package services

import (
	"context"
	"fmt"
	"log/slog"
	"time"
	"uuid"

	"github.com/roysitumorang/laukpauk/helper"
	"github.com/roysitumorang/laukpauk/models"
	"github.com/roysitumorang/laukpauk/repositories"
)

// Publisher queues topic payloads for the consumer: the Kafka client or the PostgreSQL job queue, by env
// JOB_QUEUE_DRIVER
type Publisher interface {
	Publish(ctx context.Context, request ...models.TopicPayload) error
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
		// RecoverStuckJobs makes the jobs claimed longer than models.JobLockTimeout ago due again
		RecoverStuckJobs(ctx context.Context) (int64, error)
		// CleanUpFailedJobs deletes the jobs failed more than models.JobFailedRetentionDays days ago
		CleanUpFailedJobs(ctx context.Context) (int64, error)
	}

	jobQueueService struct {
		jobRepository repositories.JobRepository
		// a publish in this process wakes its worker before the next poll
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

func (q *jobQueueService) Publish(ctx context.Context, request ...models.TopicPayload) error {
	ctxt := "JobQueueService-Publish"
	if len(request) == 0 {
		return nil
	}
	if err := q.jobRepository.InsertJobs(ctx, models.NanoTime{Time: time.Now()}, request...); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrInsertJobs")
		return err
	}
	select {
	case q.wake <- struct{}{}:
	default:
	}
	return nil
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
				helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrClaimJobs")
				break
			}
			for i, job := range jobs {
				if stop.Err() != nil {
					// stopping: the jobs not started go back, due at once for the next worker
					q.release(ctx, jobs[i:])
					return nil
				}
				q.run(ctx, job, handle)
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
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrReleaseJobs")
	}
}

// run handles one claimed job and records its outcome; a panic counts as a failure
func (q *jobQueueService) run(
	ctx context.Context,
	job *models.Job,
	handle func(ctx context.Context, payload models.TopicPayload) error,
) {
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
		if err = q.jobRepository.DeleteJob(ctx, job.ID); err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrDeleteJob")
		}
		helper.Log(ctx, slog.LevelInfo, helper.Sprintf("consumed job %s on topic %s (%s %s) in %s", job.ID, job.Topic, job.Event, job.RecordID, time.Since(start)), ctxt, "")
	case job.Attempts >= models.JobMaxAttempts:
		helper.Log(ctx, slog.LevelError, helper.Sprintf("job %s on topic %s (%s %s) failed for good after %d attempts: %s", job.ID, job.Topic, job.Event, job.RecordID, job.Attempts, err), ctxt, "ErrHandle")
		if err := q.jobRepository.FailJob(ctx, job.ID, now, err.Error()); err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFailJob")
		}
	default:
		helper.Log(ctx, slog.LevelError, helper.Sprintf("job %s on topic %s (%s %s) attempt %d failed: %s", job.ID, job.Topic, job.Event, job.RecordID, job.Attempts, err), ctxt, "ErrHandle")
		runAt := models.NanoTime{Time: now.Add(models.JobRetryDelay(job.Attempts))}
		if err := q.jobRepository.RetryJob(ctx, job.ID, runAt, err.Error()); err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrRetryJob")
		}
	}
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
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrUnlockStuckJobs")
		return 0, err
	}
	if n > 0 {
		helper.Log(ctx, slog.LevelInfo, helper.Sprintf("%d stuck jobs due again", n), ctxt, "")
	}
	return n, nil
}

func (q *jobQueueService) CleanUpFailedJobs(ctx context.Context) (int64, error) {
	ctxt := "JobQueueService-CleanUpFailedJobs"
	n, err := q.jobRepository.DeleteFailedJobsBefore(
		ctx,
		models.NanoTime{Time: time.Now().AddDate(0, 0, -models.JobFailedRetentionDays)},
	)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrDeleteFailedJobsBefore")
		return 0, err
	}
	return n, nil
}
