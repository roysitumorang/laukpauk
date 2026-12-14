package services

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/roysitumorang/laukpauk/helper"
	"github.com/roysitumorang/laukpauk/models"
	"github.com/valkey-io/valkey-go"
)

// eventChannelPrefix: the Valkey pub/sub channels of the events, one per event channel
const eventChannelPrefix = "laukpauk:events:"

var (
	// ErrEventServiceStopped: the server is stopping, a stream can't start
	ErrEventServiceStopped = errors.New("event service stopped")
	// ErrTooManyEventStreams: the owner has the most streams allowed open already
	ErrTooManyEventStreams = errors.New("too many event streams")
)

type (
	// EventService passes events to the event streams (server-sent events) of every server: Publish sends one through
	// Valkey pub/sub, and Run, once per server, takes them all from Valkey on one connection and hands each to the
	// streams of its channel on this server.
	EventService interface {
		Publish(ctx context.Context, channel string, event *models.Event) error
		// Subscribe opens a stream's subscription to channel, at most maxStreams at once for owner (0: no limit)
		Subscribe(channel, owner string, maxStreams int) (*EventSubscription, error)
		// Run receives the events until stop ends, then ends every subscription (Done closes)
		Run(stop context.Context) error
		// Done is closed once the server stops: the streams end
		Done() <-chan struct{}
	}

	// EventBroker carries the events between servers (Valkey pub/sub; another in tests)
	EventBroker interface {
		Publish(ctx context.Context, channel, message string) error
		// Receive hands every message of every channel to handle until ctx ends or the connection fails
		Receive(ctx context.Context, handle func(channel, message string)) error
	}

	// EventSubscription: Events has the channel's events until Close, or until the server stops
	EventSubscription struct {
		Events  <-chan *models.Event
		events  chan *models.Event
		channel string
		owner   string
		service *eventService
		once    sync.Once
	}

	eventService struct {
		broker  EventBroker
		mutex   sync.Mutex
		streams map[string]map[*EventSubscription]struct{}
		owners  map[string]int
		stopped bool
		done    chan struct{}
	}

	valkeyEventBroker struct {
		client valkey.Client
	}
)

func NewEventService(broker EventBroker) EventService {
	return &eventService{
		broker:  broker,
		streams: map[string]map[*EventSubscription]struct{}{},
		owners:  map[string]int{},
		done:    make(chan struct{}),
	}
}

// NewValkeyEventBroker carries the events on Valkey pub/sub with client (the storage's connection)
func NewValkeyEventBroker(client valkey.Client) EventBroker {
	return &valkeyEventBroker{client: client}
}

func (q *valkeyEventBroker) Publish(ctx context.Context, channel, message string) error {
	return q.client.Do(ctx, q.client.B().Publish().Channel(eventChannelPrefix+channel).Message(message).Build()).Error()
}

func (q *valkeyEventBroker) Receive(ctx context.Context, handle func(channel, message string)) error {
	return q.client.Receive(
		ctx,
		q.client.B().Psubscribe().Pattern(eventChannelPrefix+"*").Build(),
		func(message valkey.PubSubMessage) {
			handle(strings.TrimPrefix(message.Channel, eventChannelPrefix), message.Message)
		},
	)
}

func (q *eventService) Publish(ctx context.Context, channel string, event *models.Event) error {
	ctxt := "EventService-Publish"
	message, err := json.Marshal(event)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrMarshal")
		return err
	}
	if err = q.broker.Publish(ctx, channel, string(message)); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrPublish")
	}
	return err
}

func (q *eventService) Subscribe(channel, owner string, maxStreams int) (*EventSubscription, error) {
	q.mutex.Lock()
	defer q.mutex.Unlock()
	if q.stopped {
		return nil, ErrEventServiceStopped
	}
	if maxStreams > 0 && q.owners[owner] >= maxStreams {
		return nil, ErrTooManyEventStreams
	}
	events := make(chan *models.Event, models.EventSubscriptionBuffer)
	subscription := &EventSubscription{
		Events:  events,
		events:  events,
		channel: channel,
		owner:   owner,
		service: q,
	}
	if q.streams[channel] == nil {
		q.streams[channel] = map[*EventSubscription]struct{}{}
	}
	q.streams[channel][subscription] = struct{}{}
	q.owners[owner]++
	return subscription, nil
}

// Close ends the subscription; closing again does nothing
func (q *EventSubscription) Close() {
	q.once.Do(func() {
		service := q.service
		service.mutex.Lock()
		defer service.mutex.Unlock()
		if streams := service.streams[q.channel]; streams != nil {
			delete(streams, q)
			if len(streams) == 0 {
				delete(service.streams, q.channel)
			}
		}
		if service.owners[q.owner]--; service.owners[q.owner] <= 0 {
			delete(service.owners, q.owner)
		}
	})
}

func (q *eventService) Done() <-chan struct{} {
	return q.done
}

func (q *eventService) Run(stop context.Context) error {
	ctxt := "EventService-Run"
	defer func() {
		q.mutex.Lock()
		q.stopped = true
		q.mutex.Unlock()
		close(q.done)
	}()
	// a dropped connection is opened again; the events sent meanwhile are lost, the apps' reload covers them
	for {
		err := q.broker.Receive(stop, q.deliver)
		if stop.Err() != nil {
			return nil
		}
		if err != nil {
			helper.Log(stop, slog.LevelWarn, err.Error(), ctxt, "ErrReceive")
		}
		select {
		case <-stop.Done():
			return nil
		case <-time.After(time.Second):
		}
	}
}

// deliver hands a message to the streams of its channel on this server; a stream that is behind misses it
func (q *eventService) deliver(channel, message string) {
	var event models.Event
	if err := json.Unmarshal([]byte(message), &event); err != nil {
		helper.Log(context.Background(), slog.LevelWarn, err.Error(), "EventService-deliver", "ErrUnmarshal")
		return
	}
	q.mutex.Lock()
	defer q.mutex.Unlock()
	for subscription := range q.streams[channel] {
		select {
		case subscription.events <- &event:
		default:
		}
	}
}
