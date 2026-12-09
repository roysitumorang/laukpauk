package migrations

import (
	"context"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/roysitumorang/laukpauk/helper"
)

func init() {
	Migrations[1793799007541079104] = Migration{
		Version: 1793799007541079104,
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
					, status smallint NOT NULL
					, sub_status smallint NOT NULL
					, recipient_name text NOT NULL
					, recipient_mobile_phone text NOT NULL
					, buyer_note text NOT NULL
					, shopping_cost bigint NOT NULL
					, referrer_id UUID REFERENCES users (id) ON UPDATE CASCADE ON DELETE RESTRICT
					, referral_code text
					, referral_points bigint NOT NULL
					, referee_points bigint NOT NULL
					, voucher_id UUID REFERENCES vouchers (id) ON UPDATE CASCADE ON DELETE RESTRICT
					, voucher_type smallint
					, voucher_discount bigint NOT NULL
					, promotion_id UUID
					, promotion_code text
					, promotion_discount bigint NOT NULL
					, reward_points_discounted BOOLEAN NOT NULL
					, reward_points_discount bigint NOT NULL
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
					, payment_request_id text COLLATE "case_insensitive" CONSTRAINT transactions_unique_payment_request_id UNIQUE
					, payment_token_id text COLLATE "case_insensitive" CONSTRAINT transactions_unique_payment_token_id UNIQUE
					, payment_virtual_account_number text
					, payment_virtual_account_expired_at bigint
					, created_at bigint NOT NULL
					, updated_at bigint NOT NULL
					, cancelled_at bigint
					, payment_status text
					, payment_failure_code text
					, payment_captured_at bigint
					, payment_id text COLLATE "case_insensitive" CONSTRAINT transactions_unique_payment_id UNIQUE
					, paid_at bigint
					, withdrawal_requested_at bigint
					, withdrawal_reason text
					, withdrawn_by UUID REFERENCES users (id) ON UPDATE CASCADE ON DELETE RESTRICT
					, withdrawn_at bigint
					, processed_by UUID REFERENCES users (id) ON UPDATE CASCADE ON DELETE RESTRICT
					, processed_at bigint
					, revised_shopping_cost bigint NOT NULL
					, revised_discounted_shopping_cost bigint NOT NULL
					, revised_payment_amount bigint NOT NULL
					, refund_amount bigint NOT NULL
					, refunded_at bigint
					, refund_id text COLLATE "case_insensitive" CONSTRAINT transactions_unique_refund_id UNIQUE
					, shipped_by UUID REFERENCES users (id) ON UPDATE CASCADE ON DELETE RESTRICT
					, shipped_at bigint
					, delivery_actual_cost bigint NOT NULL
					, complained_at bigint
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
			if _, err = tx.Exec(
				ctx,
				`CREATE INDEX transactions_user_id_idx ON transactions (user_id);`,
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
			if _, err = tx.Exec(
				ctx,
				`CREATE INDEX transactions_status_idx ON transactions (status);`,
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
				`CREATE INDEX transactions_payment_request_id_idx ON transactions (payment_request_id);`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
				return
			}
			if _, err = tx.Exec(
				ctx,
				`CREATE INDEX transactions_payment_token_id_idx ON transactions (payment_token_id);`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
				return
			}
			if _, err = tx.Exec(
				ctx,
				`CREATE INDEX transactions_payment_id_idx ON transactions (payment_id);`,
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
				`CREATE INDEX transactions_withdrawn_by_idx ON transactions (withdrawn_by);`,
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
	}
}
