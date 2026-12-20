package services

import (
	"context"
	"errors"
	"log/slog"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/roysitumorang/laukpauk/helper"
	"github.com/roysitumorang/laukpauk/models"
	"github.com/roysitumorang/laukpauk/repositories"
)

type (
	// StatisticService computes and answers the seller dashboard's statistics (models.StatisticFigures)
	StatisticService interface {
		// RefreshStatistics recomputes today's and yesterday's statistics (yesterday's: an order completed or
		// cancelled just after midnight may still change it)
		RefreshStatistics(ctx context.Context) error
		// RebuildStatistics recomputes every day from `from` (nil: the first order's day) to today; answers the
		// days recomputed
		RebuildStatistics(ctx context.Context, from *time.Time) (int, error)
		// FindDashboard answers the dashboard of a period
		FindDashboard(ctx context.Context, period *models.StatisticPeriod) (*models.Dashboard, error)
	}

	statisticService struct {
		statisticRepository   repositories.StatisticRepository
		transactionRepository repositories.TransactionRepository
		userRepository        repositories.UserRepository
		settingRepository     repositories.SettingRepository
	}
)

func NewStatisticService(
	statisticRepository repositories.StatisticRepository,
	transactionRepository repositories.TransactionRepository,
	userRepository repositories.UserRepository,
	settingRepository repositories.SettingRepository,
) StatisticService {
	return &statisticService{
		statisticRepository:   statisticRepository,
		transactionRepository: transactionRepository,
		userRepository:        userRepository,
		settingRepository:     settingRepository,
	}
}

func (q *statisticService) RefreshStatistics(ctx context.Context) error {
	today := models.DayStart(time.Now())
	for _, day := range []time.Time{today.AddDate(0, 0, -1), today} {
		if err := q.refreshDay(ctx, day); err != nil {
			return err
		}
	}
	return nil
}

func (q *statisticService) RebuildStatistics(ctx context.Context, from *time.Time) (int, error) {
	ctxt := "StatisticService-RebuildStatistics"
	if from == nil {
		first, err := q.transactionRepository.FindFirstTransactionTime(ctx)
		if err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindFirstTransactionTime")
			return 0, err
		}
		if first == nil {
			return 0, nil
		}
		from = &first.Time
	}
	today := models.DayStart(time.Now())
	var days int
	for day := models.DayStart(*from); !day.After(today); day = day.AddDate(0, 0, 1) {
		if err := q.refreshDay(ctx, day); err != nil {
			return days, err
		}
		days++
	}
	return days, nil
}

// refreshDay recomputes one day (00:00 of the store's time zone) from the orders and accounts
func (q *statisticService) refreshDay(ctx context.Context, day time.Time) error {
	ctxt := "StatisticService-refreshDay"
	start := models.NanoTime{Time: day}
	end := models.NanoTime{Time: day.AddDate(0, 0, 1)}
	var figures models.StatisticFigures
	var err error
	if figures.NewBuyers, err = q.userRepository.CountBuyersCreated(ctx, start, end); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCountBuyersCreated")
		return err
	}
	orderCounts, err := q.transactionRepository.FindBuyerOrderCounts(ctx, start, end)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindBuyerOrderCounts")
		return err
	}
	userIDs := make([]uuid.UUID, 0, len(orderCounts))
	for userID, count := range orderCounts {
		userIDs = append(userIDs, userID)
		figures.CreatedOrders += count
	}
	orderedBefore, err := q.transactionRepository.FindBuyersOrderedBefore(ctx, userIDs, start)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindBuyersOrderedBefore")
		return err
	}
	buyers := make([]*models.DailyBuyer, 0, len(userIDs))
	for _, userID := range userIDs {
		_, before := orderedBefore[userID]
		buyers = append(buyers, &models.DailyBuyer{UserID: userID, FirstOrder: !before})
		if !before {
			figures.FirstTimeBuyers++
		}
	}
	figures.OrderingBuyers = int64(len(buyers))
	sums, err := q.transactionRepository.SumCompletedTransactions(ctx, start, end)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrSumCompletedTransactions")
		return err
	}
	productSales, err := q.transactionRepository.SumProductSales(ctx, start, end)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrSumProductSales")
		return err
	}
	var costOfGoods int64
	for _, sales := range productSales {
		costOfGoods += sales.CostOfGoods
	}
	figures.SetMoney(sums, costOfGoods)
	if figures.CancelledOrders, err = q.transactionRepository.CountCancelledTransactions(ctx, start, end); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCountCancelledTransactions")
		return err
	}
	tx, err := repositories.BeginTx(ctx)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrBeginTx")
		return err
	}
	defer func() {
		if errRollback := tx.Rollback(ctx); errRollback != nil && !errors.Is(errRollback, pgx.ErrTxClosed) {
			helper.Log(ctx, slog.LevelError, errRollback.Error(), ctxt, "ErrRollback")
		}
	}()
	if err = q.statisticRepository.SaveDailyStatistic(
		ctx,
		tx,
		day.Format(models.DateLayout),
		&figures,
		buyers,
		productSales,
		models.NanoTime{Time: time.Now()},
	); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrSaveDailyStatistic")
		return err
	}
	if err = tx.Commit(ctx); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCommit")
		return err
	}
	return nil
}

