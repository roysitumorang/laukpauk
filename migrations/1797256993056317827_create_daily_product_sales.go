package migrations

import (
	"context"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/roysitumorang/laukpauk/helper"
)

func init() {
	Migrations = append(Migrations, Migration{
		Version:     1797256993056317827,
		Description: "create daily product sales",
		Up: func(ctx context.Context, tx pgx.Tx) (err error) {
			ctxt := "Migration-Up"
			for _, query := range []string{
				// each product's completed sales on a day: the dashboard's best-selling products
				`CREATE TABLE daily_product_sales (
					day date NOT NULL
					, product_id UUID NOT NULL
					, product_name text NOT NULL
					, orders bigint NOT NULL
					, quantity bigint NOT NULL
					, sales bigint NOT NULL
					, cost_of_goods bigint NOT NULL
					, PRIMARY KEY (day, product_id)
				)`,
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
				"DROP TABLE daily_product_sales",
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
			}
			return
		},
	})
}
