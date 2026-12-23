// @title			Laukpauk API
// @version		1.0
// @description	The backend of Laukpauk, a fresh-groceries shop: the buyers' Android app and the seller web app use it.
// @description	**Words used throughout**
// @description	- **Buyer**: a customer using the Android app. **Seller**: the shop's staff using the seller web app; an **owner** is a seller who also manages the other seller accounts.
// @description	- **Order** and **transaction** mean the same thing: what a buyer checks out. Its `reference_number` (starting with `LP`) is what people quote.
// @description	- **Product** and **variant**: a product (e.g. "Ayam Potong") is sold in one or more variants, each with its own `stock_unit` (e.g. "1 kg") and price. Carts and orders hold variants.
// @description	- **Ready stock**: a product a buyer can order now. Out-of-stock products are hidden from buyers.
// @description	- **Payment channel** and **gateway**: a channel is how the buyer pays (QRIS, a bank's virtual account, an e-wallet); the gateway (Xendit, Kasera or DOKU, chosen by the server) runs the payment and tells the backend through a webhook when it is paid.
// @description	- **Code** (OTP): instead of receiving an SMS, the user *sends* a 6-digit code from their own WhatsApp (or Telegram, in testing) to the shop's number. The app shows the code with a link that opens the chat, then polls (or listens on `GET /v1/events/codes/{challenge}`) until the backend got it.
// @description	- **Points** and **wallet**: points are earned by referrals and shopping and spent at checkout; the wallet holds refunds in rupiah, spent at checkout or paid out to a bank (**payout**).
// @description	- **Record status**: soft deletion. Deleted rows keep `record_status` 1 and disappear from lists.
// @description
// @description	**Requests**
// @description	- JSON in, JSON out. Passwords are sent **base64-encoded** (`"password": "cmFoYXNpYTEyMw=="` for `rahasia123`).
// @description	- Sign in with `POST /v1/buyer/users/sign_in` or `POST /v1/seller/users/sign_in`, then send `Authorization: Bearer <id_token>` (click **Authorize** above). The token belongs to one role: a buyer token gets 401 on seller routes.
// @description	- The Android app sends `X-Version-Code` (its build number) and `X-Request-Id` (a random UUID, echoed in the response and the logs).
// @description	- Every response has the same envelope (`helper.Response`): `status_code`, `status`, `message` (the reason on errors, e.g. `name: is required`), `data`, `request_id`, `latency`.
// @description	- Times are RFC 3339 strings in UTC. Money is whole rupiah (integers).
// @description	- Lists page in one of three ways, each giving the next page's full URL so clients never build it:
// @description	- `page` and `limit` (seller lists): `data.info` has `total` and `pages`, `data.links.next` the next page.
// @description	- `before_id` (buyer histories: notifications, wallet, points, payouts): `data.links.next` until it is null.
// @description	- `next_row_no` (buyer products): `data.next` until it is null.
// @description	- `limit` is 1–100, 10 when missing; anything else answers 400.
// @description	- 401: no token, an expired or signed-out one, or one of the other role. 422: the request breaks a rule (`message` says which), or the server couldn't finish it.
// @description
// @description				**More**: [ENDPOINTS.md](https://github.com/roysitumorang/laukpauk/blob/dev/ENDPOINTS.md) maps the Android app's screens to these endpoints; [BUYER_FLOW.md](https://github.com/roysitumorang/laukpauk-mobile/blob/dev/docs/BUYER_FLOW.md) walks through the buyer's journey.
//
// @contact.name				Roy Situmorang
// @contact.email				roy.situmorang@gmail.com
//
// @BasePath					/
// @schemes					https http
// @accept						json
// @produce					json
//
// @tag.name					Auth
// @tag.description			Sign up, sign in, codes sent from WhatsApp, unlocking and password reset (buyers and sellers).
// @tag.name					Account
// @tag.description			The signed-in user's own profile, password, mobile phone, sign-out and account deletion.
// @tag.name					Addresses
// @tag.description			A buyer's delivery addresses, and the address search and pin-on-map helpers.
// @tag.name					Products
// @tag.description			The catalogue as buyers see it: lists, search, detail, and personal lists (recently viewed, buy again, for you).
// @tag.name					Categories
// @tag.description			Product categories as buyers see them.
// @tag.name					Search
// @tag.description			A buyer's search history.
// @tag.name					Cart
// @tag.description			The buyer's cart.
// @tag.name					Checkout
// @tag.description			What checkout needs: payment channels, delivery schedule, vouchers, promotion codes, gifts and point caps.
// @tag.name					Orders
// @tag.description			A buyer's orders: create (checkout), list, detail, cancel, receive and invoice.
// @tag.name					Promotions
// @tag.description			Running product promotions (the Promo tab) and promotion codes.
// @tag.name					Vouchers
// @tag.description			Vouchers a buyer can use.
// @tag.name					Wallet
// @tag.description			A buyer's wallet history and payouts to a bank.
// @tag.name					Points
// @tag.description			A buyer's points history.
// @tag.name					Notifications
// @tag.description			Notifications (the inbox) and the devices that get push messages.
// @tag.name					Content
// @tag.description			The home and search screens' banners and sections, and recipes.
// @tag.name					Settings
// @tag.description			The shop settings both apps read.
// @tag.name					Photos
// @tag.description			Photo upload: upload first, then save the returned filename on the record.
// @tag.name					Events
// @tag.description			Live updates over Server-Sent Events: order changes and code confirmations.
// @tag.name					Seller: Dashboard
// @tag.description			The shop's numbers for a period.
// @tag.name					Seller: Orders
// @tag.description			Process, ship, complete or cancel orders.
// @tag.name					Seller: Products
// @tag.description			Products and their variants.
// @tag.name					Seller: Categories
// @tag.description			Product categories.
// @tag.name					Seller: Promotions
// @tag.description			Product promotions and promotion codes.
// @tag.name					Seller: Vouchers
// @tag.description			Vouchers.
// @tag.name					Seller: Gifts
// @tag.description			Gifts given with orders above a minimum purchase.
// @tag.name					Seller: Points
// @tag.description			Point rules (earning and spending caps) and buyers' points history.
// @tag.name					Seller: Payouts
// @tag.description			Buyers' payout requests: approve after transferring, or reject.
// @tag.name					Seller: Users
// @tag.description			Buyer and seller accounts.
// @tag.name					Seller: Notifications
// @tag.description			Notifications to buyers (draft, then send) and the seller's own inbox.
// @tag.name					Seller: Content
// @tag.description			Banners, the home and search screens' sections, and recipes.
// @tag.name					Seller: Search
// @tag.description			Searches that found nothing, and synonyms that fix them.
// @tag.name					Seller: Delivery
// @tag.description			Delivery plans: when orders are delivered.
// @tag.name					Seller: Settings
// @tag.description			Shop settings.
// @tag.name					Webhooks
// @tag.description			Called by payment gateways, WhatsApp (Meta) and Telegram, never by the apps.
//
// @securityDefinitions.apikey	BearerAuth
// @in							header
// @name						Authorization
// @description				"Bearer <id_token>" from sign_in
package main

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"os/signal"
	"runtime/debug"
	"strings"
	"syscall"
	"time"

	"github.com/go-co-op/gocron/v2"
	"github.com/google/uuid"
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
						ctx := work
						scheduler, err := gocron.NewScheduler(
							gocron.WithStopTimeout(shutdownTimeout),
							gocron.WithGlobalJobOptions(
								// a run is skipped while the job's previous one still runs
								gocron.WithSingletonMode(gocron.LimitModeReschedule),
								// a panic ends its run only; gocron recovers it only with this listener
								gocron.WithEventListeners(gocron.AfterJobRunsWithPanic(func(_ uuid.UUID, _ string, recoverData any) {
									helper.Log(ctx, slog.LevelError, helper.Sprintf("cron: panic: %v\n%s", recoverData, debug.Stack()), ctxt, "ErrPanic")
								})),
							),
						)
						if err != nil {
							helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrNewScheduler")
							return err
						}
						var job gocron.Job
						// the quick every-minute jobs, one after another: one database connection at a time instead of a
						// burst at every minute (the embedding, which waits for the model, runs on its own below)
						if job, err = scheduler.NewJob(gocron.CronJob("* * * * *", false), gocron.NewTask(func() {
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
						})); err != nil {
							helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrNewJob")
							return err
						}
						helper.Log(ctx, slog.LevelInfo, helper.Sprintf("cron: job added with ID %s", job.ID()), ctxt, "")
						// shopping points, for every period whose last day is over: daily, just after midnight
						if job, err = scheduler.NewJob(gocron.CronJob("5 0 * * *", false), gocron.NewTask(func() {
							if err := service.TransactionService.AccumulatePointEarnings(ctx); err != nil {
								helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrAccumulatePointEarnings")
							}
						})); err != nil {
							helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrNewJob")
							return err
						}
						helper.Log(ctx, slog.LevelInfo, helper.Sprintf("cron: job added with ID %s", job.ID()), ctxt, "")
						// what deleted accounts keep ends once it may (number hash, then messages, then order details)
						if job, err = scheduler.NewJob(gocron.CronJob("35 1 * * *", false), gocron.NewTask(func() {
							if _, err := service.AccountDeletionService.CleanUpDeletedAccounts(ctx); err != nil {
								helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCleanUpDeletedAccounts")
							}
						})); err != nil {
							helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrNewJob")
							return err
						}
						helper.Log(ctx, slog.LevelInfo, helper.Sprintf("cron: job added with ID %s", job.ID()), ctxt, "")
						// products whose text changed are embedded, then the similar products refreshed
						// only the embedding source of similar products (SIMILAR_PRODUCTS_SOURCE) needs embeddings
						if service.SimilarProductsSource == models.SimilarProductsSourceEmbedding {
							if job, err = scheduler.NewJob(gocron.CronJob("* * * * *", false), gocron.NewTask(func() {
								if _, err := service.ProductEmbeddingService.EmbedProducts(ctx); err != nil {
									helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrEmbedProducts")
								}
							})); err != nil {
								helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrNewJob")
								return err
							}
							helper.Log(ctx, slog.LevelInfo, helper.Sprintf("cron: job added with ID %s", job.ID()), ctxt, "")
						}
						// the seller dashboard's statistics: today's and yesterday's, every few minutes
						if job, err = scheduler.NewJob(gocron.CronJob(helper.Sprintf("*/%d * * * *", models.StatisticRefreshMinutes), false), gocron.NewTask(func() {
							if err := service.StatisticService.RefreshStatistics(ctx); err != nil {
								helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrRefreshStatistics")
							}
						})); err != nil {
							helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrNewJob")
							return err
						}
						helper.Log(ctx, slog.LevelInfo, helper.Sprintf("cron: job added with ID %s", job.ID()), ctxt, "")
						// product popularity: the orders of the last 30 days, after the day's completions
						if job, err = scheduler.NewJob(gocron.CronJob("20 0 * * *", false), gocron.NewTask(func() {
							if _, err := service.ProductService.RefreshPopularity(ctx); err != nil {
								helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrRefreshPopularity")
							}
						})); err != nil {
							helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrNewJob")
							return err
						}
						helper.Log(ctx, slog.LevelInfo, helper.Sprintf("cron: job added with ID %s", job.ID()), ctxt, "")
						// "Sering dibeli bersamaan": the pairs of the last 180 days of orders, after the popularity
						if job, err = scheduler.NewJob(gocron.CronJob("25 0 * * *", false), gocron.NewTask(func() {
							if _, err := service.ProductService.RefreshProductPairs(ctx); err != nil {
								helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrRefreshProductPairs")
							}
						})); err != nil {
							helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrNewJob")
							return err
						}
						helper.Log(ctx, slog.LevelInfo, helper.Sprintf("cron: job added with ID %s", job.ID()), ctxt, "")
						// product views and searches not repeated for a year go (models.ProductViewRetentionMonths,
						// models.SearchHistoryRetentionMonths)
						if job, err = scheduler.NewJob(gocron.CronJob("45 1 * * *", false), gocron.NewTask(func() {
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
						})); err != nil {
							helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrNewJob")
							return err
						}
						helper.Log(ctx, slog.LevelInfo, helper.Sprintf("cron: job added with ID %s", job.ID()), ctxt, "")
						// products (de)activated or back in the catalog enter the similar products of the others
						// only the embedding source of similar products (SIMILAR_PRODUCTS_SOURCE) needs embeddings
						if service.SimilarProductsSource == models.SimilarProductsSourceEmbedding {
							if job, err = scheduler.NewJob(gocron.CronJob("15 2 * * *", false), gocron.NewTask(func() {
								if err := service.ProductEmbeddingService.RefreshSimilarities(ctx); err != nil {
									helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrRefreshSimilarities")
								}
							})); err != nil {
								helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrNewJob")
								return err
							}
							helper.Log(ctx, slog.LevelInfo, helper.Sprintf("cron: job added with ID %s", job.ID()), ctxt, "")
						}
						// the PostgreSQL job queue: failed jobs go after a week
						if service.JobQueueDriver == models.JobQueueDriverPostgres {
							if job, err = scheduler.NewJob(gocron.CronJob("50 1 * * *", false), gocron.NewTask(func() {
								if _, err := service.JobQueueService.CleanUpFailedJobs(ctx); err != nil {
									helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCleanUpFailedJobs")
								}
							})); err != nil {
								helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrNewJob")
								return err
							}
							helper.Log(ctx, slog.LevelInfo, helper.Sprintf("cron: job added with ID %s", job.ID()), ctxt, "")
						}
						scheduler.Start()
						helper.Log(ctx, slog.LevelInfo, "cron: scheduled tasks running!...", ctxt, "")
						<-stop.Done()
						// no new runs; the ones running finish
						if err = scheduler.Shutdown(); err != nil {
							helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrShutdown")
						} else {
							helper.Log(ctx, slog.LevelInfo, "cron: stopped", ctxt, "")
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
