package migrations

import (
	"context"
	"database/sql"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/roysitumorang/laukpauk/helper"
	"github.com/roysitumorang/laukpauk/models"
)

func init() {
	Migrations[1793799281976984004] = Migration{
		Version: 1793799281976984004,
		Up: func(ctx context.Context, tx *sql.Tx) (err error) {
			ctxt := "Migration-Up"
			// point_earning_caps
			if _, err = tx.ExecContext(
				ctx,
				`CREATE TABLE point_earning_caps (
					id UUID NOT NULL PRIMARY KEY DEFAULT (UUID_v7())
					, record_status smallint UNSIGNED NOT NULL
					, shopping_cost_min BIGINT UNSIGNED NOT NULL
					, shopping_cost_max BIGINT UNSIGNED NOT NULL
					, earned_points bigint UNSIGNED NOT NULL
					, created_by UUID NOT NULL
					, created_at BIGINT UNSIGNED NOT NULL
					, updated_by UUID NOT NULL
					, updated_at BIGINT UNSIGNED NOT NULL
					, deleted_by UUID
					, deleted_at BIGINT UNSIGNED
					, deletion_reason TEXT
					, CONSTRAINT point_earning_caps_created_by_fkey FOREIGN KEY (created_by) REFERENCES users (id) ON UPDATE CASCADE ON DELETE RESTRICT
					, CONSTRAINT point_earning_caps_updated_by_fkey FOREIGN KEY (updated_by) REFERENCES users (id) ON UPDATE CASCADE ON DELETE RESTRICT
					, CONSTRAINT point_earning_caps_deleted_by_fkey FOREIGN KEY (deleted_by) REFERENCES users (id) ON UPDATE CASCADE ON DELETE RESTRICT
				) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_as_ci;`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExecContext")
				return
			}
			if _, err = tx.ExecContext(
				ctx,
				`CREATE INDEX point_earning_caps_shopping_cost_idx ON point_earning_caps (shopping_cost_min, shopping_cost_max);`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExecContext")
				return
			}
			if _, err = tx.ExecContext(
				ctx,
				`CREATE INDEX point_earning_caps_created_by_idx ON point_earning_caps (created_by);`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExecContext")
				return
			}
			if _, err = tx.ExecContext(
				ctx,
				`CREATE INDEX point_earning_caps_updated_by_idx ON point_earning_caps (updated_by);`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExecContext")
				return
			}
			if _, err = tx.ExecContext(
				ctx,
				`CREATE INDEX point_earning_caps_deleted_by_idx ON point_earning_caps (deleted_by);`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExecContext")
				return
			}
			var sellerID uuid.UUID
			if err = tx.QueryRowContext(
				ctx,
				`SELECT id
				FROM users
				WHERE email = ?`,
				"benni.surbakti@gmail.com",
			).Scan(&sellerID); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
				return
			}
			now := time.Now().UnixNano()
			pointEarningCaps := [][]any{
				{
					models.RecordStatusActive,
					100_000,
					149_999,
					1_500,
					sellerID,
					now,
					sellerID,
					now,
				}, {
					models.RecordStatusActive,
					150_000,
					199_999,
					2_500,
					sellerID,
					now,
					sellerID,
					now,
				}, {
					models.RecordStatusActive,
					200_000,
					299_999,
					3_500,
					sellerID,
					now,
					sellerID,
					now,
				}, {
					models.RecordStatusActive,
					300_000,
					399_999,
					5_000,
					sellerID,
					now,
					sellerID,
					now,
				}, {
					models.RecordStatusActive,
					400_000,
					499_999,
					7_000,
					sellerID,
					now,
					sellerID,
					now,
				}, {
					models.RecordStatusActive,
					500_000,
					649_999,
					10_000,
					sellerID,
					now,
					sellerID,
					now,
				}, {
					models.RecordStatusActive,
					650_000,
					799_999,
					13_000,
					sellerID,
					now,
					sellerID,
					now,
				}, {
					models.RecordStatusActive,
					800_000,
					999_999,
					17_000,
					sellerID,
					now,
					sellerID,
					now,
				}, {
					models.RecordStatusActive,
					1_000_000,
					100_000_000,
					22_000,
					sellerID,
					now,
					sellerID,
					now,
				},
			}
			for i := range pointEarningCaps {
				if _, err = tx.ExecContext(
					ctx,
					`INSERT INTO point_earning_caps (
						record_status
						, shopping_cost_min
						, shopping_cost_max
						, earned_points
						, created_by
						, created_at
						, updated_by
						, updated_at
					) VALUES (?, ?, ?, ?, ?, ?, ?, ?);`,
					pointEarningCaps[i]...,
				); err != nil {
					helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExecContext")
					return
				}
			}
			return
		},
		Down: func(ctx context.Context, tx *sql.Tx) (err error) {
			ctxt := "Migration-Down"
			if _, err = tx.ExecContext(
				ctx,
				"DROP TABLE point_earning_caps",
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExecContext")
			}
			return
		},
	}
}
