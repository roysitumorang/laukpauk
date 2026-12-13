package externals

import (
	"cmp"
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/goccy/go-json/v2"
	"github.com/roysitumorang/laukpauk/config"
	"github.com/roysitumorang/laukpauk/helper"
	"github.com/roysitumorang/laukpauk/models"
	"github.com/roysitumorang/laukpauk/pools"
	"github.com/twmb/franz-go/pkg/kgo"
)

type KafkaClient struct {
	client *kgo.Client
}

type KafkaTopic struct {
	Name     string
	Payloads []map[string]any
}

func NewKafkaClient(ctx context.Context, brokers []string) (*KafkaClient, error) {
	return newKafkaClient(ctx, brokers, config.AppName, models.SliceTopics...)
}

// NewKafkaRetryClient consumes models.KafkaRetryTopic(attempts), in its own consumer group: its records wait their
// delay, which would hold up the other topics
func NewKafkaRetryClient(ctx context.Context, brokers []string, attempts int) (*KafkaClient, error) {
	topic := models.KafkaRetryTopic(attempts)
	return newKafkaClient(ctx, brokers, config.AppName+"-"+topic, topic)
}

func newKafkaClient(ctx context.Context, brokers []string, group string, topics ...string) (*KafkaClient, error) {
	ctxt := "KafkaClient-NewKafkaClient"
	client, err := kgo.NewClient(
		kgo.SeedBrokers(brokers...),
		kgo.ConsumerGroup(group),
		kgo.AllowAutoTopicCreation(),
		kgo.ConsumeTopics(topics...),
		kgo.DisableAutoCommit(),
		kgo.BlockRebalanceOnPoll(),
		kgo.RequiredAcks(kgo.AllISRAcks()),
		kgo.ConsumeResetOffset(kgo.NewOffset().AtStart()),
	)
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrNewClient")
		return nil, err
	}
	return &KafkaClient{client: client}, nil
}

func (s *KafkaClient) Ping(ctx context.Context) (err error) {
	ctxt := "KafkaClient-Ping"
	if err = s.client.Ping(ctx); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrPing")
	}
	return
}

// Publish sends each payload to the topic it names
func (s *KafkaClient) Publish(ctx context.Context, request ...models.TopicPayload) (err error) {
	return s.publish(ctx, "", request...)
}

// PublishTo sends the payloads to topic (a retry or dead-letter topic), which they don't name
func (s *KafkaClient) PublishTo(ctx context.Context, topic string, request ...models.TopicPayload) (err error) {
	return s.publish(ctx, topic, request...)
}

func (s *KafkaClient) publish(ctx context.Context, topic string, request ...models.TopicPayload) (err error) {
	ctxt := "KafkaClient-Publish"
	if len(request) == 0 {
		return
	}
	sb := pools.BuilderPool.Get()
	defer func() {
		sb.Reset()
		pools.BuilderPool.Put(sb)
	}()
	now := time.Now()
	var wg sync.WaitGroup
	for _, message := range request {
		payload, err := json.Marshal(message)
		if err != nil {
			helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrMarshal")
			return err
		}
		wg.Add(1)
		record := &kgo.Record{
			Topic: cmp.Or(topic, message.Topic.String()),
			Value: payload,
		}
		s.client.Produce(ctx, record, func(result *kgo.Record, err error) {
			defer wg.Done()
			if err != nil {
				helper.Capture(ctx, slog.LevelError, fmt.Errorf("publish message failed: %v", err), ctxt, "ErrProduce")
				return
			}
			sb.Reset()
			_, _ = fmt.Fprintf(sb, "published message to topic %s[%d]@%d: %s in %s", result.Topic, result.Partition, result.Offset, result.Value, time.Since(now).String())
			helper.Log(ctx, slog.LevelInfo, sb.String(), ctxt, "")
		})
	}
	wg.Wait()
	if err = s.client.Flush(ctx); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrFlush")
	}
	return
}

func (s *KafkaClient) PollFetches(ctx context.Context) kgo.Fetches {
	return s.client.PollFetches(ctx)
}

func (s *KafkaClient) CommitUncommittedOffsets(ctx context.Context) (err error) {
	ctxt := "KafkaClient-CommitUncommittedOffsets"
	if err = s.client.CommitUncommittedOffsets(ctx); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrCommitUncommittedOffsets")
	}
	return
}

func (s *KafkaClient) AllowRebalance() {
	s.client.AllowRebalance()
}

func (s *KafkaClient) Close() {
	s.client.Close()
}
