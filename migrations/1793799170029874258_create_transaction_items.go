package migrations

import (
	"context"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/roysitumorang/laukpauk/helper"
)

func init() {
	Migrations = append(Migrations, Migration{
		Version:     1793799170029874258,
		Description: "create transaction items",
		Up: func(ctx context.Context, tx pgx.Tx) (err error) {
			ctxt := "Migration-Up"
			// transaction_items
			if _, err = tx.Exec(
				ctx,
				`CREATE TABLE transaction_items (
				id UUID NOT NULL PRIMARY KEY DEFAULT uuidv7()
				, transaction_id UUID NOT NULL REFERENCES transactions (id) ON UPDATE CASCADE ON DELETE RESTRICT
				, product_variant_id UUID NOT NULL REFERENCES product_variants (id) ON UPDATE CASCADE ON DELETE RESTRICT
				, product_id UUID NOT NULL REFERENCES products (id) ON UPDATE CASCADE ON DELETE RESTRICT
				, product_name text NOT NULL
				, product_photo text NOT NULL
				, stock_unit text NOT NULL
				, cost_price bigint NOT NULL
				, selling_price bigint NOT NULL
				, discount_minimum_quantity bigint NOT NULL
				, discount_amount bigint NOT NULL
				, quantity bigint NOT NULL
				, subtotal bigint NOT NULL
				, buyer_note text NOT NULL
				, revised_quantity bigint NOT NULL
				, revised_subtotal bigint NOT NULL
				, revision_note text NOT NULL
				, out_of_stock bool NOT NULL
				-- the item's product was excluded from the order's voucher: its subtotal counts toward neither the minimum
				-- purchase nor the discount
				, excluded_from_voucher bool NOT NULL DEFAULT false
				-- a line bought at a promotion item's price
				, promotion_item_id UUID REFERENCES promotion_items (id) ON UPDATE CASCADE ON DELETE RESTRICT
				, promotion_discount bigint NOT NULL DEFAULT 0
				, CONSTRAINT transaction_items_unique_transaction_id_product_variant_id UNIQUE (transaction_id, product_variant_id)
			);`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
				return
			}
			if _, err = tx.Exec(
				ctx,
				`CREATE INDEX transaction_items_product_variant_id_idx ON transaction_items (product_variant_id);`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
				return
			}
			if _, err = tx.Exec(
				ctx,
				`CREATE INDEX transaction_items_product_id_idx ON transaction_items (product_id);`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
				return
			}
			if _, err = tx.Exec(
				ctx,
				`CREATE INDEX transaction_items_promotion_item_id_idx ON transaction_items (promotion_item_id);`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
			}
			return
		},
		Down: func(ctx context.Context, tx pgx.Tx) (err error) {
			ctxt := "Migration-Down"
			if _, err = tx.Exec(
				ctx,
				"DROP TABLE transaction_items",
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
			}
			return
		},
	})
}
