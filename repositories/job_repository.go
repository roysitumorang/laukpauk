package repositories

import (
	"context"
	"errors"
	"log/slog"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/roysitumorang/laukpauk/helper"
	"github.com/roysitumorang/laukpauk/models"
)

type JobRepository interface {
	// InsertJobs queues the payloads to run at runAt, once tx commits; without tx, at once
	InsertJobs(
		ctx context.Context,
		tx pgx.Tx,
		runAt models.NanoTime,
		payloads ...models.TopicPayload,
	) error
	// ClaimJobs locks up to limit jobs due at now, earliest first, and counts the attempt; jobs another worker
	// holds are skipped
	ClaimJobs(
		ctx context.Context,
		limit int,
		now models.NanoTime,
	) ([]*models.Job, error)
	// PublishJobs hands up to limit jobs due at now, earliest first, to publish and deletes them once it succeeds. They
	// stay locked meanwhile: other servers skip them. When it fails, or the server stops, they stay.
	PublishJobs(
		ctx context.Context,
		limit int,
		now models.NanoTime,
		publish func(jobs []*models.Job) error,
	) (int, error)
	DeleteJob(
		ctx context.Context,
		jobID uuid.UUID,
	) error
	// ReleaseJobs unlocks claimed jobs that didn't run (the worker is stopping), giving back their attempt
	ReleaseJobs(
		ctx context.Context,
		jobIDs ...uuid.UUID,
	) error
	// RetryJob unlocks the job to run again at runAt
	RetryJob(
		ctx context.Context,
		jobID uuid.UUID,
		runAt models.NanoTime,
		lastError string,
	) error
	// FailJob keeps the job as failed: it doesn't run again
	FailJob(
		ctx context.Context,
		jobID uuid.UUID,
		failedAt models.NanoTime,
		lastError string,
	) error
	// UnlockStuckJobs makes the jobs locked before lockedBefore due again (their worker stopped), or failed when
	// they used up maxAttempts
	UnlockStuckJobs(
		ctx context.Context,
		lockedBefore,
		now models.NanoTime,
		maxAttempts int,
	) (int64, error)
	// DeleteFailedJobsBefore deletes the jobs failed before failedAt
	DeleteFailedJobsBefore(
		ctx context.Context,
		failedAt models.NanoTime,
	) (int64, error)
}

type jobRepository struct {
	dbWrite *pgxpool.Pool
}

func NewJobRepository(
	dbWrite *pgxpool.Pool,
) JobRepository {
	return &jobRepository{
		dbWrite: dbWrite,
	}
}

func (q *jobRepository) InsertJobs(
	ctx context.Context,
	tx pgx.Tx,
	runAt models.NanoTime,
	payloads ...models.TopicPayload,
) error {
	ctxt := "JobRepository-InsertJobs"
	if len(payloads) == 0 {
		return nil
	}
	topics := make([]string, len(payloads))
	events := make([]string, len(payloads))
	recordIDs := make([]uuid.UUID, len(payloads))
	attempts := make([]int, len(payloads))
	lastErrors := make([]string, len(payloads))
	for i, payload := range payloads {
		topics[i] = payload.Topic.String()
		events[i] = string(payload.Event)
		recordIDs[i] = payload.ID
		attempts[i] = payload.Attempts
		lastErrors[i] = payload.Error
	}
	exec := q.dbWrite.Exec
	if tx != nil {
		exec = tx.Exec
	}
	if _, err := exec(
		ctx,
		`INSERT INTO jobs (topic, event, record_id, attempts, last_error, run_at, created_at)
		SELECT topic, event, record_id, attempts, NULLIF(last_error, ''), $6, $6
		FROM UNNEST($1::text[], $2::text[], $3::uuid[], $4::integer[], $5::text[]) AS t (topic, event, record_id, attempts, last_error)`,
		topics,
		events,
		recordIDs,
		attempts,
		lastErrors,
		runAt,
	); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
		return helper.Unexpected(err)
	}
	return nil
}

func (q *jobRepository) ClaimJobs(
	ctx context.Context,
	limit int,
	now models.NanoTime,
) ([]*models.Job, error) {
	ctxt := "JobRepository-ClaimJobs"
	tx, err := q.dbWrite.Begin(ctx)
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrBegin")
		return nil, helper.Unexpected(err)
	}
	defer func(ctx context.Context) {
		if err := tx.Rollback(ctx); err != nil && !errors.Is(err, pgx.ErrTxClosed) {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrRollback")
		}
	}(ctx)
	jobs, err := q.lockDueJobs(ctx, tx, limit, now)
	if err != nil {
		return nil, err
	}
	if len(jobs) == 0 {
		return nil, nil
	}
	jobIDs := make([]uuid.UUID, len(jobs))
	for i, job := range jobs {
		job.Attempts++
		jobIDs[i] = job.ID
	}
	if _, err = tx.Exec(
		ctx,
		"UPDATE jobs SET locked_at = $1, attempts = attempts + 1 WHERE id = ANY($2)",
		now,
		jobIDs,
	); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
		return nil, helper.Unexpected(err)
	}
	if err = tx.Commit(ctx); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrCommit")
		return nil, helper.Unexpected(err)
	}
	return jobs, nil
}