func (q *statisticService) FindDashboard(ctx context.Context, period *models.StatisticPeriod) (*models.Dashboard, error) {
	ctxt := "StatisticService-FindDashboard"
	setting, err := q.settingRepository.FindSetting(ctx)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindSetting")
		return nil, err
	}
	previous := period.Previous()
	response := &models.Dashboard{
		PeriodStart:         period.Start.Format(models.DateLayout),
		PeriodEnd:           period.End.Format(models.DateLayout),
		Interval:            period.Interval,
		PreviousPeriodStart: previous.Start.Format(models.DateLayout),
		PreviousPeriodEnd:   previous.End.Format(models.DateLayout),
	}
	days, err := q.statisticRepository.FindDailyStatistics(ctx, response.PeriodStart, response.PeriodEnd)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindDailyStatistics")
		return nil, err
	}
	if response.Totals, err = q.periodTotals(ctx, response.PeriodStart, response.PeriodEnd, days); err != nil {
		return nil, err
	}
	if response.Totals.CompletedOrders > 0 {
		response.AverageOrderValue = response.Totals.Revenue / response.Totals.CompletedOrders
	}
	previousDays, err := q.statisticRepository.FindDailyStatistics(ctx, response.PreviousPeriodStart, response.PreviousPeriodEnd)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindDailyStatistics")
		return nil, err
	}
	if response.Previous, err = q.periodTotals(ctx, response.PreviousPeriodStart, response.PreviousPeriodEnd, previousDays); err != nil {
		return nil, err
	}
	for _, day := range days {
		if day.UpdatedAt != nil && (response.UpdatedAt == nil || day.UpdatedAt.After(response.UpdatedAt.Time)) {
			response.UpdatedAt = day.UpdatedAt
		}
	}
	if response.Series, err = q.series(ctx, period, days); err != nil {
		return nil, err
	}
	limit := int(setting.BestSellingProductsCount)
	if limit < 1 {
		limit = models.DefaultBestSellingProductsCount
	}
	if response.BestSellingProducts, err = q.statisticRepository.FindBestSellingProducts(
		ctx,
		response.PeriodStart,
		response.PeriodEnd,
		limit,
	); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindBestSellingProducts")
		return nil, err
	}
	if response.BestSellingProducts == nil {
		response.BestSellingProducts = []*models.ProductSales{}
	}
	return response, nil
}

// periodTotals adds up the days, counting each ordering buyer once in the period
func (q *statisticService) periodTotals(
	ctx context.Context,
	start,
	end string,
	days []*models.DailyStatistic,
) (models.StatisticFigures, error) {
	ctxt := "StatisticService-periodTotals"
	var response models.StatisticFigures
	for _, day := range days {
		response.Add(&day.StatisticFigures)
	}
	var err error
	if response.OrderingBuyers, err = q.statisticRepository.CountOrderingBuyers(ctx, start, end); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCountOrderingBuyers")
	}
	return response, err
}

// series answers every day (or month) of the period in order, zeros where there are no statistics; a month counts
// each ordering buyer once
func (q *statisticService) series(
	ctx context.Context,
	period *models.StatisticPeriod,
	days []*models.DailyStatistic,
) ([]*models.DailyStatistic, error) {
	byDate := make(map[string]*models.DailyStatistic, len(days))
	for _, day := range days {
		byDate[day.Date] = day
	}
	var response []*models.DailyStatistic
	if period.Interval == models.StatisticIntervalDay {
		for day := period.Start; !day.After(period.End); day = day.AddDate(0, 0, 1) {
			date := day.Format(models.DateLayout)
			if statistic, ok := byDate[date]; ok {
				response = append(response, statistic)
			} else {
				response = append(response, &models.DailyStatistic{Date: date})
			}
		}
		return response, nil
	}
	months := map[string]*models.DailyStatistic{}
	for _, day := range days {
		month := day.Date[:len(models.MonthLayout)]
		statistic, ok := months[month]
		if !ok {
			statistic = &models.DailyStatistic{Date: month}
			months[month] = statistic
		}
		statistic.Add(&day.StatisticFigures)
	}
	for month := time.Date(period.Start.Year(), period.Start.Month(), 1, 0, 0, 0, 0, time.Local); !month.After(period.End); month = month.AddDate(0, 1, 0) {
		key := month.Format(models.MonthLayout)
		statistic, ok := months[key]
		if !ok {
			response = append(response, &models.DailyStatistic{Date: key})
			continue
		}
		// the month's part of the period: each ordering buyer once
		start := month
		if start.Before(period.Start) {
			start = period.Start
		}
		end := month.AddDate(0, 1, -1)
		if end.After(period.End) {
			end = period.End
		}
		var err error
		if statistic.OrderingBuyers, err = q.statisticRepository.CountOrderingBuyers(
			ctx,
			start.Format(models.DateLayout),
			end.Format(models.DateLayout),
		); err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), "StatisticService-series", "ErrCountOrderingBuyers")
			return nil, err
		}
		response = append(response, statistic)
	}
	return response, nil
}
