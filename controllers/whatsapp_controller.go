package controllers

import (
	"context"
	"crypto/subtle"
	"errors"
	"log/slog"
	"time"

	"github.com/coregx/coregex"
	"github.com/goccy/go-json/v2"
	"github.com/gofiber/fiber/v3"
	"github.com/jackc/pgx/v5"
	"github.com/roysitumorang/laukpauk/externals"
	"github.com/roysitumorang/laukpauk/helper"
	"github.com/roysitumorang/laukpauk/repositories"
	"github.com/roysitumorang/laukpauk/services"
)

// whatsappCodePattern finds a 6-digit code in a message a user sends from the account's WhatsApp.
var whatsappCodePattern = coregex.MustCompile(`(?:^|\D)(\d{6})(?:\D|$)`)

type whatsappController struct {
	whatsappClient *externals.WhatsappClient
	messageService services.MessageService
	userService    services.UserService
}

func NewWhatsappController(
	whatsappClient *externals.WhatsappClient,
	messageService services.MessageService,
	userService services.UserService,
) *whatsappController {
	return &whatsappController{
		whatsappClient: whatsappClient,
		messageService: messageService,
		userService:    userService,
	}
}

func (q *whatsappController) Mount(r fiber.Router) {
	r.Group("/v1/webhook").
		Get("", q.V1WebhookVerify).
		Post("", q.V1WebhookReceive)
}

// V1WebhookVerify answers Meta's subscription check: it echoes hub.challenge when hub.mode is
// "subscribe" and hub.verify_token matches.
//
//	@Summary		WhatsApp webhook check
//	@Description	Meta's subscription check: echoes `hub.challenge` when `hub.mode` is subscribe and `hub.verify_token` matches.
//	@Tags			Webhooks
//	@Produce		json
//	@Param			hub.mode			query		string	true	"subscribe"
//	@Param			hub.verify_token	query		string	true	"the WHATSAPP_WEBHOOK_VERIFY_TOKEN setting"
//	@Param			hub.challenge		query		string	true	"echoed back"
//	@Success		200					{string}	string
//	@Failure		403					{object}	helper.Response	"not allowed for this account"
//	@Router			/whatsapp/v1/webhook [get]
func (q *whatsappController) V1WebhookVerify(c fiber.Ctx) error {
	if c.Query("hub.mode") != "subscribe" ||
		subtle.ConstantTimeCompare(
			helper.String2ByteSlice(c.Query("hub.verify_token")),
			q.whatsappClient.VerifyToken,
		) != 1 {
		return helper.NewResponse(fiber.StatusForbidden).
			SetMessage("invalid verify token").
			JSON(c)
	}
	return helper.NewResponse(fiber.StatusOK).
		SendString(c, c.Query("hub.challenge"))
}

