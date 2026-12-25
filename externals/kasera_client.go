package externals

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/goccy/go-json/v2"
	"github.com/roysitumorang/laukpauk/helper"
	"github.com/roysitumorang/laukpauk/models"
	"github.com/roysitumorang/laukpauk/pools"
	"github.com/valyala/fasthttp"
)

// KaseraClient is Kasera Pay (https://pay.kasera.id/docs/api): payment requests (POST /v1/transactions), payment
// methods (GET /v1/payment_methods) and signed webhooks (Kasera-Signature-V1). Test keys start with kp_test_.
type KaseraClient struct {
	baseURL,
	apiKey,
	webhookSecret string
	client *fasthttp.Client
	// the time webhooks are checked against; time.Now but in tests
	now func() time.Time
}

// kaseraSignatureTolerance: a webhook signed longer ago (or further ahead) than this is refused, so a captured
// request can't be replayed later.
const kaseraSignatureTolerance = 5 * time.Minute

// kaseraWIB: Kasera reads delivery_date as a date in WIB.
var kaseraWIB = time.FixedZone("WIB", 7*60*60)

// kaseraMaxExpiry is the longest expires_in_minutes Kasera takes (7 days).
const kaseraMaxExpiry = 10080

type (
	KaseraCustomer struct {
		Name  string `json:"name,omitempty"`
		Phone string `json:"phone,omitempty"`
	}
	KaseraTransactionRequest struct {
		Amount             int64           `json:"amount"`
		Description        string          `json:"description,omitempty"`
		ExternalID         string          `json:"external_id,omitempty"`
		MerchantRef        string          `json:"merchant_ref,omitempty"`
		Customer           *KaseraCustomer `json:"customer,omitempty"`
		PaymentMethods     []string        `json:"payment_methods,omitempty"`
		ExpiresInMinutes   int64           `json:"expires_in_minutes,omitempty"`
		DeliveryDate       string          `json:"delivery_date,omitempty"`
		DeliveryTermsShown bool            `json:"delivery_terms_shown,omitempty"`
	}
	KaseraTransaction struct {
		ID            string                      `json:"id"`
		Status        string                      `json:"status"`
		Amount        int64                       `json:"amount"`
		Fee           int64                       `json:"fee"`
		CheckoutURL   string                      `json:"checkout_url"`
		PaymentMethod string                      `json:"payment_method"`
		Payment       *KaseraPayment              `json:"payment"`
		Instructions  *models.PaymentInstructions `json:"instructions"`
		ExpiresAt     time.Time                   `json:"expires_at"`
		ExternalID    string                      `json:"external_id"`
		Livemode      bool                        `json:"livemode"`
	}
	// KaseraPayment is what the rail issued: a QRIS string, a payment code (a virtual account number) or a page.
	KaseraPayment struct {
		Type        string `json:"type"`
		QRString    string `json:"qr_string"`
		PaymentCode string `json:"payment_code"`
		Bank        string `json:"bank"`
		DisplayName string `json:"display_name"`
		RedirectURL string `json:"redirect_url"`
	}
	KaseraPaymentMethod struct {
		Code        string `json:"code"`
		DisplayName string `json:"display_name"`
		Type        string `json:"type"`
		MinAmount   int64  `json:"min_amount"`
		MaxAmount   int64  `json:"max_amount"`
	}
	KaseraError struct {
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	// KaseraWebhook is a webhook event: payment.paid is the one that says the money came in.
	KaseraWebhook struct {
		ID       string `json:"id"`
		Type     string `json:"type"`
		Livemode bool   `json:"livemode"`
		Data     struct {
			PaymentRequestID string     `json:"payment_request_id"`
			Amount           int64      `json:"amount"`
			Fee              *int64     `json:"fee"`
			PaidAt           *time.Time `json:"paid_at"`
			ExternalID       string     `json:"external_id"`
			Status           string     `json:"status"`
			FailureReason    string     `json:"failure_reason"`
		} `json:"data"`
	}
)

func NewKaseraClient(
	baseURL,
	apiKey,
	webhookSecret string,
	timeout time.Duration,
) *KaseraClient {
	if baseURL == "" {
		baseURL = "https://pay.kasera.id"
	}
	return &KaseraClient{
		baseURL:       strings.TrimRight(baseURL, "/"),
		apiKey:        apiKey,
		webhookSecret: webhookSecret,
		client: &fasthttp.Client{
			ReadTimeout:  timeout,
			WriteTimeout: timeout,
		},
		now: time.Now,
	}
}

// Gateway is Kasera Pay.
func (q *KaseraClient) Gateway() models.PaymentGateway {
	return models.PaymentGatewayKasera
}

// do sends a request to the API and reads its JSON answer into response; idempotencyKey is sent when not empty.
func (q *KaseraClient) do(ctx context.Context, method, path, idempotencyKey string, body any, response any) error {
	ctxt := "KaseraClient-Do"
	sb := pools.BuilderPool.Get()
	defer func() {
		sb.Reset()
		pools.BuilderPool.Put(sb)
	}()
	req := fasthttp.AcquireRequest()
	resp := fasthttp.AcquireResponse()
	defer func() {
		fasthttp.ReleaseRequest(req)
		fasthttp.ReleaseResponse(resp)
	}()
	sb.Reset()
	_, _ = fmt.Fprintf(sb, "%s%s", q.baseURL, path)
	req.SetRequestURI(sb.String())
	req.Header.SetMethod(method)
	req.Header.Set("Accept", "application/json")
	sb.Reset()
	_, _ = fmt.Fprintf(sb, "Bearer %s", q.apiKey)
	req.Header.Set("Authorization", sb.String())
	if idempotencyKey != "" {
		req.Header.Set("Idempotency-Key", idempotencyKey)
	}
	if body != nil {
		requestBody, err := json.Marshal(body)
		if err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrMarshal")
			return helper.Unexpected(err)
		}
		req.Header.SetContentType("application/json")
		req.SetBodyRaw(requestBody)
	}
	if err := q.client.Do(req, resp); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrDo")
		return helper.Unexpected(err)
	}
	if resp.StatusCode() >= fasthttp.StatusBadRequest {
		var kaseraError KaseraError
		_ = json.Unmarshal(resp.Body(), &kaseraError)
		return &kaseraStatusError{status: resp.StatusCode(), code: kaseraError.Error.Code, message: kaseraError.Error.Message}
	}
	// an answer nobody reads
	if response == nil {
		return nil
	}
	if err := json.Unmarshal(resp.Body(), response); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrUnmarshal")
		return helper.Unexpected(err)
	}
	return nil
}

