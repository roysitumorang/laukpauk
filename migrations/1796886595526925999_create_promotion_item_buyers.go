package migrations

import (
	"context"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/roysitumorang/laukpauk/helper"
)

func init() {
	Migrations = append(Migrations, Migration{
		Version:     1796886595526925999,
		Description: "create promotion item buyers",
		Up: func(ctx context.Context, tx pgx.Tx) (err error) {
			ctxt := "Migration-Up"
			// a buyer buys a promotion item in one order: the row is created with the order, deleted when it is cancelled
			if _, err = tx.Exec(
				ctx,
				`CREATE TABLE promotion_item_buyers (
					id UUID NOT NULL PRIMARY KEY DEFAULT uuidv7()
					, promotion_item_id UUID NOT NULL REFERENCES promotion_items (id) ON UPDATE CASCADE ON DELETE RESTRICT
					, user_id UUID NOT NULL REFERENCES users (id) ON UPDATE CASCADE ON DELETE RESTRICT
					, transaction_id UUID NOT NULL REFERENCES transactions (id) ON UPDATE CASCADE ON DELETE RESTRICT
					, quantity bigint NOT NULL CHECK (quantity > 0)
					, created_at bigint NOT NULL
					, CONSTRAINT promotion_item_buyers_unique_promotion_item_user UNIQUE (promotion_item_id, user_id)
				);`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
				return
			}
			if _, err = tx.Exec(ctx, "CREATE INDEX promotion_item_buyers_transaction_id_idx ON promotion_item_buyers (transaction_id)"); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
				return
			}
			if _, err = tx.Exec(ctx, "CREATE INDEX promotion_item_buyers_user_id_idx ON promotion_item_buyers (user_id)"); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
			}
			return
		},
		Down: func(ctx context.Context, tx pgx.Tx) (err error) {
			ctxt := "Migration-Down"
			if _, err = tx.Exec(
				ctx,
				"DROP TABLE promotion_item_buyers",
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
			}
			return
		},
	})
}
