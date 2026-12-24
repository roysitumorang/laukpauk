package migrations

import (
	"context"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/roysitumorang/laukpauk/helper"
)

func init() {
	Migrations = append(Migrations, Migration{
		Version:     1793800118519067935,
		Description: "create payouts",
		Up: func(ctx context.Context, tx pgx.Tx) (err error) {
			ctxt := "Migration-Up"
			// payouts: a buyer's request to move wallet money to their bank account; the seller transfers it and approves
			// it with the bank's reference, or rejects it (the wallet gets the amount back)
			if _, err = tx.Exec(
				ctx,
				`CREATE TABLE payouts (
					id UUID NOT NULL PRIMARY KEY DEFAULT uuidv7()
					, user_id UUID NOT NULL REFERENCES users (id) ON UPDATE CASCADE ON DELETE RESTRICT
					, status smallint NOT NULL
					, amount bigint NOT NULL CONSTRAINT payouts_positive_amount CHECK (amount > 0)
					, bank_name text NOT NULL
					, bank_account_number text NOT NULL
					, bank_account_holder text NOT NULL
					, note text
					, reviewed_by UUID REFERENCES users (id) ON UPDATE CASCADE ON DELETE RESTRICT
					, reviewed_at bigint
					, transfer_reference text
					, rejection_reason text
					, created_at bigint NOT NULL
					, updated_at bigint NOT NULL
				);`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
				return
			}
			for _, query := range []string{
				`CREATE INDEX payouts_user_id_id_idx ON payouts (user_id, id);`,
				`CREATE INDEX payouts_reviewed_by_idx ON payouts (reviewed_by);`,
				`CREATE INDEX payouts_status_idx ON payouts (status);`,
				// one pending payout per buyer
				`CREATE UNIQUE INDEX payouts_unique_pending_user_id_idx ON payouts (user_id) WHERE status = 0;`,
				// the wallet rows of a payout and of its rejection
				`ALTER TABLE wallets ADD COLUMN payout_id UUID REFERENCES payouts (id) ON UPDATE CASCADE ON DELETE RESTRICT;`,
				`CREATE INDEX wallets_payout_id_idx ON wallets (payout_id);`,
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
				"ALTER TABLE wallets DROP COLUMN payout_id",
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
				return
			}
			if _, err = tx.Exec(
				ctx,
				"DROP TABLE payouts",
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
			}
			return
		},
	})
}
