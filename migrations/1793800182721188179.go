package migrations

import (
	"context"
	"database/sql"
	"log/slog"

	"github.com/roysitumorang/laukpauk/helper"
)

func init() {
	Migrations[1793800182721188179] = Migration{
		Version: 1793800182721188179,
		Up: func(ctx context.Context, tx *sql.Tx) (err error) {
			ctxt := "Migration-Up"
			// recipes
			if _, err = tx.ExecContext(
				ctx,
				`CREATE TABLE recipes (
					id UUID NOT NULL PRIMARY KEY DEFAULT (UUID_v7())
					, record_status smallint UNSIGNED NOT NULL
					, name VARCHAR(255)
					, deleted_name TEXT
					, photo TEXT NOT NULL
					, description TEXT NOT NULL
					, instagram_link TEXT NOT NULL
					, facebook_link TEXT NOT NULL
					, created_by UUID NOT NULL
					, created_at BIGINT UNSIGNED NOT NULL
					, updated_by UUID NOT NULL
					, updated_at BIGINT UNSIGNED NOT NULL
					, deleted_by UUID
					, deleted_at BIGINT UNSIGNED
					, deletion_reason TEXT
					, active_name_key VARCHAR(255) AS (IF(record_status = 0, name, NULL)) PERSISTENT INVISIBLE
					, CONSTRAINT recipes_created_by_fkey FOREIGN KEY (created_by) REFERENCES users (id) ON UPDATE CASCADE ON DELETE RESTRICT
					, CONSTRAINT recipes_updated_by_fkey FOREIGN KEY (updated_by) REFERENCES users (id) ON UPDATE CASCADE ON DELETE RESTRICT
					, CONSTRAINT recipes_deleted_by_fkey FOREIGN KEY (deleted_by) REFERENCES users (id) ON UPDATE CASCADE ON DELETE RESTRICT
					, CONSTRAINT recipes_unique_name_idx UNIQUE (active_name_key)
				) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_as_ci;`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExecContext")
				return
			}
			if _, err = tx.ExecContext(
				ctx,
				`CREATE INDEX recipes_record_status_idx ON recipes (record_status);`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExecContext")
				return
			}
			if _, err = tx.ExecContext(
				ctx,
				`CREATE INDEX recipes_created_by_idx ON recipes (created_by);`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExecContext")
				return
			}
			if _, err = tx.ExecContext(
				ctx,
				`CREATE INDEX recipes_updated_by_idx ON recipes (updated_by);`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExecContext")
				return
			}
			if _, err = tx.ExecContext(
				ctx,
				`CREATE INDEX recipes_deleted_by_idx ON recipes (deleted_by);`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExecContext")
			}
			return
		},
		Down: func(ctx context.Context, tx *sql.Tx) (err error) {
			ctxt := "Migration-Down"
			if _, err = tx.ExecContext(
				ctx,
				"DROP TABLE recipes",
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExecContext")
			}
			return
		},
	}
}
