package services

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/roysitumorang/laukpauk/helper"
	"github.com/roysitumorang/laukpauk/models"
	"github.com/roysitumorang/laukpauk/repositories"
)

// Publisher queues topic payloads for the consumers
type Publisher interface {
	// Publish stores the payloads in the jobs table within tx, the transaction of the change they are about: both are
	// kept or neither is. It doesn't wait for Kafka, nor need it.
	Publish(ctx context.Context, tx pgx.Tx, request ...models.TopicPayload) error
	// Wake has the published jobs taken at once instead of at the next poll. Call it after the commit.
	Wake()
}

type (
	JobQueueService interface {
		Publisher
		// Consume runs the due jobs with handle until stop is done: a job is deleted once handle succeeds, runs again
		// later when it fails, and is kept as failed after models.JobMaxAttempts. Jobs run on work, which a stop
		// doesn't cancel: the job running finishes, the claimed ones not started yet are handed back.
		Consume(
			stop,
			work context.Context,
			handle func(ctx context.Context, payload models.TopicPayload) error,
		) error
		// Relay hands the due jobs that the brokers don't have to publish (the Kafka driver) until stop is done: new jobs
		// at once, the ones left from a time without brokers when they are back, earliest first, and the ones the brokers
		// lost models.JobRepublishAfter after they were due. A job published twice runs once: see RunJob. It returns
		// models.ErrKafkaTopicsGone when it can't go on with this connection.
		Relay(
			stop context.Context,
			publish func(ctx context.Context, jobs []*models.Job) error,
		) error
		// RunJob runs a job that Kafka handed out with handle and records its outcome, as Consume does. A job that is done
		// already does nothing. When it fails it returns how many attempts failed so far; 0 when it did not run.
		RunJob(
			ctx context.Context,
			jobID uuid.UUID,
			handle func(ctx context.Context, payload models.TopicPayload) error,
		) (attempts int, err error)
		// RetryPublished records that the brokers have the retry of a job; otherwise Relay publishes it once it is due
		RetryPublished(ctx context.Context, jobID uuid.UUID, attempts int)
		// Defer keeps a failed job that has no row yet (published by an older version): Relay publishes it at runAt
		Defer(ctx context.Context, runAt time.Time, request models.TopicPayload) error
		// RecoverStuckJobs makes the jobs claimed longer than models.JobLockTimeout ago due again
		RecoverStuckJobs(ctx context.Context) (int64, error)
		// CleanUpFailedJobs deletes the jobs failed more than models.JobFailedRetentionDays days ago
		CleanUpFailedJobs(ctx context.Context) (int64, error)
	}

	jobQueueService struct {
		jobRepository repositories.JobRepository
		// a publish in this process wakes Consume or Relay before the next poll
		wake chan struct{}
	}
)

func NewJobQueueService(
	jobRepository repositories.JobRepository,
) JobQueueService {
	return &jobQueueService{
		jobRepository: jobRepository,
		wake:          make(chan struct{}, 1),
	}
}

func (q *jobQueueService) Publish(ctx context.Context, tx pgx.Tx, request ...models.TopicPayload) error {
	return q.jobRepository.InsertJobs(ctx, tx, models.NanoTime{Time: time.Now()}, request...)
}

func (q *jobQueueService) Wake() {
	select {
	case q.wake <- struct{}{}:
	default:
	}
}

func (q *jobQueueService) Defer(ctx context.Context, runAt time.Time, request models.TopicPayload) error {
	return q.jobRepository.InsertJobs(ctx, nil, models.NanoTime{Time: runAt}, request)
}

func (q *jobQueueService) Relay(
	stop context.Context,
	publish func(ctx context.Context, jobs []*models.Job) error,
) error {
	ctxt := "JobQueueService-Relay"
	ctx := stop
	ticker := time.NewTicker(models.JobPollInterval)
	defer ticker.Stop()
	var failingSince time.Time
	for {
		published := models.JobBatchSize
		var err error
		// a full batch means more may be due
		for published == models.JobBatchSize && err == nil && stop.Err() == nil {
			now := time.Now()
			published, err = q.jobRepository.PublishJobs(
				ctx,
				models.JobBatchSize,
				models.NanoTime{Time: now},
				models.NanoTime{Time: now.Add(-models.JobRepublishAfter)},
				func(jobs []*models.Job) error {
					return publish(ctx, jobs)
				},
			)
		}
		if stop.Err() != nil {
			// what was being published stays in the table: the next start does it again
			return nil
		}
		if errors.Is(err, models.ErrKafkaTopicsGone) {
			return err
		}
		if err != nil {
			if failingSince.IsZero() {
				// reported once per outage
				failingSince = time.Now()
				helper.Capture(ctx, slog.LevelError, fmt.Errorf("jobs wait in the database until they can be published: %w", err), ctxt, "ErrPublishJobs")
			}
			select {
			case <-stop.Done():
				return nil
			case <-time.After(models.KafkaRetryInterval):
			}
			continue
		}
		if !failingSince.IsZero() && published > 0 {
			helper.Log(ctx, slog.LevelInfo, helper.Sprintf("publishing jobs again, after %s", time.Since(failingSince).Round(time.Second)), ctxt, "")
			failingSince = time.Time{}
		}
		select {
		case <-stop.Done():
			return nil
		case <-ticker.C:
		case <-q.wake:
		}
	}
}

