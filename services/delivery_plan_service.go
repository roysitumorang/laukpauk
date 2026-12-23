package services

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/roysitumorang/laukpauk/helper"
	"github.com/roysitumorang/laukpauk/models"
	"github.com/roysitumorang/laukpauk/repositories"
)

type (
	DeliveryPlanService interface {
		FindDeliveryPlans(
			ctx context.Context,
			request *models.DeliveryPlanFilter,
		) ([]*models.DeliveryPlan, *models.Pagination, error)
		FindDeliveryPlan(
			ctx context.Context,
			request *models.DeliveryPlanFilter,
		) (*models.DeliveryPlan, error)
		CreateDeliveryPlan(
			ctx context.Context,
			tx pgx.Tx,
			request *models.DeliveryPlan,
		) (*models.DeliveryPlan, error)
		UpdateDeliveryPlan(
			ctx context.Context,
			tx pgx.Tx,
			request *models.DeliveryPlan,
		) (*models.DeliveryPlan, error)
		AutoUpdateDate(ctx context.Context) error
	}

	deliveryPlanService struct {
		deliveryPlanRepository repositories.DeliveryPlanRepository
	}
)

func NewDeliveryPlanService(
	deliveryPlanRepository repositories.DeliveryPlanRepository,
) DeliveryPlanService {
	return &deliveryPlanService{
		deliveryPlanRepository: deliveryPlanRepository,
	}
}

func (q *deliveryPlanService) FindDeliveryPlans(
	ctx context.Context,
	request *models.DeliveryPlanFilter,
) ([]*models.DeliveryPlan, *models.Pagination, error) {
	deliveryPlans, total, pages, err := q.deliveryPlanRepository.FindDeliveryPlans(ctx, request)
	if err != nil {
		return nil, nil, err
	}
	n := len(deliveryPlans)
	rows := make([]*models.DeliveryPlan, n)
	if n > 0 {
		copy(rows, deliveryPlans)
	}
	pagination, err := models.NewPagination(
		total,
		pages,
		request.Limit,
		request.Page,
		request.PaginationURL,
		request.UrlValues,
	)
	if err != nil {
		return nil, nil, err
	}
	return rows, pagination, nil
}

func (q *deliveryPlanService) FindDeliveryPlan(
	ctx context.Context,
	request *models.DeliveryPlanFilter,
) (*models.DeliveryPlan, error) {
	return q.deliveryPlanRepository.FindDeliveryPlan(ctx, request)
}

func (q *deliveryPlanService) CreateDeliveryPlan(
	ctx context.Context,
	tx pgx.Tx,
	request *models.DeliveryPlan,
) (*models.DeliveryPlan, error) {
	return q.deliveryPlanRepository.CreateDeliveryPlan(ctx, tx, request)
}

func (q *deliveryPlanService) UpdateDeliveryPlan(
	ctx context.Context,
	tx pgx.Tx,
	request *models.DeliveryPlan,
) (*models.DeliveryPlan, error) {
	return q.deliveryPlanRepository.UpdateDeliveryPlan(ctx, tx, request)
}

func (q *deliveryPlanService) AutoUpdateDate(ctx context.Context) error {
	ctxt := "DeliveryPlanService-AutoUpdateDate"
	now := time.Now().In(time.Local)
	weekday := models.DeliveryWeekdayWeekdays
	if wd := now.Weekday(); wd == time.Sunday ||
		wd == time.Friday ||
		wd == time.Saturday {
		weekday = models.DeliveryWeekday(wd)
	}
	deliveryPlans, _, _, err := q.deliveryPlanRepository.FindDeliveryPlans(
		ctx,
		models.NewDeliveryPlanFilter().
			WithDeliveryWeekdays(weekday),
	)
	if err != nil {
		return err
	}
	var request []*models.DeliveryPlan
	for _, deliveryPlan := range deliveryPlans {
		if deliveryPlan.TransactionWindowMin.Time.In(time.Local).Format(time.DateOnly) == now.Format(time.DateOnly) {
			continue
		}
		if err = deliveryPlan.Validate(); err != nil {
			return err
		}
		deliveryPlan.UpdatedAt = models.NanoTime{Time: now}
		request = append(request, deliveryPlan)
	}
	if len(request) == 0 {
		return nil
	}
	tx, err := repositories.BeginTx(ctx)
	if err != nil {
		return err
	}
	defer func(ctx context.Context) {
		if err = tx.Rollback(ctx); errors.Is(err, pgx.ErrTxClosed) {
			err = nil
		}
		if err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrRollback")
		}
	}(ctx)
	for i := range request {
		if _, err = q.deliveryPlanRepository.UpdateDeliveryPlan(ctx, tx, request[i]); err != nil {
			return err
		}
	}
	if err = tx.Commit(ctx); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCommit")
		return helper.Unexpected(err)
	}
	return nil
}
