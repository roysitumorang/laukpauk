package externals

import (
	"context"
	"crypto/subtle"
	"errors"
	"time"

	"github.com/roysitumorang/laukpauk/models"
)

// PaymentGateway is what the backend needs from a payment gateway (Xendit, Kasera Pay, DOKU): ask an order's payment,
// call it off, and read the gateway's notification of a payment. PAYMENT_GATEWAY picks the one new orders use; each
// order then stays with its own (transactions.payment_gateway).
type PaymentGateway interface {
	Gateway() models.PaymentGateway
	// Create asks the gateway for an order's payment through one of its channels.
	Create(ctx context.Context, order PaymentOrder) (*Payment, error)
	// Void calls off a payment that is still open, so it can't be paid any more; gateways without such a call let
	// it expire.
	Void(ctx context.Context, reference, orderID string) error
	// Notification authenticates a webhook request and reads it; nil, without an error, for a notification about
	// nothing the backend acts on (e.g. a test ping).
	Notification(ctx context.Context, request PaymentWebhookRequest) (*PaymentNotification, error)
}

// PaymentWebhookRequest is a gateway's request to the backend, as received: some gateways sign the method and the
// path (as the gateway called it, before any rewrite) besides the body.
type PaymentWebhookRequest struct {
	Method string
	Path   string
	Header func(key string) string
	Body   []byte
}

// PaymentTokenIssuer is a gateway that first asks the backend for an access token, then sends its notifications
// with it (DOKU SNAP): IssueToken answers that request's HTTP status and body.
// PaymentSimulator is a gateway whose test mode settles a payment without money, for testing (the buyer app's
// development builds): the gateway then notifies the backend as it would for a real payment
type PaymentSimulator interface {
	// TestMode: the gateway's credentials are test ones (only then can a payment be simulated)
	TestMode() bool
	// SimulatePayment pays the payment its details (Payment.Details, saved with the order) describe
	SimulatePayment(ctx context.Context, details map[string]any) error
}

type PaymentTokenIssuer interface {
	IssueToken(ctx context.Context, request PaymentWebhookRequest) (int, any)
}

// PaymentMethodLister is a gateway that lists its payment methods (Kasera's GET /v1/payment_methods), so its
// payment_channels can be kept in step with them (`payment_channel sync`).
type PaymentMethodLister interface {
	PaymentMethods(ctx context.Context) ([]*models.PaymentChannel, error)
}

// PaymentOrder is what a gateway is asked to collect for an order.
type PaymentOrder struct {
	// the order's id: the gateway's external / reference id, so its notifications name the order
	OrderID         string
	ReferenceNumber string
	Amount          int64
	ChannelCode     string
	Description     string
	ExpiresIn       time.Duration
	CustomerName    string
	CustomerPhone   string
	DeliveryDate    time.Time
}

// Payment is what the gateway answered: how the buyer pays, and until when.
type Payment struct {
	Reference    string
	Type         models.PaymentType
	Code         *string
	URL          *string
	Instructions *models.PaymentInstructions
	ExpiresAt    time.Time
	// what only this gateway has (transactions.payment_details)
	Details map[string]any
}

// PaymentNotification is a gateway's notification about an order's payment.
type PaymentNotification struct {
	// the notification's own id (transactions.payment_notification_id)
	ID string
	// the order's id, as sent in PaymentOrder.OrderID
	OrderID       string
	Reference     string
	Amount        int64
	Status        models.PaymentStatus
	PaidAt        time.Time
	Fee           *int64
	FailureReason *string
}

var (
	// ErrPaymentNotificationUnauthenticated: the request's token or signature is missing or wrong.
	ErrPaymentNotificationUnauthenticated = errors.New("payment notification: not authenticated")
	// ErrPaymentNotificationInvalid: the body can't be read as a notification.
	ErrPaymentNotificationInvalid = errors.New("payment notification: invalid")
	// ErrPaymentSimulationUnavailable: the order's gateway can't simulate a payment, or isn't in test mode
	ErrPaymentSimulationUnavailable = errors.New("payment simulation: only with a payment gateway in test mode")
	// ErrPaymentNotPending: the order has no payment waiting to be paid
	ErrPaymentNotPending = errors.New("payment: not waiting to be paid")
	// ErrPaymentClosedAtGateway: the gateway no longer takes a payment for the order (paid, expired or cancelled
	// there), though the order still waits: the gateway's notification hasn't arrived
	ErrPaymentClosedAtGateway = errors.New("payment: already paid (or closed) at the gateway, but its notification hasn't arrived; check the webhook URL in the gateway's dashboard (DOMAIN/v1/payments/...)")
)

// secretsEqual compares a received secret with the configured one in constant time; an unconfigured secret never
// matches.
func secretsEqual(received, configured string) bool {
	return configured != "" && subtle.ConstantTimeCompare([]byte(received), []byte(configured)) == 1
}
