package migrations

import (
	"context"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/roysitumorang/laukpauk/helper"
)

func init() {
	Migrations = append(Migrations, Migration{
		Version:     1793797496585996818,
		Description: "create notification targets",
		Up: func(ctx context.Context, tx pgx.Tx) (err error) {
			ctxt := "Migration-Up"
			// notification_targets
			if _, err = tx.Exec(
				ctx,
				`CREATE TABLE notification_targets (
					id UUID NOT NULL PRIMARY KEY DEFAULT uuidv7()
					, user_id UUID NOT NULL REFERENCES users (id) ON UPDATE CASCADE ON DELETE RESTRICT
					-- the session that registered the device: deleting it (sign-out, signed out elsewhere, password
					-- change, expiry) removes the target, so the device stops getting the user's pushes
					, json_web_token_id UUID NOT NULL REFERENCES json_web_tokens (id) ON UPDATE CASCADE ON DELETE CASCADE
					, firebase_installation_id text NOT NULL CONSTRAINT notification_targets_unique_firebase_installation_id UNIQUE
					, created_at bigint NOT NULL
					, updated_at bigint NOT NULL
				);`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
				return
			}
			if _, err = tx.Exec(
				ctx,
				`CREATE INDEX notification_targets_user_id_idx ON notification_targets (user_id);`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
				return
			}
			if _, err = tx.Exec(
				ctx,
				`CREATE INDEX notification_targets_json_web_token_id_idx ON notification_targets (json_web_token_id);`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
			}
			return
		},
		Down: func(ctx context.Context, tx pgx.Tx) (err error) {
			ctxt := "Migration-Down"
			if _, err = tx.Exec(
				ctx,
				"DROP TABLE notification_targets",
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
			}
			return
		},
	})
}
