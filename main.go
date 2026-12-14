//	@title			Laukpauk API
//	@version		0.1.0
//	@description	This is documentation of Laukpauk API.

//	@contact.name	Roy Situmorang
//	@contact.email	roy.situmorang@gmail.com

//	@host
//	@BasePath	/v1

//	@accept		json
//	@produce	json

//	@schemes	http https

//	@securitydefinitions.apikey	apiKey
//	@in							header
//	@name						x-api-key
//	@description				Laukpauk API call requires X-Api-Key request header

// @Security	ApiKeyAuth
package main

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/robfig/cron/v3"
	"github.com/roysitumorang/laukpauk/config"
	"github.com/roysitumorang/laukpauk/helper"
	"github.com/roysitumorang/laukpauk/models"
	"github.com/roysitumorang/laukpauk/router"
	"github.com/urfave/cli/v3"
	"golang.org/x/sync/errgroup"
)

func main() {
	ctxt := "Main"
	ctx := context.Background()
	logger := helper.NewLogger()
	cmd := &cli.Command{
		Name: config.AppName,
		Commands: []*cli.Command{
			{
				Name:    "version",
				Aliases: []string{"v"},
				Usage:   "print version",
				Action: func(ctx context.Context, cmd *cli.Command) error {
					_, _ = os.Stdout.WriteString(helper.Sprintf("Version: %s\nCommit: %s\nBuild: %s\n", config.Version, config.Commit, config.Build))
					return nil
				},
			}, {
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
					g.Go(func() error {
						return service.Consume(stop, work)
					})
					// the events for the event streams; a stop ends the streams, so the server needn't wait for them
					g.Go(func() error {
						return service.EventService.Run(stop)
					})
					g.Go(func() error {
						ctx := work
						c := cron.New(cron.WithChain(
							cron.Recover(cron.DefaultLogger),
							cron.SkipIfStillRunning(cron.DefaultLogger),
						))
						var (
							entryID cron.EntryID
							err     error
						)
						// the quick every-minute jobs, one after another: one database connection at a time instead of a
						// burst at every minute (the embedding, which waits for the model, runs on its own below)
						if entryID, err = c.AddFunc("* * * * *", func() {
							if err := service.TransactionService.AutoCompleteTransactions(ctx); err != nil {
								helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrAutoCompleteTransactions")
							}
							if err := service.TransactionService.AutoCancelOverdueTransactions(ctx); err != nil {
								helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrAutoCancelOverdueTransactions")
							}
							if err := service.DeliveryPlanService.AutoUpdateDate(ctx); err != nil {
								helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrAutoUpdateDate")
							}
							// the PostgreSQL job queue: jobs whose worker stopped run again
							if service.JobQueueDriver == models.JobQueueDriverPostgres {
								if _, err := service.JobQueueService.RecoverStuckJobs(ctx); err != nil {
									helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrRecoverStuckJobs")
								}
							}
							if _, err := service.JsonWebTokenService.AutoDeleteExpiredJsonWebTokens(ctx); err != nil {
								helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrAutoDeleteExpiredJsonWebTokens")
							}
						}); err != nil {
							helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrAddFunc")
							return err
						}
						helper.Log(ctx, slog.LevelInfo, helper.Sprintf("cron: entry added with ID %d", entryID), ctxt, "")
						// shopping points, for every period whose last day is over: daily, just after midnight
						if entryID, err = c.AddFunc("5 0 * * *", func() {
							if err := service.TransactionService.AccumulatePointEarnings(ctx); err != nil {
								helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrAccumulatePointEarnings")
							}
						}); err != nil {
							helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrAddFunc")
							return err
						}
						helper.Log(ctx, slog.LevelInfo, helper.Sprintf("cron: entry added with ID %d", entryID), ctxt, "")
						// what deleted accounts keep ends once it may (number hash, then messages, then order details)
						if entryID, err = c.AddFunc("35 1 * * *", func() {
							if _, err := service.AccountDeletionService.CleanUpDeletedAccounts(ctx); err != nil {
								helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCleanUpDeletedAccounts")
							}
						}); err != nil {
							helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrAddFunc")
							return err
						}
						helper.Log(ctx, slog.LevelInfo, helper.Sprintf("cron: entry added with ID %d", entryID), ctxt, "")
						// products whose text changed are embedded, then the similar products refreshed
						// only the embedding source of similar products (SIMILAR_PRODUCTS_SOURCE) needs embeddings
						if service.SimilarProductsSource == models.SimilarProductsSourceEmbedding {
							if entryID, err = c.AddFunc("* * * * *", func() {
								if _, err := service.ProductEmbeddingService.EmbedProducts(ctx); err != nil {
									helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrEmbedProducts")
								}
							}); err != nil {
								helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrAddFunc")
								return err
							}
							helper.Log(ctx, slog.LevelInfo, helper.Sprintf("cron: entry added with ID %d", entryID), ctxt, "")
						}
						// the seller dashboard's statistics: today's and yesterday's, every few minutes
						if entryID, err = c.AddFunc(helper.Sprintf("*/%d * * * *", models.StatisticRefreshMinutes), func() {
							if err := service.StatisticService.RefreshStatistics(ctx); err != nil {
								helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrRefreshStatistics")
							}
						}); err != nil {
							helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrAddFunc")
							return err
						}
						helper.Log(ctx, slog.LevelInfo, helper.Sprintf("cron: entry added with ID %d", entryID), ctxt, "")
						// product popularity: the orders of the last 30 days, after the day's completions
						if entryID, err = c.AddFunc("20 0 * * *", func() {
							if _, err := service.ProductService.RefreshPopularity(ctx); err != nil {
								helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrRefreshPopularity")
							}
						}); err != nil {
							helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrAddFunc")
							return err
						}
						helper.Log(ctx, slog.LevelInfo, helper.Sprintf("cron: entry added with ID %d", entryID), ctxt, "")
						// "Sering dibeli bersamaan": the pairs of the last 180 days of orders, after the popularity
						if entryID, err = c.AddFunc("25 0 * * *", func() {
							if _, err := service.ProductService.RefreshProductPairs(ctx); err != nil {
								helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrRefreshProductPairs")
							}
						}); err != nil {
							helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrAddFunc")
							return err
						}
						helper.Log(ctx, slog.LevelInfo, helper.Sprintf("cron: entry added with ID %d", entryID), ctxt, "")
						// product views and searches not repeated for a year go (models.ProductViewRetentionMonths,
						// models.SearchHistoryRetentionMonths)
						if entryID, err = c.AddFunc("45 1 * * *", func() {
							if _, err := service.ProductService.CleanUpProductViews(ctx); err != nil {
								helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCleanUpProductViews")
							}
							if _, err := service.SearchService.CleanUpSearchHistories(ctx); err != nil {
								helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCleanUpSearchHistories")
							}
							// and searches that found nothing, not repeated for 90 days (models.SearchMissRetentionDays)
							if _, err := service.SearchService.CleanUpSearchMisses(ctx); err != nil {
								helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCleanUpSearchMisses")
							}
						}); err != nil {
							helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrAddFunc")
							return err
						}
						helper.Log(ctx, slog.LevelInfo, helper.Sprintf("cron: entry added with ID %d", entryID), ctxt, "")
						// products (de)activated or back in the catalog enter the similar products of the others
						// only the embedding source of similar products (SIMILAR_PRODUCTS_SOURCE) needs embeddings
						if service.SimilarProductsSource == models.SimilarProductsSourceEmbedding {
							if entryID, err = c.AddFunc("15 2 * * *", func() {
								if err := service.ProductEmbeddingService.RefreshSimilarities(ctx); err != nil {
									helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrRefreshSimilarities")
								}
							}); err != nil {
								helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrAddFunc")
								return err
							}
							helper.Log(ctx, slog.LevelInfo, helper.Sprintf("cron: entry added with ID %d", entryID), ctxt, "")
						}
						// the PostgreSQL job queue: failed jobs go after a week
						if service.JobQueueDriver == models.JobQueueDriverPostgres {
							if entryID, err = c.AddFunc("50 1 * * *", func() {
								if _, err := service.JobQueueService.CleanUpFailedJobs(ctx); err != nil {
									helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCleanUpFailedJobs")
								}
							}); err != nil {
								helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrAddFunc")
								return err
							}
							helper.Log(ctx, slog.LevelInfo, helper.Sprintf("cron: entry added with ID %d", entryID), ctxt, "")
						}
						c.Start()
						helper.Log(ctx, slog.LevelInfo, "cron: scheduled tasks running!...", ctxt, "")
						<-stop.Done()
						// no new runs; the ones running finish
						stopped := c.Stop()
						select {
						case <-stopped.Done():
							helper.Log(ctx, slog.LevelInfo, "cron: stopped", ctxt, "")
						case <-time.After(shutdownTimeout):
							helper.Log(ctx, slog.LevelError, "cron: tasks still running after the shutdown timeout", ctxt, "ErrStop")
						}
						return nil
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
			}, {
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
			}, {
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
						helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrAutoUpdateDate")
						return err
					}
					duration := time.Since(now)
					helper.Log(ctx, slog.LevelInfo, helper.Sprintf("delivery plan date updated successfully in %s", duration.String()), ctxt, "")
					return nil
				},
			}, {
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
						helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCleanUpDeletedAccounts")
						return err
					}
					helper.Log(ctx, slog.LevelInfo, helper.Sprintf("deleted accounts: %d number hashes, %d notifications, %d messages, %d orders cleared", cleanup.MobilePhoneHashes, cleanup.Notifications, cleanup.Messages, cleanup.Transactions), ctxt, "")
					return nil
				},
			}, {
				Name:  "product",
				Usage: "product embed|reembed|similar|popularity|pairs: embed the products whose text changed (also every minute) | embed every product again, after EMBEDDING_MODEL changed | recompute the similar products (also daily) | count each product's orders of the last 30 days (also daily) | recompute the products often bought together (also daily)",
				Action: func(ctx context.Context, cmd *cli.Command) error {
					action := cmd.Args().First()
					if action != "embed" && action != "reembed" && action != "similar" && action != "popularity" && action != "pairs" {
						return errors.New("requires a parameter: embed | reembed | similar | popularity | pairs")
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
					if action == "pairs" {
						count, err := service.ProductService.RefreshProductPairs(ctx)
						if err != nil {
							helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrRefreshProductPairs")
							return err
						}
						helper.Log(ctx, slog.LevelInfo, helper.Sprintf("pairs of %d products refreshed in %s", count, time.Since(now).String()), ctxt, "")
						return nil
					}
					if action == "popularity" {
						count, err := service.ProductService.RefreshPopularity(ctx)
						if err != nil {
							helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrRefreshPopularity")
							return err
						}
						helper.Log(ctx, slog.LevelInfo, helper.Sprintf("popularity of %d products refreshed in %s", count, time.Since(now).String()), ctxt, "")
						return nil
					}
					if action == "similar" {
						if err = service.ProductEmbeddingService.RefreshSimilarities(ctx); err != nil {
							helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrRefreshSimilarities")
							return err
						}
						helper.Log(ctx, slog.LevelInfo, helper.Sprintf("similar products refreshed in %s", time.Since(now).String()), ctxt, "")
						return nil
					}
					if action == "reembed" {
						count, err := service.ProductEmbeddingService.ResetProductEmbeddings(ctx)
						if err != nil {
							helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrResetProductEmbeddings")
							return err
						}
						helper.Log(ctx, slog.LevelInfo, helper.Sprintf("%d products to embed again", count), ctxt, "")
					}
					// a command embeds the whole backlog, batch after batch
					var total int
					for {
						embedded, err := service.ProductEmbeddingService.EmbedProducts(ctx)
						if err != nil {
							helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrEmbedProducts")
							return err
						}
						if total += embedded; embedded == 0 {
							break
						}
					}
					helper.Log(ctx, slog.LevelInfo, helper.Sprintf("%d products embedded in %s", total, time.Since(now).String()), ctxt, "")
					return nil
				},
			}, {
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
						helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCleanUpSearchHistories")
						return err
					}
					misses, err := service.SearchService.CleanUpSearchMisses(ctx)
					if err != nil {
						helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCleanUpSearchMisses")
						return err
					}
					helper.Log(ctx, slog.LevelInfo, helper.Sprintf("search cleanup: %d histories, %d misses deleted in %s", histories, misses, time.Since(now).String()), ctxt, "")
					return nil
				},
			}, {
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
						helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrSyncPaymentChannels")
						return err
					}
					helper.Log(ctx, slog.LevelInfo, helper.Sprintf("%d payment channels synced in %s", n, time.Since(now).String()), ctxt, "")
					return nil
				},
			}, {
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
						helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrRebuildStatistics")
						return err
					}
					helper.Log(ctx, slog.LevelInfo, helper.Sprintf("statistics: %d days recomputed", days), ctxt, "")
					return nil
				},
			}, {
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
						helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrSetWebhook")
						return err
					}
					helper.Log(ctx, slog.LevelInfo, helper.Sprintf("telegram webhook set to %s", webhookURL), ctxt, "")
					return nil
				},
			}, {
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
							helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrAccumulatePointEarnings")
							return err
						}
						helper.Log(ctx, slog.LevelInfo, helper.Sprintf("shopping points accumulated successfully in %s", time.Since(now).String()), ctxt, "")
						return nil
					}
					if err = service.TransactionService.AutoCompleteTransactions(ctx); err != nil {
						helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrAutoCompleteTransactions")
						return err
					}
					duration := time.Since(now)
					helper.Log(ctx, slog.LevelInfo, helper.Sprintf("transactions autocompleted successfully in %s", duration.String()), ctxt, "")
					return nil
				},
			},
		},
	}
	if err := cmd.Run(ctx, os.Args); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrRun")
		// a failed command or startup check exits non-zero, so systemd, cron and scripts see the failure
		os.Exit(1)
	}
}
