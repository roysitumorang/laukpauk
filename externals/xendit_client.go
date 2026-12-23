package externals

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/goccy/go-json/v2"
	"github.com/roysitumorang/laukpauk/helper"
	"github.com/roysitumorang/laukpauk/models"
	"github.com/roysitumorang/laukpauk/pools"
	"github.com/valyala/fasthttp"
)

type (
	XenditClient struct {
		baseURL,
		apiKey,
		webhookToken string
		client *fasthttp.Client
	}

	XenditPaymentRequestRequest struct {
		ReferenceID        string `json:"reference_id"`
		PaymentChannelType string `json:"type"`
		Country            string `json:"country"`
		Currency           string `json:"currency"`
		RequestAmount      int64  `json:"request_amount"`
		CaptureMethod      string `json:"capture_method"`
		ChannelCode        string `json:"channel_code"`
		ChannelProperties  struct {
			DisplayName string     `json:"display_name,omitempty"`
			ExpiresAt   *time.Time `json:"expires_at,omitempty"`
			CardDetails struct {
				CVN                   string `json:"cvn"`
				CardNumber            string `json:"card_number"`
				ExpiryYear            string `json:"expiry_year"`
				ExpiryMonth           string `json:"expiry_month"`
				CardholderFirstName   string `json:"cardholder_first_name"`
				CardholderLastName    string `json:"cardholder_last_name"`
				CardholderEmail       string `json:"cardholder_email"`
				CardholderPhoneNumber string `json:"cardholder_phone_number"`
			} `json:"card_details"`
		} `json:"channel_properties"`
		Description string         `json:"description"`
		Metadata    map[string]any `json:"metadata"`
	}

	XenditPaymentRequestResponse struct {
		ErrorCode         string         `json:"error_code"`
		Message           string         `json:"message"`
		PaymentRequestID  string         `json:"payment_request_id"`
		PaymentTokenID    *string        `json:"payment_token_id"`
		Country           string         `json:"country"`
		Currency          string         `json:"currency"`
		BusinessID        string         `json:"business_id"`
		ReferenceID       string         `json:"reference_id"`
		Description       string         `json:"description"`
		Metadata          map[string]any `json:"metadata"`
		Created           time.Time      `json:"created"`
		Updated           time.Time      `json:"updated"`
		Status            string         `json:"status"`
		CaptureMethod     string         `json:"capture_method"`
		ChannelCode       string         `json:"channel_code"`
		RequestAmount     int64          `json:"request_amount"`
		ChannelProperties struct {
			DisplayName string    `json:"display_name"`
			ExpiresAt   time.Time `json:"expires_at"`
		} `json:"channel_properties"`
		ChannelType string `json:"type"`
		Actions     []struct {
			Type       string `json:"type"`
			Descriptor string `json:"descriptor"`
			Value      string `json:"value"`
		} `json:"actions"`
		CustomerID      string `json:"customer_id"`
		LatestPaymentID string `json:"latest_payment_id"`
		FailureCode     string `json:"failure_code"`
	}

	XenditPaymentCancellationResponse struct {
		ErrorCode        string `json:"error_code"`
		Message          string `json:"message"`
		PaymentID        string `json:"payment_id"`
		BusinessID       string `json:"business_id"`
		ReferenceID      string `json:"reference_id"`
		PaymentRequestID string `json:"payment_request_id"`
		PaymentTokenID   string `json:"payment_token_id"`
		CustomerID       string `json:"customer_id"`
		ChannelType      string `json:"type"`
		Country          string `json:"country"`
		Currency         string `json:"currency"`
		RequestAmount    int64  `json:"request_amount"`
		CaptureMethod    string `json:"capture_method"`
		ChannelCode      string `json:"channel_code"`
		Captures         []struct {
			CaptureTimestamp time.Time `json:"capture_timestamp"`
			CaptureID        string    `json:"capture_id"`
			CaptureAmount    int64     `json:"capture_amount"`
		} `json:"captures"`

		Status         string `json:"status"`
		PaymentDetails struct {
			AuthorizationData struct {
				AuthorizationCode             string `json:"authorization_code"`
				CVNVerificationResult         string `json:"cvn_verification_result"`
				AddressVerificationResult     string `json:"address_verification_result"`
				RetrievalReferenceNumber      string `json:"retrieval_reference_number"`
				NetworkResponseCode           string `json:"network_response_code"`
				NetworkResponseCodeDescriptor string `json:"network_response_code_descriptor"`
				NetworkTransactionID          string `json:"network_transaction_id"`
				AcquirerMerchantID            string `json:"acquirer_merchant_id"`
				ReconciliationID              string `json:"reconciliation_id"`
			} `json:"authorization_data"`
			AuthenticationData struct {
				Flow string `json:"flow"`
				ARes struct {
					ECI                 string `json:"eci"`
					MessageVersion      string `json:"message_version"`
					AuthenticationValue string `json:"authentication_value"`
					DSTransID           string `json:"ds_trans_id"`
				} `json:"a_res"`
			} `json:"authentication_data"`
			IssuerName         string `json:"issuer_name"`
			PayerAccountNumber string `json:"payer_account_number"`
			PayerName          string `json:"payer_name"`
			ReceiptID          string `json:"receipt_id"`
			Remark             string `json:"remark"`
			Network            string `json:"network"`
			FundSource         string `json:"fund_source"`
		} `json:"payment_details"`
		FailureCode string         `json:"failure_code"`
		Metadata    map[string]any `json:"metadata"`
		Created     time.Time      `json:"created"`
		Updated     time.Time      `json:"updated"`
	}
)

