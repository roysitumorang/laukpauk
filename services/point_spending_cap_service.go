package services

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/roysitumorang/laukpauk/models"
	"github.com/roysitumorang/laukpauk/repositories"
)

type PointSpendingCapService interface {
	FindPointSpendingCaps(
		ctx context.Context,
		request *models.PointSpendingCapFilter,
	) ([]*models.PointSpendingCap, *models.Pagination, error)
	FindPointSpendingCap(
		ctx context.Context,
		request *models.PointSpendingCapFilter,
	) (*models.PointSpendingCap, error)
	CreatePointSpendingCap(
		ctx context.Context,
		tx pgx.Tx,
		request *models.PointSpendingCap,
	) (*models.PointSpendingCap, error)
	UpdatePointSpendingCap(
		ctx context.Context,
		tx pgx.Tx,
		request *models.PointSpendingCap,
	) (*models.PointSpendingCap, error)
	SavePointSpendingCap(
		ctx context.Context,
		tx pgx.Tx,
		request *models.PointSpendingCap,
	) (*models.PointSpendingCap, error)
}

type pointSpendingCapService struct {
	pointSpendingCapRepository repositories.PointSpendingCapRepository
}

func NewPointSpendingCapService(
	pointSpendingCapRepository repositories.PointSpendingCapRepository,
) PointSpendingCapService {
	return &pointSpendingCapService{
		pointSpendingCapRepository: pointSpendingCapRepository,
	}
}

func (q *pointSpendingCapService) FindPointSpendingCaps(
	ctx context.Context,
	request *models.PointSpendingCapFilter,
) ([]*models.PointSpendingCap, *models.Pagination, error) {
	pointSpendingCaps, total, pages, err := q.pointSpendingCapRepository.FindPointSpendingCaps(ctx, request)
	if err != nil {
		return nil, nil, err
	}
	n := len(pointSpendingCaps)
	rows := make([]*models.PointSpendingCap, n)
	if n > 0 {
		copy(rows, pointSpendingCaps)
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

func (q *pointSpendingCapService) FindPointSpendingCap(
	ctx context.Context,
	request *models.PointSpendingCapFilter,
) (*models.PointSpendingCap, error) {
	return q.pointSpendingCapRepository.FindPointSpendingCap(ctx, request)
}

func (q *pointSpendingCapService) CreatePointSpendingCap(
	ctx context.Context,
	tx pgx.Tx,
	request *models.PointSpendingCap,
) (*models.PointSpendingCap, error) {
	return q.pointSpendingCapRepository.CreatePointSpendingCap(ctx, tx, request)
}

func (q *pointSpendingCapService) UpdatePointSpendingCap(
	ctx context.Context,
	tx pgx.Tx,
	request *models.PointSpendingCap,
) (*models.PointSpendingCap, error) {
	return q.pointSpendingCapRepository.UpdatePointSpendingCap(ctx, tx, request)
}

func (q *pointSpendingCapService) SavePointSpendingCap(
	ctx context.Context,
	tx pgx.Tx,
	request *models.PointSpendingCap,
) (response *models.PointSpendingCap, err error) {
	if request.New() {
		response, err = q.pointSpendingCapRepository.CreatePointSpendingCap(ctx, tx, request)
	} else {
		response, err = q.pointSpendingCapRepository.UpdatePointSpendingCap(ctx, tx, request)
	}
	return response, err
}
