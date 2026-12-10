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

type PromotionService interface {
	FindPromotions(
		ctx context.Context,
		request *models.PromotionFilter,
	) ([]*models.Promotion, *models.Pagination, error)
	FindPromotion(
		ctx context.Context,
		request *models.PromotionFilter,
	) (*models.Promotion, error)
	CreatePromotion(
		ctx context.Context,
		tx pgx.Tx,
		request *models.Promotion,
	) (*models.Promotion, error)
	UpdatePromotion(
		ctx context.Context,
		tx pgx.Tx,
		request *models.Promotion,
	) (*models.Promotion, error)
	FindPromotionItems(
		ctx context.Context,
		request *models.PromotionItemFilter,
	) ([]*models.PromotionItem, *models.Pagination, error)
	FindPromotionItem(
		ctx context.Context,
		request *models.PromotionItemFilter,
	) (*models.PromotionItem, error)
	SavePromotionItem(
		ctx context.Context,
		tx pgx.Tx,
		promotion *models.Promotion,
		request *models.PromotionItem,
	) (*models.PromotionItem, error)
	DeletePromotionItem(
		ctx context.Context,
		tx pgx.Tx,
		request *models.PromotionItem,
		deletedBy uuid.UUID,
		deletionReason *string,
	) (*models.PromotionItem, error)
	// FindBoughtPromotionItemIDs returns which of the items the buyer already bought.
	FindBoughtPromotionItemIDs(
		ctx context.Context,
		buyerID uuid.UUID,
		promotionItemIDs ...uuid.UUID,
	) (map[uuid.UUID]struct{}, error)
	// WithItems fills in the promotions' active items, available ones only when available is set.
	WithItems(
		ctx context.Context,
		available bool,
		promotions ...*models.Promotion,
	) error
}

type promotionService struct {
	promotionRepository          repositories.PromotionRepository
	promotionItemRepository      repositories.PromotionItemRepository
	productVariantRepository     repositories.ProductVariantRepository
	promotionItemBuyerRepository repositories.PromotionItemBuyerRepository
}

func NewPromotionService(
	promotionRepository repositories.PromotionRepository,
	promotionItemRepository repositories.PromotionItemRepository,
	productVariantRepository repositories.ProductVariantRepository,
	promotionItemBuyerRepository repositories.PromotionItemBuyerRepository,
) PromotionService {
	return &promotionService{
		promotionRepository:          promotionRepository,
		promotionItemRepository:      promotionItemRepository,
		productVariantRepository:     productVariantRepository,
		promotionItemBuyerRepository: promotionItemBuyerRepository,
	}
}

func (q *promotionService) FindBoughtPromotionItemIDs(
	ctx context.Context,
	buyerID uuid.UUID,
	promotionItemIDs ...uuid.UUID,
) (map[uuid.UUID]struct{}, error) {
	ctxt := "PromotionService-FindBoughtPromotionItemIDs"
	response, err := q.promotionItemBuyerRepository.FindBoughtPromotionItemIDs(ctx, buyerID, promotionItemIDs...)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindBoughtPromotionItemIDs")
	}
	return response, err
}

func (q *promotionService) FindPromotions(
	ctx context.Context,
	request *models.PromotionFilter,
) ([]*models.Promotion, *models.Pagination, error) {
	ctxt := "PromotionService-FindPromotions"
	promotions, total, pages, err := q.promotionRepository.FindPromotions(ctx, request)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindPromotions")
		return nil, nil, err
	}
	n := len(promotions)
	rows := make([]*models.Promotion, n)
	if n > 0 {
		copy(rows, promotions)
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

func (q *promotionService) FindPromotion(
	ctx context.Context,
	request *models.PromotionFilter,
) (*models.Promotion, error) {
	ctxt := "PromotionService-FindPromotion"
	response, err := q.promotionRepository.FindPromotion(ctx, request)
	if errors.Is(err, models.ErrPromotionNotFound) {
		return nil, err
	}
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindPromotion")
	}
	return response, err
}

func (q *promotionService) CreatePromotion(
	ctx context.Context,
	tx pgx.Tx,
	request *models.Promotion,
) (*models.Promotion, error) {
	ctxt := "PromotionService-CreatePromotion"
	response, err := q.promotionRepository.CreatePromotion(ctx, tx, request)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCreatePromotion")
		return nil, err
	}
	return response, nil
}

