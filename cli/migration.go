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

func migrationCommand() *cli.Command {
	ctxt := "Cli-MigrationCommand"
	return &cli.Command{
		Name:  "migration",
		Usage: "migration new|run",
		Action: func(ctx context.Context, cmd *cli.Command) error {
			if cmd.Args().Len() == 0 ||
				(cmd.Args().First() != "new" &&
					cmd.Args().First() != "run") {
				return errors.New("requires a parameter: new | run")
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
			var activity string
			switch cmd.Args().First() {
			case "new":
				if err = service.Migrator.CreateMigrationFile(); err != nil {
					helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrCreateMigrationFile")
					return err
				}
				activity = "creating"
			case "run":
				if err = service.Migrator.Migrate(ctx); err != nil {
					helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrMigrate")
					return err
				}
				activity = "running"
			}
			duration := time.Since(now)
			helper.Log(ctx, slog.LevelInfo, helper.Sprintf("%s migration successfully in %s", activity, duration.String()), ctxt, "")
			return nil
		},
	}
}
