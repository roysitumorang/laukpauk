package config

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/roysitumorang/laukpauk/externals"
	"github.com/roysitumorang/laukpauk/helper"
	"github.com/roysitumorang/laukpauk/models"
)

// Kafka: the clients of the job queue. They are there once Connect succeeded; the server runs without it
type Kafka struct {
	Client       *externals.KafkaClient
	RetryClients []*externals.KafkaClient // one per attempt after the first
	ShareWorkers int                      // jobs handled at once in a share group (KAFKA_SHARE_WORKERS)
	brokers      []string
	share        bool
}

// NewKafka reads the settings, without connecting to KAFKA_BROKERS
func NewKafka() (*Kafka, error) {
	response := &Kafka{}
	for broker := range strings.SplitSeq(os.Getenv("KAFKA_BROKERS"), ",") {
		if broker = strings.TrimSpace(broker); broker != "" {
			response.brokers = append(response.brokers, broker)
		}
	}
	if len(response.brokers) == 0 {
		return nil, errors.New("KAFKA_BROKERS is empty: set it (localhost:9092), or JOB_QUEUE_DRIVER=postgres to do without Kafka")
	}
	// env KAFKA_CONSUMER: group (the default) or share
	switch kafkaConsumer := cmp.Or(os.Getenv("KAFKA_CONSUMER"), models.KafkaConsumerGroup); kafkaConsumer {
	case models.KafkaConsumerGroup:
	case models.KafkaConsumerShare:
		response.share = true
		var err error
		if response.ShareWorkers, err = models.ParseKafkaShareWorkers(os.Getenv("KAFKA_SHARE_WORKERS")); err != nil {
			return nil, err
		}
	default:
		return nil, fmt.Errorf("KAFKA_CONSUMER: %q isn't %s or %s", kafkaConsumer, models.KafkaConsumerGroup, models.KafkaConsumerShare)
	}
	return response, nil
}

// Connect connects to the brokers and creates the topics. After an error it can be called again
func (q *Kafka) Connect(ctx context.Context) (err error) {
	defer func() {
		if err != nil {
			q.Disconnect(ctx)
		}
	}()
	if q.share {
		q.Client, err = externals.NewKafkaShareClient(ctx, q.brokers)
	} else {
		q.Client, err = externals.NewKafkaClient(ctx, q.brokers)
	}
	if err != nil {
		return
	}
	if err = q.Client.Ping(ctx); err != nil {
		return fmt.Errorf("kafka: no answer from KAFKA_BROKERS %v: %w", q.brokers, err)
	}
	for _, topic := range models.SliceTopics {
		if err = q.Client.Publish(ctx, topic, models.TopicPayload{Topic: models.Topic(topic)}); err != nil {
			return
		}
	}
	// a failed job waits on a retry topic per attempt; an empty payload creates the topic
	for attempts := 1; attempts < models.JobMaxAttempts; attempts++ {
		if err = q.Client.Publish(ctx, models.KafkaRetryTopic(attempts), models.TopicPayload{}); err != nil {
			return
		}
		retryClient, errRetry := externals.NewKafkaRetryClient(ctx, q.brokers, attempts)
		if err = errRetry; err != nil {
			return
		}
		q.RetryClients = append(q.RetryClients, retryClient)
	}
	return
}

// Disconnect makes the clients leave their groups together. A leave during a rebalance (another server joining) waits
// for it, up to the rebalance timeout: past models.KafkaCloseTimeout the process goes on, and the brokers drop its
// members when their sessions end. Connect makes new clients.
func (q *Kafka) Disconnect(ctx context.Context) {
	ctxt := "Config-Kafka-Disconnect"
	var wg sync.WaitGroup
	for _, kafkaClient := range append(q.RetryClients, q.Client) {
		if kafkaClient != nil {
			wg.Go(kafkaClient.Close)
		}
	}
	q.Client, q.RetryClients = nil, nil
	closed := make(chan struct{})
	go func() {
		wg.Wait()
		close(closed)
	}()
	select {
	case <-closed:
	case <-time.After(models.KafkaCloseTimeout):
		helper.Log(ctx, slog.LevelWarn, helper.Sprintf("kafka: leaving the groups takes over %s, going on without waiting", models.KafkaCloseTimeout), ctxt, "ErrClose")
	}
}
