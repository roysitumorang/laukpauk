package migrations

import (
	"context"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/roysitumorang/laukpauk/helper"
)

func init() {
	Migrations = append(Migrations, Migration{
		Version:     1793797350716595614,
		Description: "create products",
		Up: func(ctx context.Context, tx pgx.Tx) (err error) {
			ctxt := "Migration-Up"
			// products
			if _, err = tx.Exec(
				ctx,
				`CREATE TABLE products (
					id UUID NOT NULL PRIMARY KEY DEFAULT uuidv7()
					, record_status smallint NOT NULL
					, product_category_id UUID REFERENCES product_categories (id) ON UPDATE CASCADE ON DELETE RESTRICT
					, product_category_name text NOT NULL COLLATE "natural_sort"
					, name text NOT NULL COLLATE "case_insensitive"
					, photo text NOT NULL
					, description text NOT NULL
					, ready_stock BOOLEAN NOT NULL
					, pinned BOOLEAN NOT NULL DEFAULT FALSE
					, hits bigint NOT NULL
					, lowest_selling_price bigint NOT NULL DEFAULT 0
					, created_by UUID NOT NULL REFERENCES users (id) ON UPDATE CASCADE ON DELETE RESTRICT
					, created_at bigint NOT NULL
					, updated_by UUID NOT NULL REFERENCES users (id) ON UPDATE CASCADE ON DELETE RESTRICT
					, updated_at bigint NOT NULL
					, deleted_by UUID REFERENCES users (id) ON UPDATE CASCADE ON DELETE RESTRICT
					, deleted_at bigint
					, deletion_reason text
					-- search (see ProductRepository): the name lowercased, for trigram matching, and the words of the
					-- name, category and description, stemmed for Indonesian and weighted in that order; generated, so
					-- they follow every change of the product in its own transaction
					, search_name text COLLATE "C" GENERATED ALWAYS AS (lower(name COLLATE "C")) STORED
					, search_vector tsvector GENERATED ALWAYS AS (
						setweight(to_tsvector('indonesian', name), 'A')
						|| setweight(to_tsvector('indonesian', product_category_name), 'B')
						|| setweight(to_tsvector('indonesian', description), 'C')
					) STORED
					-- similar products (see ProductEmbeddingService): a hash of the text embedded (name, category and
					-- description), and the hash of the text last embedded; they differ until the product is embedded
					, embedding_text_hash text COLLATE "C" GENERATED ALWAYS AS (
						md5((name COLLATE "C") || '|' || (product_category_name COLLATE "C") || '|' || description)
					) STORED
					, embedded_text_hash text COLLATE "C" NOT NULL DEFAULT ''
					-- popularity: the completed orders of the last 30 days holding the product (daily)
					, orders_30_days bigint NOT NULL DEFAULT 0
				);`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
				return
			}
			if _, err = tx.Exec(
				ctx,
				`CREATE INDEX products_record_status_idx ON products (record_status);`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
				return
			}
			if _, err = tx.Exec(
				ctx,
				`CREATE INDEX products_product_category_id_idx ON products (product_category_id);`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
				return
			}
			if _, err = tx.Exec(
				ctx,
				`CREATE UNIQUE INDEX products_unique_name_idx ON products (name) WHERE record_status = 0;`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
				return
			}
			if _, err = tx.Exec(
				ctx,
				`CREATE INDEX products_photo_idx ON products (photo);`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
				return
			}
			if _, err = tx.Exec(
				ctx,
				`CREATE INDEX products_ready_stock_idx ON products (ready_stock);`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
				return
			}
			if _, err = tx.Exec(
				ctx,
				`CREATE INDEX products_pinned_idx ON products (pinned);`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
				return
			}
			if _, err = tx.Exec(
				ctx,
				`CREATE INDEX products_hits_idx ON products (hits);`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
				return
			}
			if _, err = tx.Exec(
				ctx,
				`CREATE INDEX products_created_by_idx ON products (created_by);`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
				return
			}
			if _, err = tx.Exec(
				ctx,
				`CREATE INDEX products_updated_by_idx ON products (updated_by);`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
				return
			}
			if _, err = tx.Exec(
				ctx,
				`CREATE INDEX products_deleted_by_idx ON products (deleted_by);`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
				return
			}
			if _, err = tx.Exec(
				ctx,
				`CREATE INDEX products_search_name_idx ON products USING GIN (search_name gin_trgm_ops);`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
				return
			}
			if _, err = tx.Exec(
				ctx,
				`CREATE INDEX products_search_vector_idx ON products USING GIN (search_vector);`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
				return
			}
			if _, err = tx.Exec(
				ctx,
				`CREATE INDEX products_lowest_selling_price_idx ON products (lowest_selling_price);`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
				return
			}
			if _, err = tx.Exec(
				ctx,
				`CREATE INDEX products_orders_30_days_idx ON products (orders_30_days);`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
				return
			}
			if _, err = tx.Exec(
				ctx,
				// the products to embed (again)
				`CREATE INDEX products_embedding_stale_idx ON products (id) WHERE embedded_text_hash <> embedding_text_hash;`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
			}
			return
		},
		Down: func(ctx context.Context, tx pgx.Tx) (err error) {
			ctxt := "Migration-Down"
			if _, err = tx.Exec(
				ctx,
				"DROP TABLE products",
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
			}
			return
		},
	})
}
