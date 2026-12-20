package services

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/roysitumorang/laukpauk/models"
)

// memoryEventBroker stands for Valkey pub/sub: what is published reaches every Receive
type memoryEventBroker struct {
	mutex    sync.Mutex
	handlers []func(channel, message string)
	ready    chan struct{}
	values   map[string]memoryValue
}

type memoryValue struct {
	value     string
	expiredAt time.Time
}

func newMemoryEventBroker() *memoryEventBroker {
	return &memoryEventBroker{ready: make(chan struct{}, 1), values: map[string]memoryValue{}}
}

func (q *memoryEventBroker) Put(_ context.Context, key, value string, ttl time.Duration) error {
	q.mutex.Lock()
	defer q.mutex.Unlock()
	q.values[key] = memoryValue{value: value, expiredAt: time.Now().Add(ttl)}
	return nil
}

func (q *memoryEventBroker) Take(_ context.Context, key string) (string, error) {
	q.mutex.Lock()
	defer q.mutex.Unlock()
	value, ok := q.values[key]
	delete(q.values, key)
	if !ok || time.Now().After(value.expiredAt) {
		return "", nil
	}
	return value.value, nil
}

func (q *memoryEventBroker) Publish(_ context.Context, channel, message string) error {
	q.mutex.Lock()
	defer q.mutex.Unlock()
	for _, handle := range q.handlers {
		handle(channel, message)
	}
	return nil
}

func (q *memoryEventBroker) Receive(ctx context.Context, handle func(channel, message string)) error {
	q.mutex.Lock()
	q.handlers = append(q.handlers, handle)
	q.mutex.Unlock()
	q.ready <- struct{}{}
	<-ctx.Done()
	return ctx.Err()
}

func TestEventServiceDelivers(t *testing.T) {
	broker := newMemoryEventBroker()
	service := NewEventService(broker)
	stop, cancel := context.WithCancel(context.Background())
	ran := make(chan error, 1)
	go func() { ran <- service.Run(stop) }()
	<-broker.ready

	first, err := service.Subscribe("code:a", "a", 0)
	if err != nil {
		t.Fatal(err)
	}
	other, err := service.Subscribe("code:b", "b", 0)
	if err != nil {
		t.Fatal(err)
	}
	event, _ := models.NewEvent(models.EventNameCode, models.CodeEventData{State: "confirmed"})
	if err = service.Publish(context.Background(), "code:a", event); err != nil {
		t.Fatal(err)
	}
	select {
	case got := <-first.Events:
		if got.Name != models.EventNameCode || string(got.Data) != `{"state":"confirmed"}` {
			t.Errorf("got %s %s", got.Name, got.Data)
		}
	case <-time.After(time.Second):
		t.Fatal("the subscriber of code:a got nothing")
	}
	select {
	case got := <-other.Events:
		t.Errorf("the subscriber of code:b got %s", got.Name)
	default:
	}

	// a closed subscription gets nothing more
	first.Close()
	first.Close()
	_ = service.Publish(context.Background(), "code:a", event)
	select {
	case <-first.Events:
		t.Error("a closed subscription got an event")
	default:
	}

	// a stop ends the streams and refuses new ones
	cancel()
	if err = <-ran; err != nil {
		t.Fatal(err)
	}
	select {
	case <-service.Done():
	default:
		t.Fatal("Done isn't closed after the stop")
	}
	if _, err = service.Subscribe("code:c", "c", 0); !errors.Is(err, ErrEventServiceStopped) {
		t.Errorf("Subscribe after the stop: %v", err)
	}
}

func TestEventServiceLimitsStreams(t *testing.T) {
	service := NewEventService(newMemoryEventBroker())
	var subscriptions []*EventSubscription
	for range 3 {
		subscription, err := service.Subscribe("code:a", "a", 3)
		if err != nil {
			t.Fatal(err)
		}
		subscriptions = append(subscriptions, subscription)
	}
	if _, err := service.Subscribe("code:a", "a", 3); !errors.Is(err, ErrTooManyEventStreams) {
		t.Fatalf("a 4th stream: %v", err)
	}
	// another owner has its own limit
	if _, err := service.Subscribe("code:b", "b", 3); err != nil {
		t.Fatal(err)
	}
	subscriptions[0].Close()
	if _, err := service.Subscribe("code:a", "a", 3); err != nil {
		t.Fatalf("after one closed: %v", err)
	}
}

func TestEventServiceDropsForSlowStream(t *testing.T) {
	broker := newMemoryEventBroker()
	service := NewEventService(broker)
	stop, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() { _ = service.Run(stop) }()
	<-broker.ready
	subscription, err := service.Subscribe("seller:1", "1", 0)
	if err != nil {
		t.Fatal(err)
	}
	event, _ := models.NewEvent("order", map[string]string{"id": "x"})
	// a stream that is behind misses events instead of holding up the others
	for range models.EventSubscriptionBuffer + 5 {
		if err = service.Publish(context.Background(), "seller:1", event); err != nil {
			t.Fatal(err)
		}
	}
	if got := len(subscription.Events); got != models.EventSubscriptionBuffer {
		t.Errorf("%d events wait, want %d", got, models.EventSubscriptionBuffer)
	}
}

func TestEventServiceTickets(t *testing.T) {
	broker := newMemoryEventBroker()
	service := NewEventService(broker)
	ctx := context.Background()
	ticket, err := service.CreateTicket(ctx, "buyer:1")
	if err != nil {
		t.Fatal(err)
	}
	if len(ticket.Ticket) != models.EventTicketLength || time.Until(ticket.ExpiredAt) > models.EventTicketDuration {
		t.Fatalf("ticket %q until %s", ticket.Ticket, ticket.ExpiredAt)
	}
	// the ticket isn't kept in the clear
	for key := range broker.values {
		if strings.Contains(key, ticket.Ticket) {
			t.Errorf("key %q holds the ticket", key)
		}
	}
	owner, err := service.UseTicket(ctx, ticket.Ticket)
	if err != nil || owner != "buyer:1" {
		t.Fatalf("UseTicket = %q, %v", owner, err)
	}
	// once only
	if _, err = service.UseTicket(ctx, ticket.Ticket); !errors.Is(err, ErrEventTicketInvalid) {
		t.Errorf("a spent ticket: %v", err)
	}
	for _, bad := range []string{"", "short", strings.Repeat("x", models.EventTicketLength)} {
		if _, err = service.UseTicket(ctx, bad); !errors.Is(err, ErrEventTicketInvalid) {
			t.Errorf("UseTicket(%q): %v", bad, err)
		}
	}
	// an expired ticket
	expired, _ := service.CreateTicket(ctx, "buyer:2")
	for key, value := range broker.values {
		value.expiredAt = time.Now().Add(-time.Second)
		broker.values[key] = value
	}
	if _, err = service.UseTicket(ctx, expired.Ticket); !errors.Is(err, ErrEventTicketInvalid) {
		t.Errorf("an expired ticket: %v", err)
	}
}
