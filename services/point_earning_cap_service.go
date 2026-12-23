package services

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/roysitumorang/laukpauk/models"
	"github.com/roysitumorang/laukpauk/repositories"
)

type PointEarningCapService interface {
	FindPointEarningCaps(
		ctx context.Context,
		request *models.PointEarningCapFilter,
	) ([]*models.PointEarningCap, *models.Pagination, error)
	FindPointEarningCap(
		ctx context.Context,
		request *models.PointEarningCapFilter,
	) (*models.PointEarningCap, error)
	CreatePointEarningCap(
		ctx context.Context,
		tx pgx.Tx,
		request *models.PointEarningCap,
	) (*models.PointEarningCap, error)
	UpdatePointEarningCap(
		ctx context.Context,
		tx pgx.Tx,
		request *models.PointEarningCap,
	) (*models.PointEarningCap, error)
	SavePointEarningCap(
		ctx context.Context,
		tx pgx.Tx,
		request *models.PointEarningCap,
	) (*models.PointEarningCap, error)
}

type pointEarningCapService struct {
	pointEarningCapRepository repositories.PointEarningCapRepository
}

func NewPointEarningCapService(
	pointEarningCapRepository repositories.PointEarningCapRepository,
) PointEarningCapService {
	return &pointEarningCapService{
		pointEarningCapRepository: pointEarningCapRepository,
	}
}

func (q *pointEarningCapService) FindPointEarningCaps(
	ctx context.Context,
	request *models.PointEarningCapFilter,
) ([]*models.PointEarningCap, *models.Pagination, error) {
	pointEarningCaps, total, pages, err := q.pointEarningCapRepository.FindPointEarningCaps(ctx, request)
	if err != nil {
		return nil, nil, err
	}
	n := len(pointEarningCaps)
	rows := make([]*models.PointEarningCap, n)
	if n > 0 {
		copy(rows, pointEarningCaps)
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

func (q *pointEarningCapService) FindPointEarningCap(
	ctx context.Context,
	request *models.PointEarningCapFilter,
) (*models.PointEarningCap, error) {
	return q.pointEarningCapRepository.FindPointEarningCap(ctx, request)
}

func (q *pointEarningCapService) CreatePointEarningCap(
	ctx context.Context,
	tx pgx.Tx,
	request *models.PointEarningCap,
) (*models.PointEarningCap, error) {
	return q.pointEarningCapRepository.CreatePointEarningCap(ctx, tx, request)
}

func (q *pointEarningCapService) UpdatePointEarningCap(
	ctx context.Context,
	tx pgx.Tx,
	request *models.PointEarningCap,
) (*models.PointEarningCap, error) {
	return q.pointEarningCapRepository.UpdatePointEarningCap(ctx, tx, request)
}

func (q *pointEarningCapService) SavePointEarningCap(
	ctx context.Context,
	tx pgx.Tx,
	request *models.PointEarningCap,
) (response *models.PointEarningCap, err error) {
	if request.New() {
		response, err = q.pointEarningCapRepository.CreatePointEarningCap(ctx, tx, request)
	} else {
		response, err = q.pointEarningCapRepository.UpdatePointEarningCap(ctx, tx, request)
	}
	return response, err
}