// kaseraStatusError is an error answer of Kasera's API: its status and error code
type kaseraStatusError struct {
	status        int
	code, message string
}

func (q *kaseraStatusError) Error() string {
	return fmt.Sprintf("kasera pay %d %s: %s", q.status, q.code, q.message)
}

// TestMode: the API key is a test key (kp_test_), whose payments can be simulated
func (q *KaseraClient) TestMode() bool {
	return strings.HasPrefix(q.apiKey, "kp_test_")
}

// SimulatePayment pays a test payment: POST /api/v1/checkout/{token}/simulate-payment with outcome succeeded, the
// token being the end of its checkout_url (…/p/{token}). Kasera then sends the signed payment.paid webhook, which
// marks the order paid. A live payment answers 404.
func (q *KaseraClient) SimulatePayment(ctx context.Context, details map[string]any) error {
	checkoutURL, _ := details["checkout_url"].(string)
	i := strings.LastIndex(checkoutURL, "/p/")
	if i < 0 {
		return errors.New("kasera pay: the payment has no checkout page to simulate")
	}
	token := checkoutURL[i+len("/p/"):]
	if j := strings.IndexAny(token, "?#/"); j >= 0 {
		token = token[:j]
	}
	if token == "" {
		return errors.New("kasera pay: the payment has no checkout page to simulate")
	}
	err := q.do(
		ctx,
		fasthttp.MethodPost,
		"/api/v1/checkout/"+url.PathEscape(token)+"/simulate-payment",
		"",
		map[string]string{"outcome": "succeeded"},
		nil,
	)
	// paid (or expired) at Kasera already, while the order still waits for the webhook
	if statusError, ok := errors.AsType[*kaseraStatusError](err); ok && statusError.status == fasthttp.StatusConflict && statusError.code == "not_payable" {
		return fmt.Errorf("%w (kasera: %s)", ErrPaymentClosedAtGateway, statusError.message)
	}
	return err
}

