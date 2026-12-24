package migrations

import (
	"context"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/roysitumorang/laukpauk/helper"
)

func init() {
	Migrations = append(Migrations, Migration{
		Version:     1797131907888504254,
		Description: "create search misses",
		Up: func(ctx context.Context, tx pgx.Tx) (err error) {
			ctxt := "Migration-Up"
			for _, query := range []string{
				// a buyer product search (its first page) that found nothing, by its normalized keyword: how many times
				// and when first and last. Not tied to a buyer. Saving a synonym group removes the misses of its words.
				`CREATE TABLE search_misses (
					id UUID NOT NULL PRIMARY KEY DEFAULT uuidv7()
					, keyword text COLLATE "C" NOT NULL
					, searches bigint NOT NULL
					, first_searched_at bigint NOT NULL
					, last_searched_at bigint NOT NULL
				)`,
				"CREATE UNIQUE INDEX search_misses_unique_keyword ON search_misses (keyword)",
				"CREATE INDEX search_misses_searches_idx ON search_misses (searches)",
				"CREATE INDEX search_misses_last_searched_at_idx ON search_misses (last_searched_at)",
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
				"DROP TABLE search_misses",
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
			}
			return
		},
	})
}
