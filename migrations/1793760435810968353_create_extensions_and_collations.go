package migrations

import (
	"context"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/roysitumorang/laukpauk/helper"
)

func init() {
	Migrations = append(Migrations, Migration{
		Version:     1793760435810968353,
		Description: "create extensions and collations",
		Up: func(ctx context.Context, tx pgx.Tx) (err error) {
			ctxt := "Migration-Up"
			for _, query := range []string{
				// a variant is in one promotion at a time (promotion_items_no_overlap)
				"CREATE EXTENSION IF NOT EXISTS btree_gist",
				// trigram matching of product names (typos and parts of words in search)
				"CREATE EXTENSION IF NOT EXISTS pg_trgm",
				// pgvector: product embeddings, for similar products
				"CREATE EXTENSION IF NOT EXISTS vector",
				`CREATE COLLATION IF NOT EXISTS natural_sort (
					PROVIDER = 'icu'
					, LOCALE = 'en-US-u-kn-true'
				)`,
				// case-insensitive comparisons ("ks-level2") that also sort numbers naturally ("kn-true": "Item 2"
				// before "Item 10"), like natural_sort
				`CREATE COLLATION IF NOT EXISTS case_insensitive (
					PROVIDER = 'icu'
					, LOCALE = 'und-u-kn-true-ks-level2'
					, DETERMINISTIC = false
				)`,
			} {
				if _, err = tx.Exec(ctx, query); err != nil {
					helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
					return
				}
			}
			return
		},
		// the extensions stay: a superuser may have created them (README, step 2)
		Down: func(ctx context.Context, tx pgx.Tx) (err error) {
			ctxt := "Migration-Down"
			for _, query := range []string{"DROP COLLATION case_insensitive", "DROP COLLATION natural_sort"} {
				if _, err = tx.Exec(ctx, query); err != nil {
					helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
					return
				}
			}
			return
		},
	})
}
