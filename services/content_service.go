package services

import (
	"context"
	"errors"
	"log/slog"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/roysitumorang/laukpauk/helper"
	"github.com/roysitumorang/laukpauk/models"
	"github.com/roysitumorang/laukpauk/repositories"
)

type ContentService interface {
	FindContents(
		ctx context.Context,
		request *models.ContentFilter,
	) ([]*models.Content, *models.Pagination, error)
	FindContent(
		ctx context.Context,
		request *models.ContentFilter,
	) (*models.Content, error)
	CreateContent(
		ctx context.Context,
		tx pgx.Tx,
		request *models.Content,
	) (*models.Content, error)
	UpdateContent(
		ctx context.Context,
		tx pgx.Tx,
		request *models.Content,
	) (*models.Content, error)
	FindContentItem(
		ctx context.Context,
		request *models.ContentItemFilter,
	) (*models.ContentItem, error)
	CreateContentItem(
		ctx context.Context,
		tx pgx.Tx,
		request *models.ContentItem,
	) (*models.ContentItem, error)
	UpdateContentItem(
		ctx context.Context,
		tx pgx.Tx,
		request *models.ContentItem,
	) (*models.ContentItem, error)
	// WithItems fills in the contents' active items, newest first. forBuyer leaves out the items of products that are
	// gone or out of stock, and keeps at most limit items per content (0: all); products sections' items carry their
	// product either way.
	WithItems(
		ctx context.Context,
		forBuyer bool,
		limit int,
		contents ...*models.Content,
	) error
}

type contentService struct {
	contentRepository     repositories.ContentRepository
	contentItemRepository repositories.ContentItemRepository
	productRepository     repositories.ProductRepository
}

func NewContentService(
	contentRepository repositories.ContentRepository,
	contentItemRepository repositories.ContentItemRepository,
	productRepository repositories.ProductRepository,
) ContentService {
	return &contentService{
		contentRepository:     contentRepository,
		contentItemRepository: contentItemRepository,
		productRepository:     productRepository,
	}
}

func (q *contentService) FindContents(
	ctx context.Context,
	request *models.ContentFilter,
) ([]*models.Content, *models.Pagination, error) {
	ctxt := "ContentService-FindContents"
	contents, total, pages, err := q.contentRepository.FindContents(ctx, request)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindContents")
		return nil, nil, err
	}
	pagination, err := models.NewPagination(total, pages, request.Limit, request.Page, request.PaginationURL, request.UrlValues)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrNewPagination")
		return nil, nil, err
	}
	return contents, pagination, nil
}

func (q *contentService) FindContent(
	ctx context.Context,
	request *models.ContentFilter,
) (*models.Content, error) {
	ctxt := "ContentService-FindContent"
	response, err := q.contentRepository.FindContent(ctx, request)
	if err != nil && !errors.Is(err, models.ErrContentNotFound) {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindContent")
	}
	return response, err
}

func (q *contentService) CreateContent(
	ctx context.Context,
	tx pgx.Tx,
	request *models.Content,
) (*models.Content, error) {
	ctxt := "ContentService-CreateContent"
	response, err := q.contentRepository.CreateContent(ctx, tx, request)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCreateContent")
	}
	return response, err
}

func (q *contentService) UpdateContent(
	ctx context.Context,
	tx pgx.Tx,
	request *models.Content,
) (*models.Content, error) {
	ctxt := "ContentService-UpdateContent"
	response, err := q.contentRepository.UpdateContent(ctx, tx, request)
	if err != nil && !errors.Is(err, models.ErrContentNotFound) {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrUpdateContent")
	}
	return response, err
}

func (q *contentService) FindContentItem(
	ctx context.Context,
	request *models.ContentItemFilter,
) (*models.ContentItem, error) {
	ctxt := "ContentService-FindContentItem"
	response, err := q.contentItemRepository.FindContentItem(ctx, request)
	if err != nil && !errors.Is(err, models.ErrContentItemNotFound) {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindContentItem")
	}
	return response, err
}

func (q *contentService) CreateContentItem(
	ctx context.Context,
	tx pgx.Tx,
	request *models.ContentItem,
) (*models.ContentItem, error) {
	ctxt := "ContentService-CreateContentItem"
	response, err := q.contentItemRepository.CreateContentItem(ctx, tx, request)
	if err != nil && !errors.Is(err, models.ErrContentItemDuplicatedProduct) {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCreateContentItem")
	}
	return response, err
}

func (q *contentService) UpdateContentItem(
	ctx context.Context,
	tx pgx.Tx,
	request *models.ContentItem,
) (*models.ContentItem, error) {
	ctxt := "ContentService-UpdateContentItem"
	response, err := q.contentItemRepository.UpdateContentItem(ctx, tx, request)
	if err != nil && !errors.Is(err, models.ErrContentItemDuplicatedProduct) && !errors.Is(err, models.ErrContentItemNotFound) {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrUpdateContentItem")
	}
	return response, err
}

func (q *contentService) WithItems(
	ctx context.Context,
	forBuyer bool,
	limit int,
	contents ...*models.Content,
) error {
	ctxt := "ContentService-WithItems"
	if len(contents) == 0 {
		return nil
	}
	contentIDs := make([]uuid.UUID, len(contents))
	mapContents := make(map[uuid.UUID]*models.Content, len(contents))
	for i, content := range contents {
		contentIDs[i] = content.ID
		mapContents[content.ID] = content
		content.Items = []*models.ContentItem{}
	}
	items, err := q.contentItemRepository.FindContentItems(
		ctx,
		models.NewContentItemFilter().
			WithContentIDs(contentIDs...).
			WithRecordStatuses(models.RecordStatusActive),
	)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindContentItems")
		return err
	}
	// the products of the products sections, in one query
	var productIDs []uuid.UUID
	for _, item := range items {
		if item.ProductID != nil {
			productIDs = append(productIDs, *item.ProductID)
		}
	}
	mapProducts := map[uuid.UUID]*models.Product{}
	if len(productIDs) > 0 {
		filter := models.NewProductFilter().
			WithProductIDs(productIDs...).
			WithRecordStatuses(models.RecordStatusActive)
		if forBuyer {
			filter.WithReadyStock(new(true))
		}
		products, _, _, err := q.productRepository.FindProducts(ctx, filter)
		if err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindProducts")
			return err
		}
		for _, product := range products {
			mapProducts[product.ID] = product
		}
	}
	for _, item := range items {
		content, ok := mapContents[item.ContentID]
		if !ok {
			continue
		}
		if item.ProductID != nil {
			if item.Product, ok = mapProducts[*item.ProductID]; !ok && forBuyer {
				continue
			}
		}
		if limit > 0 && len(content.Items) >= limit {
			continue
		}
		content.Items = append(content.Items, item)
	}
	return nil
}
