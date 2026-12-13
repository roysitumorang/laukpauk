package migrations

import (
	"context"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/roysitumorang/laukpauk/helper"
)

func init() {
	Migrations[1797143433858548309] = Migration{
		Version: 1797143433858548309,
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
			for _, query := range []string{"DROP TABLE product_similarities", "DROP TABLE product_embeddings"} {
				if _, err = tx.Exec(ctx, query); err != nil {
					helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
					return
				}
			}
			return
		},
	}
}