// kaseraPhone writes an Indonesian mobile number as E.164 (08… → +628…).
func kaseraPhone(phone string) string {
	phone = strings.TrimSpace(phone)
	switch {
	case strings.HasPrefix(phone, "+"):
		return phone
	case strings.HasPrefix(phone, "62"):
		return "+" + phone
	case strings.HasPrefix(phone, "0"):
		return "+62" + phone[1:]
	}
	return phone
}

// Create asks a payment request through the order's payment method, valid until the order's payment deadline. The
// order id is its external_id and the Idempotency-Key, so a retry gets the first answer. The recipient, delivery
// date and delivery_terms_shown are always sent: Kasera requires them above Rp 1.000.000.
func (q *KaseraClient) Create(ctx context.Context, order PaymentOrder) (*Payment, error) {
	expiresIn := max(1, min(int64(order.ExpiresIn/time.Minute), kaseraMaxExpiry))
	request := KaseraTransactionRequest{
		Amount:             order.Amount,
		Description:        order.Description,
		ExternalID:         order.OrderID,
		MerchantRef:        order.ReferenceNumber,
		PaymentMethods:     []string{order.ChannelCode},
		ExpiresInMinutes:   expiresIn,
		DeliveryTermsShown: true,
	}
	if order.CustomerName != "" || order.CustomerPhone != "" {
		request.Customer = &KaseraCustomer{Name: order.CustomerName, Phone: kaseraPhone(order.CustomerPhone)}
	}
	if !order.DeliveryDate.IsZero() {
		request.DeliveryDate = order.DeliveryDate.In(kaseraWIB).Format(time.DateOnly)
	}
	var transaction KaseraTransaction
	if err := q.do(ctx, fasthttp.MethodPost, "/v1/transactions", order.OrderID, request, &transaction); err != nil {
		return nil, err
	}
	return kaseraPayment(&transaction), nil
}

// kaseraPayment reads what the buyer pays with: the rail's QRIS string or payment code, or else the checkout page.
func kaseraPayment(transaction *KaseraTransaction) *Payment {
	payment := Payment{
		Reference:    transaction.ID,
		Type:         models.PaymentTypeRedirect,
		Instructions: transaction.Instructions,
		ExpiresAt:    transaction.ExpiresAt,
		Details:      map[string]any{"payment_method": transaction.PaymentMethod, "livemode": transaction.Livemode},
	}
	if transaction.CheckoutURL != "" {
		payment.Details["checkout_url"] = transaction.CheckoutURL
	}
	if p := transaction.Payment; p != nil {
		if p.Bank != "" {
			payment.Details["bank"] = p.Bank
		}
		switch {
		case p.Type == "qr" && p.QRString != "":
			payment.Type, payment.Code = models.PaymentTypeQR, &p.QRString
		case p.Type == "payment_code" && p.PaymentCode != "":
			payment.Type, payment.Code = models.PaymentTypeCode, &p.PaymentCode
		case p.RedirectURL != "":
			payment.URL = &p.RedirectURL
		}
	}
	// nothing issued yet (or a page to pay on): the checkout page
	if payment.Code == nil && payment.URL == nil && transaction.CheckoutURL != "" {
		payment.URL = &transaction.CheckoutURL
	}
	return &payment
}

// Void does nothing: Kasera has no call to cancel a payment request, which expires at its expires_at.
func (q *KaseraClient) Void(context.Context, string, string) error {
	return nil
}

