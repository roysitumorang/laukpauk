package migrations

import (
	"context"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/roysitumorang/laukpauk/helper"
)

func init() {
	Migrations = append(Migrations, Migration{
		Version:     1797143433858548309,
		Description: "create product embeddings",
		Up: func(ctx context.Context, tx pgx.Tx) (err error) {
			ctxt := "Migration-Up"
			for _, query := range []string{
				// a product's embedding (pgvector) by the self-hosted model (EMBEDDING_MODEL), of the text hashed in
				// products.embedding_text_hash; its dimensions are the model's (models.ProductEmbeddingDimensions)
				`CREATE TABLE product_embeddings (
					product_id UUID NOT NULL PRIMARY KEY REFERENCES products (id) ON UPDATE CASCADE ON DELETE CASCADE
					, embedding vector(768) NOT NULL
					, model text NOT NULL
					, updated_at bigint NOT NULL
				)`,
				"CREATE INDEX product_embeddings_embedding_idx ON product_embeddings USING hnsw (embedding vector_cosine_ops)",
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
				"DROP TABLE product_embeddings",
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
			}
			return
		},
	})
}
