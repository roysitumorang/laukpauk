package controllers

import (
	"log/slog"

	"github.com/goccy/go-json/v2"
	"github.com/gofiber/fiber/v3"
	"github.com/roysitumorang/laukpauk/externals"
	"github.com/roysitumorang/laukpauk/helper"
	"github.com/roysitumorang/laukpauk/services"
)

// The store's Telegram bot's webhook (env MESSAGING_CHANNEL telegram), set with `laukpauk telegram set_webhook`.
type telegramController struct {
	telegramClient  *externals.TelegramClient
	telegramService services.TelegramService
}

func NewTelegramController(
	telegramClient *externals.TelegramClient,
	telegramService services.TelegramService,
) *telegramController {
	return &telegramController{
		telegramClient:  telegramClient,
		telegramService: telegramService,
	}
}

func (q *telegramController) Mount(r fiber.Router) {
	r.Post("/v1/webhook", q.V1WebhookReceive)
}

// V1WebhookReceive takes an update the bot received: only with the secret token given to setWebhook. It answers 200
// once handled, or 500 for Telegram to send the update again.
func (q *telegramController) V1WebhookReceive(c fiber.Ctx) error {
	ctx := c.Context()
	ctxt := "TelegramController-V1WebhookReceive"
	if !q.telegramClient.VerifySecretToken(c.Get(externals.TelegramSecretTokenHeader)) {
		return helper.NewResponse(fiber.StatusUnauthorized).
			SendStatus(c)
	}
	var update externals.TelegramUpdate
	if err := json.Unmarshal(c.Body(), &update); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrUnmarshal")
		return helper.NewResponse(fiber.StatusBadRequest).
			SendStatus(c)
	}
	if err := q.telegramService.HandleUpdate(ctx, &update); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrHandleUpdate")
		return helper.NewResponse(fiber.StatusInternalServerError).
			SendStatus(c)
	}
	return helper.NewResponse(fiber.StatusOK).
		SendStatus(c)
}
