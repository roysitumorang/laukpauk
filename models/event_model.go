package models

import (
	"encoding/json"
	"strings"
	"time"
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

	// EventNameCode: where a code the user sends from the account's WhatsApp (or Telegram) stands, data
	// CodeEventData
	EventNameCode = "code"

	// eventChannelCodePrefix + a challenge's HMAC: the events of that code
	eventChannelCodePrefix = "code:"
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
