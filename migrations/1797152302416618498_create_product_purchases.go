package migrations

import (
	"context"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/roysitumorang/laukpauk/helper"
)

func init() {
	Migrations = append(Migrations, Migration{
		Version:     1797152302416618498,
		Description: "create product purchases",
		Up: func(ctx context.Context, tx pgx.Tx) (err error) {
			ctxt := "Migration-Up"
			for _, query := range []string{
				// a buyer's purchases of a product ("Beli lagi"): in how many completed orders and when first and last;
				// kept with the account, deleted when it is
				`CREATE TABLE product_purchases (
					user_id UUID NOT NULL REFERENCES users (id) ON UPDATE CASCADE ON DELETE CASCADE
					, product_id UUID NOT NULL REFERENCES products (id) ON UPDATE CASCADE ON DELETE CASCADE
					, purchases bigint NOT NULL
					, first_purchased_at bigint NOT NULL
					, last_purchased_at bigint NOT NULL
					, PRIMARY KEY (user_id, product_id)
				)`,
				"CREATE INDEX product_purchases_user_id_last_purchased_at_idx ON product_purchases (user_id, last_purchased_at)",
				"CREATE INDEX product_purchases_product_id_idx ON product_purchases (product_id)",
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
			if _, err = tx.Exec(
				ctx,
				"DROP TABLE product_purchases",
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
			}
			return
		},
	})
}
