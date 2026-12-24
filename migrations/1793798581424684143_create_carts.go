package migrations

import (
	"context"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/roysitumorang/laukpauk/helper"
)

func init() {
	Migrations = append(Migrations, Migration{
		Version:     1793798581424684143,
		Description: "create carts",
		Up: func(ctx context.Context, tx pgx.Tx) (err error) {
			ctxt := "Migration-Up"
			// carts
			if _, err = tx.Exec(
				ctx,
				`CREATE TABLE carts (
					id UUID NOT NULL PRIMARY KEY DEFAULT uuidv7()
					, user_id UUID REFERENCES users (id) ON UPDATE CASCADE ON DELETE RESTRICT CONSTRAINT carts_unique_user_id UNIQUE
					, deleted_user_id UUID REFERENCES users (id) ON UPDATE CASCADE ON DELETE RESTRICT
					-- the gift the cart reached (see gifts), checked again on every change of the cart
					, gift_id UUID REFERENCES gifts (id) ON UPDATE CASCADE ON DELETE RESTRICT
					, created_at bigint NOT NULL
					, updated_at bigint NOT NULL
				);`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
				return
			}
			if _, err = tx.Exec(
				ctx,
				`CREATE INDEX carts_deleted_user_id_idx ON carts (deleted_user_id);`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
				return
			}
			if _, err = tx.Exec(
				ctx,
				`CREATE INDEX carts_gift_id_idx ON carts (gift_id);`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
			}
			return
		},
		Down: func(ctx context.Context, tx pgx.Tx) (err error) {
			ctxt := "Migration-Down"
			if _, err = tx.Exec(
				ctx,
				"DROP TABLE carts",
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
			}
			return
		},
	})
}
