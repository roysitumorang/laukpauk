package externals

import (
	"bytes"
	"context"
	"crypto"
	"crypto/hmac"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/sha512"
	"crypto/x509"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	stdjson "encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/goccy/go-json/v2"
	"github.com/roysitumorang/laukpauk/helper"
	"github.com/roysitumorang/laukpauk/models"
	"github.com/valyala/fasthttp"
)

// DokuClient is DOKU's SNAP API (Bank Indonesia's standard) for virtual accounts:
//   - to DOKU: a B2B access token (POST /authorization/v1/access-token/b2b, signed SHA256withRSA with our private key
//     over "clientId|timestamp"), then create / delete VA signed HMAC-SHA512 with the secret key;
//   - from DOKU: before notifying, DOKU asks our token endpoint (/v1/payments/doku/token) for an access token, signed
//     SHA256withRSA with DOKU's private key (checked with DOKU's public key); the payment notification then carries
//     that token and an HMAC-SHA512 signature over our notification path.
type DokuClient struct {
	baseURL,
	clientID,
	secretKey string
	privateKey    *rsa.PrivateKey
	dokuPublicKey *rsa.PublicKey
	client        *fasthttp.Client
	now           func() time.Time

	// the B2B access token to call DOKU with, until it expires
	mu          sync.Mutex
	accessToken string
	expiresAt   time.Time
}

const (
	dokuTokenPath     = "/authorization/v1/access-token/b2b"
	dokuCreateVAPath  = "/virtual-accounts/bi-snap-va/v1.1/transfer-va/create-va"
	dokuDeleteVAPath  = "/virtual-accounts/bi-snap-va/v1.1/transfer-va/delete-va"
	dokuTimestamp     = "2006-01-02T15:04:05-07:00"
	dokuTokenLifetime = 15 * time.Minute
	// how far a token request's X-TIMESTAMP may be from now
	dokuTimestampTolerance = 5 * time.Minute
)

var dokuWIB = time.FixedZone("WIB", 7*60*60)

// NewDokuClient reads the keys as PEM (escaped "\n" allowed, as env values carry them): our private key (PKCS#8 or
// PKCS#1) and DOKU's public key.
func NewDokuClient(
	baseURL,
	clientID,
	secretKey,
	privateKeyPEM,
	dokuPublicKeyPEM string,
	timeout time.Duration,
) (*DokuClient, error) {
	if baseURL == "" {
		baseURL = "https://api.doku.com"
	}
	privateKey, err := parseRSAPrivateKey(privateKeyPEM)
	if err != nil {
		return nil, fmt.Errorf("DOKU_PRIVATE_KEY: %w", err)
	}
	dokuPublicKey, err := parseRSAPublicKey(dokuPublicKeyPEM)
	if err != nil {
		return nil, fmt.Errorf("DOKU_PUBLIC_KEY: %w", err)
	}
	return &DokuClient{
		baseURL:       strings.TrimRight(baseURL, "/"),
		clientID:      clientID,
		secretKey:     secretKey,
		privateKey:    privateKey,
		dokuPublicKey: dokuPublicKey,
		client: &fasthttp.Client{
			ReadTimeout:  timeout,
			WriteTimeout: timeout,
		},
		now: time.Now,
	}, nil
}

func pemBlock(value string) (*pem.Block, error) {
	block, _ := pem.Decode([]byte(strings.ReplaceAll(strings.TrimSpace(value), `\n`, "\n")))
	if block == nil {
		return nil, errors.New("not a PEM key")
	}
	return block, nil
}

func parseRSAPrivateKey(value string) (*rsa.PrivateKey, error) {
	block, err := pemBlock(value)
	if err != nil {
		return nil, err
	}
	if key, err := x509.ParsePKCS1PrivateKey(block.Bytes); err == nil {
		return key, nil
	}
	key, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return nil, err
	}
	rsaKey, ok := key.(*rsa.PrivateKey)
	if !ok {
		return nil, errors.New("not an RSA key")
	}
	return rsaKey, nil
}

func parseRSAPublicKey(value string) (*rsa.PublicKey, error) {
	block, err := pemBlock(value)
	if err != nil {
		return nil, err
	}
	if key, err := x509.ParsePKCS1PublicKey(block.Bytes); err == nil {
		return key, nil
	}
	key, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return nil, err
	}
	rsaKey, ok := key.(*rsa.PublicKey)
	if !ok {
		return nil, errors.New("not an RSA key")
	}
	return rsaKey, nil
}

// Gateway is DOKU.
func (q *DokuClient) Gateway() models.PaymentGateway {
	return models.PaymentGatewayDoku
}

