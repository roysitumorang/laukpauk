package externals

import (
	"context"
	"crypto/subtle"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"github.com/goccy/go-json/jsontext"
	"github.com/goccy/go-json/v2"
	"github.com/gofiber/fiber/v3"
	"github.com/roysitumorang/laukpauk/helper"
	"github.com/valyala/fasthttp"
)

// The Telegram Bot API (https://core.telegram.org/bots/api), for env MESSAGING_CHANNEL telegram: the store's bot
// receives the codes users send (through its webhook) and sends them messages.

const (
	TelegramDefaultBaseURL = "https://api.telegram.org"
	// TelegramSecretTokenHeader carries the secret_token given to setWebhook on every webhook call
	TelegramSecretTokenHeader = "X-Telegram-Bot-Api-Secret-Token"
	// TelegramStatusSent is the delivery status of a message Telegram took: it reports no delivered or read
	TelegramStatusSent = "sent"
)

var ErrTelegramNotConfigured = errors.New("telegram: TELEGRAM_BOT_TOKEN is not set")

type TelegramClient struct {
	baseURL     string
	token       string
	username    string
	secretToken []byte
	client      *fasthttp.Client
}

// NewTelegramClient talks to the bot of token (TELEGRAM_BOT_TOKEN), named username (TELEGRAM_BOT_USERNAME, for its
// t.me links); its webhook calls carry secretToken (TELEGRAM_WEBHOOK_SECRET_TOKEN). An empty baseURL uses
// api.telegram.org.
func NewTelegramClient(baseURL, token, username, secretToken string, timeout time.Duration) *TelegramClient {
	if baseURL == "" {
		baseURL = TelegramDefaultBaseURL
	}
	return &TelegramClient{
		baseURL:     strings.TrimRight(baseURL, "/"),
		token:       token,
		username:    strings.TrimPrefix(username, "@"),
		secretToken: []byte(secretToken),
		client: &fasthttp.Client{
			ReadTimeout:  timeout,
			WriteTimeout: timeout,
		},
	}
}

// CodeLink opens the bot with the code as its start parameter: tapping Start sends "/start <code>"
func (q *TelegramClient) CodeLink(code string) string {
	return "https://t.me/" + q.username + "?start=" + code
}

// VerifySecretToken tells whether a webhook call carries the bot's secret token
func (q *TelegramClient) VerifySecretToken(token string) bool {
	return len(q.secretToken) > 0 && subtle.ConstantTimeCompare([]byte(token), q.secretToken) == 1
}

type (
	TelegramUser struct {
		ID int64 `json:"id"`
	}

	TelegramChat struct {
		ID int64 `json:"id"`
	}

	// TelegramContact is a contact a user shared; UserID is the Telegram user it belongs to, when they have one
	TelegramContact struct {
		PhoneNumber string `json:"phone_number"`
		UserID      int64  `json:"user_id"`
	}

	TelegramMessage struct {
		MessageID int64            `json:"message_id"`
		From      *TelegramUser    `json:"from"`
		Chat      TelegramChat     `json:"chat"`
		Text      string           `json:"text"`
		Contact   *TelegramContact `json:"contact"`
	}

	// TelegramUpdate is what the webhook receives; only private messages to the bot matter
	TelegramUpdate struct {
		UpdateID int64            `json:"update_id"`
		Message  *TelegramMessage `json:"message"`
	}

	telegramKeyboardButton struct {
		Text           string `json:"text"`
		RequestContact bool   `json:"request_contact,omitempty"`
	}

	telegramReplyMarkup struct {
		Keyboard        [][]telegramKeyboardButton `json:"keyboard,omitempty"`
		ResizeKeyboard  bool                       `json:"resize_keyboard,omitempty"`
		OneTimeKeyboard bool                       `json:"one_time_keyboard,omitempty"`
		RemoveKeyboard  bool                       `json:"remove_keyboard,omitempty"`
	}

	telegramSendMessage struct {
		ChatID      int64                `json:"chat_id"`
		Text        string               `json:"text"`
		ReplyMarkup *telegramReplyMarkup `json:"reply_markup,omitempty"`
	}

	telegramResponse struct {
		OK          bool           `json:"ok"`
		Description string         `json:"description"`
		ErrorCode   int            `json:"error_code"`
		Result      jsontext.Value `json:"result"`
	}
)

