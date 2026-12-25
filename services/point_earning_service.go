package services

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/roysitumorang/laukpauk/models"
	"github.com/roysitumorang/laukpauk/repositories"
)

type PointEarningService interface {
	FindPointEarnings(
		ctx context.Context,
		request *models.PointEarningFilter,
	) ([]*models.PointEarning, *models.Pagination, error)
	FindPointEarning(
		ctx context.Context,
		request *models.PointEarningFilter,
	) (*models.PointEarning, error)
	CreatePointEarning(
		ctx context.Context,
		tx pgx.Tx,
		request *models.PointEarning,
	) (*models.PointEarning, error)
	UpdatePointEarning(
		ctx context.Context,
		tx pgx.Tx,
		request *models.PointEarning,
	) (*models.PointEarning, error)
	SavePointEarning(
		ctx context.Context,
		tx pgx.Tx,
		request *models.PointEarning,
	) (*models.PointEarning, error)
}

type pointEarningService struct {
	pointEarningRepository repositories.PointEarningRepository
}

func NewPointEarningService(
	pointEarningRepository repositories.PointEarningRepository,
) PointEarningService {
	return &pointEarningService{
		pointEarningRepository: pointEarningRepository,
	}
}

func (q *pointEarningService) FindPointEarnings(
	ctx context.Context,
	request *models.PointEarningFilter,
) ([]*models.PointEarning, *models.Pagination, error) {
	pointEarnings, total, pages, err := q.pointEarningRepository.FindPointEarnings(ctx, request)
	if err != nil {
		return nil, nil, err
	}
	n := len(pointEarnings)
	rows := make([]*models.PointEarning, n)
	if n > 0 {
		copy(rows, pointEarnings)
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

func (q *pointEarningService) FindPointEarning(
	ctx context.Context,
	request *models.PointEarningFilter,
) (*models.PointEarning, error) {
	return q.pointEarningRepository.FindPointEarning(ctx, request)
}

func (q *pointEarningService) CreatePointEarning(
	ctx context.Context,
	tx pgx.Tx,
	request *models.PointEarning,
) (*models.PointEarning, error) {
	return q.pointEarningRepository.CreatePointEarning(ctx, tx, request)
}

func (q *pointEarningService) UpdatePointEarning(
	ctx context.Context,
	tx pgx.Tx,
	request *models.PointEarning,
) (*models.PointEarning, error) {
	return q.pointEarningRepository.UpdatePointEarning(ctx, tx, request)
}

func (q *pointEarningService) SavePointEarning(
	ctx context.Context,
	tx pgx.Tx,
	request *models.PointEarning,
) (response *models.PointEarning, err error) {
	if request.New() {
		response, err = q.pointEarningRepository.CreatePointEarning(ctx, tx, request)
	} else {
		response, err = q.pointEarningRepository.UpdatePointEarning(ctx, tx, request)
	}
	return response, err
}
