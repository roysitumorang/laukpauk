package migrations

import (
	"context"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/roysitumorang/laukpauk/helper"
)

func init() {
	Migrations = append(Migrations, Migration{
		Version:     1793799236307355285,
		Description: "create transaction counters",
		Up: func(ctx context.Context, tx pgx.Tx) (err error) {
			ctxt := "Migration-Up"
			// transaction_counters
			if _, err = tx.Exec(
				ctx,
				`CREATE TABLE transaction_counters (
					id UUID NOT NULL PRIMARY KEY DEFAULT uuidv7()
					, transaction_window text NOT NULL COLLATE "case_insensitive"
					, hits bigint NOT NULL CHECK (hits >= 0)
					, created_at bigint NOT NULL
					, updated_at bigint NOT NULL
					, CONSTRAINT transaction_counters_unique_transaction_window UNIQUE (transaction_window)
				);`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
			}
			return
		},
		Down: func(ctx context.Context, tx pgx.Tx) (err error) {
			ctxt := "Migration-Down"
			if _, err = tx.Exec(
				ctx,
				"DROP TABLE transaction_counters",
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
			}
			return
		},
	})
}
