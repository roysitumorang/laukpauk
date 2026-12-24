package migrations

import (
	"context"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/roysitumorang/laukpauk/helper"
)

func init() {
	Migrations = append(Migrations, Migration{
		Version:     1793798530000000000,
		Description: "create gifts",
		Up: func(ctx context.Context, tx pgx.Tx) (err error) {
			ctxt := "Migration-Up"
			for _, query := range []string{
				// a gift the seller adds to an order: a cart whose shopping cost reaches minimum_purchase between
				// valid_from and valid_until gets the oldest such gift (carts.gift_id), which goes with the order
				// (transactions.gift_id and a copy of its name, description and photo). quota is shown, not enforced,
				// as in the legacy backend. Only while setting.gift_enabled.
				`CREATE TABLE gifts (
					id UUID NOT NULL PRIMARY KEY DEFAULT uuidv7()
					, record_status smallint NOT NULL
					, name text NOT NULL COLLATE "case_insensitive"
					, photo text
					, description text NOT NULL
					, minimum_purchase bigint NOT NULL
					, valid_from bigint NOT NULL
					, valid_until bigint NOT NULL
					, quota bigint NOT NULL
					, created_by UUID NOT NULL REFERENCES users (id) ON UPDATE CASCADE ON DELETE RESTRICT
					, created_at bigint NOT NULL
					, updated_by UUID NOT NULL REFERENCES users (id) ON UPDATE CASCADE ON DELETE RESTRICT
					, updated_at bigint NOT NULL
					, deleted_by UUID REFERENCES users (id) ON UPDATE CASCADE ON DELETE RESTRICT
					, deleted_at bigint
				)`,
				"CREATE INDEX gifts_record_status_idx ON gifts (record_status)",
				// the gifts valid at a time, for the cart check
				"CREATE INDEX gifts_valid_from_valid_until_idx ON gifts (valid_from, valid_until)",
				"CREATE INDEX gifts_created_by_idx ON gifts (created_by)",
				"CREATE INDEX gifts_updated_by_idx ON gifts (updated_by)",
				"CREATE INDEX gifts_deleted_by_idx ON gifts (deleted_by)",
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
			if _, err = tx.Exec(ctx, "DROP TABLE gifts"); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
			}
			return
		},
	})
}
