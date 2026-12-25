package migrations

import (
	"context"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/roysitumorang/laukpauk/helper"
)

func init() {
	Migrations = append(Migrations, Migration{
		Version:     1793798930531125831,
		Description: "create promotion items",
		Up: func(ctx context.Context, tx pgx.Tx) (err error) {
			ctxt := "Migration-Up"
			// promotion_items
			if _, err = tx.Exec(
				ctx,
				`CREATE TABLE promotion_items (
					id UUID NOT NULL PRIMARY KEY DEFAULT uuidv7()
					, record_status smallint NOT NULL
					, promotion_id UUID NOT NULL REFERENCES promotions (id) ON UPDATE CASCADE ON DELETE RESTRICT
					, product_category_id UUID NOT NULL REFERENCES product_categories (id) ON UPDATE CASCADE ON DELETE RESTRICT
					, product_category_name text NOT NULL COLLATE "natural_sort"
					, product_id UUID NOT NULL REFERENCES products (id) ON UPDATE CASCADE ON DELETE RESTRICT
					, product_name text NOT NULL COLLATE "natural_sort"
					, product_photo text NOT NULL
					, product_ready_stock bool NOT NULL
					, product_variant_id UUID NOT NULL REFERENCES product_variants (id) ON UPDATE CASCADE ON DELETE RESTRICT
					, stock_unit text NOT NULL COLLATE "case_insensitive"
					, weight_in_grams bigint NOT NULL
					, cost_price bigint NOT NULL
					, selling_price bigint NOT NULL
					, discount_type smallint NOT NULL
					, discount_rate bigint NOT NULL
					, discount_minimum_quantity bigint NOT NULL
					, discount_amount bigint NOT NULL
					, sale_price bigint NOT NULL
					, promotion_discount bigint NOT NULL CHECK (promotion_discount > 0)
					, promo_price bigint NOT NULL CHECK (promo_price > 0)
					, description text NOT NULL
					, max_quantity_per_buyer bigint NOT NULL CHECK (max_quantity_per_buyer > 0)
					, total_quantity bigint NOT NULL CHECK (total_quantity > 0)
					, sold_quantity bigint NOT NULL DEFAULT 0 CHECK (sold_quantity >= 0 AND sold_quantity <= total_quantity)
					, effective_start_date bigint NOT NULL
					, effective_end_date bigint NOT NULL
					, created_by UUID NOT NULL REFERENCES users (id) ON UPDATE CASCADE ON DELETE RESTRICT
					, created_at bigint NOT NULL
					, updated_by UUID NOT NULL REFERENCES users (id) ON UPDATE CASCADE ON DELETE RESTRICT
					, updated_at bigint NOT NULL
					, deleted_by UUID REFERENCES users (id) ON UPDATE CASCADE ON DELETE RESTRICT
					, deleted_at bigint
					, deletion_reason text
				);`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
				return
			}
			if _, err = tx.Exec(
				ctx,
				"CREATE INDEX promotion_items_record_status_idx ON promotion_items (record_status)",
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
				return
			}
			// a variant is in one promotion at a time: its active items' dates never overlap
			if _, err = tx.Exec(
				ctx,
				`ALTER TABLE promotion_items ADD CONSTRAINT promotion_items_no_overlap EXCLUDE USING gist (
					product_variant_id WITH =,
					int8range(effective_start_date, effective_end_date, '[]') WITH &&
				) WHERE (record_status = 0)`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
				return
			}
			if _, err = tx.Exec(
				ctx,
				"CREATE INDEX promotion_items_promotion_id_idx ON promotion_items (promotion_id)",
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
				return
			}
			if _, err = tx.Exec(
				ctx,
				"CREATE INDEX promotion_items_product_variant_id_idx ON promotion_items (product_variant_id)",
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
				return
			}
			if _, err = tx.Exec(
				ctx,
				"CREATE INDEX promotion_items_created_by_idx ON promotion_items (created_by)",
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
				return
			}
			if _, err = tx.Exec(
				ctx,
				"CREATE INDEX promotion_items_updated_by_idx ON promotion_items (updated_by)",
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
				return
			}
			if _, err = tx.Exec(
				ctx,
				"CREATE INDEX promotion_items_deleted_by_idx ON promotion_items (deleted_by)",
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
			}
			return
		},
		Down: func(ctx context.Context, tx pgx.Tx) (err error) {
			ctxt := "Migration-Down"
			if _, err = tx.Exec(
				ctx,
				"DROP TABLE promotion_items",
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
			}
			return
		},
	})
}