// dokuBodyDigest is Lowercase(HexEncode(SHA-256(minify(body)))).
func dokuBodyDigest(body []byte) string {
	var minified bytes.Buffer
	if err := stdjson.Compact(&minified, body); err != nil {
		minified.Reset()
		minified.Write(body)
	}
	sum := sha256.Sum256(minified.Bytes())
	return hex.EncodeToString(sum[:])
}

// dokuSymmetricSignature is HMAC-SHA512(secret, "METHOD:path:token:digest(body):timestamp"), as base64.
func dokuSymmetricSignature(secret, method, path, accessToken string, body []byte, timestamp string) []byte {
	mac := hmac.New(sha512.New, []byte(secret))
	_, _ = mac.Write([]byte(method + ":" + path + ":" + accessToken + ":" + dokuBodyDigest(body) + ":" + timestamp))
	return mac.Sum(nil)
}

// dokuAmount writes rupiah as SNAP's "21000.00".
func dokuAmount(amount int64) string {
	return strconv.FormatInt(amount, 10) + ".00"
}

// parseDokuAmount reads "21000.00" (whole rupiah only).
func parseDokuAmount(value string) (int64, error) {
	whole, cents, _ := strings.Cut(value, ".")
	if strings.Trim(cents, "0") != "" {
		return 0, fmt.Errorf("amount %q: not whole rupiah", value)
	}
	return strconv.ParseInt(whole, 10, 64)
}

// dokuChannel reads a channel code "<DOKU channel>:<partnerServiceId>", e.g. "VIRTUAL_ACCOUNT_BCA:19008".
func dokuChannel(code string) (channel, partnerServiceID string, err error) {
	channel, partnerServiceID, ok := strings.Cut(code, ":")
	partnerServiceID = strings.TrimSpace(partnerServiceID)
	if !ok || channel == "" || partnerServiceID == "" || len(partnerServiceID) > 8 {
		return "", "", fmt.Errorf("doku channel code %q: want <channel>:<partnerServiceId>", code)
	}
	// SNAP's partnerServiceId is 8 characters, left-padded with spaces
	return channel, fmt.Sprintf("%8s", partnerServiceID), nil
}

// dokuCustomerNo is a 10-digit number from the order id, the VA number's own part.
func dokuCustomerNo(orderID string) string {
	sum := sha256.Sum256([]byte(orderID))
	return fmt.Sprintf("%010d", binary.BigEndian.Uint64(sum[:8])%10_000_000_000)
}

type dokuTokenResponse struct {
	ResponseCode    string `json:"responseCode"`
	ResponseMessage string `json:"responseMessage"`
	AccessToken     string `json:"accessToken"`
	// "900" or 900
	ExpiresIn any `json:"expiresIn"`
}

// token answers the B2B access token, asking DOKU for a new one shortly before the last expires.
func (q *DokuClient) token(ctx context.Context) (string, error) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.accessToken != "" && q.now().Before(q.expiresAt.Add(-time.Minute)) {
		return q.accessToken, nil
	}
	timestamp := q.now().In(dokuWIB).Format(dokuTimestamp)
	digest := sha256.Sum256([]byte(q.clientID + "|" + timestamp))
	signature, err := rsa.SignPKCS1v15(rand.Reader, q.privateKey, crypto.SHA256, digest[:])
	if err != nil {
		return "", err
	}
	var response dokuTokenResponse
	if err = q.send(ctx, fasthttp.MethodPost, dokuTokenPath, map[string]string{
		"X-CLIENT-KEY": q.clientID,
		"X-TIMESTAMP":  timestamp,
		"X-SIGNATURE":  base64.StdEncoding.EncodeToString(signature),
	}, []byte(`{"grantType":"client_credentials"}`), &response); err != nil {
		return "", err
	}
	if response.AccessToken == "" {
		return "", fmt.Errorf("doku token %s: %s", response.ResponseCode, response.ResponseMessage)
	}
	var seconds int64
	switch v := response.ExpiresIn.(type) {
	case float64:
		seconds = int64(v)
	case string:
		seconds, _ = strconv.ParseInt(v, 10, 64)
	}
	if seconds <= 0 {
		seconds = int64(dokuTokenLifetime / time.Second)
	}
	q.accessToken, q.expiresAt = response.AccessToken, q.now().Add(time.Duration(seconds)*time.Second)
	return q.accessToken, nil
}