func NewXenditClient(
	baseURL,
	apiKey,
	webhookToken string,
	timeout time.Duration,
) *XenditClient {
	sb := pools.BufferPool.Get()
	defer func() {
		sb.Reset()
		pools.BufferPool.Put(sb)
	}()
	sb.Reset()
	_, _ = fmt.Fprintf(sb, "%s:", apiKey)
	return &XenditClient{
		baseURL:      baseURL,
		apiKey:       base64.StdEncoding.EncodeToString(sb.Bytes()),
		webhookToken: webhookToken,
		client: &fasthttp.Client{
			ReadTimeout:  timeout,
			WriteTimeout: timeout,
		},
	}
}

func (q *XenditClient) CreatePaymentRequest(
	ctx context.Context,
	buyerID,
	referenceID,
	displayName,
	country,
	currency string,
	requestAmount int64,
	captureMethod,
	channelCode,
	description string,
) (
	paymentRequestID string,
	paymentTokenID *string,
	virtualAccountNumber *string,
	virtualAccountExpiredAt *time.Time,
	err error,
) {
	request := XenditPaymentRequestRequest{
		ReferenceID:        referenceID,
		PaymentChannelType: "PAY",
		Country:            country,
		Currency:           currency,
		RequestAmount:      requestAmount,
		CaptureMethod:      "AUTOMATIC",
		ChannelCode:        channelCode,
		Description:        description,
	}
	request.ChannelProperties.DisplayName = displayName
	response, err := q.createPaymentRequest(ctx, request)
	if err != nil {
		return "", nil, nil, nil, err
	}
	if len(response.Actions) > 0 {
		virtualAccountNumber = &response.Actions[0].Value
	}
	virtualAccountExpiredAt = &response.ChannelProperties.ExpiresAt
	return response.PaymentRequestID, response.PaymentTokenID, virtualAccountNumber, virtualAccountExpiredAt, nil
}

// createPaymentRequest is POST /v3/payment_requests.
func (q *XenditClient) createPaymentRequest(ctx context.Context, request XenditPaymentRequestRequest) (*XenditPaymentRequestResponse, error) {
	ctxt := "XenditConsumer-CreatePaymentRequest"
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
	_, _ = fmt.Fprintf(sb, "%s/v3/payment_requests", q.baseURL)
	req.SetRequestURI(sb.String())
	req.Header.SetMethod(fasthttp.MethodPost)
	req.Header.SetContentType("application/json")
	req.Header.Set("accept", "application/json")
	req.Header.Set("api-version", "2024-11-11")
	// the same order never asks twice: a retry gets the first answer
	req.Header.Set("idempotency-key", request.ReferenceID)
	sb.Reset()
	_, _ = fmt.Fprintf(sb, "Basic %s", q.apiKey)
	req.Header.Set("Authorization", sb.String())
	requestBody, err := json.Marshal(request)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrMarshal")
		return nil, helper.Unexpected(err)
	}
	req.SetBodyRaw(requestBody)
	if err = q.client.Do(req, resp); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrDo")
		return nil, helper.Unexpected(err)
	}
	var response XenditPaymentRequestResponse
	if err = json.Unmarshal(resp.Body(), &response); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrUnmarshal")
		return nil, helper.Unexpected(err)
	}
	if resp.StatusCode() != fasthttp.StatusCreated && resp.StatusCode() != fasthttp.StatusOK {
		return nil, fmt.Errorf("%s: %s", response.ErrorCode, response.Message)
	}
	return &response, nil
}

