package externals

import (
	"context"
	"errors"
	"testing"
	"time"
	"uuid"

	"github.com/roysitumorang/laukpauk/models"
)

// a request isn't held by brokers that are away
func TestKafkaPublishWithoutBrokers(t *testing.T) {
	// nothing listens on port 1
	client, err := newKafkaClient(t.Context(), []string{"127.0.0.1:1"}, "test", models.TopicMessage.String())
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	message := models.TopicPayload{Topic: models.TopicMessage, Event: models.TopicMessageEventSend, ID: uuid.New()}
	start := time.Now()
	if err = client.publish(t.Context(), 200*time.Millisecond, "", message, message); !errors.Is(err, models.ErrKafkaPublishPending) {
		t.Errorf("got %v, want ErrKafkaPublishPending", err)
	}
	if elapsed := time.Since(start); elapsed > 2*time.Second {
		t.Errorf("waited %s", elapsed)
	}
	if n := client.client.BufferedProduceRecords(); n != 2 {
		t.Errorf("%d records kept for later, want 2", n)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
	defer cancel()
	if err = client.PublishTo(ctx, models.KafkaDeadTopic, message); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("got %v, want the context's error", err)
	}
}
