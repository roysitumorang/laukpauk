package services

import (
	"context"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/roysitumorang/laukpauk/models"
	"github.com/roysitumorang/laukpauk/repositories"
)

type DeliveryAddressService interface {
	FindDeliveryAddresses(
		ctx context.Context,
		request *models.DeliveryAddressFilter,
	) ([]*models.DeliveryAddress, *models.Pagination, error)
	FindDeliveryAddress(
		ctx context.Context,
		request *models.DeliveryAddressFilter,
	) (*models.DeliveryAddress, error)
	CreateDeliveryAddress(
		ctx context.Context,
		tx pgx.Tx,
		request *models.DeliveryAddress,
	) (*models.DeliveryAddress, error)
	UpdateDeliveryAddress(
		ctx context.Context,
		tx pgx.Tx,
		request *models.DeliveryAddress,
	) (*models.DeliveryAddress, error)
	UnsetMain(
		ctx context.Context,
		tx pgx.Tx,
		userID uuid.UUID,
	) error
}

type deliveryAddressService struct {
	deliveryAddressRepository repositories.DeliveryAddressRepository
}

func NewDeliveryAddressService(
	deliveryAddressRepository repositories.DeliveryAddressRepository,
) DeliveryAddressService {
	return &deliveryAddressService{
		deliveryAddressRepository: deliveryAddressRepository,
	}
}

func (q *deliveryAddressService) FindDeliveryAddresses(
	ctx context.Context,
	request *models.DeliveryAddressFilter,
) ([]*models.DeliveryAddress, *models.Pagination, error) {
	deliveryAddresses, total, pages, err := q.deliveryAddressRepository.FindDeliveryAddresses(ctx, request)
	if err != nil {
		return nil, nil, err
	}
	n := len(deliveryAddresses)
	rows := make([]*models.DeliveryAddress, n)
	if n > 0 {
		copy(rows, deliveryAddresses)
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

func (q *deliveryAddressService) FindDeliveryAddress(
	ctx context.Context,
	request *models.DeliveryAddressFilter,
) (*models.DeliveryAddress, error) {
	return q.deliveryAddressRepository.FindDeliveryAddress(ctx, request)
}

func (q *deliveryAddressService) CreateDeliveryAddress(
	ctx context.Context,
	tx pgx.Tx,
	request *models.DeliveryAddress,
) (*models.DeliveryAddress, error) {
	return q.deliveryAddressRepository.CreateDeliveryAddress(ctx, tx, request)
}

func (q *deliveryAddressService) UpdateDeliveryAddress(
	ctx context.Context,
	tx pgx.Tx,
	request *models.DeliveryAddress,
) (*models.DeliveryAddress, error) {
	return q.deliveryAddressRepository.UpdateDeliveryAddress(ctx, tx, request)
}

func (q *deliveryAddressService) UnsetMain(
	ctx context.Context,
	tx pgx.Tx,
	userID uuid.UUID,
) error {
	return q.deliveryAddressRepository.UnsetMain(ctx, tx, userID)
}
