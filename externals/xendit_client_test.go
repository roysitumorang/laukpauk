package externals

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/roysitumorang/laukpauk/models"
)

func xenditHeader(token string) func(string) string {
	return func(key string) string {
		if key == "x-callback-token" {
			return token
		}
		return ""
	}
}

func TestXenditNotification(t *testing.T) {
	client := NewXenditClient("", "key", "secret-token", time.Second)
	ctx := context.Background()
	capture := []byte(`{"event":"payment.capture","business_id":"b1","created":"2026-12-10T12:00:01Z",
		"data":{"payment_id":"py-1","payment_request_id":"pr-1","reference_id":"01a26a0c-3a90-7f12-9d3e-55c1b0a7e612",
		"status":"SUCCEEDED","request_amount":21000,"created":"2026-12-10T11:59:00Z","updated":"2026-12-10T12:00:00Z",
		"captures":[{"capture_timestamp":"2026-12-10T12:00:00Z","capture_amount":21000}]}}`)
	for name, token := range map[string]string{"no token": "", "wrong token": "guess"} {
		if _, err := client.Notification(ctx, PaymentWebhookRequest{Method: "POST", Header: xenditHeader(token), Body: capture}); !errors.Is(err, ErrPaymentNotificationUnauthenticated) {
			t.Errorf("%s: err = %v, want unauthenticated", name, err)
		}
	}
	unconfigured := NewXenditClient("", "key", "", time.Second)
	if _, err := unconfigured.Notification(ctx, PaymentWebhookRequest{Method: "POST", Header: xenditHeader(""), Body: capture}); !errors.Is(err, ErrPaymentNotificationUnauthenticated) {
		t.Errorf("no webhook token configured: err = %v, want unauthenticated", err)
	}
	n, err := client.Notification(ctx, PaymentWebhookRequest{Method: "POST", Header: xenditHeader("secret-token"), Body: capture})
	if err != nil || n == nil {
		t.Fatalf("capture: %v %v", n, err)
	}
	if n.ID != "py-1" || n.OrderID != "01a26a0c-3a90-7f12-9d3e-55c1b0a7e612" || n.Reference != "pr-1" || n.Amount != 21000 ||
		n.Status != models.PaymentStatusPaid || !n.PaidAt.Equal(time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)) {
		t.Errorf("capture = %+v", n)
	}
	failure := []byte(`{"event":"payment.failure","created":"2026-12-10T12:00:01Z","data":{"payment_id":"py-2",
		"payment_request_id":"pr-1","reference_id":"o1","status":"FAILED","request_amount":21000,"failure_code":"INSUFFICIENT_BALANCE"}}`)
	if n, err = client.Notification(ctx, PaymentWebhookRequest{Method: "POST", Header: xenditHeader("secret-token"), Body: failure}); err != nil || n.Status != models.PaymentStatusFailed ||
		n.FailureReason == nil || *n.FailureReason != "INSUFFICIENT_BALANCE" {
		t.Errorf("failure = %+v %v", n, err)
	}
	if n, err = client.Notification(ctx, PaymentWebhookRequest{Method: "POST", Header: xenditHeader("secret-token"), Body: []byte(`{"event":"payment_token.activation","data":{}}`)}); n != nil || err != nil {
		t.Errorf("another event = %+v %v, want nothing", n, err)
	}
	if _, err = client.Notification(ctx, PaymentWebhookRequest{Method: "POST", Header: xenditHeader("secret-token"), Body: []byte(`{"paymentCapture":{}}`)}); !errors.Is(err, ErrPaymentNotificationInvalid) {
		t.Errorf("not an event: err = %v, want invalid", err)
	}
}

func TestXenditCreate(t *testing.T) {
	var got map[string]any
	var idempotencyKey, authorization string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(body, &got)
		idempotencyKey, authorization = r.Header.Get("idempotency-key"), r.Header.Get("Authorization")
		w.WriteHeader(http.StatusCreated)
		_, _ = io.WriteString(w, `{"payment_request_id":"pr-9","reference_id":"o9","status":"REQUIRES_ACTION","channel_code":"QRIS",
			"channel_properties":{"expires_at":"2026-12-11T12:00:00Z"},
			"actions":[{"type":"PRESENT_TO_CUSTOMER","descriptor":"QR_STRING","value":"00020101021226"}]}`)
	}))
	defer server.Close()
	client := NewXenditClient(server.URL, "key", "token", time.Second)
	payment, err := client.Create(context.Background(), PaymentOrder{
		OrderID: "o9", Amount: 21000, ChannelCode: "QRIS", Description: "Pembayaran Transaksi LP1", ExpiresIn: time.Hour, CustomerName: "Budi",
	})
	if err != nil {
		t.Fatal(err)
	}
	if got["reference_id"] != "o9" || got["channel_code"] != "QRIS" || got["request_amount"] != float64(21000) || idempotencyKey != "o9" ||
		authorization != "Basic a2V5Og==" {
		t.Errorf("request = %v, idempotency-key %q, authorization %q", got, idempotencyKey, authorization)
	}
	if payment.Reference != "pr-9" || payment.Type != models.PaymentTypeQR || payment.Code == nil || *payment.Code != "00020101021226" ||
		!payment.ExpiresAt.Equal(time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)) {
		t.Errorf("payment = %+v", payment)
	}
}
