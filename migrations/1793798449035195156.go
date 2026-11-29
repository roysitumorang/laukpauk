package migrations

import (
	"context"
	"database/sql"
	"log/slog"

	"github.com/roysitumorang/laukpauk/helper"
)

func init() {
	Migrations[1793798449035195156] = Migration{
		Version: 1793798449035195156,
		Up: func(ctx context.Context, tx *sql.Tx) (err error) {
			ctxt := "Migration-Up"
			// vouchers
			if _, err = tx.ExecContext(
				ctx,
				`CREATE TABLE vouchers (
					id UUID NOT NULL PRIMARY KEY DEFAULT (UUID_v7())
					, record_status smallint UNSIGNED NOT NULL
					, voucher_type smallint UNSIGNED NOT NULL
					, target_audience smallint UNSIGNED NOT NULL
					, code VARCHAR(255)
					, deleted_code TEXT
					, photo TEXT NOT NULL
					, name TEXT NOT NULL
					, discount bigint UNSIGNED NOT NULL
					, minimum_purchase bigint UNSIGNED NOT NULL
					, quota_per_buyer bigint UNSIGNED NOT NULL
					, effective_start_time BIGINT UNSIGNED NOT NULL
					, effective_end_time BIGINT UNSIGNED NOT NULL
					, effective_start_date BIGINT UNSIGNED NOT NULL
					, effective_end_date BIGINT UNSIGNED NOT NULL
					, description TEXT NOT NULL
					, created_by UUID NOT NULL
					, created_at BIGINT UNSIGNED NOT NULL
					, updated_by UUID NOT NULL
					, updated_at BIGINT UNSIGNED NOT NULL
					, deleted_by UUID
					, deleted_at BIGINT UNSIGNED
					, deletion_reason TEXT
					, CONSTRAINT vouchers_created_by_fkey FOREIGN KEY (created_by) REFERENCES users (id) ON UPDATE CASCADE ON DELETE RESTRICT
					, CONSTRAINT vouchers_updated_by_fkey FOREIGN KEY (updated_by) REFERENCES users (id) ON UPDATE CASCADE ON DELETE RESTRICT
					, CONSTRAINT vouchers_deleted_by_fkey FOREIGN KEY (deleted_by) REFERENCES users (id) ON UPDATE CASCADE ON DELETE RESTRICT
					, CONSTRAINT vouchers_unique_code_idx UNIQUE (code)
				) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_as_ci;`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExecContext")
				return
			}
			if _, err = tx.ExecContext(
				ctx,
				`CREATE INDEX vouchers_record_status_idx ON vouchers (record_status);`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExecContext")
				return
			}
			if _, err = tx.ExecContext(
				ctx,
				`CREATE INDEX vouchers_voucher_type_idx ON vouchers (voucher_type);`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExecContext")
				return
			}
			if _, err = tx.ExecContext(
				ctx,
				`CREATE INDEX vouchers_target_audience_idx ON vouchers (target_audience);`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExecContext")
				return
			}
			if _, err = tx.ExecContext(
				ctx,
				`CREATE INDEX vouchers_effective_start_time_idx ON vouchers (effective_start_time);`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExecContext")
				return
			}
			if _, err = tx.ExecContext(
				ctx,
				`CREATE INDEX vouchers_effective_end_time_idx ON vouchers (effective_end_time);`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExecContext")
				return
			}
			if _, err = tx.ExecContext(
				ctx,
				`CREATE INDEX vouchers_effective_start_date_idx ON vouchers (effective_start_date);`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExecContext")
				return
			}
			if _, err = tx.ExecContext(
				ctx,
				`CREATE INDEX vouchers_effective_end_date_idx ON vouchers (effective_end_date);`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExecContext")
				return
			}
			if _, err = tx.ExecContext(
				ctx,
				`CREATE INDEX vouchers_created_by_idx ON vouchers (created_by);`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExecContext")
				return
			}
			if _, err = tx.ExecContext(
				ctx,
				`CREATE INDEX vouchers_updated_by_idx ON vouchers (updated_by);`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExecContext")
				return
			}
			if _, err = tx.ExecContext(
				ctx,
				`CREATE INDEX vouchers_deleted_by_idx ON vouchers (deleted_by);`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExecContext")
			}
			return
		},
		Down: func(ctx context.Context, tx *sql.Tx) (err error) {
			ctxt := "Migration-Down"
			if _, err = tx.ExecContext(
				ctx,
				"DROP TABLE vouchers",
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExecContext")
			}
			return
		},
	}
}
