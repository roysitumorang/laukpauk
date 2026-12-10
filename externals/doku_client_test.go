package externals

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/roysitumorang/laukpauk/models"
)

type dokuTestKeys struct {
	merchant, doku *rsa.PrivateKey
	merchantPEM    string
	dokuPublicPEM  string
}

func newDokuTestKeys(t *testing.T) dokuTestKeys {
	t.Helper()
	merchant, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	doku, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	privateDER, _ := x509.MarshalPKCS8PrivateKey(merchant)
	publicDER, _ := x509.MarshalPKIXPublicKey(&doku.PublicKey)
	return dokuTestKeys{
		merchant: merchant,
		doku:     doku,
		// as an env value carries it: one line, "\n" escaped
		merchantPEM:   strings.ReplaceAll(string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: privateDER})), "\n", `\n`),
		dokuPublicPEM: string(pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: publicDER})),
	}
}

func rsaSign(t *testing.T, key *rsa.PrivateKey, s string) string {
	digest := sha256.Sum256([]byte(s))
	signature, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, digest[:])
	if err != nil {
		t.Fatal(err)
	}
	return base64.StdEncoding.EncodeToString(signature)
}

func dokuHeaders(values map[string]string) func(string) string {
	return func(key string) string { return values[key] }
}

func TestDokuTokenAndNotification(t *testing.T) {
	keys := newDokuTestKeys(t)
	client, err := NewDokuClient("", "BRN-0001", "secret-key", keys.merchantPEM, keys.dokuPublicPEM, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 11, 9, 0, 0, 0, time.UTC)
	client.now = func() time.Time { return now }
	ctx := context.Background()
	ts := now.In(dokuWIB).Format(dokuTimestamp)
	tokenRequest := func(clientKey, timestamp, signature string) PaymentWebhookRequest {
		return PaymentWebhookRequest{Method: "POST", Path: "/v1/payments/doku/token", Header: dokuHeaders(map[string]string{
			"X-CLIENT-KEY": clientKey, "X-TIMESTAMP": timestamp, "X-SIGNATURE": signature,
		}), Body: []byte(`{"grantType":"client_credentials"}`)}
	}
	old := now.Add(-6 * time.Minute).In(dokuWIB).Format(dokuTimestamp)
	for name, request := range map[string]PaymentWebhookRequest{
		"another client":       tokenRequest("BRN-9999", ts, rsaSign(t, keys.doku, "BRN-9999|"+ts)),
		"signed by someone":    tokenRequest("BRN-0001", ts, rsaSign(t, keys.merchant, "BRN-0001|"+ts)),
		"another timestamp":    tokenRequest("BRN-0001", ts, rsaSign(t, keys.doku, "BRN-0001|"+old)),
		"timestamp 6 min ago":  tokenRequest("BRN-0001", old, rsaSign(t, keys.doku, "BRN-0001|"+old)),
		"signature not base64": tokenRequest("BRN-0001", ts, "!!"),
	} {
		if status, body := client.IssueToken(ctx, request); status != http.StatusUnauthorized {
			t.Errorf("%s: %d %v, want 401", name, status, body)
		}
	}
	status, body := client.IssueToken(ctx, tokenRequest("BRN-0001", ts, rsaSign(t, keys.doku, "BRN-0001|"+ts)))
	answer, _ := body.(map[string]any)
	token, _ := answer["accessToken"].(string)
	if status != http.StatusOK || answer["responseCode"] != "2007300" || answer["tokenType"] != "Bearer" || answer["expiresIn"] != "900" || token == "" {
		t.Fatalf("token = %d %v", status, body)
	}
	// the notification, pretty-printed: the signature is over the minified body
	notification := []byte(`{
		"partnerServiceId": "   19008",
		"customerNo": "0123456789",
		"virtualAccountNo": "   190080123456789",
		"virtualAccountName": "Budi",
		"trxId": "01a26a0c-3a90-7f12-9d3e-55c1b0a7e612",
		"paymentRequestId": "pr-doku-1",
		"paidAmount": {"value": "21000.00", "currency": "IDR"},
		"trxDateTime": "2026-12-11T15:59:00+07:00",
		"additionalInfo": {"channel": "VIRTUAL_ACCOUNT_BCA"}
	}`)
	sign := func(accessToken string, body []byte) string {
		return base64.StdEncoding.EncodeToString(dokuSymmetricSignature("secret-key", "POST", "/v1/payments/doku", accessToken, body, ts))
	}
	notify := func(accessToken, signature string, body []byte) PaymentWebhookRequest {
		return PaymentWebhookRequest{Method: "POST", Path: "/v1/payments/doku", Header: dokuHeaders(map[string]string{
			"Authorization": "Bearer " + accessToken, "X-TIMESTAMP": ts, "X-SIGNATURE": signature, "X-EXTERNAL-ID": "418075533589",
		}), Body: body}
	}
	n, err := client.Notification(ctx, notify(token, sign(token, notification), notification))
	if err != nil || n == nil {
		t.Fatalf("notification: %v %v", n, err)
	}
	if n.ID != "pr-doku-1" || n.OrderID != "01a26a0c-3a90-7f12-9d3e-55c1b0a7e612" || n.Reference != "   190080123456789" || n.Amount != 21000 ||
		n.Status != models.PaymentStatusPaid || !n.PaidAt.Equal(time.Date(2026, 12, 11, 8, 59, 0, 0, time.UTC)) {
		t.Errorf("notification = %+v", n)
	}
	hexSignature := hex.EncodeToString(dokuSymmetricSignature("secret-key", "POST", "/v1/payments/doku", token, notification, ts))
	if _, err = client.Notification(ctx, notify(token, hexSignature, notification)); err != nil {
		t.Errorf("hex signature: %v", err)
	}
	tampered := []byte(strings.Replace(string(notification), "21000.00", "1.00", 1))
	forged := client.issueAccessToken()[:10] + "xx.yy"
	for name, request := range map[string]PaymentWebhookRequest{
		"tampered body":       notify(token, sign(token, notification), tampered),
		"another path":        {Method: "POST", Path: "/v1/payments/kasera", Header: notify(token, sign(token, notification), notification).Header, Body: notification},
		"forged token":        notify(forged, sign(forged, notification), notification),
		"no signature":        notify(token, "", notification),
		"signed with a guess": notify(token, base64.StdEncoding.EncodeToString(dokuSymmetricSignature("guess", "POST", "/v1/payments/doku", token, notification, ts)), notification),
	} {
		if _, err = client.Notification(ctx, request); !errors.Is(err, ErrPaymentNotificationUnauthenticated) {
			t.Errorf("%s: err = %v, want unauthenticated", name, err)
		}
	}
	now = now.Add(16 * time.Minute)
	if _, err = client.Notification(ctx, notify(token, sign(token, notification), notification)); !errors.Is(err, ErrPaymentNotificationUnauthenticated) {
		t.Errorf("expired token: err = %v, want unauthenticated", err)
	}
}