func (q *promotionService) UpdatePromotion(
	ctx context.Context,
	tx pgx.Tx,
	request *models.Promotion,
) (*models.Promotion, error) {
	ctxt := "PromotionService-UpdatePromotion"
	response, err := q.promotionRepository.UpdatePromotion(ctx, tx, request)
	if errors.Is(err, models.ErrPromotionNotFound) {
		return nil, err
	}
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrUpdatePromotion")
		return nil, err
	}
	if response.PromotionType != models.PromotionTypeProduct {
		return response, nil
	}
	// its active items follow its dates (the overlap constraint may refuse them), and go with it when deleted
	items, err := q.promotionItemRepository.LockPromotionItems(
		ctx,
		tx,
		models.NewPromotionItemFilter().
			WithPromotionIDs(response.ID).
			WithRecordStatuses(models.RecordStatusActive),
	)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrLockPromotionItems")
		return nil, err
	}
	for _, item := range items {
		item.SetPromotion(response)
		item.UpdatedBy = response.UpdatedBy
		item.UpdatedAt = response.UpdatedAt
		if response.RecordStatus == models.RecordStatusDeleted {
			item.RecordStatus = models.RecordStatusDeleted
			item.DeletedBy = response.DeletedBy
			item.DeletedAt = response.DeletedAt
			item.DeletionReason = response.DeletionReason
		}
		if _, err = q.promotionItemRepository.UpdatePromotionItem(ctx, tx, item); err != nil {
			if !errors.Is(err, models.ErrPromotionItemOverlap) {
				helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrUpdatePromotionItem")
			}
			return nil, err
		}
	}
	return response, nil
}

func (q *promotionService) FindPromotionItems(
	ctx context.Context,
	request *models.PromotionItemFilter,
) ([]*models.PromotionItem, *models.Pagination, error) {
	ctxt := "PromotionService-FindPromotionItems"
	items, total, pages, err := q.promotionItemRepository.FindPromotionItems(ctx, request)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindPromotionItems")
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
	return items, pagination, nil
}

func (q *promotionService) FindPromotionItem(
	ctx context.Context,
	request *models.PromotionItemFilter,
) (*models.PromotionItem, error) {
	ctxt := "PromotionService-FindPromotionItem"
	response, err := q.promotionItemRepository.FindPromotionItem(ctx, request)
	if err != nil && !errors.Is(err, models.ErrPromotionItemNotFound) {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindPromotionItem")
	}
	return response, err
}

// SavePromotionItem adds a variant to a product promotion, or changes an item: the variant's columns are copied
// and promo_price worked out; the promotion's dates are copied.
func (q *promotionService) SavePromotionItem(
	ctx context.Context,
	tx pgx.Tx,
	promotion *models.Promotion,
	request *models.PromotionItem,
) (*models.PromotionItem, error) {
	ctxt := "PromotionService-SavePromotionItem"
	productVariant, err := q.productVariantRepository.FindProductVariant(
		ctx,
		models.NewProductVariantFilter().
			WithRecordStatuses(models.RecordStatusActive).
			WithProductVariantIDs(request.ProductVariantID),
	)
	if err != nil {
		if !errors.Is(err, models.ErrProductVariantNotFound) {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindProductVariant")
		}
		return nil, err
	}
	request.SetPromotion(promotion)
	if err = request.SetProductVariant(productVariant); err != nil {
		return nil, err
	}
	var response *models.PromotionItem
	if request.New() {
		response, err = q.promotionItemRepository.CreatePromotionItem(ctx, tx, request)
	} else {
		response, err = q.promotionItemRepository.UpdatePromotionItem(ctx, tx, request)
	}
	if err != nil && !errors.Is(err, models.ErrPromotionItemOverlap) && !errors.Is(err, models.ErrPromotionItemDiscountTooHigh) {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrSavePromotionItem")
	}
	return response, err
}

// DeletePromotionItem takes an item out of its promotion; orders that bought it keep pointing to it.
func (q *promotionService) DeletePromotionItem(
	ctx context.Context,
	tx pgx.Tx,
	request *models.PromotionItem,
	deletedBy uuid.UUID,
	deletionReason *string,
) (*models.PromotionItem, error) {
	ctxt := "PromotionService-DeletePromotionItem"
	now := models.NanoTime{Time: time.Now()}
	request.RecordStatus = models.RecordStatusDeleted
	request.UpdatedBy = deletedBy
	request.UpdatedAt = now
	request.DeletedBy = &deletedBy
	request.DeletedAt = &now
	request.DeletionReason = deletionReason
	response, err := q.promotionItemRepository.UpdatePromotionItem(ctx, tx, request)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrUpdatePromotionItem")
	}
	return response, err
}

func (q *promotionService) WithItems(
	ctx context.Context,
	available bool,
	promotions ...*models.Promotion,
) error {
	ctxt := "PromotionService-WithItems"
	if len(promotions) == 0 {
		return nil
	}
	promotionIDs := make([]uuid.UUID, len(promotions))
	mapPromotions := make(map[uuid.UUID]*models.Promotion, len(promotions))
	for i, promotion := range promotions {
		promotionIDs[i] = promotion.ID
		mapPromotions[promotion.ID] = promotion
		promotion.Items = []*models.PromotionItem{}
	}
	items, _, _, err := q.promotionItemRepository.FindPromotionItems(
		ctx,
		models.NewPromotionItemFilter().
			WithPromotionIDs(promotionIDs...).
			WithRecordStatuses(models.RecordStatusActive).
			WithAvailable(available).
			WithSortings(models.Sorting{Field: "product_name", Direction: models.SortingDirectionAsc}),
	)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindPromotionItems")
		return err
	}
	for _, item := range items {
		if promotion, ok := mapPromotions[item.PromotionID]; ok {
			promotion.Items = append(promotion.Items, item)
		}
	}
	return nil
}
