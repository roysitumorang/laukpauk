package migrations

import (
	"context"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/roysitumorang/laukpauk/helper"
)

func init() {
	Migrations = append(Migrations, Migration{
		Version:     1796950001000000000,
		Description: "create content items",
		Up: func(ctx context.Context, tx pgx.Tx) (err error) {
			ctxt := "Migration-Up"
			for _, query := range []string{
				// an item of a section, as legacy konten_item: a product, or a banner (photo) opening link_id
				`CREATE TABLE content_items (
					id UUID NOT NULL PRIMARY KEY DEFAULT uuidv7()
					, record_status smallint NOT NULL
					, content_id UUID NOT NULL REFERENCES contents (id) ON UPDATE CASCADE ON DELETE RESTRICT
					, product_id UUID REFERENCES products (id) ON UPDATE CASCADE ON DELETE RESTRICT
					, photo text
					, link_id UUID
					, caption text NOT NULL
					, created_by UUID NOT NULL REFERENCES users (id) ON UPDATE CASCADE ON DELETE RESTRICT
					, created_at bigint NOT NULL
					, updated_by UUID NOT NULL REFERENCES users (id) ON UPDATE CASCADE ON DELETE RESTRICT
					, updated_at bigint NOT NULL
					, deleted_by UUID REFERENCES users (id) ON UPDATE CASCADE ON DELETE RESTRICT
					, deleted_at bigint
					, deletion_reason text
					, CONSTRAINT content_items_product_or_photo CHECK (num_nonnulls(product_id, photo) = 1)
				)`,
				"CREATE INDEX content_items_content_id_idx ON content_items (content_id)",
				"CREATE UNIQUE INDEX content_items_unique_content_product_idx ON content_items (content_id, product_id) WHERE record_status = 0 AND product_id IS NOT NULL",
				"CREATE INDEX content_items_product_id_idx ON content_items (product_id)",
				"CREATE INDEX content_items_created_by_idx ON content_items (created_by)",
				"CREATE INDEX content_items_updated_by_idx ON content_items (updated_by)",
				"CREATE INDEX content_items_deleted_by_idx ON content_items (deleted_by)",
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
				"DROP TABLE content_items",
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
			}
			return
		},
	})
}
