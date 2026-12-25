package migrations

import (
	"context"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/roysitumorang/laukpauk/helper"
)

func init() {
	Migrations = append(Migrations, Migration{
		Version:     1796950000000000000,
		Description: "create contents",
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
				"DROP TABLE contents",
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
			}
			return
		},
	})
}
