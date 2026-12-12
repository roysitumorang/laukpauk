package migrations

import (
	"context"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/roysitumorang/laukpauk/helper"
)

func init() {
	Migrations[1796960000000000000] = Migration{
		Version: 1796960000000000000,
		Up: func(ctx context.Context, tx pgx.Tx) (err error) {
			ctxt := "Migration-Up"
			for _, query := range []string{
				// a deleted buyer account's mobile phone, kept only as a one-way hash (HMAC-SHA256 with the server
				// secret): the number can't sign up again, or become another account's number, for the setting's
				// deleted_mobile_phone_block_in_days after deleted_at
				`CREATE TABLE deleted_mobile_phones (
					id UUID NOT NULL PRIMARY KEY DEFAULT uuidv7()
					, mobile_phone_hash text NOT NULL
					, deleted_at bigint NOT NULL
				)`,
				"CREATE INDEX deleted_mobile_phones_mobile_phone_hash_idx ON deleted_mobile_phones (mobile_phone_hash, deleted_at)",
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
			if _, err = tx.Exec(ctx, "DROP TABLE deleted_mobile_phones"); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
			}
			return
		},
	}
}
