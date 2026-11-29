package migrations

import (
	"context"
	"database/sql"
	"log/slog"

	"github.com/roysitumorang/laukpauk/helper"
)

func init() {
	Migrations[1793798749762014454] = Migration{
		Version: 1793798749762014454,
		Up: func(ctx context.Context, tx *sql.Tx) (err error) {
			ctxt := "Migration-Up"
			// delivery_addresses
			if _, err = tx.ExecContext(
				ctx,
				`CREATE TABLE delivery_addresses (
					id UUID NOT NULL PRIMARY KEY DEFAULT (UUID_v7())
					, record_status smallint UNSIGNED NOT NULL
					, user_id UUID NOT NULL
					, origin_longitude VARCHAR(255) NOT NULL
					, origin_latitude VARCHAR(255) NOT NULL
					, destination_longitude VARCHAR(255) NOT NULL
					, destination_latitude VARCHAR(255) NOT NULL
					, distance_meters bigint UNSIGNED NOT NULL
					, distance_km bigint UNSIGNED NOT NULL
					, street_address TEXT NOT NULL
					, street_address_note TEXT NOT NULL
					, label TEXT NOT NULL
					, main BOOLEAN NOT NULL
					, created_at BIGINT UNSIGNED NOT NULL
					, updated_at BIGINT UNSIGNED NOT NULL
					, deleted_at BIGINT UNSIGNED
					, deletion_reason TEXT
					, main_user_id UUID AS (IF(main, user_id, NULL)) PERSISTENT INVISIBLE
					, CONSTRAINT delivery_addresses_user_id_fkey FOREIGN KEY (user_id) REFERENCES users (id) ON UPDATE RESTRICT ON DELETE RESTRICT
					-- RESTRICT, not CASCADE: MariaDB won't let a generated column read a column whose foreign key cascades
					, CONSTRAINT delivery_addresses_unique_user_destination UNIQUE (user_id, destination_longitude, destination_latitude)
					, CONSTRAINT delivery_addresses_unique_main_per_user_idx UNIQUE (main_user_id)
				) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_as_ci;`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExecContext")
				return
			}
			if _, err = tx.ExecContext(
				ctx,
				`CREATE INDEX delivery_addresses_record_status_idx ON delivery_addresses (record_status);`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExecContext")
				return
			}
			if _, err = tx.ExecContext(
				ctx,
				`CREATE INDEX delivery_addresses_origin_longitude_idx ON delivery_addresses (origin_longitude);`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExecContext")
				return
			}
			if _, err = tx.ExecContext(
				ctx,
				`CREATE INDEX delivery_addresses_origin_latitude_idx ON delivery_addresses (origin_latitude);`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExecContext")
				return
			}
			if _, err = tx.ExecContext(
				ctx,
				`CREATE INDEX delivery_addresses_destination_longitude_idx ON delivery_addresses (destination_longitude);`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExecContext")
				return
			}
			if _, err = tx.ExecContext(
				ctx,
				`CREATE INDEX delivery_addresses_destination_latitude_idx ON delivery_addresses (destination_latitude);`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExecContext")
				return
			}
			if _, err = tx.ExecContext(
				ctx,
				`CREATE INDEX delivery_addresses_main_idx ON delivery_addresses (main);`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExecContext")
				return
			}
			return
		},
		Down: func(ctx context.Context, tx *sql.Tx) (err error) {
			ctxt := "Migration-Down"
			if _, err = tx.ExecContext(
				ctx,
				"DROP TABLE delivery_addresses",
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExecContext")
			}
			return
		},
	}
}
