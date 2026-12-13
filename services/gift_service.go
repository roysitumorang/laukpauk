package services

import (
	"context"
	"errors"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/roysitumorang/laukpauk/helper"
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
	ctxt := "GiftService-FindGifts"
	gifts, total, pages, err := q.giftRepository.FindGifts(ctx, request)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindGifts")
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
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrNewPagination")
		return nil, nil, err
	}
	return gifts, pagination, nil
}

func (q *giftService) FindGift(
	ctx context.Context,
	request *models.GiftFilter,
) (*models.Gift, error) {
	ctxt := "GiftService-FindGift"
	response, err := q.giftRepository.FindGift(ctx, request)
	if err != nil && !errors.Is(err, models.ErrGiftNotFound) {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindGift")
	}
	return response, err
}

func (q *giftService) CreateGift(
	ctx context.Context,
	tx pgx.Tx,
	request *models.Gift,
) (*models.Gift, error) {
	ctxt := "GiftService-CreateGift"
	response, err := q.giftRepository.CreateGift(ctx, tx, request)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCreateGift")
	}
	return response, err
}

func (q *giftService) UpdateGift(
	ctx context.Context,
	tx pgx.Tx,
	request *models.Gift,
) (*models.Gift, error) {
	ctxt := "GiftService-UpdateGift"
	response, err := q.giftRepository.UpdateGift(ctx, tx, request)
	if err != nil && !errors.Is(err, models.ErrGiftNotFound) {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrUpdateGift")
	}
	return response, err
}