// send makes a request to DOKU and reads its JSON answer; a failed HTTP status answers DOKU's responseCode.
func (q *DokuClient) send(ctx context.Context, method, path string, headers map[string]string, requestBody []byte, response any) error {
	ctxt := "DokuClient-Send"
	req := fasthttp.AcquireRequest()
	resp := fasthttp.AcquireResponse()
	defer func() {
		fasthttp.ReleaseRequest(req)
		fasthttp.ReleaseResponse(resp)
	}()
	req.SetRequestURI(q.baseURL + path)
	req.Header.SetMethod(method)
	req.Header.SetContentType("application/json")
	req.Header.Set("Accept", "application/json")
	for key, value := range headers {
		req.Header.Set(key, value)
	}
	req.SetBodyRaw(requestBody)
	if err := q.client.Do(req, resp); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrDo")
		return helper.Unexpected(err)
	}
	if resp.StatusCode() >= fasthttp.StatusBadRequest {
		var failure struct {
			ResponseCode    string `json:"responseCode"`
			ResponseMessage string `json:"responseMessage"`
		}
		_ = json.Unmarshal(resp.Body(), &failure)
		return fmt.Errorf("doku %d %s: %s", resp.StatusCode(), failure.ResponseCode, failure.ResponseMessage)
	}
	return json.Unmarshal(resp.Body(), response)
}

// transactional sends a SNAP transactional request: B2B token, HMAC-SHA512 signature, partner and external ids.
func (q *DokuClient) transactional(ctx context.Context, method, path string, body, response any) error {
	accessToken, err := q.token(ctx)
	if err != nil {
		return err
	}
	requestBody, err := json.Marshal(body)
	if err != nil {
		return err
	}
	now := q.now()
	timestamp := now.In(dokuWIB).Format(dokuTimestamp)
	return q.send(ctx, method, path, map[string]string{
		"Authorization": "Bearer " + accessToken,
		"X-TIMESTAMP":   timestamp,
		"X-SIGNATURE":   base64.StdEncoding.EncodeToString(dokuSymmetricSignature(q.secretKey, method, path, accessToken, requestBody, timestamp)),
		"X-PARTNER-ID":  q.clientID,
		// numeric, unique within the day
		"X-EXTERNAL-ID": strconv.FormatInt(now.UnixNano(), 10),
		"CHANNEL-ID":    "H2H",
	}, requestBody, response)
}

type (
	dokuTotalAmount struct {
		Value    string `json:"value"`
		Currency string `json:"currency"`
	}
	dokuCreateVARequest struct {
		PartnerServiceID      string          `json:"partnerServiceId"`
		CustomerNo            string          `json:"customerNo"`
		VirtualAccountNo      string          `json:"virtualAccountNo"`
		VirtualAccountName    string          `json:"virtualAccountName"`
		VirtualAccountPhone   string          `json:"virtualAccountPhone,omitempty"`
		TrxID                 string          `json:"trxId"`
		TotalAmount           dokuTotalAmount `json:"totalAmount"`
		AdditionalInfo        map[string]any  `json:"additionalInfo"`
		VirtualAccountTrxType string          `json:"virtualAccountTrxType"`
		ExpiredDate           string          `json:"expiredDate"`
	}
	dokuCreateVAResponse struct {
		ResponseCode       string `json:"responseCode"`
		ResponseMessage    string `json:"responseMessage"`
		VirtualAccountData struct {
			VirtualAccountNo string `json:"virtualAccountNo"`
			ExpiredDate      string `json:"expiredDate"`
			AdditionalInfo   struct {
				HowToPayPage string `json:"howToPayPage"`
				HowToPayAPI  string `json:"howToPayApi"`
			} `json:"additionalInfo"`
		} `json:"virtualAccountData"`
	}
)

