// Package cron runs the scheduled jobs of the server.
package cron

import (
	"context"
	"log/slog"
	"runtime/debug"
	"time"

	"github.com/go-co-op/gocron/v2"
	"github.com/google/uuid"
	"github.com/roysitumorang/laukpauk/helper"
	"github.com/roysitumorang/laukpauk/models"
	"github.com/roysitumorang/laukpauk/router"
)

// Run runs the scheduled jobs until stop is done, then waits up to shutdownTimeout for the ones that run. The jobs
// get ctx, which a stop doesn't cancel: a job isn't cut halfway.
func Run(stop, ctx context.Context, service *router.Service, shutdownTimeout time.Duration) error {
	ctxt := "Cron-Run"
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
			helper.LogError(ctx, err, ctxt, "ErrAutoCompleteTransactions")
		}
		if err := service.TransactionService.AutoCancelOverdueTransactions(ctx); err != nil {
			helper.LogError(ctx, err, ctxt, "ErrAutoCancelOverdueTransactions")
		}
		if err := service.DeliveryPlanService.AutoUpdateDate(ctx); err != nil {
			helper.LogError(ctx, err, ctxt, "ErrAutoUpdateDate")
		}
		// the PostgreSQL job queue: jobs whose worker stopped run again
		if service.JobQueueDriver == models.JobQueueDriverPostgres {
			if _, err := service.JobQueueService.RecoverStuckJobs(ctx); err != nil {
				helper.LogError(ctx, err, ctxt, "ErrRecoverStuckJobs")
			}
		}
		if _, err := service.JsonWebTokenService.AutoDeleteExpiredJsonWebTokens(ctx); err != nil {
			helper.LogError(ctx, err, ctxt, "ErrAutoDeleteExpiredJsonWebTokens")
		}
	})); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrNewJob")
		return err
	}
	helper.Log(ctx, slog.LevelInfo, helper.Sprintf("cron: job added with ID %s", job.ID()), ctxt, "")
	// shopping points, for every period whose last day is over: daily, just after midnight
	if job, err = scheduler.NewJob(gocron.CronJob("5 0 * * *", false), gocron.NewTask(func() {
		if err := service.TransactionService.AccumulatePointEarnings(ctx); err != nil {
			helper.LogError(ctx, err, ctxt, "ErrAccumulatePointEarnings")
		}
	})); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrNewJob")
		return err
	}
	helper.Log(ctx, slog.LevelInfo, helper.Sprintf("cron: job added with ID %s", job.ID()), ctxt, "")
	// what deleted accounts keep ends once it may (number hash, then messages, then order details)
	if job, err = scheduler.NewJob(gocron.CronJob("35 1 * * *", false), gocron.NewTask(func() {
		if _, err := service.AccountDeletionService.CleanUpDeletedAccounts(ctx); err != nil {
			helper.LogError(ctx, err, ctxt, "ErrCleanUpDeletedAccounts")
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
				helper.LogError(ctx, err, ctxt, "ErrEmbedProducts")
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
			helper.LogError(ctx, err, ctxt, "ErrRefreshStatistics")
		}
	})); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrNewJob")
		return err
	}
	helper.Log(ctx, slog.LevelInfo, helper.Sprintf("cron: job added with ID %s", job.ID()), ctxt, "")
	// product popularity: the orders of the last 30 days, after the day's completions
	if job, err = scheduler.NewJob(gocron.CronJob("20 0 * * *", false), gocron.NewTask(func() {
		if _, err := service.ProductService.RefreshPopularity(ctx); err != nil {
			helper.LogError(ctx, err, ctxt, "ErrRefreshPopularity")
		}
	})); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrNewJob")
		return err
	}
	helper.Log(ctx, slog.LevelInfo, helper.Sprintf("cron: job added with ID %s", job.ID()), ctxt, "")
	// "Sering dibeli bersamaan": the pairs of the last 180 days of orders, after the popularity
	if job, err = scheduler.NewJob(gocron.CronJob("25 0 * * *", false), gocron.NewTask(func() {
		if _, err := service.ProductService.RefreshProductPairs(ctx); err != nil {
			helper.LogError(ctx, err, ctxt, "ErrRefreshProductPairs")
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
			helper.LogError(ctx, err, ctxt, "ErrCleanUpProductViews")
		}
		if _, err := service.SearchService.CleanUpSearchHistories(ctx); err != nil {
			helper.LogError(ctx, err, ctxt, "ErrCleanUpSearchHistories")
		}
		// and searches that found nothing, not repeated for 90 days (models.SearchMissRetentionDays)
		if _, err := service.SearchService.CleanUpSearchMisses(ctx); err != nil {
			helper.LogError(ctx, err, ctxt, "ErrCleanUpSearchMisses")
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
				helper.LogError(ctx, err, ctxt, "ErrRefreshSimilarities")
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
				helper.LogError(ctx, err, ctxt, "ErrCleanUpFailedJobs")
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
}
