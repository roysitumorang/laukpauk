package config

import (
	"cmp"
	"context"
	"fmt"
	"log/slog"
	"os"
	"strings"

	"github.com/roysitumorang/laukpauk/externals"
	"github.com/roysitumorang/laukpauk/helper"
	"github.com/roysitumorang/laukpauk/models"
)

// Kafka: the clients of the job queue
type Kafka struct {
	Client       *externals.KafkaClient
	RetryClients []*externals.KafkaClient // one per attempt after the first
	ShareWorkers int                      // jobs handled at once in a share group (KAFKA_SHARE_WORKERS)
}

// NewKafka connects to KAFKA_BROKERS and creates the topics
func NewKafka(ctx context.Context) (*Kafka, error) {
	ctxt := "Config-NewKafka"
	var (
		response Kafka
		err      error
	)
	brokers := strings.Split(os.Getenv("KAFKA_BROKERS"), ",")
	// env KAFKA_CONSUMER: group (the default) or share
	switch kafkaConsumer := cmp.Or(os.Getenv("KAFKA_CONSUMER"), models.KafkaConsumerGroup); kafkaConsumer {
	case models.KafkaConsumerGroup:
		response.Client, err = externals.NewKafkaClient(ctx, brokers)
	case models.KafkaConsumerShare:
		if response.ShareWorkers, err = models.ParseKafkaShareWorkers(os.Getenv("KAFKA_SHARE_WORKERS")); err == nil {
			response.Client, err = externals.NewKafkaShareClient(ctx, brokers)
		}
	default:
		err = fmt.Errorf("KAFKA_CONSUMER: %q isn't %s or %s", kafkaConsumer, models.KafkaConsumerGroup, models.KafkaConsumerShare)
	}
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrNewKafkaClient")
		return nil, err
	}
	if err = response.Client.Ping(ctx); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrPing")
		return nil, err
	}
	messages := make([]models.TopicPayload, len(models.SliceTopics))
	for i, topic := range models.SliceTopics {
		messages[i] = models.TopicPayload{
			Topic: models.Topic(topic),
		}
	}
	if err = response.Client.Publish(ctx, messages...); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrPublish")
		return nil, err
	}
	// a failed job waits on a retry topic per attempt; an empty payload creates the topic
	for attempts := 1; attempts < models.JobMaxAttempts; attempts++ {
		retryClient, err := externals.NewKafkaRetryClient(ctx, brokers, attempts)
		if err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrNewKafkaRetryClient")
			return nil, err
		}
		response.RetryClients = append(response.RetryClients, retryClient)
		if err = response.Client.PublishTo(ctx, models.KafkaRetryTopic(attempts), models.TopicPayload{}); err != nil {
			helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrPublishTo")
			return nil, err
		}
	}
	return &response, nil
}
