package models

import (
	"errors"
	"time"
	"uuid"
)

// The seller dashboard's statistics: one row per day of the store's time zone (time.Local), recomputed by
// StatisticService.RefreshStatistics every StatisticRefreshMinutes for today and yesterday (and by
// `laukpauk statistics rebuild` for any earlier day), so the dashboard adds up days instead of scanning orders.
//
// An order counts on the day it was placed (created), completed or cancelled; its money only counts once it is
// completed, on its completion day, at its revised amounts (after the seller's out-of-stock lines and changed
// quantities).

const (
	StatisticIntervalDay   = "day"
	StatisticIntervalMonth = "month"
	// StatisticRefreshMinutes: how often today's and yesterday's statistics are recomputed
	StatisticRefreshMinutes = 10
	// StatisticMaxDays: the longest period the dashboard answers by day; by month, StatisticMaxMonthDays
	StatisticMaxDays      = 366
	StatisticMaxMonthDays = 1830
	// StatisticAutoMonthDays: a period longer than this is answered by month when no interval is asked
	StatisticAutoMonthDays = 62
	// DateLayout: how a day is written in the statistics (YYYY-MM-DD)
	DateLayout = "2006-01-02"
	// MonthLayout: how a month is written in the dashboard's series (YYYY-MM)
	MonthLayout = "2006-01"
	// DefaultBestSellingProductsCount: setting best_selling_products_count when not set (legacy numberOfBestSellingProducts)
	DefaultBestSellingProductsCount = 10
	MaxBestSellingProductsCount     = 50
)

var (
	ErrStatisticPeriodStartInvalid = errors.New("period_start: is invalid")
	ErrStatisticPeriodEndInvalid   = errors.New("period_end: is invalid")
	ErrStatisticPeriodReversed     = errors.New("period_start: must not be after period_end")
	ErrStatisticIntervalInvalid    = errors.New("interval: must be day or month")
)

type (
	// StatisticFigures: the numbers of a day, or of a period (the days added up)
	StatisticFigures struct {
		// NewBuyers: buyer accounts created
		NewBuyers int64 `json:"new_buyers" example:"55"`
		// OrderingBuyers: buyers who placed at least one order (each counted once in a period)
		OrderingBuyers int64 `json:"ordering_buyers" example:"400"`
		// FirstTimeBuyers: buyers whose first order ever was placed then
		FirstTimeBuyers int64 `json:"first_time_buyers" example:"20"`
		// CreatedOrders: orders placed; CompletedOrders and CancelledOrders: orders completed, cancelled
		CreatedOrders int64 `json:"created_orders" example:"548"`
		// orders completed
		CompletedOrders int64 `json:"completed_orders" example:"520"`
		// orders cancelled
		CancelledOrders int64 `json:"cancelled_orders" example:"22"`
		// GrossSales (Penjualan): the completed orders' goods at their selling prices, after the seller's revisions
		GrossSales int64 `json:"gross_sales" example:"43840000"`
		// DeliveryFees (Ongkir): the delivery the buyers were charged
		DeliveryFees int64 `json:"delivery_fees" example:"5480000"`
		// Discounts (Diskon): what the store gave off: promotions, vouchers and points (the buyer's wallet is the
		// buyer's own money, not a discount)
		Discounts int64 `json:"discounts" example:"1200000"`
		// Revenue (Pendapatan): GrossSales + DeliveryFees - Discounts, what the buyers paid for the orders
		Revenue int64 `json:"revenue" example:"49320000"`
		// CostOfGoods (Modal): the goods' cost prices (Harga modal) times the quantities sold
		CostOfGoods int64 `json:"cost_of_goods" example:"30000000"`
		// DeliveryCosts (Biaya kirim): what delivering the orders actually cost (entered when shipping)
		DeliveryCosts int64 `json:"delivery_costs" example:"5480000"`
		// PaymentFees (Biaya pembayaran): the payment gateway's fees
		PaymentFees int64 `json:"payment_fees" example:"340000"`
		// GrossProfit (Laba kotor): GrossSales - CostOfGoods, the margin on the goods before discounts and costs
		GrossProfit int64 `json:"gross_profit" example:"13840000"`
		// NetProfit (Laba bersih): Revenue - CostOfGoods - DeliveryCosts - PaymentFees
		NetProfit int64 `json:"net_profit" example:"13500000"`
	}

	// DailyStatistic: the figures of one day (Date, YYYY-MM-DD) or, in a series by month, one month (YYYY-MM)
	DailyStatistic struct {
		// the day (bucket start)
		Date string `json:"date" example:"2026-12-19"`
		StatisticFigures
		UpdatedAt *NanoTime `json:"-"`
	}

	// ProductSales: one product's completed sales on a day, or in a period
	ProductSales struct {
		// the product
		ProductID uuid.UUID `json:"product_id" example:"01a28efa-e842-722b-b2f9-ddc3edab080d"`
		// the product's name, copied
		ProductName string `json:"product_name" example:"Ayam Potong Segar"`
		// Orders: completed orders holding the product
		Orders int64 `json:"orders" example:"18"`
		// units sold
		Quantity int64 `json:"quantity" example:"36"`
		// rupiah
		Sales int64 `json:"sales" example:"360000"`
		// cost price of what was sold, rupiah
		CostOfGoods int64 `json:"cost_of_goods" example:"30000000"`
	}

	// DailyBuyer: a buyer who placed an order on a day, and whether it was their first ever
	DailyBuyer struct {
		UserID     uuid.UUID
		FirstOrder bool
	}

	// CompletedTransactionSums: the money of the orders completed in a span of time
	CompletedTransactionSums struct {
		Count, GrossSales, DeliveryFees, Paid, DeliveryCosts, PaymentFees int64
	}

	// Dashboard answers GET /v1/seller/dashboard
	Dashboard struct {
		// first day
		PeriodStart string `json:"period_start" example:"2026-12-01"`
		// last day
		PeriodEnd string `json:"period_end" example:"2026-12-31"`
		// day or month
		Interval string `json:"interval" example:"day"`
		// the whole period
		Totals StatisticFigures `json:"totals"`
		// AverageOrderValue: Revenue / CompletedOrders (0 without completed orders)
		AverageOrderValue int64 `json:"average_order_value" example:"94846"`
		// the period of the same length just before, to compare with
		PreviousPeriodStart string `json:"previous_period_start" example:"2026-11-01"`
		PreviousPeriodEnd   string `json:"previous_period_end" example:"2026-11-30"`
		// the same figures for the period just before, to compare
		Previous StatisticFigures `json:"previous"`
		// Series: every day (or month) of the period, in order, zeros where nothing happened
		Series []*DailyStatistic `json:"series"`
		// BestSellingProducts: the setting's best_selling_products_count products completed in the most orders
		BestSellingProducts []*ProductSales `json:"best_selling_products"`
		// UpdatedAt: when the period's statistics were last recomputed (null before the first time)
		UpdatedAt *NanoTime `json:"updated_at" example:"2026-12-19T03:15:00Z"`
	}
)

