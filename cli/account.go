package cli

import (
	"context"
	"errors"
	"log/slog"

	"github.com/roysitumorang/laukpauk/helper"
	"github.com/roysitumorang/laukpauk/router"
	"github.com/urfave/cli/v3"
)

func accountCommand() *cli.Command {
	ctxt := "Cli-AccountCommand"
	return &cli.Command{
		Name:  "account",
		Usage: "account cleanup: end what deleted accounts keep, once it may go (also daily)",
		Action: func(ctx context.Context, cmd *cli.Command) error {
			if cmd.Args().First() != "cleanup" {
				return errors.New("requires a parameter: cleanup")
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
			cleanup, err := service.AccountDeletionService.CleanUpDeletedAccounts(ctx)
			if err != nil {
				helper.LogError(ctx, err, ctxt, "ErrCleanUpDeletedAccounts")
				return err
			}
			helper.Log(ctx, slog.LevelInfo, helper.Sprintf("deleted accounts: %d number hashes, %d notifications, %d messages, %d orders cleared", cleanup.MobilePhoneHashes, cleanup.Notifications, cleanup.Messages, cleanup.Transactions), ctxt, "")
			return nil
		},
	}
}
