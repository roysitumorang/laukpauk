package migrations

import (
	"context"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/roysitumorang/laukpauk/helper"
)

func init() {
	Migrations = append(Migrations, Migration{
		Version:     1797155340866390802,
		Description: "create search histories",
		Up: func(ctx context.Context, tx pgx.Tx) (err error) {
			ctxt := "Migration-Up"
			for _, query := range []string{
				// a signed-in buyer's product searches by normalized keyword (the app's search history, on every device):
				// how many times and when last; kept models.SearchHistoryRetentionMonths after the last search, deleted
				// with the account or by the buyer
				`CREATE TABLE search_histories (
					id UUID NOT NULL PRIMARY KEY DEFAULT uuidv7()
					, user_id UUID NOT NULL REFERENCES users (id) ON UPDATE CASCADE ON DELETE CASCADE
					, keyword text COLLATE "C" NOT NULL
					, searches bigint NOT NULL
					, last_searched_at bigint NOT NULL
				)`,
				"CREATE UNIQUE INDEX search_histories_unique_user_id_keyword ON search_histories (user_id, keyword)",
				"CREATE INDEX search_histories_user_id_last_searched_at_idx ON search_histories (user_id, last_searched_at)",
				"CREATE INDEX search_histories_last_searched_at_idx ON search_histories (last_searched_at)",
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
			if _, err = tx.Exec(ctx, "DROP TABLE search_histories"); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
			}
			return
		},
	})
}
