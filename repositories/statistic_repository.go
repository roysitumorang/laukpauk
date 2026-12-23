package repositories

import (
	"context"
	"fmt"
	"log/slog"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/roysitumorang/laukpauk/helper"
	"github.com/roysitumorang/laukpauk/models"
)

// StatisticRepository keeps the seller dashboard's statistics: daily_statistics, daily_buyers and
// daily_product_sales, one day (YYYY-MM-DD, the store's time zone) at a time
type StatisticRepository interface {
	// SaveDailyStatistic replaces a day's statistics, buyers and product sales
	SaveDailyStatistic(
		ctx context.Context,
		tx pgx.Tx,
		day string,
		figures *models.StatisticFigures,
		buyers []*models.DailyBuyer,
		productSales []*models.ProductSales,
		now models.NanoTime,
	) error
	// FindDailyStatistics answers the days of [start, end] that have statistics, in order
	FindDailyStatistics(ctx context.Context, start, end string) ([]*models.DailyStatistic, error)
	// CountOrderingBuyers counts the buyers who ordered in [start, end], each once
	CountOrderingBuyers(ctx context.Context, start, end string) (int64, error)
	// FindBestSellingProducts answers the products completed in the most orders in [start, end]
	FindBestSellingProducts(ctx context.Context, start, end string, limit int) ([]*models.ProductSales, error)
}

type statisticRepository struct {
	dbRead,
	dbWrite *pgxpool.Pool
}

func NewStatisticRepository(
	dbRead,
	dbWrite *pgxpool.Pool,
) StatisticRepository {
	return &statisticRepository{
		dbRead:  dbRead,
		dbWrite: dbWrite,
	}
}

func (q *statisticRepository) SaveDailyStatistic(
	ctx context.Context,
	tx pgx.Tx,
	day string,
	figures *models.StatisticFigures,
	buyers []*models.DailyBuyer,
	productSales []*models.ProductSales,
	now models.NanoTime,
) error {
	ctxt := "StatisticRepository-SaveDailyStatistic"
	if _, err := tx.Exec(
		ctx,
		`INSERT INTO daily_statistics (
			day
			, new_buyers
			, ordering_buyers
			, first_time_buyers
			, created_orders
			, completed_orders
			, cancelled_orders
			, gross_sales
			, delivery_fees
			, discounts
			, revenue
			, cost_of_goods
			, delivery_costs
			, payment_fees
			, gross_profit
			, net_profit
			, updated_at
		) VALUES ($1::date, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17)
		ON CONFLICT (day) DO UPDATE SET
			new_buyers = EXCLUDED.new_buyers
			, ordering_buyers = EXCLUDED.ordering_buyers
			, first_time_buyers = EXCLUDED.first_time_buyers
			, created_orders = EXCLUDED.created_orders
			, completed_orders = EXCLUDED.completed_orders
			, cancelled_orders = EXCLUDED.cancelled_orders
			, gross_sales = EXCLUDED.gross_sales
			, delivery_fees = EXCLUDED.delivery_fees
			, discounts = EXCLUDED.discounts
			, revenue = EXCLUDED.revenue
			, cost_of_goods = EXCLUDED.cost_of_goods
			, delivery_costs = EXCLUDED.delivery_costs
			, payment_fees = EXCLUDED.payment_fees
			, gross_profit = EXCLUDED.gross_profit
			, net_profit = EXCLUDED.net_profit
			, updated_at = EXCLUDED.updated_at`,
		day,
		figures.NewBuyers,
		figures.OrderingBuyers,
		figures.FirstTimeBuyers,
		figures.CreatedOrders,
		figures.CompletedOrders,
		figures.CancelledOrders,
		figures.GrossSales,
		figures.DeliveryFees,
		figures.Discounts,
		figures.Revenue,
		figures.CostOfGoods,
		figures.DeliveryCosts,
		figures.PaymentFees,
		figures.GrossProfit,
		figures.NetProfit,
		now,
	); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
		return helper.Unexpected(err)
	}
	for _, table := range []string{"daily_buyers", "daily_product_sales"} {
		if _, err := tx.Exec(ctx, "DELETE FROM "+table+" WHERE day = $1::date", day); err != nil {
			helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
			return helper.Unexpected(err)
		}
	}
	if len(buyers) > 0 {
		var sb strings.Builder
		_, _ = sb.WriteString("INSERT INTO daily_buyers (day, user_id, first_order) VALUES ")
		params := make([]any, 0, len(buyers)*2+1)
		params = append(params, day)
		for i, buyer := range buyers {
			if i > 0 {
				_, _ = sb.WriteString(", ")
			}
			params = append(params, buyer.UserID, buyer.FirstOrder)
			_, _ = fmt.Fprintf(&sb, "($1::date, $%d, $%d)", len(params)-1, len(params))
		}
		if _, err := tx.Exec(ctx, sb.String(), params...); err != nil {
			helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
			return helper.Unexpected(err)
		}
	}
	if len(productSales) > 0 {
		var sb strings.Builder
		_, _ = sb.WriteString(
			"INSERT INTO daily_product_sales (day, product_id, product_name, orders, quantity, sales, cost_of_goods) VALUES ",
		)
		params := make([]any, 0, len(productSales)*6+1)
		params = append(params, day)
		for i, sales := range productSales {
			if i > 0 {
				_, _ = sb.WriteString(", ")
			}
			params = append(params, sales.ProductID, sales.ProductName, sales.Orders, sales.Quantity, sales.Sales, sales.CostOfGoods)
			n := len(params)
			_, _ = fmt.Fprintf(&sb, "($1::date, $%d, $%d, $%d, $%d, $%d, $%d)", n-5, n-4, n-3, n-2, n-1, n)
		}
		if _, err := tx.Exec(ctx, sb.String(), params...); err != nil {
			helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
			return helper.Unexpected(err)
		}
	}
	return nil
}

