package models

import (
	"time"
	"uuid"
)

// The job queue behind the notification and message topics: env JOB_QUEUE_DRIVER picks Kafka (the default) or a
// table in PostgreSQL (jobs).
const (
	JobQueueDriverKafka    = "kafka"
	JobQueueDriverPostgres = "postgres"
)

const (
	// JobBatchSize is how many due jobs a worker claims at once
	JobBatchSize = 50
	// JobPollInterval is how often a worker looks for due jobs; a job published by the same process wakes it at once
	JobPollInterval = time.Second
	// JobMaxAttempts is how many times a job runs before it is kept as failed
	JobMaxAttempts = 5
	// JobLockTimeout is how long a claimed job may run: a job claimed longer ago (its worker stopped) is due again
	JobLockTimeout = 5 * time.Minute
	// JobFailedRetentionDays is how long a failed job stays in the table, to be looked into
	JobFailedRetentionDays = 7
)

// Job is a TopicPayload waiting in the jobs table
type Job struct {
	ID       uuid.UUID
	Topic    Topic
	Event    TopicEvent
	RecordID uuid.UUID
	Attempts int
}

func (q *Job) Payload() TopicPayload {
	return TopicPayload{
		Topic: q.Topic,
		Event: q.Event,
		ID:    q.RecordID,
	}
}

// JobRetryDelay is the wait before a job's next run after its attempts-th one failed: 10s, 40s, 1m30s, 2m40s...
func JobRetryDelay(attempts int) time.Duration {
	attempts = max(attempts, 1)
	return time.Duration(attempts*attempts) * 10 * time.Second
}
