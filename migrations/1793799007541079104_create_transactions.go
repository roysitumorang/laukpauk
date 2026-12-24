package migrations

import (
	"context"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/roysitumorang/laukpauk/helper"
)

func init() {
	Migrations = append(Migrations, Migration{
		Version:     1793799007541079104,
		Description: "create transactions",
		Up: func(ctx context.Context, tx pgx.Tx) (err error) {
			ctxt := "Migration-Up"
			// transactions
			if _, err = tx.Exec(
				ctx,
				`CREATE TABLE transactions (
					id UUID NOT NULL PRIMARY KEY DEFAULT uuidv7()
					, parent_id UUID REFERENCES transactions (id) ON UPDATE CASCADE ON DELETE RESTRICT
					, reordered BOOLEAN NOT NULL
					, user_id UUID NOT NULL REFERENCES users (id) ON UPDATE CASCADE ON DELETE RESTRICT
					, cart_id UUID NOT NULL REFERENCES carts (id) ON UPDATE CASCADE ON DELETE RESTRICT CONSTRAINT transactions_unique_cart_id UNIQUE
					, reference_number text NOT NULL COLLATE "case_insensitive"
					-- what the seller app's order search matches (any part of the reference number), lowercased for
					-- the trigram index
					, search_reference_number text COLLATE "C" GENERATED ALWAYS AS (lower(reference_number COLLATE "C")) STORED
					, status smallint NOT NULL
					, sub_status smallint NOT NULL
					, recipient_name text NOT NULL
					, recipient_mobile_phone text NOT NULL
					, buyer_note text NOT NULL
					, shopping_cost bigint NOT NULL
					, referrer_id UUID REFERENCES users (id) ON UPDATE CASCADE ON DELETE RESTRICT
					, referral_code text
					, referrer_points bigint NOT NULL
					, referee_points bigint NOT NULL
					, voucher_id UUID REFERENCES vouchers (id) ON UPDATE CASCADE ON DELETE RESTRICT
					, voucher_type smallint
					, voucher_discount bigint NOT NULL
					, promotion_id UUID REFERENCES promotions (id) ON UPDATE CASCADE ON DELETE RESTRICT
					, promotion_code text
					-- the gift that came with the order (see gifts), with a copy of its name, description and photo
					, gift_id UUID REFERENCES gifts (id) ON UPDATE CASCADE ON DELETE RESTRICT
					, gift_name text
					, gift_description text
					, gift_photo text
					, promotion_discount bigint NOT NULL
					, points_discounted BOOLEAN NOT NULL
					, points_discount bigint NOT NULL
					, wallet_discounted BOOLEAN NOT NULL
					, wallet_amount bigint NOT NULL
					, wallet_discount bigint NOT NULL
					, discounted_shopping_cost bigint NOT NULL
					, delivery_estimated_cost bigint NOT NULL
					, discounted_delivery_estimated_cost bigint NOT NULL
					, delivery_address_id UUID NOT NULL REFERENCES delivery_addresses (id) ON UPDATE CASCADE ON DELETE RESTRICT
					, delivery_destination_latitude text NOT NULL
					, delivery_destination_longitude text NOT NULL
					, delivery_distance_km bigint NOT NULL
					, delivery_street_address text NOT NULL
					, delivery_street_address_note text NOT NULL
					, delivery_instruction text NOT NULL
					, delivery_datetime bigint NOT NULL
					, payment_amount bigint NOT NULL
					, payment_due_date bigint
					, payment_channel_id UUID REFERENCES payment_channels (id) ON UPDATE CASCADE ON DELETE RESTRICT
					, payment_channel_name text
					, payment_gateway smallint
					, payment_reference text COLLATE "case_insensitive"
					, payment_type smallint
					, payment_code text
					, payment_url text
					, payment_instructions jsonb
					, created_at bigint NOT NULL
					, updated_at bigint NOT NULL
					, cancelled_at bigint
					, payment_status smallint
					, payment_failure_reason text
					, payment_fee bigint
					, payment_notification_id text COLLATE "case_insensitive"
					, payment_details jsonb
					, paid_at bigint
					, cancellation_requested_at bigint
					, cancellation_reason text
					, cancelled_by UUID REFERENCES users (id) ON UPDATE CASCADE ON DELETE RESTRICT
					, processed_by UUID REFERENCES users (id) ON UPDATE CASCADE ON DELETE RESTRICT
					, processed_at bigint
					, revised_shopping_cost bigint NOT NULL
					, revised_discounted_shopping_cost bigint NOT NULL
					, revised_payment_amount bigint NOT NULL
					, revision_refund bigint NOT NULL
					, cancellation_refund bigint NOT NULL
					, points_refund bigint NOT NULL
					, shipped_by UUID REFERENCES users (id) ON UPDATE CASCADE ON DELETE RESTRICT
					, shipped_at bigint
					, delivery_actual_cost bigint NOT NULL
					, received_at bigint
					, complaint text
					, completed_by UUID REFERENCES users (id) ON UPDATE CASCADE ON DELETE RESTRICT
					, completed_at bigint
				);`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
				return
			}
			if _, err = tx.Exec(
				ctx,
				`CREATE INDEX transactions_parent_id_idx ON transactions (parent_id);`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
				return
			}
			if _, err = tx.Exec(
				ctx,
				`CREATE INDEX transactions_reordered_idx ON transactions (reordered);`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
				return
			}
			// a buyer's orders, newest first
			if _, err = tx.Exec(
				ctx,
				`CREATE INDEX transactions_user_id_id_idx ON transactions (user_id, id);`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
				return
			}
			if _, err = tx.Exec(
				ctx,
				`CREATE UNIQUE INDEX transactions_unique_reference_number_idx ON transactions (reference_number);`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
				return
			}
			// the seller app's order search (q): any part of the reference number
			if _, err = tx.Exec(
				ctx,
				`CREATE INDEX transactions_search_reference_number_idx ON transactions USING GIN (search_reference_number gin_trgm_ops);`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
				return
			}
			// the seller app's orders of one status, newest first
			if _, err = tx.Exec(
				ctx,
				`CREATE INDEX transactions_status_id_idx ON transactions (status, id);`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
				return
			}
			if _, err = tx.Exec(
				ctx,
				// the completed transactions of a window (product popularity, daily)
				`CREATE INDEX transactions_completed_at_idx ON transactions (completed_at) WHERE completed_at IS NOT NULL;`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
				return
			}
			if _, err = tx.Exec(
				ctx,
				`CREATE INDEX transactions_sub_status_idx ON transactions (sub_status);`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
				return
			}
			if _, err = tx.Exec(
				ctx,
				`CREATE INDEX transactions_referrer_id_idx ON transactions (referrer_id);`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
				return
			}
			if _, err = tx.Exec(
				ctx,
				`CREATE INDEX transactions_voucher_id_idx ON transactions (voucher_id);`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
				return
			}
			if _, err = tx.Exec(
				ctx,
				`CREATE INDEX transactions_promotion_id_idx ON transactions (promotion_id);`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
				return
			}
			if _, err = tx.Exec(
				ctx,
				`CREATE INDEX transactions_delivery_address_id_idx ON transactions (delivery_address_id);`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
				return
			}
			if _, err = tx.Exec(
				ctx,
				`CREATE INDEX transactions_payment_due_date_idx ON transactions (payment_due_date);`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
				return
			}
			if _, err = tx.Exec(
				ctx,
				`CREATE INDEX transactions_payment_channel_id_idx ON transactions (payment_channel_id);`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
				return
			}
			if _, err = tx.Exec(
				ctx,
				// a payment reference and a notification are unique within their gateway
				`CREATE UNIQUE INDEX transactions_payment_gateway_reference_idx ON transactions (payment_gateway, payment_reference);`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
				return
			}
			if _, err = tx.Exec(
				ctx,
				`CREATE UNIQUE INDEX transactions_payment_gateway_notification_id_idx ON transactions (payment_gateway, payment_notification_id);`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
				return
			}
			if _, err = tx.Exec(
				ctx,
				`CREATE INDEX transactions_payment_status_idx ON transactions (payment_status);`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
				return
			}
			if _, err = tx.Exec(
				ctx,
				`CREATE INDEX transactions_created_at_idx ON transactions (created_at);`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
				return
			}
			if _, err = tx.Exec(
				ctx,
				`CREATE INDEX transactions_cancelled_by_idx ON transactions (cancelled_by);`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
				return
			}
			// the dashboard's statistics count each day's cancellations
			if _, err = tx.Exec(
				ctx,
				`CREATE INDEX transactions_cancelled_at_idx ON transactions (cancelled_at) WHERE cancelled_at IS NOT NULL;`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
				return
			}
			if _, err = tx.Exec(
				ctx,
				`CREATE INDEX transactions_processed_by_idx ON transactions (processed_by);`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
				return
			}
			if _, err = tx.Exec(
				ctx,
				`CREATE INDEX transactions_shipped_by_idx ON transactions (shipped_by);`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
				return
			}
			if _, err = tx.Exec(
				ctx,
				`CREATE INDEX transactions_shipped_at_idx ON transactions (shipped_at);`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
				return
			}
			if _, err = tx.Exec(
				ctx,
				`CREATE INDEX transactions_completed_by_idx ON transactions (completed_by);`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
			}
			return
		},
		Down: func(ctx context.Context, tx pgx.Tx) (err error) {
			ctxt := "Migration-Down"
			if _, err = tx.Exec(
				ctx,
				"DROP TABLE transactions",
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
			}
			return
		},
	})
}
