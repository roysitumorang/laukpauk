package models

import (
	"errors"
	"fmt"
	"strconv"
	"time"
	"uuid"
)

// The job queue behind the notification and message topics: env JOB_QUEUE_DRIVER picks Kafka (the default) or a
// table in PostgreSQL (jobs). With Kafka that table is the outbox: a job stays there until
// it is done, so nothing the brokers lose is lost.
const (
	JobQueueDriverKafka    = "kafka"
	JobQueueDriverPostgres = "postgres"
)

// How the Kafka driver consumes the job topics: env KAFKA_CONSUMER picks a consumer group (the default), where each
// partition goes to one server, or a share group (KIP-932, Kafka 4.2+), where every server takes jobs from every
// partition, each job locked to one server until it acknowledges it. The retry topics always use consumer groups:
// their jobs wait their delay in order.
const (
	KafkaConsumerGroup = "group"
	KafkaConsumerShare = "share"
	// KafkaShareGroupSuffix: the share group is the consumer group's name plus this, as both kinds of group share
	// one namespace
	KafkaShareGroupSuffix = "-share"
	// KafkaShareMaxRecords is how many jobs a server holds at once in a share group; each stays locked to it for the
	// broker's share.record.lock.duration.ms (30 seconds by default), so a batch must be handled within that
	KafkaShareMaxRecords = 20
	// DefaultKafkaShareWorkers is how many jobs a server handles at once in a share group (env KAFKA_SHARE_WORKERS,
	// 1 to KafkaShareMaxRecords)
	DefaultKafkaShareWorkers = 4
	// KafkaCloseTimeout is how long a stop waits for the Kafka clients to leave their groups
	KafkaCloseTimeout = 5 * time.Second
	// KafkaPublishTimeout is how long a publish waits for the brokers to store its jobs
	KafkaPublishTimeout = 10 * time.Second
	// KafkaRetryInterval is the wait before the brokers are tried again when they don't answer
	KafkaRetryInterval = 5 * time.Second
	// KafkaPause is the wait of a consumer after an error of the brokers
	KafkaPause = time.Second
	// KafkaShareFeature is the broker feature of share groups, at least version 1 when they are on
	KafkaShareFeature = "share.version"
)

// ErrKafkaShareGroupsOff: the brokers don't have share groups on (Kafka before 4.2, or share.version 0)
var ErrKafkaShareGroupsOff = errors.New("kafka: share groups are off on the brokers (share.version < 1); turn them on with kafka-features.sh --bootstrap-server <broker> upgrade --feature share.version=1, or use KAFKA_CONSUMER=group")

// ErrJobRunning: another worker has the job, or had it when it stopped a moment ago
var ErrJobRunning = errors.New("the job is already running")

// ErrKafkaTopicsGone: the brokers no longer know the topics, because they came back without their data. The clients then
// have to be made again
var ErrKafkaTopicsGone = errors.New("kafka: the brokers lost the topics")

// ParseKafkaShareWorkers reads env KAFKA_SHARE_WORKERS: empty is DefaultKafkaShareWorkers
func ParseKafkaShareWorkers(value string) (int, error) {
	if value == "" {
		return DefaultKafkaShareWorkers, nil
	}
	workers, err := strconv.Atoi(value)
	if err != nil || workers < 1 || workers > KafkaShareMaxRecords {
		return 0, fmt.Errorf("KAFKA_SHARE_WORKERS: %q isn't a number from 1 to %d", value, KafkaShareMaxRecords)
	}
	return workers, nil
}

const (
	// JobBatchSize is how many due jobs a worker claims at once
	JobBatchSize = 50
	// JobPollInterval is how often a worker looks for due jobs; a job published by the same process wakes it at once
	JobPollInterval = time.Second
	// JobMaxAttempts is how many times a job runs before it is kept as failed
	JobMaxAttempts = 5
	// JobLockTimeout is how long a claimed job may run: a job claimed longer ago (its worker stopped) is due again
	JobLockTimeout = 5 * time.Minute
	// JobRepublishAfter is how long a job published to Kafka may wait to run after it was due: past it, the brokers have
	// probably lost it, so it is published again. A second record does no harm, the job runs once
	JobRepublishAfter = 10 * time.Minute
	// JobFailedRetentionDays is how long a failed job stays in the table, to be looked into
	JobFailedRetentionDays = 7
)

// The Kafka driver's retries: a job failed for the n-th time goes to KafkaRetryTopic(n), consumed JobRetryDelay(n)
// after; after JobMaxAttempts it goes to KafkaDeadTopic, kept for the broker's retention (log.retention.hours, 7
// days by default) and consumed by nobody.
const KafkaDeadTopic = "job-dead"

// KafkaRetryTopic is the topic of the jobs whose attempts-th run failed, 1 to JobMaxAttempts-1
func KafkaRetryTopic(attempts int) string {
	return "job-retry-" + strconv.Itoa(attempts)
}

// Job is a TopicPayload waiting in the jobs table
type Job struct {
	ID       uuid.UUID
	Topic    Topic
	Event    TopicEvent
	RecordID uuid.UUID
	Attempts int
	// why the last attempt failed
	LastError *string
}

func (q *Job) Payload() TopicPayload {
	response := TopicPayload{
		Topic:    q.Topic,
		Event:    q.Event,
		ID:       q.RecordID,
		JobID:    q.ID,
		Attempts: q.Attempts,
	}
	if q.LastError != nil {
		response.Error = *q.LastError
	}
	return response
}

// JobRetryDelay is the wait before a job's next run after its attempts-th one failed: 10s, 40s, 1m30s, 2m40s...
func JobRetryDelay(attempts int) time.Duration {
	attempts = max(attempts, 1)
	return time.Duration(attempts*attempts) * 10 * time.Second
}
