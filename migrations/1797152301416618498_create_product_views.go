package migrations

import (
	"context"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/roysitumorang/laukpauk/helper"
)

func init() {
	Migrations = append(Migrations, Migration{
		Version:     1797152301416618498,
		Description: "create product views",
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
				"DROP TABLE product_views",
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
			}
			return
		},
	})
}