func (q *XenditClient) CancelPaymentRequest(
	ctx context.Context,
	paymentRequestID string,
) (bool, error) {
	ctxt := "XenditConsumer-CancelPaymentRequest"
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
	_, _ = fmt.Fprintf(sb, "%s/v3/payment_requests/%s/cancel", q.baseURL, paymentRequestID)
	req.SetRequestURI(sb.String())
	req.Header.SetMethod(fasthttp.MethodPost)
	req.Header.Set("accept", "application/json")
	req.Header.Set("api-version", "2024-11-11")
	sb.Reset()
	_, _ = fmt.Fprintf(sb, "Basic %s", q.apiKey)
	req.Header.Set("Authorization", sb.String())
	err := q.client.Do(req, resp)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrDo")
		return false, helper.Unexpected(err)
	}
	var response XenditPaymentRequestResponse
	if err = json.Unmarshal(resp.Body(), &response); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrUnmarshal")
		return false, helper.Unexpected(err)
	}
	if resp.StatusCode() != fasthttp.StatusOK {
		return false, fmt.Errorf("%s: %s", response.ErrorCode, response.Message)
	}
	if response.Status != "CANCELED" {
		return false, errors.New(response.FailureCode)
	}
	return true, nil
}

func (q *XenditClient) CancelPayment(
	ctx context.Context,
	paymentID string,
) (bool, error) {
	ctxt := "XenditConsumer-CancelPayment"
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
	_, _ = fmt.Fprintf(sb, "%s/v3/payments/%s/cancel", q.baseURL, paymentID)
	req.SetRequestURI(sb.String())
	req.Header.SetMethod(fasthttp.MethodPost)
	req.Header.Set("accept", "application/json")
	req.Header.Set("api-version", "2024-11-11")
	sb.Reset()
	_, _ = fmt.Fprintf(sb, "Basic %s", q.apiKey)
	req.Header.Set("Authorization", sb.String())
	err := q.client.Do(req, resp)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrDo")
		return false, helper.Unexpected(err)
	}
	var response XenditPaymentCancellationResponse
	if err = json.Unmarshal(resp.Body(), &response); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrUnmarshal")
		return false, helper.Unexpected(err)
	}
	if resp.StatusCode() != fasthttp.StatusOK {
		return false, fmt.Errorf("%s: %s", response.ErrorCode, response.Message)
	}
	if response.Status != "SUCCEEDED" {
		return false, errors.New(response.FailureCode)
	}
	return true, nil
}

// Gateway is Xendit.
func (q *XenditClient) Gateway() models.PaymentGateway {
	return models.PaymentGatewayXendit
}

