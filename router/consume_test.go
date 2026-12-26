package router

import (
	"context"
	"os"
	"testing"
	"uuid"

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
