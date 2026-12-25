package cli

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/roysitumorang/laukpauk/helper"
	"github.com/roysitumorang/laukpauk/router"
	"github.com/urfave/cli/v3"
)

func paymentChannelCommand() *cli.Command {
	ctxt := "Cli-PaymentChannelCommand"
	return &cli.Command{
		Name:  "payment_channel",
		Usage: "payment_channel sync: save the active payment gateway's payment methods as its channels",
		Action: func(ctx context.Context, cmd *cli.Command) error {
			if cmd.Args().First() != "sync" {
				return errors.New("requires a parameter: sync")
			}
			now := time.Now()
			if err := helper.InitHelper(); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrInitHelper")
				return err
			}
			service, err := router.MakeHandler(ctx, router.ForCommandLine())
			if err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrMakeHandler")
				return err
			}
			n, err := service.PaymentChannelService.SyncPaymentChannels(ctx)
			if err != nil {
				helper.LogError(ctx, err, ctxt, "ErrSyncPaymentChannels")
				return err
			}
			helper.Log(ctx, slog.LevelInfo, helper.Sprintf("%d payment channels synced in %s", n, time.Since(now).String()), ctxt, "")
			return nil
		},
	}
}
