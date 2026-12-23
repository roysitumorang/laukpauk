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

func deliveryPlanCommand() *cli.Command {
	ctxt := "Cli-DeliveryPlanCommand"
	return &cli.Command{
		Name:  "delivery_plan",
		Usage: "delivery_plan update",
		Action: func(ctx context.Context, cmd *cli.Command) error {
			if cmd.Args().Len() == 0 ||
				cmd.Args().First() != "update" {
				return errors.New("requires a parameter: update")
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
			if err = service.DeliveryPlanService.AutoUpdateDate(ctx); err != nil {
				helper.LogError(ctx, err, ctxt, "ErrAutoUpdateDate")
				return err
			}
			duration := time.Since(now)
			helper.Log(ctx, slog.LevelInfo, helper.Sprintf("delivery plan date updated successfully in %s", duration.String()), ctxt, "")
			return nil
		},
	}
}
