package models

import (
	"testing"
	"time"
	"uuid"
)

func TestJobRetryDelay(t *testing.T) {
	for attempts, want := range map[int]time.Duration{
		0: 10 * time.Second,
		1: 10 * time.Second,
		2: 40 * time.Second,
		3: 90 * time.Second,
		4: 160 * time.Second,
	} {
		if got := JobRetryDelay(attempts); got != want {
			t.Errorf("JobRetryDelay(%d) = %s, want %s", attempts, got, want)
		}
	}
}

func TestJobPayload(t *testing.T) {
	id := uuid.New()
	job := Job{Topic: TopicNotification, Event: TopicNotificationEventBadge, RecordID: id}
	if got := job.Payload(); got.Topic != TopicNotification || got.Event != TopicNotificationEventBadge || got.ID != id {
		t.Errorf("Payload() = %+v", got)
	}
}
