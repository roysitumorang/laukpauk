package migrations

import (
	"context"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/roysitumorang/laukpauk/helper"
)

func init() {
	Migrations = append(Migrations, Migration{
		Version:     1797171816342534578,
		Description: "create jobs",
		Up: func(ctx context.Context, tx pgx.Tx) (err error) {
			ctxt := "Migration-Up"
			for _, query := range []string{
				// the job queue when env JOB_QUEUE_DRIVER is postgres: a topic payload to consume at run_at. A worker
				// claims a job by setting locked_at; it deletes the job once done, or sets it to run again later, or
				// after models.JobMaxAttempts sets failed_at (kept models.JobFailedRetentionDays days).
				`CREATE TABLE jobs (
					id UUID NOT NULL PRIMARY KEY DEFAULT uuidv7()
					, topic text COLLATE "C" NOT NULL
					, event text COLLATE "C" NOT NULL
					, record_id UUID NOT NULL
					, attempts integer NOT NULL DEFAULT 0
					, run_at bigint NOT NULL
					, locked_at bigint
					, failed_at bigint
					, last_error text
					, created_at bigint NOT NULL
				)`,
				// due jobs, in order
				"CREATE INDEX jobs_run_at_idx ON jobs (run_at) WHERE locked_at IS NULL AND failed_at IS NULL",
				"CREATE INDEX jobs_locked_at_idx ON jobs (locked_at) WHERE locked_at IS NOT NULL",
				"CREATE INDEX jobs_failed_at_idx ON jobs (failed_at) WHERE failed_at IS NOT NULL",
			} {
				if _, err = tx.Exec(ctx, query); err != nil {
					helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
					return
				}
			}
			return
		},
		Down: func(ctx context.Context, tx pgx.Tx) (err error) {
			ctxt := "Migration-Down"
			if _, err = tx.Exec(ctx, "DROP TABLE jobs"); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
			}
			return
		},
	})
}