// Create asks a payment request (Payments API v3) through the order's channel: a virtual account number or a QRIS
// string to show, or a page to open, valid until the order's payment deadline.
func (q *XenditClient) Create(ctx context.Context, order PaymentOrder) (*Payment, error) {
	expiresAt := time.Now().Add(order.ExpiresIn).UTC().Truncate(time.Second)
	request := XenditPaymentRequestRequest{
		ReferenceID:        order.OrderID,
		PaymentChannelType: "PAY",
		Country:            "ID",
		Currency:           "IDR",
		RequestAmount:      order.Amount,
		CaptureMethod:      "AUTOMATIC",
		ChannelCode:        order.ChannelCode,
		Description:        order.Description,
	}
	request.ChannelProperties.DisplayName = order.CustomerName
	request.ChannelProperties.ExpiresAt = &expiresAt
	response, err := q.createPaymentRequest(ctx, request)
	if err != nil {
		return nil, err
	}
	payment := Payment{
		Reference: response.PaymentRequestID,
		ExpiresAt: expiresAt,
		Details:   map[string]any{"channel_code": response.ChannelCode},
	}
	if !response.ChannelProperties.ExpiresAt.IsZero() {
		payment.ExpiresAt = response.ChannelProperties.ExpiresAt
	}
	if response.PaymentTokenID != nil {
		payment.Details["payment_token_id"] = *response.PaymentTokenID
	}
	for _, action := range response.Actions {
		value := action.Value
		switch action.Descriptor {
		case "QR_STRING":
			payment.Type, payment.Code = models.PaymentTypeQR, &value
		case "VIRTUAL_ACCOUNT_NUMBER", "PAYMENT_CODE":
			payment.Type, payment.Code = models.PaymentTypeCode, &value
		case "WEB_URL", "DEEPLINK_URL":
			payment.URL = &value
			if payment.Code == nil {
				payment.Type = models.PaymentTypeRedirect
			}
		}
	}
	return &payment, nil
}

// Void cancels a payment request that is still open.
func (q *XenditClient) Void(ctx context.Context, reference, _ string) error {
	_, err := q.CancelPaymentRequest(ctx, reference)
	return err
}

// XenditWebhook is the body of a Payments API notification (the x-callback-token header authenticates it).
type XenditWebhook struct {
	Event      string    `json:"event"`
	BusinessID string    `json:"business_id"`
	Created    time.Time `json:"created"`
	Data       struct {
		PaymentID        string    `json:"payment_id"`
		PaymentRequestID string    `json:"payment_request_id"`
		ReferenceID      string    `json:"reference_id"`
		Status           string    `json:"status"`
		RequestAmount    int64     `json:"request_amount"`
		FailureCode      string    `json:"failure_code"`
		Created          time.Time `json:"created"`
		Updated          time.Time `json:"updated"`
		Captures         []struct {
			CaptureTimestamp time.Time `json:"capture_timestamp"`
			CaptureAmount    int64     `json:"capture_amount"`
		} `json:"captures"`
	} `json:"data"`
}

// Notification checks the x-callback-token header against the account's webhook verification token, then reads a
// payment.capture (paid), payment.failure (failed) or payment_request.expiry (expired) event; other events are not
// acted on.
func (q *XenditClient) Notification(_ context.Context, request PaymentWebhookRequest) (*PaymentNotification, error) {
	if !secretsEqual(request.Header("x-callback-token"), q.webhookToken) {
		return nil, ErrPaymentNotificationUnauthenticated
	}
	var webhook XenditWebhook
	if err := json.Unmarshal(request.Body, &webhook); err != nil || webhook.Event == "" {
		return nil, ErrPaymentNotificationInvalid
	}
	notification := PaymentNotification{
		OrderID:   webhook.Data.ReferenceID,
		Reference: webhook.Data.PaymentRequestID,
		Amount:    webhook.Data.RequestAmount,
	}
	switch webhook.Event {
	case "payment.capture":
		if webhook.Data.Status != "SUCCEEDED" {
			return nil, nil
		}
		notification.ID = webhook.Data.PaymentID
		notification.Status = models.PaymentStatusPaid
		notification.PaidAt = webhook.Data.Updated
		if len(webhook.Data.Captures) > 0 {
			notification.PaidAt = webhook.Data.Captures[0].CaptureTimestamp
			notification.Amount = webhook.Data.Captures[0].CaptureAmount
		}
	case "payment.failure":
		notification.ID = webhook.Data.PaymentID
		notification.Status = models.PaymentStatusFailed
		notification.FailureReason = &webhook.Data.FailureCode
	case "payment_request.expiry":
		notification.ID = webhook.Event + ":" + webhook.Data.PaymentRequestID
		notification.Status = models.PaymentStatusExpired
	default:
		return nil, nil
	}
	if notification.PaidAt.IsZero() {
		notification.PaidAt = webhook.Created
	}
	if notification.OrderID == "" || notification.Reference == "" {
		return nil, ErrPaymentNotificationInvalid
	}
	return &notification, nil
}
