package migrations

import (
	"context"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/roysitumorang/laukpauk/helper"
)

func init() {
	Migrations = append(Migrations, Migration{
		Version:     1797143434858548309,
		Description: "create product similarities",
		Up: func(ctx context.Context, tx pgx.Tx) (err error) {
			ctxt := "Migration-Up"
			for _, query := range []string{
				// a product's most similar products, best first (rank 1), kept by ProductEmbeddingService; the buyer
				// product detail's "Produk Serupa" reads the active, ready-stock ones
				`CREATE TABLE product_similarities (
					product_id UUID NOT NULL REFERENCES products (id) ON UPDATE CASCADE ON DELETE CASCADE
					, similar_product_id UUID NOT NULL REFERENCES products (id) ON UPDATE CASCADE ON DELETE CASCADE
					, rank smallint NOT NULL
					, score real NOT NULL
					, PRIMARY KEY (product_id, rank)
				)`,
				"CREATE INDEX product_similarities_similar_product_id_idx ON product_similarities (similar_product_id)",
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
				"DROP TABLE product_similarities",
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
			}
			return
		},
	})
}