// lockDueJobs locks up to limit jobs due at now for tx, earliest first; jobs another worker holds are skipped
func (q *jobRepository) lockDueJobs(
	ctx context.Context,
	tx pgx.Tx,
	limit int,
	now models.NanoTime,
) ([]*models.Job, error) {
	ctxt := "JobRepository-lockDueJobs"
	rows, err := tx.Query(
		ctx,
		`SELECT
			id
			, topic
			, event
			, record_id
			, attempts
			, last_error
		FROM jobs
		WHERE locked_at IS NULL
			AND failed_at IS NULL
			AND run_at <= $1
		ORDER BY run_at, id
		LIMIT $2
		FOR UPDATE SKIP LOCKED`,
		now,
		limit,
	)
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrQuery")
		return nil, helper.Unexpected(err)
	}
	// reads every row and closes them before the UPDATE: the transaction's connection can't send a query while the rows
	// are open
	jobs, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[models.Job])
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrCollectRows")
		return nil, helper.Unexpected(err)
	}
	return jobs, nil
}

func (q *jobRepository) PublishJobs(
	ctx context.Context,
	limit int,
	now models.NanoTime,
	publish func(jobs []*models.Job) error,
) (int, error) {
	ctxt := "JobRepository-PublishJobs"
	tx, err := q.dbWrite.Begin(ctx)
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrBegin")
		return 0, helper.Unexpected(err)
	}
	defer func(ctx context.Context) {
		if err := tx.Rollback(ctx); err != nil && !errors.Is(err, pgx.ErrTxClosed) {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrRollback")
		}
	}(context.WithoutCancel(ctx))
	jobs, err := q.lockDueJobs(ctx, tx, limit, now)
	if err != nil || len(jobs) == 0 {
		return 0, err
	}
	if err = publish(jobs); err != nil {
		return 0, err
	}
	jobIDs := make([]uuid.UUID, len(jobs))
	for i, job := range jobs {
		jobIDs[i] = job.ID
	}
	if _, err = tx.Exec(ctx, "DELETE FROM jobs WHERE id = ANY($1)", jobIDs); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
		return 0, helper.Unexpected(err)
	}
	if err = tx.Commit(ctx); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrCommit")
		return 0, helper.Unexpected(err)
	}
	return len(jobs), nil
}

func (q *jobRepository) ReleaseJobs(
	ctx context.Context,
	jobIDs ...uuid.UUID,
) error {
	ctxt := "JobRepository-ReleaseJobs"
	if len(jobIDs) == 0 {
		return nil
	}
	if _, err := q.dbWrite.Exec(
		ctx,
		"UPDATE jobs SET locked_at = NULL, attempts = GREATEST(attempts - 1, 0) WHERE locked_at IS NOT NULL AND id = ANY($1)",
		jobIDs,
	); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
		return helper.Unexpected(err)
	}
	return nil
}

func (q *jobRepository) DeleteJob(
	ctx context.Context,
	jobID uuid.UUID,
) error {
	ctxt := "JobRepository-DeleteJob"
	if _, err := q.dbWrite.Exec(ctx, "DELETE FROM jobs WHERE id = $1", jobID); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
		return helper.Unexpected(err)
	}
	return nil
}

func (q *jobRepository) RetryJob(
	ctx context.Context,
	jobID uuid.UUID,
	runAt models.NanoTime,
	lastError string,
) error {
	ctxt := "JobRepository-RetryJob"
	if _, err := q.dbWrite.Exec(
		ctx,
		"UPDATE jobs SET locked_at = NULL, run_at = $2, last_error = $3 WHERE id = $1",
		jobID,
		runAt,
		lastError,
	); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
		return helper.Unexpected(err)
	}
	return nil
}

func (q *jobRepository) FailJob(
	ctx context.Context,
	jobID uuid.UUID,
	failedAt models.NanoTime,
	lastError string,
) error {
	ctxt := "JobRepository-FailJob"
	if _, err := q.dbWrite.Exec(
		ctx,
		"UPDATE jobs SET locked_at = NULL, failed_at = $2, last_error = $3 WHERE id = $1",
		jobID,
		failedAt,
		lastError,
	); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
		return helper.Unexpected(err)
	}
	return nil
}

func (q *jobRepository) UnlockStuckJobs(
	ctx context.Context,
	lockedBefore,
	now models.NanoTime,
	maxAttempts int,
) (int64, error) {
	ctxt := "JobRepository-UnlockStuckJobs"
	result, err := q.dbWrite.Exec(
		ctx,
		`UPDATE jobs SET
			locked_at = NULL
			, run_at = $2::bigint
			, failed_at = CASE WHEN attempts >= $3 THEN $2::bigint END
			, last_error = 'lock timed out'
		WHERE locked_at < $1`,
		lockedBefore,
		now,
		maxAttempts,
	)
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
		return 0, helper.Unexpected(err)
	}
	return result.RowsAffected(), nil
}

func (q *jobRepository) DeleteFailedJobsBefore(
	ctx context.Context,
	failedAt models.NanoTime,
) (int64, error) {
	ctxt := "JobRepository-DeleteFailedJobsBefore"
	result, err := q.dbWrite.Exec(ctx, "DELETE FROM jobs WHERE failed_at < $1", failedAt)
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
		return 0, helper.Unexpected(err)
	}
	return result.RowsAffected(), nil
}