// SendText sends text to the chat (closing any keyboard of the bot) and answers its message id as
// "<chat id>:<message id>", unique across chats
func (q *TelegramClient) SendText(ctx context.Context, chatID int64, text string) (string, error) {
	return q.sendMessage(ctx, &telegramSendMessage{
		ChatID:      chatID,
		Text:        text,
		ReplyMarkup: &telegramReplyMarkup{RemoveKeyboard: true},
	})
}

// AskContact sends text with a button sharing the user's own contact (their phone number)
func (q *TelegramClient) AskContact(ctx context.Context, chatID int64, text, button string) error {
	_, err := q.sendMessage(ctx, &telegramSendMessage{
		ChatID: chatID,
		Text:   text,
		ReplyMarkup: &telegramReplyMarkup{
			Keyboard:        [][]telegramKeyboardButton{{{Text: button, RequestContact: true}}},
			ResizeKeyboard:  true,
			OneTimeKeyboard: true,
		},
	})
	return err
}

func (q *TelegramClient) sendMessage(ctx context.Context, message *telegramSendMessage) (string, error) {
	var result struct {
		MessageID int64 `json:"message_id"`
	}
	if err := q.call(ctx, "sendMessage", message, &result); err != nil {
		return "", err
	}
	return strconv.FormatInt(message.ChatID, 10) + ":" + strconv.FormatInt(result.MessageID, 10), nil
}

// SetWebhook points the bot's updates (messages only) to url, with the secret token
func (q *TelegramClient) SetWebhook(ctx context.Context, url string) error {
	return q.call(ctx, "setWebhook", map[string]any{
		"url":             url,
		"secret_token":    string(q.secretToken),
		"allowed_updates": []string{"message"},
	}, nil)
}

func (q *TelegramClient) call(ctx context.Context, method string, request, result any) error {
	ctxt := "TelegramClient-call"
	if q.token == "" {
		return ErrTelegramNotConfigured
	}
	payload, err := json.Marshal(request)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrMarshal")
		return helper.Unexpected(err)
	}
	req := fasthttp.AcquireRequest()
	resp := fasthttp.AcquireResponse()
	defer func() {
		fasthttp.ReleaseRequest(req)
		fasthttp.ReleaseResponse(resp)
	}()
	req.SetRequestURI(q.baseURL + "/bot" + q.token + "/" + method)
	req.Header.SetMethod(fasthttp.MethodPost)
	req.Header.SetContentType("application/json")
	req.SetBodyRaw(payload)
	if err = q.client.Do(req, resp); err != nil {
		// the URL holds the token: not logged
		helper.Log(ctx, slog.LevelError, "telegram: "+method+": request failed", ctxt, "ErrDo")
		return helper.Unexpected(fmt.Errorf("telegram: %s: request failed", method))
	}
	var response telegramResponse
	if err = json.Unmarshal(resp.Body(), &response); err != nil {
		return fmt.Errorf("telegram: %s: HTTP %d", method, resp.StatusCode())
	}
	if !response.OK || resp.StatusCode() < fiber.StatusOK || resp.StatusCode() >= fiber.StatusMultipleChoices {
		return fmt.Errorf("telegram: %s: %d %s", method, response.ErrorCode, response.Description)
	}
	if result != nil && len(response.Result) > 0 {
		if err = json.Unmarshal(response.Result, result); err != nil {
			return fmt.Errorf("telegram: %s: %w", method, err)
		}
	}
	return nil
}
