package migrations

import (
	"context"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/roysitumorang/laukpauk/helper"
)

func init() {
	Migrations[1797256991056317827] = Migration{
		Version: 1797256991056317827,
		Up: func(ctx context.Context, tx pgx.Tx) (err error) {
			ctxt := "Migration-Up"
			for _, query := range []string{
				// the seller dashboard's numbers, one row per day of the store's time zone (models.StatisticFigures),
				// recomputed for today and yesterday every few minutes and by `laukpauk statistics rebuild`
				`CREATE TABLE daily_statistics (
					day date NOT NULL PRIMARY KEY
					, new_buyers bigint NOT NULL
					, ordering_buyers bigint NOT NULL
					, first_time_buyers bigint NOT NULL
					, created_orders bigint NOT NULL
					, completed_orders bigint NOT NULL
					, cancelled_orders bigint NOT NULL
					, gross_sales bigint NOT NULL
					, delivery_fees bigint NOT NULL
					, discounts bigint NOT NULL
					, revenue bigint NOT NULL
					, cost_of_goods bigint NOT NULL
					, delivery_costs bigint NOT NULL
					, payment_fees bigint NOT NULL
					, gross_profit bigint NOT NULL
					, net_profit bigint NOT NULL
					, updated_at bigint NOT NULL
				)`,
				// the buyers who placed an order on a day: a period counts each of them once
				`CREATE TABLE daily_buyers (
					day date NOT NULL
					, user_id UUID NOT NULL
					, first_order BOOLEAN NOT NULL
					, PRIMARY KEY (day, user_id)
				)`,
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
			if _, err = tx.Exec(ctx, "DROP TABLE daily_product_sales, daily_buyers, daily_statistics"); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
			}
			return
		},
	}
}
