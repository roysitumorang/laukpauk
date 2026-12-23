package cli

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"strings"

	"github.com/roysitumorang/laukpauk/helper"
	"github.com/roysitumorang/laukpauk/models"
	"github.com/roysitumorang/laukpauk/router"
	"github.com/urfave/cli/v3"
)

func telegramCommand() *cli.Command {
	ctxt := "Cli-TelegramCommand"
	return &cli.Command{
		Name:  "telegram",
		Usage: "telegram set_webhook: point the Telegram bot (MESSAGING_CHANNEL telegram) at DOMAIN/v1/telegram/webhook",
		Action: func(ctx context.Context, cmd *cli.Command) error {
			if cmd.Args().First() != "set_webhook" {
				return errors.New("requires a parameter: set_webhook")
			}
			if err := helper.InitHelper(); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrInitHelper")
				return err
			}
			service, err := router.MakeHandler(ctx, router.ForCommandLine())
			if err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrMakeHandler")
				return err
			}
			if service.MessagingChannel != models.MessagingChannelTelegram {
				return errors.New("env MESSAGING_CHANNEL must be telegram")
			}
			// /v1/telegram/webhook: the alias of /telegram/v1/webhook under /v1, which the API's proxy already forwards
			// Telegram only calls HTTPS: a DOMAIN without a scheme (sadia.id) gets https://, an http:// one is refused
			domain := strings.TrimRight(os.Getenv("DOMAIN"), "/")
			if strings.HasPrefix(domain, "http://") {
				return errors.New("env DOMAIN must be https: Telegram only calls HTTPS webhooks")
			}
			if !strings.HasPrefix(domain, "https://") {
				domain = "https://" + domain
			}
			webhookURL := domain + "/v1/telegram/webhook"
			if err = service.TelegramClient.SetWebhook(ctx, webhookURL); err != nil {
				helper.LogError(ctx, err, ctxt, "ErrSetWebhook")
				return err
			}
			helper.Log(ctx, slog.LevelInfo, helper.Sprintf("telegram webhook set to %s", webhookURL), ctxt, "")
			return nil
		},
	}
}
