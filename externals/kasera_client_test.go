package externals

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"github.com/roysitumorang/laukpauk/models"
)

const kaseraTestSecret = "whsec_test_secret"

func kaseraHeaders(values map[string]string) func(string) string {
	return func(key string) string { return values[key] }
}

func kaseraWebhook(header func(string) string, body []byte) PaymentWebhookRequest {
	return PaymentWebhookRequest{Method: "POST", Path: "/v1/payments/kasera", Header: header, Body: body}
}

func signedKasera(t time.Time, body []byte, secrets ...string) string {
	ts := strconv.FormatInt(t.Unix(), 10)
	header := "t=" + ts
	for _, secret := range secrets {
		header += ",v1=" + kaseraSignature(secret, ts, body)
	}
	return header
}

func TestKaseraNotification(t *testing.T) {
	now := time.Date(2026, 12, 11, 9, 0, 0, 0, time.UTC)
	client := NewKaseraClient("", "kp_test_x", kaseraTestSecret, time.Second)
	client.now = func() time.Time { return now }
	ctx := context.Background()
	paid := []byte(`{"id":"evt_1","type":"payment.paid","livemode":false,"created_at":"2026-12-11T15:59:58+07:00",
		"data":{"payment_request_id":"payreq_1","amount":21000,"fee":147,"net":20853,"currency":"IDR",
		"paid_at":"2026-12-11T15:59:57+07:00","external_id":"01a26a0c-3a90-7f12-9d3e-55c1b0a7e612","merchant_ref":"LP1"}}`)
	refused := map[string]string{
		"no signature":           "",
		"wrong secret":           signedKasera(now, paid, "whsec_other"),
		"signed 6 minutes ago":   signedKasera(now.Add(-6*time.Minute), paid, kaseraTestSecret),
		"signed 6 minutes ahead": signedKasera(now.Add(6*time.Minute), paid, kaseraTestSecret),
		"no v1":                  "t=" + strconv.FormatInt(now.Unix(), 10),
		"another body":           signedKasera(now, []byte(`{"id":"evt_1"}`), kaseraTestSecret),
	}
	for name, header := range refused {
		if _, err := client.Notification(ctx, kaseraWebhook(kaseraHeaders(map[string]string{"Kasera-Signature-V1": header}), paid)); !errors.Is(err, ErrPaymentNotificationUnauthenticated) {
			t.Errorf("%s: err = %v, want unauthenticated", name, err)
		}
	}
	unconfigured := NewKaseraClient("", "kp_test_x", "", time.Second)
	if _, err := unconfigured.Notification(ctx, kaseraWebhook(kaseraHeaders(map[string]string{"Kasera-Signature-V1": signedKasera(time.Now(), paid, "")}), paid)); !errors.Is(err, ErrPaymentNotificationUnauthenticated) {
		t.Errorf("no signing secret configured: err = %v, want unauthenticated", err)
	}
	// during a secret rotation the header carries one v1 per secret
	for name, header := range map[string]string{
		"signed":         signedKasera(now.Add(-4*time.Minute), paid, kaseraTestSecret),
		"while rotating": signedKasera(now, paid, "whsec_old", kaseraTestSecret),
	} {
		n, err := client.Notification(ctx, kaseraWebhook(kaseraHeaders(map[string]string{"Kasera-Signature-V1": header}), paid))
		if err != nil || n == nil {
			t.Fatalf("%s: %v %v", name, n, err)
		}
		if n.ID != "evt_1" || n.OrderID != "01a26a0c-3a90-7f12-9d3e-55c1b0a7e612" || n.Reference != "payreq_1" || n.Amount != 21000 ||
			n.Status != models.PaymentStatusPaid || n.Fee == nil || *n.Fee != 147 || !n.PaidAt.Equal(time.Date(2026, 12, 11, 8, 59, 57, 0, time.UTC)) {
			t.Errorf("%s: %+v", name, n)
		}
	}
	// the event id from the header when the body has none
	expired := []byte(`{"type":"payment.expired","data":{"payment_request_id":"payreq_1","amount":21000,"external_id":"o1"}}`)
	n, err := client.Notification(ctx, kaseraWebhook(kaseraHeaders(map[string]string{"Kasera-Signature-V1": signedKasera(now, expired, kaseraTestSecret), "Kasera-Event-Id": "evt_2"}), expired))
	if err != nil || n.Status != models.PaymentStatusExpired || n.ID != "evt_2" {
		t.Errorf("expired = %+v %v", n, err)
	}
	ping := []byte(`{"id":"evt_3","type":"test.ping","test":true}`)
	if n, err = client.Notification(ctx, kaseraWebhook(kaseraHeaders(map[string]string{"Kasera-Signature-V1": signedKasera(now, ping, kaseraTestSecret)}), ping)); n != nil || err != nil {
		t.Errorf("test.ping = %+v %v, want nothing", n, err)
	}
	broken := []byte(`not json`)
	if _, err = client.Notification(ctx, kaseraWebhook(kaseraHeaders(map[string]string{"Kasera-Signature-V1": signedKasera(now, broken, kaseraTestSecret)}), broken)); !errors.Is(err, ErrPaymentNotificationInvalid) {
		t.Errorf("not json: err = %v, want invalid", err)
	}
}

