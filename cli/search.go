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

func searchCommand() *cli.Command {
	ctxt := "Cli-SearchCommand"
	return &cli.Command{
		Name:  "search",
		Usage: "search cleanup: delete buyers' searches not repeated for 12 months and searches that found nothing not repeated for 90 days (also daily)",
		Action: func(ctx context.Context, cmd *cli.Command) error {
			if cmd.Args().First() != "cleanup" {
				return errors.New("requires a parameter: cleanup")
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
			histories, err := service.SearchService.CleanUpSearchHistories(ctx)
			if err != nil {
				helper.LogError(ctx, err, ctxt, "ErrCleanUpSearchHistories")
				return err
			}
			misses, err := service.SearchService.CleanUpSearchMisses(ctx)
			if err != nil {
				helper.LogError(ctx, err, ctxt, "ErrCleanUpSearchMisses")
				return err
			}
			helper.Log(ctx, slog.LevelInfo, helper.Sprintf("search cleanup: %d histories, %d misses deleted in %s", histories, misses, time.Since(now).String()), ctxt, "")
			return nil
		},
	}
}
