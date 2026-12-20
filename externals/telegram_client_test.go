package externals

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// telegramServer records the last method and payload and answers with body.
func telegramServer(t *testing.T, body string) (*httptest.Server, *string, *map[string]any) {
	t.Helper()
	var path string
	payload := map[string]any{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path = r.URL.Path
		b, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(b, &payload)
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, body)
	}))
	t.Cleanup(srv.Close)
	return srv, &path, &payload
}

func TestTelegramCodeLinkAndSecretToken(t *testing.T) {
	q := NewTelegramClient("", "123:abc", "laukpauk_bot", "s3cret", time.Second)
	if got := q.CodeLink("123456"); got != "https://t.me/laukpauk_bot?start=123456" {
		t.Errorf("link %s", got)
	}
	if !q.VerifySecretToken("s3cret") || q.VerifySecretToken("other") || q.VerifySecretToken("") {
		t.Error("secret token")
	}
	if NewTelegramClient("", "123:abc", "laukpauk_bot", "", time.Second).VerifySecretToken("") {
		t.Error("an unset secret token accepts nothing")
	}
}

func TestTelegramSendTextAnswersChatAndMessageID(t *testing.T) {
	srv, path, payload := telegramServer(t, `{"ok":true,"result":{"message_id":77}}`)
	q := NewTelegramClient(srv.URL, "123:abc", "laukpauk_bot", "s3cret", time.Second)
	id, err := q.SendText(context.Background(), 42, "Halo")
	if err != nil || id != "42:77" {
		t.Fatalf("id %q err %v", id, err)
	}
	if *path != "/bot123:abc/sendMessage" || (*payload)["text"] != "Halo" || (*payload)["chat_id"] != float64(42) {
		t.Errorf("path %s payload %v", *path, *payload)
	}
}

func TestTelegramAskContactSendsAContactButton(t *testing.T) {
	srv, _, payload := telegramServer(t, `{"ok":true,"result":{"message_id":1}}`)
	q := NewTelegramClient(srv.URL, "123:abc", "laukpauk_bot", "s3cret", time.Second)
	if err := q.AskContact(context.Background(), 42, "Bagikan", "Bagikan nomor HP"); err != nil {
		t.Fatal(err)
	}
	markup, _ := (*payload)["reply_markup"].(map[string]any)
	rows, _ := markup["keyboard"].([]any)
	if len(rows) != 1 {
		t.Fatalf("markup %v", markup)
	}
	button := rows[0].([]any)[0].(map[string]any)
	if button["request_contact"] != true || button["text"] != "Bagikan nomor HP" {
		t.Errorf("button %v", button)
	}
}

func TestTelegramErrors(t *testing.T) {
	srv, _, _ := telegramServer(t, `{"ok":false,"error_code":403,"description":"Forbidden: bot was blocked by the user"}`)
	q := NewTelegramClient(srv.URL, "123:abc", "laukpauk_bot", "s3cret", time.Second)
	if _, err := q.SendText(context.Background(), 42, "Halo"); err == nil {
		t.Error("an error answer must fail")
	}
	if _, err := NewTelegramClient(srv.URL, "", "", "", time.Second).SendText(context.Background(), 42, "Halo"); err != ErrTelegramNotConfigured {
		t.Errorf("without a token: %v", err)
	}
}

func TestTelegramSetWebhook(t *testing.T) {
	srv, path, payload := telegramServer(t, `{"ok":true,"result":true}`)
	q := NewTelegramClient(srv.URL, "123:abc", "laukpauk_bot", "s3cret", time.Second)
	if err := q.SetWebhook(context.Background(), "https://example.com/v1/telegram/webhook"); err != nil {
		t.Fatal(err)
	}
	if *path != "/bot123:abc/setWebhook" || (*payload)["secret_token"] != "s3cret" || (*payload)["url"] != "https://example.com/v1/telegram/webhook" {
		t.Errorf("path %s payload %v", *path, *payload)
	}
}
