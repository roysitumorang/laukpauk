package migrations

import (
	"context"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/roysitumorang/laukpauk/helper"
)

func init() {
	Migrations = append(Migrations, Migration{
		Version:     1797223850939188659,
		Description: "create telegram chats",
		Up: func(ctx context.Context, tx pgx.Tx) (err error) {
			ctxt := "Migration-Up"
			for _, query := range []string{
				// a Telegram chat with the store's bot and the mobile phone its user proved by sharing their own
				// contact (env MESSAGING_CHANNEL telegram): a code sent there counts for that number, and messages to
				// that number go there. Deleting an account deletes its number's chats.
				`CREATE TABLE telegram_chats (
					id UUID NOT NULL PRIMARY KEY DEFAULT uuidv7()
					, chat_id bigint NOT NULL
					, mobile_phone text NOT NULL
					, created_at bigint NOT NULL
					, updated_at bigint NOT NULL
				)`,
				"CREATE UNIQUE INDEX telegram_chats_chat_id_idx ON telegram_chats (chat_id)",
				"CREATE INDEX telegram_chats_mobile_phone_idx ON telegram_chats (mobile_phone)",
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
			if _, err = tx.Exec(ctx, "DROP TABLE telegram_chats"); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
			}
			return
		},
	})
}
