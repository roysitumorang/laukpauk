package migrations

import (
	"context"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/roysitumorang/laukpauk/helper"
)

func init() {
	Migrations = append(Migrations, Migration{
		Version:     1797158064364632097,
		Description: "create product pairs",
		Up: func(ctx context.Context, tx pgx.Tx) (err error) {
			ctxt := "Migration-Up"
			for _, query := range []string{
				// "Sering dibeli bersamaan": the products most often in the same completed orders as a product, best
				// first (rank 1), recomputed daily by ProductService.RefreshProductPairs: orders is how many orders
				// held both, score the share of the product's orders that did
				`CREATE TABLE product_pairs (
					product_id UUID NOT NULL REFERENCES products (id) ON UPDATE CASCADE ON DELETE CASCADE
					, paired_product_id UUID NOT NULL REFERENCES products (id) ON UPDATE CASCADE ON DELETE CASCADE
					, rank smallint NOT NULL
					, orders bigint NOT NULL
					, score real NOT NULL
					, PRIMARY KEY (product_id, rank)
				)`,
				"CREATE INDEX product_pairs_paired_product_id_idx ON product_pairs (paired_product_id)",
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
			if _, err = tx.Exec(ctx, "DROP TABLE product_pairs"); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
			}
			return
		},
	})
}
