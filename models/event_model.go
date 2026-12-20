package models

import (
	"encoding/json"
	"strings"
	"time"
	"uuid"
)

const (
	// EventHeartbeatInterval: a comment this often keeps an event stream open through proxies and shows the app a
	// dropped connection
	EventHeartbeatInterval = 20 * time.Second
	// EventRetryInterval: how long an app's EventSource waits before reconnecting a dropped stream
	EventRetryInterval = 3 * time.Second
	// EventSubscriptionBuffer: events waiting for a slow stream; more are dropped (a stream only signals, the app
	// reloads what changed)
	EventSubscriptionBuffer = 16
	// MaxCodeEventStreams: streams open at once for one code's challenge (a page reloaded, or in two tabs)
	MaxCodeEventStreams = 3
	// MaxUserEventStreams: a signed-in user's streams open at once (devices and tabs)
	MaxUserEventStreams = 5
	// EventTicketDuration: how long a ticket to open a user's event stream lasts; it opens one stream only
	EventTicketDuration = time.Minute
	// EventStreamLifetime: a user's stream ends after this long, and the app opens another with a new ticket, so a
	// signed-out or banned user's stream doesn't outlive the check for long
	EventStreamLifetime = 30 * time.Minute
	// EventTicketLength: a ticket's length
	EventTicketLength = 43

	// EventNameCode: where a code the user sends from the account's WhatsApp (or Telegram) stands, data
	// CodeEventData
	EventNameCode = "code"
	// EventNameTransaction: a transaction of the user changed, data TransactionEventData. Sent with each transaction
	// notification, to its recipient: the buyer, or every active seller.
	EventNameTransaction = "transaction"

	// eventChannelCodePrefix + a challenge's HMAC: the events of that code
	eventChannelCodePrefix = "code:"
	// eventChannelUserPrefix + a user's ID: the events of that user
	eventChannelUserPrefix = "user:"
)

// EventStreamPath: path is an event stream's (/v1/events/..., /v1/buyer/events, /v1/seller/events), which isn't
// compressed and which nginx doesn't buffer
func EventStreamPath(path string) bool {
	return strings.HasPrefix(path, "/v1/events/") ||
		path == "/v1/buyer/events" ||
		path == "/v1/seller/events"
}

// Event is what goes down an event stream: its name and JSON data. Events only signal that something changed; the
// app then asks the usual endpoint, so a lost event costs a reload, never a wrong state.
type Event struct {
	Name string          `json:"name"`
	Data json.RawMessage `json:"data"`
}

// NewEvent is an event named name with data as JSON
func NewEvent(name string, data any) (*Event, error) {
	encoded, err := json.Marshal(data)
	if err != nil {
		return nil, err
	}
	return &Event{Name: name, Data: encoded}, nil
}

// CodeEventData: a code's state, "waiting", "confirmed", "expired" or "mismatch" (OtpState.String)
type CodeEventData struct {
	State string `json:"state"`
}

type (
	// TransactionEventData: which transaction changed, what happened (a TransactionEvent: "paid", "processed",
	// "shipped", "completed", "cancelled", "cancellation_requested", "complained", ...) and the recipient's unread
	// notifications after it
	TransactionEventData struct {
		ID                  uuid.UUID `json:"id"`
		Event               string    `json:"event"`
		UnreadNotifications int64     `json:"unread_notifications"`
	}

	// EventTicket opens one event stream of the user who asked for it, until ExpiredAt
	EventTicket struct {
		// opens one event stream, once, within a minute
		Ticket    string    `json:"ticket" example:"tk_4f1a9c0d2e"`
		ExpiredAt time.Time `json:"expired_at" example:"2026-12-19T03:15:00Z"`
	}
)

// UserEventChannel is the event channel of the user's own events
func UserEventChannel(userID uuid.UUID) string {
	return eventChannelUserPrefix + userID.String()
}

// CodeEventChannel is the event channel of the code whose challenge has otpChallenge as HMAC (users.otp_challenge)
func CodeEventChannel(otpChallenge string) string {
	return eventChannelCodePrefix + otpChallenge
}

// String names the state for an event: "mismatch", "expired", "waiting" or "confirmed"
func (q OtpState) String() string {
	switch q {
	case OtpStateExpired:
		return "expired"
	case OtpStateWaiting:
		return "waiting"
	case OtpStateConfirmed:
		return "confirmed"
	default:
		return "mismatch"
	}
}

// Final: nothing more happens to a code in this state, so its stream ends
func (q OtpState) Final() bool {
	return q != OtpStateWaiting
}
