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
	CartService interface {
		FindCarts(
			ctx context.Context,
			request *models.CartFilter,
		) ([]*models.Cart, *models.Pagination, error)
		FindCart(
			ctx context.Context,
			request *models.CartFilter,
		) (*models.Cart, error)
		SaveCart(
			ctx context.Context,
			tx pgx.Tx,
			request *models.Cart,
		) (*models.Cart, error)
	}

	cartService struct {
		cartRepository    repositories.CartRepository
		giftRepository    repositories.GiftRepository
		settingRepository repositories.SettingRepository
	}
)

func NewCartService(
	cartRepository repositories.CartRepository,
	giftRepository repositories.GiftRepository,
	settingRepository repositories.SettingRepository,
) CartService {
	return &cartService{
		cartRepository:    cartRepository,
		giftRepository:    giftRepository,
		settingRepository: settingRepository,
	}
}

func (q *cartService) FindCarts(
	ctx context.Context,
	request *models.CartFilter,
) ([]*models.Cart, *models.Pagination, error) {
	ctxt := "CartService-FindCarts"
	carts, total, pages, err := q.cartRepository.FindCarts(ctx, request)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindCarts")
		return nil, nil, err
	}
	n := len(carts)
	rows := make([]*models.Cart, n)
	if n > 0 {
		copy(rows, carts)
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
	return rows, pagination, nil
}

func (q *cartService) FindCart(
	ctx context.Context,
	request *models.CartFilter,
) (*models.Cart, error) {
	ctxt := "CartService-FindCart"
	response, err := q.cartRepository.FindCart(ctx, request)
	if err != nil {
		if !errors.Is(err, models.ErrCartNotFound) {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindCart")
		}
		return response, err
	}
	if err = q.attachGift(ctx, response); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrAttachGift")
		return nil, err
	}
	return response, nil
}

// attachGift answers the cart's gift with it; with gifts off (setting.gift_enabled false), the cart shows none
func (q *cartService) attachGift(ctx context.Context, cart *models.Cart) error {
	cart.Gift = nil
	if cart.GiftID == nil {
		return nil
	}
	setting, err := q.settingRepository.FindSetting(ctx)
	if err != nil {
		return err
	}
	if !setting.GiftEnabled {
		cart.GiftID = nil
		return nil
	}
	gift, err := q.giftRepository.FindGift(ctx, models.NewGiftFilter().WithGiftIDs(*cart.GiftID))
	if errors.Is(err, models.ErrGiftNotFound) {
		cart.GiftID = nil
		return nil
	}
	if err != nil {
		return err
	}
	cart.Gift = gift
	return nil
}

// checkGift is the legacy cart check (giftChecking, on every change of the cart), see models.CartGiftCheck
func (q *cartService) checkGift(ctx context.Context, request *models.Cart) error {
	setting, err := q.settingRepository.FindSetting(ctx)
	if err != nil {
		return err
	}
	var current *models.Gift
	if setting.GiftEnabled && request.UserID != nil {
		cart, err := q.cartRepository.FindCart(ctx, models.NewCartFilter().WithUserIDs(*request.UserID))
		if err != nil && !errors.Is(err, models.ErrCartNotFound) {
			return err
		}
		if cart != nil && cart.GiftID != nil {
			if current, err = q.giftRepository.FindGift(ctx, models.NewGiftFilter().WithGiftIDs(*cart.GiftID)); err != nil {
				if !errors.Is(err, models.ErrGiftNotFound) {
					return err
				}
				current = nil
			}
		}
	}
	now := request.UpdatedAt
	if now.IsZero() {
		now = models.NanoTime{Time: time.Now()}
	}
	shoppingCost := request.ShoppingCost()
	gift, err := models.CartGiftCheck(setting.GiftEnabled, current, shoppingCost, now, func() (*models.Gift, error) {
		gift, err := q.giftRepository.FindCartGift(ctx, shoppingCost, now)
		if errors.Is(err, models.ErrGiftNotFound) {
			return nil, nil
		}
		return gift, err
	})
	if err != nil {
		return err
	}
	request.Gift = gift
	request.GiftID = nil
	if gift != nil {
		request.GiftID = &gift.ID
	}
	return nil
}

func (q *cartService) SaveCart(
	ctx context.Context,
	tx pgx.Tx,
	request *models.Cart,
) (*models.Cart, error) {
	ctxt := "CartService-SaveCart"
	if err := q.checkGift(ctx, request); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCheckGift")
		return nil, err
	}
	response, err := q.cartRepository.SaveCart(ctx, tx, request)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrSaveCart")
		return nil, err
	}
	response.Gift = request.Gift
	return response, nil
}