// Add adds another day's (or period's) figures, OrderingBuyers included (a caller counting buyers once per
// period sets it afterwards)
func (q *StatisticFigures) Add(other *StatisticFigures) {
	q.NewBuyers += other.NewBuyers
	q.OrderingBuyers += other.OrderingBuyers
	q.FirstTimeBuyers += other.FirstTimeBuyers
	q.CreatedOrders += other.CreatedOrders
	q.CompletedOrders += other.CompletedOrders
	q.CancelledOrders += other.CancelledOrders
	q.GrossSales += other.GrossSales
	q.DeliveryFees += other.DeliveryFees
	q.Discounts += other.Discounts
	q.Revenue += other.Revenue
	q.CostOfGoods += other.CostOfGoods
	q.DeliveryCosts += other.DeliveryCosts
	q.PaymentFees += other.PaymentFees
	q.GrossProfit += other.GrossProfit
	q.NetProfit += other.NetProfit
}

// SetMoney fills the money figures from the completed orders' sums and their goods' cost
func (q *StatisticFigures) SetMoney(sums *CompletedTransactionSums, costOfGoods int64) {
	q.CompletedOrders = sums.Count
	q.GrossSales = sums.GrossSales
	q.DeliveryFees = sums.DeliveryFees
	// what was paid (money and wallet) is the goods and delivery less what the store gave off
	q.Revenue = sums.Paid
	q.Discounts = sums.GrossSales + sums.DeliveryFees - sums.Paid
	q.CostOfGoods = costOfGoods
	q.DeliveryCosts = sums.DeliveryCosts
	q.PaymentFees = sums.PaymentFees
	q.GrossProfit = sums.GrossSales - costOfGoods
	q.NetProfit = q.Revenue - costOfGoods - sums.DeliveryCosts - sums.PaymentFees
}

// DayStart: the start (00:00 in the store's time zone) of the day t falls on
func DayStart(t time.Time) time.Time {
	t = t.In(time.Local)
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.Local)
}

// StatisticPeriod: the days a dashboard request covers, in the store's time zone
type StatisticPeriod struct {
	Start, End time.Time // both 00:00, End included
	Interval   string
}

// ParseStatisticPeriod reads period_start and period_end (RFC 3339, both required) and interval (day, month, or
// empty: by day up to StatisticAutoMonthDays days, else by month). Only their days count: a time of day is ignored.
func ParseStatisticPeriod(periodStart, periodEnd, interval string) (*StatisticPeriod, error) {
	start, err := time.Parse(time.RFC3339, periodStart)
	if err != nil {
		return nil, ErrStatisticPeriodStartInvalid
	}
	end, err := time.Parse(time.RFC3339, periodEnd)
	if err != nil {
		return nil, ErrStatisticPeriodEndInvalid
	}
	response := &StatisticPeriod{Start: DayStart(start), End: DayStart(end), Interval: interval}
	if response.Start.After(response.End) {
		return nil, ErrStatisticPeriodReversed
	}
	days := response.Days()
	switch interval {
	case "":
		response.Interval = StatisticIntervalDay
		if days > StatisticAutoMonthDays {
			response.Interval = StatisticIntervalMonth
		}
	case StatisticIntervalDay, StatisticIntervalMonth:
	default:
		return nil, ErrStatisticIntervalInvalid
	}
	if response.Interval == StatisticIntervalDay && days > StatisticMaxDays {
		return nil, errors.New("period_end: by day, a period is at most 366 days")
	}
	if days > StatisticMaxMonthDays {
		return nil, errors.New("period_end: a period is at most 1830 days")
	}
	return response, nil
}

// Days: how many days the period covers
func (q *StatisticPeriod) Days() int {
	// whole days between two midnights, safe across a daylight-saving change
	return int(q.End.Sub(q.Start).Round(24*time.Hour)/(24*time.Hour)) + 1
}

// Previous: the period of the same length that ends the day before this one starts
func (q *StatisticPeriod) Previous() *StatisticPeriod {
	end := q.Start.AddDate(0, 0, -1)
	return &StatisticPeriod{Start: end.AddDate(0, 0, 1-q.Days()), End: end, Interval: q.Interval}
}
