package cli

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/roysitumorang/laukpauk/cron"
	"github.com/roysitumorang/laukpauk/helper"
	"github.com/roysitumorang/laukpauk/router"
	"github.com/urfave/cli/v3"
	"golang.org/x/sync/errgroup"
)

func runCommand(logger *slog.Logger) *cli.Command {
	ctxt := "Cli-RunCommand"
	return &cli.Command{
		Name:  "run",
		Usage: "run app",
		Action: func(ctx context.Context, cmd *cli.Command) error {
			err := helper.InitHelper()
			if err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrInitHelper")
				return err
			}
			service, err := router.MakeHandler(ctx)
			if err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrMakeHandler")
				return err
			}
			if err = service.Migrator.Migrate(ctx); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrMigrate")
				return err
			}
			shutdownTimeout, err := router.ShutdownTimeout()
			if err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrShutdownTimeout")
				return err
			}
			profileAddress, err := router.ProfileAddress()
			if err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrProfileAddress")
				return err
			}
			// graceful stop: SIGTERM (systemd, docker, kill) or Ctrl-C ends stop; the HTTP server, the job
			// consumers and the scheduled tasks then start nothing new and finish what runs, for up to
			// shutdownTimeout, before the pools close. A part failing (the port taken) stops the others too.
			signalled, stopSignals := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
			defer stopSignals()
			g, stop := errgroup.WithContext(signalled)
			// what runs keeps its context through a stop: a job or task isn't cut halfway
			work := context.WithoutCancel(ctx)
			g.Go(func() error {
				return service.HTTPServerMain(stop, logger, shutdownTimeout)
			})
			if profileAddress != "" {
				g.Go(func() error {
					return service.ProfileServerMain(stop, profileAddress)
				})
			}
			g.Go(func() error {
				return service.Consume(stop, work)
			})
			// the events for the event streams; a stop ends the streams, so the server needn't wait for them
			g.Go(func() error {
				return service.EventService.Run(stop)
			})
			g.Go(func() error {
				return cron.Run(stop, work, service, shutdownTimeout)
			})
			done := make(chan error, 1)
			go func() {
				done <- g.Wait()
			}()
			select {
			case err = <-done:
			case <-stop.Done():
				helper.Log(work, slog.LevelInfo, helper.Sprintf("stopping: waiting up to %s for requests, jobs and tasks", shutdownTimeout), ctxt, "")
				select {
				case err = <-done:
				// the parts each give up after shutdownTimeout; a little more for them to return
				case <-time.After(shutdownTimeout + 5*time.Second):
					err = errors.New("stop: gave up waiting for requests, jobs and tasks")
				}
			}
			service.Close(work)
			if err != nil {
				helper.Capture(work, slog.LevelError, err, ctxt, "ErrWait")
				return err
			}
			helper.Log(work, slog.LevelInfo, "stopped", ctxt, "")
			return nil
		},
	}
}
