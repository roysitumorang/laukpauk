package cli

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/roysitumorang/laukpauk/helper"
	"github.com/roysitumorang/laukpauk/migrations"
	"github.com/roysitumorang/laukpauk/router"
	"github.com/urfave/cli/v3"
)

func migrationCommand() *cli.Command {
	ctxt := "Cli-MigrationCommand"
	return &cli.Command{
		Name:  "migration",
		Usage: "migration new NAME|run|status",
		Action: func(ctx context.Context, cmd *cli.Command) error {
			activity := cmd.Args().First()
			switch activity {
			case "new":
				// needs no .env and no database
				path, err := migrations.CreateMigrationFile(strings.Join(cmd.Args().Tail(), " "))
				if err != nil {
					return err
				}
				fmt.Println(path)
				return nil
			case "run", "status":
			default:
				return errors.New("requires a parameter: new NAME | run | status")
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
			if activity == "status" {
				statuses, err := service.Migrator.FindStatuses(ctx)
				if err != nil {
					helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrFindStatuses")
					return err
				}
				return printMigrations(statuses)
			}
			if err = service.Migrator.Migrate(ctx); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrMigrate")
				return err
			}
			duration := time.Since(now)
			helper.Log(ctx, slog.LevelInfo, helper.Sprintf("running migration successfully in %s", duration.String()), ctxt, "")
			return nil
		},
	}
}

// printMigrations shows when each migration was created in the time zone of .env (TZ)
func printMigrations(statuses []migrations.Status) error {
	table := tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', 0)
	_, _ = fmt.Fprintln(table, "status\tversion\tcreated\tdescription")
	for _, status := range statuses {
		state := "down"
		if status.IsUp {
			state = "up"
		}
		description := status.Description
		if !status.HasFile {
			description += " (no file)"
		}
		created := time.Unix(0, status.Version).In(time.Local).Format("2006-01-02 15:04")
		_, _ = fmt.Fprintf(table, "%s\t%d\t%s\t%s\n", state, status.Version, created, description)
	}
	return table.Flush()
}
