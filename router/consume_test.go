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

// a panic is a failed job, not the end of the consumer
func TestRunKafkaJobPanic(t *testing.T) {
	q := &Service{MessageService: panickingMessageService{}}
	if err := q.runKafkaJob(t.Context(), models.TopicPayload{Topic: models.TopicMessage, ID: uuid.New()}); err == nil {
		t.Error("a panic wasn't reported as a failure")
	}
}

type deferringJobQueueService struct {
	services.JobQueueService
	runAt    time.Time
	deferred []models.TopicPayload
}

func (q *deferringJobQueueService) Defer(_ context.Context, runAt time.Time, request models.TopicPayload) error {
	q.runAt = runAt
	q.deferred = append(q.deferred, request)
	return nil
}

// a failed job that can't reach its retry topic waits in the database, with its attempts counted
func TestRetryKafkaJobWithoutBrokers(t *testing.T) {
	// nothing listens on port 1
	client, err := externals.NewKafkaRetryClient(t.Context(), []string{"127.0.0.1:1"}, 1)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	jobQueueService := &deferringJobQueueService{}
	q := &Service{Kafka: &config.Kafka{Client: client}, JobQueueService: jobQueueService}
	// done already: the test needn't wait models.KafkaPublishTimeout
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	id := uuid.New()
	q.retryKafkaJob(ctx, models.TopicPayload{Topic: models.TopicMessage, Event: models.TopicMessageEventSend, ID: id}, 2, errors.New("broken"))
	if len(jobQueueService.deferred) != 1 {
		t.Fatalf("%d jobs kept, want 1", len(jobQueueService.deferred))
	}
	if got := jobQueueService.deferred[0]; got.ID != id || got.Topic != models.TopicMessage || got.Attempts != 2 || got.Error != "broken" {
		t.Errorf("kept %+v", got)
	}
	if wait := time.Until(jobQueueService.runAt); wait > models.JobRetryDelay(2) || wait < models.JobRetryDelay(2)-5*time.Second {
		t.Errorf("due in %s", wait)
	}
}