// V1WebhookReceive accepts notifications signed with the app secret. It stores the delivery status of the
// messages we sent, and confirms the waiting code of the account whose WhatsApp number sent a message holding
// exactly one 6-digit code that matches it, replying in that chat whether it did. Meta retries anything other than
// a 200, so a valid notification is acknowledged even when nothing acts on it, and a status or code that couldn't
// be stored answers 500 to be sent again.
//
//	@Summary		WhatsApp webhook
//	@Description	Messages and delivery statuses from WhatsApp, signed with the app secret (`X-Hub-Signature-256`). A message
//	@Description	holding a waiting code from the account's number confirms it, and the chat gets a reply. Anything but 200
//	@Description	makes Meta retry.
//	@Tags			Webhooks
//	@Accept			json
//	@Produce		json
//	@Param			body	body		object	true	"the sender's own format"
//	@Success		200		{object}	helper.Response
//	@Failure		400		{object}	helper.Response	"the request can't be read: a missing or invalid field or parameter (message says which)"
//	@Failure		401		{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
//	@Failure		422		{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
//	@Router			/whatsapp/v1/webhook [post]
func (q *whatsappController) V1WebhookReceive(c fiber.Ctx) error {
	ctx := c.Context()
	ctxt := "WhatsappController-V1WebhookReceive"
	// the signature covers the raw body, before any decoding
	body := c.Request().Body()
	if !q.whatsappClient.VerifyWhatsappSignature(ctx, body, c.Get(externals.WhatsappSignatureHeader)) {
		return helper.NewResponse(fiber.StatusUnauthorized).
			SetMessage("invalid signature").
			JSON(c)
	}
	var payload externals.WhatsappWebhook
	if err := json.Unmarshal(body, &payload); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrUnmarshal")
		return helper.NewResponse(fiber.StatusBadRequest).
			SetMessage(helper.UnexpectedErrorMessage).
			JSON(c)
	}
	if payload.Object == externals.WhatsappWebhookObject {
		for _, entry := range payload.Entry {
			for _, change := range entry.Changes {
				if change.Field != "messages" {
					continue
				}
				value := change.Value
				for _, e := range value.Errors {
					helper.Log(ctx, slog.LevelWarn, helper.Sprintf("whatsapp: error %d: %s %s", e.Code, e.Title, whatsappErrorDetails(e)), ctxt, "")
				}
				for _, status := range value.Statuses {
					if status.Status == externals.WhatsappStatusFailed {
						for _, e := range status.Errors {
							helper.Log(ctx, slog.LevelWarn, helper.Sprintf("whatsapp: message %s to %s failed: %d %s %s", status.ID, status.RecipientID, e.Code, e.Title, whatsappErrorDetails(e)), ctxt, "")
						}
					} else {
						helper.Log(ctx, slog.LevelInfo, helper.Sprintf("whatsapp: message %s to %s %s", status.ID, status.RecipientID, status.Status), ctxt, "")
					}
					if err := q.messageService.UpdateDeliveryStatus(ctx, status.ID, status.Status); err != nil {
						helper.LogError(ctx, err, ctxt, "ErrUpdateDeliveryStatus")
						return helper.NewResponse(fiber.StatusInternalServerError).
							SetMessage(helper.ErrorMessage(err)).
							JSON(c)
					}
				}
				// message contents aren't logged: they're the customer's
				for _, message := range value.Messages {
					helper.Log(ctx, slog.LevelInfo, helper.Sprintf("whatsapp: received %s message %s from %s", message.Type, message.ID, message.From), ctxt, "")
					if message.Type != "text" || message.Text == nil {
						continue
					}
					codes := whatsappCodePattern.FindAllStringSubmatch(message.Text.Body, -1)
					if len(codes) != 1 {
						continue
					}
					tx, err := repositories.BeginTx(ctx)
					if err != nil {
						helper.LogError(ctx, err, ctxt, "ErrBeginTx")
						return helper.NewResponse(fiber.StatusInternalServerError).
							SetMessage(helper.ErrorMessage(err)).
							JSON(c)
					}
					confirmed, err := q.userService.ConfirmOtp(ctx, tx, "+"+message.From, codes[0][1], time.Now().In(time.Local))
					if err == nil {
						err = tx.Commit(ctx)
					}
					if rollbackErr := tx.Rollback(ctx); rollbackErr != nil && !errors.Is(rollbackErr, pgx.ErrTxClosed) {
						helper.Log(ctx, slog.LevelError, rollbackErr.Error(), ctxt, "ErrRollback")
					}
					if err != nil {
						helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrConfirmOtp")
						return helper.NewResponse(fiber.StatusInternalServerError).
							SetMessage(helper.UnexpectedErrorMessage).
							JSON(c)
					}
					q.userService.PublishCodeConfirmed(ctx, confirmed)
					// the user just wrote, so a text reply is allowed; it isn't needed for the code to count
					reply := "Kode tidak dikenali atau sudah kedaluwarsa. Minta kode baru di aplikasi Laukpauk."
					if len(confirmed) > 0 {
						reply = "Kode diterima. Silakan kembali ke aplikasi Laukpauk."
					}
					go func(to string) {
						ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
						defer cancel()
						if _, err := q.whatsappClient.SendText(ctx, to, reply, false); err != nil {
							helper.Log(ctx, slog.LevelWarn, err.Error(), ctxt, "ErrSendText")
						}
					}(message.From)
				}
			}
		}
	}
	return helper.NewResponse(fiber.StatusOK).
		SendStatus(c)
}

func whatsappErrorDetails(e externals.WhatsappWebhookError) string {
	if e.ErrorData != nil && e.ErrorData.Details != "" {
		return e.ErrorData.Details
	}
	return e.Message
}
