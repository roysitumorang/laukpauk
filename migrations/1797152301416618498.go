package migrations

import (
	"context"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/roysitumorang/laukpauk/helper"
)

func init() {
	Migrations[1797152301416618498] = Migration{
		Version: 1797152301416618498,
		Up: func(ctx context.Context, tx pgx.Tx) (err error) {
			ctxt := "Migration-Up"
			for _, query := range []string{
				// a buyer's views of a product's detail ("Terakhir dilihat"): how many and when first and last; kept
				// models.ProductViewRetentionMonths after the last view, deleted with the account or by the buyer
				`CREATE TABLE product_views (
					user_id UUID NOT NULL REFERENCES users (id) ON UPDATE CASCADE ON DELETE CASCADE
					, product_id UUID NOT NULL REFERENCES products (id) ON UPDATE CASCADE ON DELETE CASCADE
					, views bigint NOT NULL
					, first_viewed_at bigint NOT NULL
					, last_viewed_at bigint NOT NULL
					, PRIMARY KEY (user_id, product_id)
				)`,
				"CREATE INDEX product_views_user_id_last_viewed_at_idx ON product_views (user_id, last_viewed_at)",
				"CREATE INDEX product_views_last_viewed_at_idx ON product_views (last_viewed_at)",
				"CREATE INDEX product_views_product_id_idx ON product_views (product_id)",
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
			for _, query := range []string{"DROP TABLE product_purchases", "DROP TABLE product_views"} {
				if _, err = tx.Exec(ctx, query); err != nil {
					helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
					return
				}
			}
			return
		},
	}
}
