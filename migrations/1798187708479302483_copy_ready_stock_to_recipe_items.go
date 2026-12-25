package migrations

import (
	"context"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/roysitumorang/laukpauk/helper"
)

func init() {
	Migrations = append(Migrations, Migration{
		Version:     1798187708479302483,
		Description: "copy ready stock to recipe items",
		// recipe items were saved without the ready stock of their product, so buyers saw every ingredient as out of
		// stock
		Up: func(ctx context.Context, tx pgx.Tx) (err error) {
			ctxt := "Migration-Up"
			if _, err = tx.Exec(
				ctx,
				`UPDATE recipe_items SET
					product_ready_stock = products.ready_stock
				FROM products
				WHERE products.id = recipe_items.product_id
					AND recipe_items.product_ready_stock <> products.ready_stock`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
			}
			return
		},
		// the copies were wrong before, so there is nothing to go back to
		Down: func(ctx context.Context, tx pgx.Tx) error {
			return nil
		},
	})
}
