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

func transactionCommand() *cli.Command {
	ctxt := "Cli-TransactionCommand"
	return &cli.Command{
		Name:  "transaction",
		Usage: "transaction autocomplete|accumulate_points",
		Action: func(ctx context.Context, cmd *cli.Command) error {
			if cmd.Args().Len() == 0 ||
				(cmd.Args().First() != "autocomplete" && cmd.Args().First() != "accumulate_points") {
				return errors.New("requires a parameter: autocomplete|accumulate_points")
			}
			now := time.Now()
			err := helper.InitHelper()
			if err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrInitHelper")
				return err
			}
			service, err := router.MakeHandler(ctx, router.ForCommandLine())
			if err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrMakeHandler")
				return err
			}
			if cmd.Args().First() == "accumulate_points" {
				if err = service.TransactionService.AccumulatePointEarnings(ctx); err != nil {
					helper.LogError(ctx, err, ctxt, "ErrAccumulatePointEarnings")
					return err
				}
				helper.Log(ctx, slog.LevelInfo, helper.Sprintf("shopping points accumulated successfully in %s", time.Since(now).String()), ctxt, "")
				return nil
			}
			if err = service.TransactionService.AutoCompleteTransactions(ctx); err != nil {
				helper.LogError(ctx, err, ctxt, "ErrAutoCompleteTransactions")
				return err
			}
			duration := time.Since(now)
			helper.Log(ctx, slog.LevelInfo, helper.Sprintf("transactions autocompleted successfully in %s", duration.String()), ctxt, "")
			return nil
		},
	}
}
