package services

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/roysitumorang/laukpauk/models"
	"github.com/roysitumorang/laukpauk/repositories"
)

type (
	NotificationTargetService interface {
		FindNotificationTargets(
			ctx context.Context,
			request *models.NotificationTargetFilter,
		) ([]*models.NotificationTarget, *models.Pagination, error)
		FindNotificationTarget(
			ctx context.Context,
			request *models.NotificationTargetFilter,
		) (*models.NotificationTarget, error)
		SaveNotificationTarget(
			ctx context.Context,
			tx pgx.Tx,
			request *models.NotificationTarget,
		) (*models.NotificationTarget, error)
		DeleteNotificationTarget(
			ctx context.Context,
			tx pgx.Tx,
			request *models.NotificationTargetFilter,
		) (int64, error)
	}

	notificationTargetService struct {
		notificationTargetRepository repositories.NotificationTargetRepository
	}
)

func NewNotificationTargetService(
	notificationTargetRepository repositories.NotificationTargetRepository,
) NotificationTargetService {
	return &notificationTargetService{
		notificationTargetRepository: notificationTargetRepository,
	}
}

func (q *notificationTargetService) FindNotificationTargets(
	ctx context.Context,
	request *models.NotificationTargetFilter,
) ([]*models.NotificationTarget, *models.Pagination, error) {
	notificationTargets, total, pages, err := q.notificationTargetRepository.FindNotificationTargets(ctx, request)
	if err != nil {
		return nil, nil, err
	}
	n := len(notificationTargets)
	rows := make([]*models.NotificationTarget, n)
	if n > 0 {
		copy(rows, notificationTargets)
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

func (q *notificationTargetService) FindNotificationTarget(
	ctx context.Context,
	request *models.NotificationTargetFilter,
) (*models.NotificationTarget, error) {
	return q.notificationTargetRepository.FindNotificationTarget(ctx, request)
}

func (q *notificationTargetService) SaveNotificationTarget(
	ctx context.Context,
	tx pgx.Tx,
	request *models.NotificationTarget,
) (*models.NotificationTarget, error) {
	return q.notificationTargetRepository.SaveNotificationTarget(ctx, tx, request)
}

func (q *notificationTargetService) DeleteNotificationTarget(
	ctx context.Context,
	tx pgx.Tx,
	request *models.NotificationTargetFilter,
) (int64, error) {
	return q.notificationTargetRepository.DeleteNotificationTarget(ctx, tx, request)
}