func TestKaseraCreate(t *testing.T) {
	var got map[string]any
	var path, idempotencyKey, authorization string
	answer := `{"id":"payreq_9","status":"pending","currency":"IDR","amount":1500000,"fee":0,"net":1500000,
		"checkout_url":"https://pay.kasera.id/c/ck_9","payment_method":"qris","expires_at":"2026-12-11T17:00:00+07:00",
		"payment":{"type":"qr","qr_string":"00020101021226KASERA","display_name":"QRIS"},
		"instructions":{"title":"Cara bayar QRIS","steps":["Buka aplikasi","Pindai kode"]},"livemode":false}`
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		got = nil
		_ = json.Unmarshal(body, &got)
		path, idempotencyKey, authorization = r.URL.Path, r.Header.Get("Idempotency-Key"), r.Header.Get("Authorization")
		w.WriteHeader(http.StatusCreated)
		_, _ = io.WriteString(w, answer)
	}))
	defer server.Close()
	client := NewKaseraClient(server.URL, "kp_test_x", kaseraTestSecret, time.Second)
	order := PaymentOrder{
		OrderID: "o9", ReferenceNumber: "LP9", Amount: 1500000, ChannelCode: "qris", Description: "Pembayaran Transaksi LP9",
		ExpiresIn: 2 * time.Hour, CustomerName: "Budi", CustomerPhone: "081234567890",
		DeliveryDate: time.Date(2026, 12, 11, 23, 30, 0, 0, time.UTC), // 12 December in WIB
	}
	payment, err := client.Create(context.Background(), order)
	if err != nil {
		t.Fatal(err)
	}
	customer, _ := got["customer"].(map[string]any)
	methods, _ := got["payment_methods"].([]any)
	if path != "/v1/transactions" || idempotencyKey != "o9" || authorization != "Bearer kp_test_x" ||
		got["amount"] != float64(1500000) || got["external_id"] != "o9" || got["merchant_ref"] != "LP9" ||
		got["expires_in_minutes"] != float64(120) || got["delivery_date"] != "2026-12-12" || got["delivery_terms_shown"] != true ||
		customer["name"] != "Budi" || customer["phone"] != "+6281234567890" || len(methods) != 1 || methods[0] != "qris" {
		t.Errorf("request %s %v (Idempotency-Key %q, Authorization %q)", path, got, idempotencyKey, authorization)
	}
	if payment.Reference != "payreq_9" || payment.Type != models.PaymentTypeQR || payment.Code == nil || *payment.Code != "00020101021226KASERA" ||
		payment.URL != nil || payment.Instructions == nil || len(payment.Instructions.Steps) != 2 ||
		!payment.ExpiresAt.Equal(time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC)) || payment.Details["checkout_url"] != "https://pay.kasera.id/c/ck_9" {
		t.Errorf("payment = %+v", payment)
	}
	// a virtual account number
	answer = `{"id":"payreq_10","status":"pending","checkout_url":"https://pay.kasera.id/c/ck_10","expires_at":"2026-12-11T17:00:00+07:00",
		"payment":{"type":"payment_code","payment_code":"8808123456789","bank":"bca"}}`
	if payment, err = client.Create(context.Background(), order); err != nil || payment.Type != models.PaymentTypeCode ||
		payment.Code == nil || *payment.Code != "8808123456789" || payment.Details["bank"] != "bca" {
		t.Errorf("virtual account = %+v %v", payment, err)
	}
	// nothing issued yet: the checkout page
	answer = `{"id":"payreq_11","status":"pending","checkout_url":"https://pay.kasera.id/c/ck_11","expires_at":"2026-12-11T17:00:00+07:00"}`
	if payment, err = client.Create(context.Background(), order); err != nil || payment.Type != models.PaymentTypeRedirect ||
		payment.Code != nil || payment.URL == nil || *payment.URL != "https://pay.kasera.id/c/ck_11" {
		t.Errorf("checkout page = %+v %v", payment, err)
	}
	// longer than Kasera allows: its maximum
	order.ExpiresIn = 30 * 24 * time.Hour
	_, _ = client.Create(context.Background(), order)
	if got["expires_in_minutes"] != float64(10080) {
		t.Errorf("expires_in_minutes = %v, want 10080", got["expires_in_minutes"])
	}
}

