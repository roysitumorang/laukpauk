package services

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/roysitumorang/laukpauk/models"
	"github.com/roysitumorang/laukpauk/repositories"
)

type (
	GiftService interface {
		FindGifts(
			ctx context.Context,
			request *models.GiftFilter,
		) ([]*models.Gift, *models.Pagination, error)
		FindGift(
			ctx context.Context,
			request *models.GiftFilter,
		) (*models.Gift, error)
		CreateGift(
			ctx context.Context,
			tx pgx.Tx,
			request *models.Gift,
		) (*models.Gift, error)
		UpdateGift(
			ctx context.Context,
			tx pgx.Tx,
			request *models.Gift,
		) (*models.Gift, error)
	}

	giftService struct {
		giftRepository repositories.GiftRepository
	}
)

func NewGiftService(
	giftRepository repositories.GiftRepository,
) GiftService {
	return &giftService{
		giftRepository: giftRepository,
	}
}

func (q *giftService) FindGifts(
	ctx context.Context,
	request *models.GiftFilter,
) ([]*models.Gift, *models.Pagination, error) {
	gifts, total, pages, err := q.giftRepository.FindGifts(ctx, request)
	if err != nil {
		return nil, nil, err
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
	return gifts, pagination, nil
}

func (q *giftService) FindGift(
	ctx context.Context,
	request *models.GiftFilter,
) (*models.Gift, error) {
	return q.giftRepository.FindGift(ctx, request)
}

func (q *giftService) CreateGift(
	ctx context.Context,
	tx pgx.Tx,
	request *models.Gift,
) (*models.Gift, error) {
	return q.giftRepository.CreateGift(ctx, tx, request)
}

func (q *giftService) UpdateGift(
	ctx context.Context,
	tx pgx.Tx,
	request *models.Gift,
) (*models.Gift, error) {
	return q.giftRepository.UpdateGift(ctx, tx, request)
}
