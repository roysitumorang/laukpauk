package cli

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/roysitumorang/laukpauk/helper"
	"github.com/roysitumorang/laukpauk/models"
	"github.com/roysitumorang/laukpauk/router"
	"github.com/urfave/cli/v3"
)

func statisticsCommand() *cli.Command {
	ctxt := "Cli-StatisticsCommand"
	return &cli.Command{
		Name:  "statistics",
		Usage: "statistics rebuild [YYYY-MM-DD]: recompute the seller dashboard's statistics of every day from that day (default: the first order's) to today",
		Action: func(ctx context.Context, cmd *cli.Command) error {
			if cmd.Args().First() != "rebuild" {
				return errors.New("requires a parameter: rebuild")
			}
			if err := helper.InitHelper(); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrInitHelper")
				return err
			}
			// a day of the store's time zone, set by InitHelper
			var from *time.Time
			if value := cmd.Args().Get(1); value != "" {
				day, err := time.ParseInLocation(models.DateLayout, value, time.Local)
				if err != nil {
					return errors.New("the day must be YYYY-MM-DD")
				}
				from = &day
			}
			service, err := router.MakeHandler(ctx, router.ForCommandLine())
			if err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrMakeHandler")
				return err
			}
			days, err := service.StatisticService.RebuildStatistics(ctx, from)
			if err != nil {
				helper.LogError(ctx, err, ctxt, "ErrRebuildStatistics")
				return err
			}
			helper.Log(ctx, slog.LevelInfo, helper.Sprintf("statistics: %d days recomputed", days), ctxt, "")
			return nil
		},
	}
}