func TestKaseraErrorsAndPaymentMethods(t *testing.T) {
	status, answer := http.StatusUnprocessableEntity, `{"error":{"code":"amount_too_small","message":"amount is below the minimum"}}`
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(status)
		_, _ = io.WriteString(w, answer)
	}))
	defer server.Close()
	client := NewKaseraClient(server.URL, "kp_test_x", kaseraTestSecret, time.Second)
	if _, err := client.Create(context.Background(), PaymentOrder{OrderID: "o1", Amount: 1, ChannelCode: "qris", ExpiresIn: time.Hour}); err == nil ||
		err.Error() != "kasera pay 422 amount_too_small: amount is below the minimum" {
		t.Errorf("err = %v", err)
	}
	status, answer = http.StatusOK, `{"data":[
		{"code":"qris","display_name":"QRIS","type":"qr","min_amount":1500,"max_amount":10000000,"required_customer_fields":[]},
		{"code":"va_bca","display_name":"BCA Virtual Account","type":"payment_code","min_amount":10000,"max_amount":50000000}]}`
	channels, err := client.PaymentMethods(context.Background())
	if err != nil || len(channels) != 2 {
		t.Fatalf("payment methods = %v %v", channels, err)
	}
	if c := channels[1]; c.PaymentGateway != models.PaymentGatewayKasera || c.ChannelCode != "va_bca" || c.Name != "BCA Virtual Account" ||
		c.PaymentType != models.PaymentTypeCode || c.MinimumAmount != 10000 || c.MaximumAmount != 50000000 || channels[0].PaymentType != models.PaymentTypeQR {
		t.Errorf("channels = %+v %+v", channels[0], channels[1])
	}
	if err = client.Void(context.Background(), "payreq_1", "o1"); err != nil {
		t.Errorf("void = %v, want nothing (Kasera has no cancel)", err)
	}
}

func TestKaseraPhone(t *testing.T) {
	for in, want := range map[string]string{"081234567890": "+6281234567890", "6281234567890": "+6281234567890", "+6281234567890": "+6281234567890"} {
		if got := kaseraPhone(in); got != want {
			t.Errorf("kaseraPhone(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestKaseraSimulatePayment(t *testing.T) {
	var path string
	var body map[string]string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path = r.Method + " " + r.URL.Path
		b, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(b, &body)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()
	client := NewKaseraClient(srv.URL, "kp_test_x", kaseraTestSecret, time.Second)
	if !client.TestMode() || NewKaseraClient(srv.URL, "kp_live_x", kaseraTestSecret, time.Second).TestMode() {
		t.Fatal("test mode follows the key")
	}
	err := client.SimulatePayment(context.Background(), map[string]any{"checkout_url": "https://pay.kasera.id/p/tok_123?lang=id"})
	if err != nil || path != "POST /api/v1/checkout/tok_123/simulate-payment" || body["outcome"] != "succeeded" {
		t.Fatalf("%v %s %v", err, path, body)
	}
	if err := client.SimulatePayment(context.Background(), map[string]any{}); err == nil {
		t.Error("no checkout_url: no error")
	}
	// paid at Kasera already, the webhook not arrived: a clear error instead of the raw answer
	paid := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusConflict)
		_, _ = w.Write([]byte(`{"error":{"code":"not_payable","message":"checkout is not payable"}}`))
	}))
	defer paid.Close()
	err = NewKaseraClient(paid.URL, "kp_test_x", kaseraTestSecret, time.Second).
		SimulatePayment(context.Background(), map[string]any{"checkout_url": "https://pay.kasera.id/p/tok_123"})
	if !errors.Is(err, ErrPaymentClosedAtGateway) {
		t.Errorf("409 not_payable: %v", err)
	}
}
