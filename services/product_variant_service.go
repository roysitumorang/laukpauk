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

type ProductVariantService interface {
	FindProductVariants(
		ctx context.Context,
		request *models.ProductVariantFilter,
	) ([]*models.ProductVariant, *models.Pagination, error)
	FindProductVariant(
		ctx context.Context,
		request *models.ProductVariantFilter,
	) (*models.ProductVariant, error)
	CreateProductVariant(
		ctx context.Context,
		tx pgx.Tx,
		request *models.ProductVariant,
	) (*models.ProductVariant, error)
	UpdateProductVariant(
		ctx context.Context,
		tx pgx.Tx,
		request *models.ProductVariant,
	) (*models.ProductVariant, error)
	SaveProductVariant(
		ctx context.Context,
		tx pgx.Tx,
		request *models.ProductVariant,
	) (*models.ProductVariant, error)
	ReplaceProductPhoto(
		ctx context.Context,
		tx pgx.Tx,
		oldProductPhoto,
		newProductPhoto string,
	) error
}

type productVariantService struct {
	productVariantRepository repositories.ProductVariantRepository
	productRepository        repositories.ProductRepository
	promotionItemRepository  repositories.PromotionItemRepository
}

func NewProductVariantService(
	productVariantRepository repositories.ProductVariantRepository,
	productRepository repositories.ProductRepository,
	promotionItemRepository repositories.PromotionItemRepository,
) ProductVariantService {
	return new(productVariantService{
		productVariantRepository: productVariantRepository,
		productRepository:        productRepository,
		promotionItemRepository:  promotionItemRepository,
	})
}

func (q *productVariantService) FindProductVariants(
	ctx context.Context,
	request *models.ProductVariantFilter,
) ([]*models.ProductVariant, *models.Pagination, error) {
	ctxt := "ProductVariantService-FindProductVariants"
	productVariants, total, pages, err := q.productVariantRepository.FindProductVariants(ctx, request)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindProductVariants")
		return nil, nil, err
	}
	n := len(productVariants)
	rows := make([]*models.ProductVariant, n)
	if n > 0 {
		copy(rows, productVariants)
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

func (q *productVariantService) FindProductVariant(
	ctx context.Context,
	request *models.ProductVariantFilter,
) (*models.ProductVariant, error) {
	ctxt := "ProductVariantService-FindProductVariant"
	response, err := q.productVariantRepository.FindProductVariant(ctx, request)
	if err != nil && !errors.Is(err, models.ErrProductVariantNotFound) {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindProductVariant")
	}
	return response, err
}

func (q *productVariantService) CreateProductVariant(
	ctx context.Context,
	tx pgx.Tx,
	request *models.ProductVariant,
) (*models.ProductVariant, error) {
	ctxt := "ProductVariantService-CreateProductVariant"
	response, err := q.productVariantRepository.CreateProductVariant(ctx, tx, request)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCreateProductVariant")
	}
	return response, err
}

func (q *productVariantService) UpdateProductVariant(
	ctx context.Context,
	tx pgx.Tx,
	request *models.ProductVariant,
) (*models.ProductVariant, error) {
	ctxt := "ProductVariantService-UpdateProductVariant"
	response, err := q.productVariantRepository.UpdateProductVariant(ctx, tx, request)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrUpdateProductVariant")
		return nil, err
	}
	if err = q.syncPromotionItems(ctx, tx, response); err != nil {
		return nil, err
	}
	return response, nil
}

// syncPromotionItems keeps the variant's active promotion items in step with it, in the same transaction: their
// copied columns and promo_price follow it, and they go with it when it is deleted. A price left at or below an
// item's promotion_discount is refused (ErrPromotionItemDiscountTooHigh).
func (q *productVariantService) syncPromotionItems(
	ctx context.Context,
	tx pgx.Tx,
	productVariant *models.ProductVariant,
) error {
	ctxt := "ProductVariantService-syncPromotionItems"
	items, err := q.promotionItemRepository.LockPromotionItems(
		ctx,
		tx,
		models.NewPromotionItemFilter().
			WithProductVariantIDs(productVariant.ID).
			WithRecordStatuses(models.RecordStatusActive),
	)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrLockPromotionItems")
		return err
	}
	for _, item := range items {
		item.UpdatedBy = productVariant.UpdatedBy
		item.UpdatedAt = productVariant.UpdatedAt
		if productVariant.RecordStatus == models.RecordStatusDeleted {
			item.RecordStatus = models.RecordStatusDeleted
			item.DeletedBy = productVariant.DeletedBy
			item.DeletedAt = productVariant.DeletedAt
			item.DeletionReason = productVariant.DeletionReason
		} else if err = item.SetProductVariant(productVariant); err != nil {
			return err
		}
		if _, err = q.promotionItemRepository.UpdatePromotionItem(ctx, tx, item); err != nil {
			if !errors.Is(err, models.ErrPromotionItemDiscountTooHigh) {
				helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrUpdatePromotionItem")
			}
			return err
		}
	}
	return nil
}

func (q *productVariantService) SaveProductVariant(
	ctx context.Context,
	tx pgx.Tx,
	request *models.ProductVariant,
) (response *models.ProductVariant, err error) {
	ctxt := "ProductVariantService-SaveProductVariant"
	if request.New() {
		if response, err = q.productVariantRepository.CreateProductVariant(ctx, tx, request); err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCreateProductVariant")
		}
	} else if response, err = q.productVariantRepository.UpdateProductVariant(ctx, tx, request); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrUpdateProductVariant")
	} else if err = q.syncPromotionItems(ctx, tx, response); err != nil {
		return nil, err
	}
	return response, err
}

func (q *productVariantService) ReplaceProductPhoto(
	ctx context.Context,
	tx pgx.Tx,
	oldProductPhoto,
	newProductPhoto string,
) error {
	ctxt := "ProductVariantService-ReplaceProductPhoto"
	err := q.productVariantRepository.ReplaceProductPhoto(ctx, tx, oldProductPhoto, newProductPhoto)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrReplaceProductPhoto")
		return err
	}
	// the promotion items' copies of the photo too
	if err = q.promotionItemRepository.ReplaceProductPhoto(ctx, tx, oldProductPhoto, newProductPhoto); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrReplaceProductPhotoPromotionItems")
	}
	return err
}