// Create registers a closed virtual account for the order (the order id is its trxId) through the channel
// ("VIRTUAL_ACCOUNT_BCA:19008": DOKU's channel and our partnerServiceId at that bank), expiring at the order's
// payment deadline. The buyer pays the VA number; DOKU's "how to pay" page is the payment URL.
func (q *DokuClient) Create(ctx context.Context, order PaymentOrder) (*Payment, error) {
	channel, partnerServiceID, err := dokuChannel(order.ChannelCode)
	if err != nil {
		return nil, err
	}
	customerNo := dokuCustomerNo(order.OrderID)
	expiresAt := q.now().Add(order.ExpiresIn).Truncate(time.Second)
	name := strings.TrimSpace(order.CustomerName)
	if name == "" {
		name = order.ReferenceNumber
	}
	request := dokuCreateVARequest{
		PartnerServiceID:      partnerServiceID,
		CustomerNo:            customerNo,
		VirtualAccountNo:      partnerServiceID + customerNo,
		VirtualAccountName:    helper.TruncateString(name, 255),
		VirtualAccountPhone:   strings.TrimPrefix(kaseraPhone(order.CustomerPhone), "+"),
		TrxID:                 order.OrderID,
		TotalAmount:           dokuTotalAmount{Value: dokuAmount(order.Amount), Currency: "IDR"},
		AdditionalInfo:        map[string]any{"channel": channel, "virtualAccountConfig": map[string]any{"reusableStatus": false}},
		VirtualAccountTrxType: "C",
		ExpiredDate:           expiresAt.In(dokuWIB).Format(dokuTimestamp),
	}
	var response dokuCreateVAResponse
	if err = q.transactional(ctx, fasthttp.MethodPost, dokuCreateVAPath, request, &response); err != nil {
		return nil, err
	}
	if !strings.HasPrefix(response.ResponseCode, "200") {
		return nil, fmt.Errorf("doku create va %s: %s", response.ResponseCode, response.ResponseMessage)
	}
	data := response.VirtualAccountData
	if data.VirtualAccountNo == "" {
		data.VirtualAccountNo = request.VirtualAccountNo
	}
	if t, err := time.Parse(dokuTimestamp, data.ExpiredDate); err == nil {
		expiresAt = t
	}
	// the number paid at the bank is the digits, without the space padding of partnerServiceId
	code := strings.ReplaceAll(data.VirtualAccountNo, " ", "")
	payment := Payment{
		Reference: data.VirtualAccountNo,
		Type:      models.PaymentTypeCode,
		Code:      &code,
		ExpiresAt: expiresAt,
		Details: map[string]any{
			"channel":            channel,
			"partner_service_id": partnerServiceID,
			"customer_no":        customerNo,
		},
	}
	if page := data.AdditionalInfo.HowToPayPage; page != "" {
		payment.URL = &page
	}
	return &payment, nil
}

// Void deletes the order's virtual account (its reference is the VA number: partnerServiceId then customerNo).
func (q *DokuClient) Void(ctx context.Context, reference, orderID string) error {
	if len(reference) <= 8 {
		return fmt.Errorf("doku va %q: not a virtual account number", reference)
	}
	var response struct {
		ResponseCode    string `json:"responseCode"`
		ResponseMessage string `json:"responseMessage"`
	}
	if err := q.transactional(ctx, fasthttp.MethodDelete, dokuDeleteVAPath, map[string]any{
		"partnerServiceId": reference[:8],
		"customerNo":       reference[8:],
		"virtualAccountNo": reference,
		"trxId":            orderID,
	}, &response); err != nil {
		return err
	}
	if !strings.HasPrefix(response.ResponseCode, "200") {
		return fmt.Errorf("doku delete va %s: %s", response.ResponseCode, response.ResponseMessage)
	}
	return nil
}

// tokenMAC signs an access token we issue to DOKU: HMAC-SHA256 of its expiry with a key derived from the secret key.
func (q *DokuClient) tokenMAC(expires string) []byte {
	mac := hmac.New(sha256.New, []byte("laukpauk-doku-token|"+q.secretKey))
	_, _ = mac.Write([]byte(expires))
	return mac.Sum(nil)
}

// issueAccessToken is "<expiry>.<signature>", nothing stored: any instance of the backend can check it.
func (q *DokuClient) issueAccessToken() string {
	expires := strconv.FormatInt(q.now().Add(dokuTokenLifetime).Unix(), 10)
	return base64.RawURLEncoding.EncodeToString([]byte(expires)) + "." + base64.RawURLEncoding.EncodeToString(q.tokenMAC(expires))
}

func (q *DokuClient) validAccessToken(token string) bool {
	encodedExpires, encodedMAC, ok := strings.Cut(token, ".")
	if !ok {
		return false
	}
	expires, err1 := base64.RawURLEncoding.DecodeString(encodedExpires)
	mac, err2 := base64.RawURLEncoding.DecodeString(encodedMAC)
	if err1 != nil || err2 != nil || !hmac.Equal(mac, q.tokenMAC(string(expires))) {
		return false
	}
	seconds, err := strconv.ParseInt(string(expires), 10, 64)
	return err == nil && q.now().Before(time.Unix(seconds, 0))
}

