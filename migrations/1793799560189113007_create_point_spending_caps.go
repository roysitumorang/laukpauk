package migrations

import (
	"context"
	"log/slog"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/roysitumorang/laukpauk/helper"
	"github.com/roysitumorang/laukpauk/models"
)

func init() {
	Migrations = append(Migrations, Migration{
		Version:     1793799560189113007,
		Description: "create point spending caps",
		Up: func(ctx context.Context, tx pgx.Tx) (err error) {
			ctxt := "Migration-Up"
			// point_spending_caps
			if _, err = tx.Exec(
				ctx,
				`CREATE TABLE point_spending_caps (
					id UUID NOT NULL PRIMARY KEY DEFAULT uuidv7()
					, record_status smallint NOT NULL
					, shopping_cost int8range NOT NULL
					, max_spendable_points bigint NOT NULL
					, created_by UUID NOT NULL REFERENCES users (id) ON UPDATE CASCADE ON DELETE RESTRICT
					, created_at bigint NOT NULL
					, updated_by UUID NOT NULL REFERENCES users (id) ON UPDATE CASCADE ON DELETE RESTRICT
					, updated_at bigint NOT NULL
					, deleted_by UUID REFERENCES users (id) ON UPDATE CASCADE ON DELETE RESTRICT
					, deleted_at bigint
					, deletion_reason text
					, CONSTRAINT point_spending_caps_no_overlapping_shopping_cost EXCLUDE USING gist (
						shopping_cost WITH &&
					)
				);`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
				return
			}
			if _, err = tx.Exec(
				ctx,
				`CREATE INDEX point_spending_caps_record_status_idx ON point_spending_caps (record_status);`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
				return
			}
			if _, err = tx.Exec(
				ctx,
				`CREATE INDEX point_spending_caps_shopping_cost_idx ON point_spending_caps (shopping_cost);`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
				return
			}
			if _, err = tx.Exec(
				ctx,
				`CREATE INDEX point_spending_caps_created_by_idx ON point_spending_caps (created_by);`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
				return
			}
			if _, err = tx.Exec(
				ctx,
				`CREATE INDEX point_spending_caps_updated_by_idx ON point_spending_caps (updated_by);`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
				return
			}
			if _, err = tx.Exec(
				ctx,
				`CREATE INDEX point_spending_caps_deleted_by_idx ON point_spending_caps (deleted_by);`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
				return
			}
			var sellerID uuid.UUID
			if err = tx.QueryRow(
				ctx,
				`SELECT id
				FROM users
				WHERE username = $1`,
				"bigben",
			).Scan(&sellerID); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
				return
			}
			now := time.Now().UnixNano()
			pointSpendingCaps := [][]any{
				{
					models.RecordStatusActive,
					60_000,
					149_999,
					5_000,
					sellerID,
					now,
					sellerID,
					now,
				}, {
					models.RecordStatusActive,
					150_000,
					249_999,
					7_500,
					sellerID,
					now,
					sellerID,
					now,
				}, {
					models.RecordStatusActive,
					250_000,
					399_999,
					10_000,
					sellerID,
					now,
					sellerID,
					now,
				}, {
					models.RecordStatusActive,
					400_000,
					99_999_999,
					15_000,
					sellerID,
					now,
					sellerID,
					now,
				},
			}
			for i := range pointSpendingCaps {
				if _, err = tx.Exec(
					ctx,
					`INSERT INTO point_spending_caps (
						record_status
						, shopping_cost
						, max_spendable_points
						, created_by
						, created_at
						, updated_by
						, updated_at
					) VALUES ($1, int8range($2, $3, '[]'), $4, $5, $6, $7, $8);`,
					pointSpendingCaps[i]...,
				); err != nil {
					helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
					return
				}
			}
			return
		},
		Down: func(ctx context.Context, tx pgx.Tx) (err error) {
			ctxt := "Migration-Down"
			if _, err = tx.Exec(
				ctx,
				"DROP TABLE point_spending_caps",
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
			}
			return
		},
	})
}
