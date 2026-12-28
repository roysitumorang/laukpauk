package externals

import (
	"testing"
	"time"
	"uuid"

	"github.com/roysitumorang/laukpauk/models"
)

// a publish without brokers ends with an error and leaves nothing behind: the jobs table has the jobs, and the client
// sending them later as well would only make duplicates
func TestKafkaPublishWithoutBrokers(t *testing.T) {
	// nothing listens on port 1
	client, err := newKafkaClient(t.Context(), []string{"127.0.0.1:1"}, "test", models.TopicMessage.String())
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	message := models.TopicPayload{Topic: models.TopicMessage, Event: models.TopicMessageEventSend, ID: uuid.New()}
	start := time.Now()
	if err = client.publish(t.Context(), 200*time.Millisecond, "", message, message); err == nil {
		t.Error("published without brokers")
	}
	if elapsed := time.Since(start); elapsed > 2*time.Second {
		t.Errorf("waited %s", elapsed)
	}
	if n := client.client.BufferedProduceRecords(); n != 0 {
		t.Errorf("%d records kept for later, want 0", n)
	}
}