func (q *jobQueueService) Consume(
	stop,
	work context.Context,
	handle func(ctx context.Context, payload models.TopicPayload) error,
) error {
	ctxt := "JobQueueService-Consume"
	ctx := work
	ticker := time.NewTicker(models.JobPollInterval)
	defer ticker.Stop()
	for {
		// a full batch means more may be due: claim again at once
		for stop.Err() == nil {
			jobs, err := q.jobRepository.ClaimJobs(ctx, models.JobBatchSize, models.NanoTime{Time: time.Now()})
			if err != nil {
				helper.LogError(ctx, err, ctxt, "ErrClaimJobs")
				break
			}
			for i, job := range jobs {
				if stop.Err() != nil {
					// stopping: the jobs not started go back, due at once for the next worker
					q.release(ctx, jobs[i:])
					return nil
				}
				_ = q.run(ctx, job, handle)
			}
			if len(jobs) < models.JobBatchSize {
				break
			}
		}
		select {
		case <-stop.Done():
			return nil
		case <-ticker.C:
		case <-q.wake:
		}
	}
}

// release hands back claimed jobs that didn't start: unlocked, their attempt not counted
func (q *jobQueueService) release(ctx context.Context, jobs []*models.Job) {
	ctxt := "JobQueueService-release"
	jobIDs := make([]uuid.UUID, 0, len(jobs))
	for _, job := range jobs {
		jobIDs = append(jobIDs, job.ID)
	}
	if err := q.jobRepository.ReleaseJobs(ctx, jobIDs...); err != nil {
		// the lock times out after models.JobLockTimeout: they run then
		helper.LogError(ctx, err, ctxt, "ErrReleaseJobs")
	}
}

func (q *jobQueueService) RunJob(
	ctx context.Context,
	jobID uuid.UUID,
	handle func(ctx context.Context, payload models.TopicPayload) error,
) (int, error) {
	job, err := q.jobRepository.ClaimJob(ctx, jobID, models.NanoTime{Time: time.Now()})
	if err != nil || job == nil {
		return 0, err
	}
	return job.Attempts, q.run(ctx, job, handle)
}

func (q *jobQueueService) RetryPublished(ctx context.Context, jobID uuid.UUID, attempts int) {
	ctxt := "JobQueueService-RetryPublished"
	if err := q.jobRepository.MarkRetryPublished(ctx, jobID, attempts, models.NanoTime{Time: time.Now()}); err != nil {
		// Relay publishes it a second time then
		helper.LogError(ctx, err, ctxt, "ErrMarkRetryPublished")
	}
}

// run handles one claimed job and records its outcome; a panic counts as a failure
func (q *jobQueueService) run(
	ctx context.Context,
	job *models.Job,
	handle func(ctx context.Context, payload models.TopicPayload) error,
) error {
	ctxt := "JobQueueService-run"
	start := time.Now()
	err := func() (err error) {
		defer func() {
			if r := recover(); r != nil {
				err = fmt.Errorf("panic: %v", r)
			}
		}()
		return handle(ctx, job.Payload())
	}()
	now := models.NanoTime{Time: time.Now()}
	switch {
	case err == nil:
		if err := q.jobRepository.DeleteJob(ctx, job.ID); err != nil {
			helper.LogError(ctx, err, ctxt, "ErrDeleteJob")
		}
		helper.Log(ctx, slog.LevelInfo, helper.Sprintf("consumed job %s on topic %s (%s %s) in %s", job.ID, job.Topic, job.Event, job.RecordID, time.Since(start)), ctxt, "")
	case job.Attempts >= models.JobMaxAttempts:
		helper.Log(ctx, slog.LevelError, helper.Sprintf("job %s on topic %s (%s %s) failed for good after %d attempts: %s", job.ID, job.Topic, job.Event, job.RecordID, job.Attempts, err), ctxt, "ErrHandle")
		if err := q.jobRepository.FailJob(ctx, job.ID, now, err.Error()); err != nil {
			helper.LogError(ctx, err, ctxt, "ErrFailJob")
		}
	default:
		helper.Log(ctx, slog.LevelError, helper.Sprintf("job %s on topic %s (%s %s) attempt %d failed: %s", job.ID, job.Topic, job.Event, job.RecordID, job.Attempts, err), ctxt, "ErrHandle")
		runAt := models.NanoTime{Time: now.Add(models.JobRetryDelay(job.Attempts))}
		if err := q.jobRepository.RetryJob(ctx, job.ID, runAt, err.Error()); err != nil {
			helper.LogError(ctx, err, ctxt, "ErrRetryJob")
		}
	}
	return err
}

func (q *jobQueueService) RecoverStuckJobs(ctx context.Context) (int64, error) {
	ctxt := "JobQueueService-RecoverStuckJobs"
	now := time.Now()
	n, err := q.jobRepository.UnlockStuckJobs(
		ctx,
		models.NanoTime{Time: now.Add(-models.JobLockTimeout)},
		models.NanoTime{Time: now},
		models.JobMaxAttempts,
	)
	if err != nil {
		return 0, err
	}
	if n > 0 {
		helper.Log(ctx, slog.LevelInfo, helper.Sprintf("%d stuck jobs due again", n), ctxt, "")
	}
	return n, nil
}

func (q *jobQueueService) CleanUpFailedJobs(ctx context.Context) (int64, error) {
	n, err := q.jobRepository.DeleteFailedJobsBefore(
		ctx,
		models.NanoTime{Time: time.Now().AddDate(0, 0, -models.JobFailedRetentionDays)},
	)
	if err != nil {
		return 0, err
	}
	return n, nil
}