func (q *statisticRepository) FindDailyStatistics(ctx context.Context, start, end string) ([]*models.DailyStatistic, error) {
	ctxt := "StatisticRepository-FindDailyStatistics"
	rows, err := q.dbRead.Query(
		ctx,
		`SELECT
			to_char(day, 'YYYY-MM-DD') AS date
			, new_buyers
			, ordering_buyers
			, first_time_buyers
			, created_orders
			, completed_orders
			, cancelled_orders
			, gross_sales
			, delivery_fees
			, discounts
			, revenue
			, cost_of_goods
			, delivery_costs
			, payment_fees
			, gross_profit
			, net_profit
			, updated_at
		FROM daily_statistics
		WHERE day BETWEEN $1::date AND $2::date
		ORDER BY day`,
		start,
		end,
	)
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrQuery")
		return nil, helper.Unexpected(err)
	}
	response, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[models.DailyStatistic])
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrCollectRows")
		return nil, helper.Unexpected(err)
	}
	return response, nil
}

func (q *statisticRepository) CountOrderingBuyers(ctx context.Context, start, end string) (int64, error) {
	ctxt := "StatisticRepository-CountOrderingBuyers"
	rows, err := q.dbRead.Query(
		ctx,
		"SELECT COUNT(DISTINCT user_id) FROM daily_buyers WHERE day BETWEEN $1::date AND $2::date",
		start,
		end,
	)
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrQuery")
		return 0, helper.Unexpected(err)
	}
	response, err := pgx.CollectOneRow(rows, pgx.RowTo[int64])
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrCollectOneRow")
		return 0, helper.Unexpected(err)
	}
	return response, nil
}

func (q *statisticRepository) FindBestSellingProducts(
	ctx context.Context,
	start,
	end string,
	limit int,
) ([]*models.ProductSales, error) {
	ctxt := "StatisticRepository-FindBestSellingProducts"
	rows, err := q.dbRead.Query(
		ctx,
		`SELECT
			product_id
			, MAX(product_name) AS product_name
			, SUM(orders) AS orders
			, SUM(quantity) AS quantity
			, SUM(sales) AS sales
			, SUM(cost_of_goods) AS cost_of_goods
		FROM daily_product_sales
		WHERE day BETWEEN $1::date AND $2::date
		GROUP BY product_id
		ORDER BY SUM(orders) DESC, SUM(sales) DESC, MAX(product_name)
		LIMIT $3`,
		start,
		end,
		limit,
	)
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrQuery")
		return nil, helper.Unexpected(err)
	}
	response, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[models.ProductSales])
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrCollectRows")
		return nil, helper.Unexpected(err)
	}
	return response, nil
}