func TestDokuCreateAndVoid(t *testing.T) {
	keys := newDokuTestKeys(t)
	tokens := 0
	var created, deleted map[string]any
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case dokuTokenPath:
			// DOKU checks our signature with the public key we uploaded
			digest := sha256.Sum256([]byte(r.Header.Get("X-CLIENT-KEY") + "|" + r.Header.Get("X-TIMESTAMP")))
			signature, _ := base64.StdEncoding.DecodeString(r.Header.Get("X-SIGNATURE"))
			if r.Header.Get("X-CLIENT-KEY") != "BRN-0001" || rsa.VerifyPKCS1v15(&keys.merchant.PublicKey, crypto.SHA256, digest[:], signature) != nil {
				w.WriteHeader(http.StatusUnauthorized)
				_, _ = io.WriteString(w, `{"responseCode":"4017300","responseMessage":"Unauthorized. [Signature]"}`)
				return
			}
			tokens++
			_, _ = io.WriteString(w, `{"responseCode":"2007300","responseMessage":"Successful","accessToken":"doku-b2b-token","tokenType":"Bearer","expiresIn":900}`)
		case dokuCreateVAPath, dokuDeleteVAPath:
			want := base64.StdEncoding.EncodeToString(dokuSymmetricSignature("secret-key", r.Method, r.URL.Path, "doku-b2b-token", body, r.Header.Get("X-TIMESTAMP")))
			if r.Header.Get("Authorization") != "Bearer doku-b2b-token" || r.Header.Get("X-SIGNATURE") != want ||
				r.Header.Get("X-PARTNER-ID") != "BRN-0001" || r.Header.Get("CHANNEL-ID") != "H2H" || r.Header.Get("X-EXTERNAL-ID") == "" {
				w.WriteHeader(http.StatusUnauthorized)
				_, _ = io.WriteString(w, `{"responseCode":"4012700","responseMessage":"Unauthorized. [Signature]"}`)
				return
			}
			if r.URL.Path == dokuDeleteVAPath {
				_ = json.Unmarshal(body, &deleted)
				_, _ = io.WriteString(w, `{"responseCode":"2003100","responseMessage":"Successful"}`)
				return
			}
			_ = json.Unmarshal(body, &created)
			_, _ = io.WriteString(w, `{"responseCode":"2002700","responseMessage":"Successful","virtualAccountData":{
				"partnerServiceId":"   19008","customerNo":"`+created["customerNo"].(string)+`","virtualAccountNo":"`+created["virtualAccountNo"].(string)+`",
				"expiredDate":"2026-12-12T16:00:00+07:00","additionalInfo":{"howToPayPage":"https://sandbox.doku.com/how-to-pay/bca","howToPayApi":"https://x"}}}`)
		}
	}))
	defer server.Close()
	client, err := NewDokuClient(server.URL, "BRN-0001", "secret-key", keys.merchantPEM, keys.dokuPublicPEM, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	order := PaymentOrder{OrderID: "o-doku-1", ReferenceNumber: "LP1", Amount: 21000, ChannelCode: "VIRTUAL_ACCOUNT_BCA:19008",
		ExpiresIn: 24 * time.Hour, CustomerName: "Budi", CustomerPhone: "081234567890"}
	payment, err := client.Create(context.Background(), order)
	if err != nil {
		t.Fatal(err)
	}
	info, _ := created["additionalInfo"].(map[string]any)
	total, _ := created["totalAmount"].(map[string]any)
	if created["partnerServiceId"] != "   19008" || created["trxId"] != "o-doku-1" || created["virtualAccountTrxType"] != "C" ||
		total["value"] != "21000.00" || total["currency"] != "IDR" || info["channel"] != "VIRTUAL_ACCOUNT_BCA" ||
		created["virtualAccountPhone"] != "6281234567890" || len(created["customerNo"].(string)) != 10 ||
		created["virtualAccountNo"] != "   19008"+created["customerNo"].(string) {
		t.Errorf("create va = %v", created)
	}
	if payment.Reference != created["virtualAccountNo"] || payment.Type != models.PaymentTypeCode || *payment.Code != "19008"+created["customerNo"].(string) ||
		payment.URL == nil || *payment.URL != "https://sandbox.doku.com/how-to-pay/bca" || !payment.ExpiresAt.Equal(time.Date(2026, 12, 12, 9, 0, 0, 0, time.UTC)) {
		t.Errorf("payment = %+v", payment)
	}
	order.OrderID = "o-doku-2"
	if _, err = client.Create(context.Background(), order); err != nil || tokens != 1 {
		t.Errorf("second create: %v, token asked %d times, want once", err, tokens)
	}
	if err = client.Void(context.Background(), payment.Reference, "o-doku-1"); err != nil ||
		deleted["partnerServiceId"] != "   19008" || deleted["customerNo"] != created["customerNo"] && deleted["trxId"] != "o-doku-1" {
		t.Errorf("void: %v %v", err, deleted)
	}
	if _, err = client.Create(context.Background(), PaymentOrder{OrderID: "o3", Amount: 1, ChannelCode: "VIRTUAL_ACCOUNT_BCA", ExpiresIn: time.Hour}); err == nil {
		t.Error("a channel code without partnerServiceId was accepted")
	}
	if _, err = NewDokuClient(server.URL, "BRN-0001", "secret-key", "not a key", keys.dokuPublicPEM, time.Second); err == nil {
		t.Error("a broken private key was accepted")
	}
}

func TestDokuAmounts(t *testing.T) {
	if got := dokuAmount(21000); got != "21000.00" {
		t.Errorf("dokuAmount = %q", got)
	}
	for in, want := range map[string]int64{"21000.00": 21000, "21000": 21000, "5.0": 5} {
		if got, err := parseDokuAmount(in); err != nil || got != want {
			t.Errorf("parseDokuAmount(%q) = %d %v", in, got, err)
		}
	}
	if _, err := parseDokuAmount("100.50"); err == nil {
		t.Error("cents were accepted")
	}
}
