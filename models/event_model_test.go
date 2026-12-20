package models

import (
	"testing"
	"uuid"
)

func TestOtpStateEvent(t *testing.T) {
	for state, want := range map[OtpState]string{
		OtpStateMismatch:  "mismatch",
		OtpStateExpired:   "expired",
		OtpStateWaiting:   "waiting",
		OtpStateConfirmed: "confirmed",
	} {
		if got := state.String(); got != want {
			t.Errorf("%d.String() = %q, want %q", state, got, want)
		}
		if got := state.Final(); got != (state != OtpStateWaiting) {
			t.Errorf("%s.Final() = %v", want, got)
		}
	}
}

func TestEventStreamPath(t *testing.T) {
	for path, want := range map[string]bool{
		"/v1/events/codes/abc":    true,
		"/v1/buyer/events":        true,
		"/v1/seller/events":       true,
		"/v1/buyer/events/ticket": false,
		"/v1/buyer/transactions":  false,
		"/v1/eventsx":             false,
		"/events/v1/codes/abc":    false,
	} {
		if got := EventStreamPath(path); got != want {
			t.Errorf("EventStreamPath(%q) = %v, want %v", path, got, want)
		}
	}
}

func TestNewEvent(t *testing.T) {
	event, err := NewEvent(EventNameCode, CodeEventData{State: "confirmed"})
	if err != nil {
		t.Fatal(err)
	}
	if event.Name != "code" || string(event.Data) != `{"state":"confirmed"}` {
		t.Errorf("NewEvent = %s %s", event.Name, event.Data)
	}
}

func TestTransactionEventData(t *testing.T) {
	id, err := uuid.Parse("0193e8a0-0000-7000-8000-000000000001")
	if err != nil {
		t.Fatal(err)
	}
	event, err := NewEvent(EventNameTransaction, TransactionEventData{ID: id, Event: string(TransactionEventShipped), UnreadNotifications: 3})
	if err != nil {
		t.Fatal(err)
	}
	want := `{"id":"0193e8a0-0000-7000-8000-000000000001","event":"shipped","unread_notifications":3}`
	if string(event.Data) != want {
		t.Errorf("data %s, want %s", event.Data, want)
	}
	if got := UserEventChannel(id); got != "user:0193e8a0-0000-7000-8000-000000000001" {
		t.Errorf("UserEventChannel = %q", got)
	}
}
