package migrations

import (
	"context"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/roysitumorang/laukpauk/helper"
)

func init() {
	Migrations = append(Migrations, Migration{
		Version:     1797131906888504254,
		Description: "create search synonyms",
		Up: func(ctx context.Context, tx pgx.Tx) (err error) {
			ctxt := "Migration-Up"
			for _, query := range []string{
				// a group of words a buyer may search for the same thing ("cabai", "cabe", "lombok"): a product search
				// with one of them also matches the others. Words are lowercased, and a word belongs to one group only
				// (checked by SearchService).
				`CREATE TABLE search_synonyms (
					id UUID NOT NULL PRIMARY KEY DEFAULT uuidv7()
					, words text[] COLLATE "C" NOT NULL
					, created_by UUID NOT NULL REFERENCES users (id) ON UPDATE CASCADE ON DELETE RESTRICT
					, created_at bigint NOT NULL
					, updated_by UUID NOT NULL REFERENCES users (id) ON UPDATE CASCADE ON DELETE RESTRICT
					, updated_at bigint NOT NULL
				)`,
				"CREATE INDEX search_synonyms_words_idx ON search_synonyms USING GIN (words)",
				"CREATE INDEX search_synonyms_created_by_idx ON search_synonyms (created_by)",
				"CREATE INDEX search_synonyms_updated_by_idx ON search_synonyms (updated_by)",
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
				"DROP TABLE search_synonyms",
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
			}
			return
		},
	})
}
