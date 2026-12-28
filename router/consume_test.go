package router

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"
	"uuid"

	"github.com/roysitumorang/laukpauk/config"
	"github.com/roysitumorang/laukpauk/externals"
	"github.com/roysitumorang/laukpauk/helper"
	"github.com/roysitumorang/laukpauk/models"
	"github.com/roysitumorang/laukpauk/services"
)

// TestMain sets up the logger: a panic is logged with helper.Capture.
func TestMain(m *testing.M) {
	helper.NewLogger()
	os.Exit(m.Run())
}

type panickingMessageService struct {
	services.MessageService
}

func (panickingMessageService) ConsumeMessage(context.Context, models.Topic, models.TopicPayload) error {
	panic("oops")
}

type fakeJobQueueService struct {
	services.JobQueueService
	attempts  int
	err       error
	published int
	runAt     time.Time
	deferred  []models.TopicPayload
}

func (q *fakeJobQueueService) RunJob(context.Context, uuid.UUID, func(context.Context, models.TopicPayload) error) (int, error) {
	return q.attempts, q.err
}

func (q *fakeJobQueueService) RetryPublished(context.Context, uuid.UUID, int) {
	q.published++
}

func (q *fakeJobQueueService) Defer(_ context.Context, runAt time.Time, request models.TopicPayload) error {
	q.runAt = runAt
	q.deferred = append(q.deferred, request)
	return nil
}

// a retry that the brokers can't take isn't marked as published: its row makes sure it runs
func TestRunKafkaJobWithoutBrokers(t *testing.T) {
	// nothing listens on port 1
	client, err := externals.NewKafkaRetryClient(t.Context(), []string{"127.0.0.1:1"}, 1)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	jobQueueService := &fakeJobQueueService{attempts: 2, err: errors.New("broken")}
	q := &Service{Kafka: &config.Kafka{Client: client}, JobQueueService: jobQueueService}
	// done already: the test needn't wait models.KafkaPublishTimeout
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	q.runKafkaJob(ctx, models.TopicPayload{Topic: models.TopicMessage, Event: models.TopicMessageEventSend, ID: uuid.New(), JobID: uuid.New()})
	if jobQueueService.published != 0 || len(jobQueueService.deferred) != 0 {
		t.Errorf("published %d times, %d jobs stored", jobQueueService.published, len(jobQueueService.deferred))
	}
}

// a job published before the outbox has no row: a panic is a failure, not the end of the consumer, and gives it one
func TestRunKafkaJobWithoutRow(t *testing.T) {
	jobQueueService := &fakeJobQueueService{}
	q := &Service{MessageService: panickingMessageService{}, JobQueueService: jobQueueService}
	id := uuid.New()
	q.runKafkaJob(t.Context(), models.TopicPayload{Topic: models.TopicMessage, Event: models.TopicMessageEventSend, ID: id, Attempts: 1})
	if len(jobQueueService.deferred) != 1 {
		t.Fatalf("%d jobs stored, want 1", len(jobQueueService.deferred))
	}
	if got := jobQueueService.deferred[0]; got.ID != id || got.Topic != models.TopicMessage || got.Attempts != 2 || got.Error != "panic: oops" {
		t.Errorf("stored %+v", got)
	}
	if wait := time.Until(jobQueueService.runAt); wait > models.JobRetryDelay(2) || wait < models.JobRetryDelay(2)-5*time.Second {
		t.Errorf("due in %s", wait)
	}
}