// IssueToken answers DOKU's token request (POST /v1/payments/doku/token): X-CLIENT-KEY must be our client id and
// X-SIGNATURE DOKU's SHA256withRSA over "clientId|X-TIMESTAMP", checked with DOKU's public key, the timestamp within 5
// minutes. The answer is SNAP's (service 73).
func (q *DokuClient) IssueToken(_ context.Context, request PaymentWebhookRequest) (int, any) {
	unauthorized := map[string]string{"responseCode": "4017300", "responseMessage": "Unauthorized. [Signature]"}
	clientKey, timestamp := request.Header("X-CLIENT-KEY"), request.Header("X-TIMESTAMP")
	if !secretsEqual(clientKey, q.clientID) {
		return fasthttp.StatusUnauthorized, map[string]string{"responseCode": "4017300", "responseMessage": "Unauthorized. [Unknown client]"}
	}
	at, err := time.Parse(dokuTimestamp, timestamp)
	if err != nil {
		if at, err = time.Parse(time.RFC3339, timestamp); err != nil {
			return fasthttp.StatusBadRequest, map[string]string{"responseCode": "4007301", "responseMessage": "Invalid field format [X-TIMESTAMP]"}
		}
	}
	if age := q.now().Sub(at); age > dokuTimestampTolerance || age < -dokuTimestampTolerance {
		return fasthttp.StatusUnauthorized, unauthorized
	}
	signature, err := base64.StdEncoding.DecodeString(request.Header("X-SIGNATURE"))
	digest := sha256.Sum256([]byte(clientKey + "|" + timestamp))
	if err != nil || rsa.VerifyPKCS1v15(q.dokuPublicKey, crypto.SHA256, digest[:], signature) != nil {
		return fasthttp.StatusUnauthorized, unauthorized
	}
	return fasthttp.StatusOK, map[string]any{
		"responseCode":    "2007300",
		"responseMessage": "Successful",
		"accessToken":     q.issueAccessToken(),
		"tokenType":       "Bearer",
		"expiresIn":       strconv.FormatInt(int64(dokuTokenLifetime/time.Second), 10),
		"additionalInfo":  map[string]any{},
	}
}

// dokuNotification is SNAP's VA payment notification.
type dokuNotification struct {
	PartnerServiceID string          `json:"partnerServiceId"`
	CustomerNo       string          `json:"customerNo"`
	VirtualAccountNo string          `json:"virtualAccountNo"`
	TrxID            string          `json:"trxId"`
	PaymentRequestID string          `json:"paymentRequestId"`
	PaidAmount       dokuTotalAmount `json:"paidAmount"`
	TrxDateTime      string          `json:"trxDateTime"`
}

// Notification checks the Authorization bearer token (one we issued, unexpired) and the X-SIGNATURE: HMAC-SHA512
// with the secret key over "METHOD:<our path>:<token>:digest(body):X-TIMESTAMP" (base64, or hex), then reads the VA
// payment: the order is its trxId, the reference its virtualAccountNo.
func (q *DokuClient) Notification(_ context.Context, request PaymentWebhookRequest) (*PaymentNotification, error) {
	accessToken, ok := strings.CutPrefix(request.Header("Authorization"), "Bearer ")
	if !ok || !q.validAccessToken(accessToken) {
		return nil, ErrPaymentNotificationUnauthenticated
	}
	expected := dokuSymmetricSignature(q.secretKey, request.Method, request.Path, accessToken, request.Body, request.Header("X-TIMESTAMP"))
	received := request.Header("X-SIGNATURE")
	if received == "" || (!hmac.Equal([]byte(received), []byte(base64.StdEncoding.EncodeToString(expected))) &&
		!hmac.Equal([]byte(strings.ToLower(received)), []byte(hex.EncodeToString(expected)))) {
		return nil, ErrPaymentNotificationUnauthenticated
	}
	var body dokuNotification
	if err := json.Unmarshal(request.Body, &body); err != nil {
		return nil, ErrPaymentNotificationInvalid
	}
	amount, err := parseDokuAmount(body.PaidAmount.Value)
	if err != nil || body.TrxID == "" || body.VirtualAccountNo == "" {
		return nil, ErrPaymentNotificationInvalid
	}
	notification := PaymentNotification{
		ID:        body.PaymentRequestID,
		OrderID:   body.TrxID,
		Reference: body.VirtualAccountNo,
		Amount:    amount,
		Status:    models.PaymentStatusPaid,
		PaidAt:    q.now(),
	}
	if notification.ID == "" {
		notification.ID = request.Header("X-EXTERNAL-ID")
	}
	if t, err := time.Parse(dokuTimestamp, body.TrxDateTime); err == nil {
		notification.PaidAt = t
	} else if t, err = time.Parse(time.RFC3339, body.TrxDateTime); err == nil {
		notification.PaidAt = t
	}
	if notification.ID == "" {
		return nil, ErrPaymentNotificationInvalid
	}
	return &notification, nil
}
