package migrations

import (
	"context"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/roysitumorang/laukpauk/helper"
)

func init() {
	Migrations[1796950000000000000] = Migration{
		Version: 1796950000000000000,
		Up: func(ctx context.Context, tx pgx.Tx) (err error) {
			ctxt := "Migration-Up"
			for _, query := range []string{
				// a section of the home (screen 0) or search (screen 1) screen, as legacy konten: products (content_type
				// 0) or a banner carousel (1) whose banners open link (products, promotions, recipes or vouchers)
				`CREATE TABLE contents (
					id UUID NOT NULL PRIMARY KEY DEFAULT uuidv7()
					, record_status smallint NOT NULL
					, screen smallint NOT NULL
					, content_type smallint NOT NULL
					, title text NOT NULL COLLATE "natural_sort"
					, position bigint NOT NULL
					, link text
					, visible bool NOT NULL
					, created_by UUID NOT NULL REFERENCES users (id) ON UPDATE CASCADE ON DELETE RESTRICT
					, created_at bigint NOT NULL
					, updated_by UUID NOT NULL REFERENCES users (id) ON UPDATE CASCADE ON DELETE RESTRICT
					, updated_at bigint NOT NULL
					, deleted_by UUID REFERENCES users (id) ON UPDATE CASCADE ON DELETE RESTRICT
					, deleted_at bigint
					, deletion_reason text
				)`,
				"CREATE INDEX contents_screen_position_idx ON contents (screen, position) WHERE record_status = 0",
				"CREATE INDEX contents_created_by_idx ON contents (created_by)",
				"CREATE INDEX contents_updated_by_idx ON contents (updated_by)",
				"CREATE INDEX contents_deleted_by_idx ON contents (deleted_by)",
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
			for _, query := range []string{"DROP TABLE content_items", "DROP TABLE contents"} {
				if _, err = tx.Exec(ctx, query); err != nil {
					helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
					return
				}
			}
			return
		},
	}
}