// PaymentMethods lists the account's payment methods (GET /v1/payment_methods) as channels.
func (q *KaseraClient) PaymentMethods(ctx context.Context) ([]*models.PaymentChannel, error) {
	var response struct {
		Data []KaseraPaymentMethod `json:"data"`
	}
	if err := q.do(ctx, fasthttp.MethodGet, "/v1/payment_methods", "", nil, &response); err != nil {
		return nil, err
	}
	channels := make([]*models.PaymentChannel, 0, len(response.Data))
	for _, method := range response.Data {
		channel := models.PaymentChannel{
			PaymentGateway: models.PaymentGatewayKasera,
			Name:           method.DisplayName,
			ChannelCode:    method.Code,
			PaymentType:    models.PaymentTypeRedirect,
			MinimumAmount:  method.MinAmount,
			MaximumAmount:  method.MaxAmount,
		}
		switch method.Type {
		case "qr":
			channel.PaymentType = models.PaymentTypeQR
		case "payment_code":
			channel.PaymentType = models.PaymentTypeCode
		}
		channels = append(channels, &channel)
	}
	return channels, nil
}

// kaseraSignature is the hex HMAC-SHA256 of "<timestamp>.<raw body>" with the signing secret.
func kaseraSignature(secret, timestamp string, body []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(timestamp))
	_, _ = mac.Write([]byte("."))
	_, _ = mac.Write(body)
	return hex.EncodeToString(mac.Sum(nil))
}

// verifySignature checks a Kasera-Signature-V1 header ("t=<unix>,v1=<hex>", two v1 during a secret rotation): the
// timestamp within kaseraSignatureTolerance, and a v1 matching the body.
func (q *KaseraClient) verifySignature(header string, body []byte) bool {
	if q.webhookSecret == "" || header == "" {
		return false
	}
	var timestamp string
	var signatures []string
	for part := range strings.SplitSeq(header, ",") {
		key, value, ok := strings.Cut(strings.TrimSpace(part), "=")
		if !ok {
			continue
		}
		switch key {
		case "t":
			timestamp = value
		case "v1":
			signatures = append(signatures, value)
		}
	}
	seconds, err := strconv.ParseInt(timestamp, 10, 64)
	if err != nil || len(signatures) == 0 {
		return false
	}
	if age := q.now().Sub(time.Unix(seconds, 0)); age > kaseraSignatureTolerance || age < -kaseraSignatureTolerance {
		return false
	}
	expected := kaseraSignature(q.webhookSecret, timestamp, body)
	matched := false
	for _, signature := range signatures {
		// every one compared, none skipped, so the time taken says nothing
		if hmac.Equal([]byte(signature), []byte(expected)) {
			matched = true
		}
	}
	return matched
}

// Notification checks the Kasera-Signature-V1 header against the webhook signing secret, then reads the event:
// payment.paid (paid), payment.failed (failed) or payment.expired (expired); test.ping and other events are not acted
// on. The event id comes from the body, else the Kasera-Event-Id header.
func (q *KaseraClient) Notification(_ context.Context, request PaymentWebhookRequest) (*PaymentNotification, error) {
	if !q.verifySignature(request.Header("Kasera-Signature-V1"), request.Body) {
		return nil, ErrPaymentNotificationUnauthenticated
	}
	var webhook KaseraWebhook
	if err := json.Unmarshal(request.Body, &webhook); err != nil || webhook.Type == "" {
		return nil, ErrPaymentNotificationInvalid
	}
	notification := PaymentNotification{
		ID:        webhook.ID,
		OrderID:   webhook.Data.ExternalID,
		Reference: webhook.Data.PaymentRequestID,
		Amount:    webhook.Data.Amount,
		Fee:       webhook.Data.Fee,
	}
	if notification.ID == "" {
		notification.ID = request.Header("Kasera-Event-Id")
	}
	switch webhook.Type {
	case "payment.paid":
		notification.Status = models.PaymentStatusPaid
		notification.PaidAt = q.now()
		if webhook.Data.PaidAt != nil {
			notification.PaidAt = *webhook.Data.PaidAt
		}
	case "payment.failed":
		notification.Status = models.PaymentStatusFailed
		if webhook.Data.FailureReason != "" {
			notification.FailureReason = &webhook.Data.FailureReason
		}
	case "payment.expired":
		notification.Status = models.PaymentStatusExpired
	default:
		return nil, nil
	}
	if notification.OrderID == "" || notification.Reference == "" || notification.ID == "" {
		return nil, ErrPaymentNotificationInvalid
	}
	return &notification, nil
}
