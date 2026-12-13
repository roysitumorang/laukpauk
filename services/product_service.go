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

type ProductService interface {
	FindSimilarProducts(
		ctx context.Context,
		product *models.Product,
	) ([]*models.Product, error)
	FindProducts(
		ctx context.Context,
		request *models.ProductFilter,
	) ([]*models.Product, *models.Pagination, error)
	InfiniteScrollProducts(
		ctx context.Context,
		request *models.ProductFilter,
	) (*models.InfiniteScroll, error)
	FindProduct(
		ctx context.Context,
		request *models.ProductFilter,
	) (*models.Product, error)
	CreateProduct(
		ctx context.Context,
		tx pgx.Tx,
		request *models.Product,
	) (*models.Product, error)
	UpdateProduct(
		ctx context.Context,
		tx pgx.Tx,
		request *models.Product,
	) (*models.Product, error)
	SaveProduct(
		ctx context.Context,
		tx pgx.Tx,
		request *models.Product,
	) (*models.Product, error)
	ReplacePhoto(
		ctx context.Context,
		tx pgx.Tx,
		oldPhoto,
		newPhoto string,
	) error
}

type productService struct {
	productRepository          repositories.ProductRepository
	searchSynonymRepository    repositories.SearchSynonymRepository
	productEmbeddingRepository repositories.ProductEmbeddingRepository
}

func NewProductService(
	productRepository repositories.ProductRepository,
	searchSynonymRepository repositories.SearchSynonymRepository,
	productEmbeddingRepository repositories.ProductEmbeddingRepository,
) ProductService {
	return &productService{
		productRepository:          productRepository,
		searchSynonymRepository:    searchSynonymRepository,
		productEmbeddingRepository: productEmbeddingRepository,
	}
}

// FindSimilarProducts answers up to models.SimilarProductsLimit active, ready-stock products for the detail of
// product ("Produk Serupa"): its similar products (product_similarities) in their order, then, when fewer, the newest
// of its category
func (q *productService) FindSimilarProducts(
	ctx context.Context,
	product *models.Product,
) ([]*models.Product, error) {
	ctxt := "ProductService-FindSimilarProducts"
	similarIDs, err := q.productEmbeddingRepository.FindSimilarProductIDs(ctx, product.ID)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindSimilarProductIDs")
		return nil, err
	}
	var response []*models.Product
	if len(similarIDs) > 0 {
		similar, _, _, err := q.productRepository.FindProducts(
			ctx,
			models.NewProductFilter().
				WithRecordStatuses(models.RecordStatusActive).
				WithReadyStock(new(true)).
				WithProductIDs(similarIDs...),
		)
		if err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindProducts")
			return nil, err
		}
		byID := make(map[uuid.UUID]*models.Product, len(similar))
		for _, item := range similar {
			byID[item.ID] = item
		}
		for _, similarID := range similarIDs {
			if item, ok := byID[similarID]; ok && len(response) < models.SimilarProductsLimit {
				response = append(response, item)
			}
		}
	}
	if len(response) < models.SimilarProductsLimit {
		excludedIDs := []uuid.UUID{product.ID}
		for _, item := range response {
			excludedIDs = append(excludedIDs, item.ID)
		}
		sameCategory, _, _, err := q.productRepository.FindProducts(
			ctx,
			models.NewProductFilter().
				WithRecordStatuses(models.RecordStatusActive).
				WithReadyStock(new(true)).
				WithProductCategoryIDs(product.ProductCategoryID).
				WithExcludedProductIDs(excludedIDs...).
				WithLimit(int64(models.SimilarProductsLimit-len(response))),
		)
		if err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindProducts")
			return nil, err
		}
		response = append(response, sameCategory...)
	}
	return response, nil
}

// withKeywordVariants adds the synonyms of the request's keyword (see models.ProductKeywordVariants)
func (q *productService) withKeywordVariants(
	ctx context.Context,
	request *models.ProductFilter,
) error {
	ctxt := "ProductService-withKeywordVariants"
	keyword := models.NormalizeProductKeyword(request.Keyword)
	if keyword == "" {
		return nil
	}
	groups, _, _, err := q.searchSynonymRepository.FindSearchSynonyms(
		ctx,
		models.NewSearchSynonymFilter().
			WithWords(models.ProductKeywordPhrases(keyword)...),
	)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindSearchSynonyms")
		return err
	}
	request.WithKeywordVariants(models.ProductKeywordVariants(keyword, groups)...)
	return nil
}

func (q *productService) FindProducts(
	ctx context.Context,
	request *models.ProductFilter,
) ([]*models.Product, *models.Pagination, error) {
	ctxt := "ProductService-FindProducts"
	if err := q.withKeywordVariants(ctx, request); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrWithKeywordVariants")
		return nil, nil, err
	}
	products, total, pages, err := q.productRepository.FindProducts(ctx, request)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindProducts")
		return nil, nil, err
	}
	n := len(products)
	rows := make([]*models.Product, n)
	if n > 0 {
		copy(rows, products)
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

func (q *productService) InfiniteScrollProducts(
	ctx context.Context,
	request *models.ProductFilter,
) (*models.InfiniteScroll, error) {
	ctxt := "ProductService-InfiniteScrollProducts"
	if err := q.withKeywordVariants(ctx, request); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrWithKeywordVariants")
		return nil, err
	}
	products, nextRowNo, err := q.productRepository.InfiniteScrollProducts(ctx, request)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrInfiniteScrollProducts")
		return nil, err
	}
	rows := make([]any, len(products))
	for i := range products {
		rows[i] = products[i]
	}
	infiniteScroll, err := models.NewInfiniteScroll(
		request.Limit,
		nextRowNo,
		request.PaginationURL,
		request.UrlValues,
		rows,
	)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrNewInfiniteScroll")
		return nil, err
	}
	return infiniteScroll, nil
}

func (q *productService) FindProduct(
	ctx context.Context,
	request *models.ProductFilter,
) (*models.Product, error) {
	ctxt := "ProductService-FindProduct"
	response, err := q.productRepository.FindProduct(ctx, request)
	if err != nil && !errors.Is(err, models.ErrProductNotFound) {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindProduct")
	}
	return response, err
}

func (q *productService) CreateProduct(
	ctx context.Context,
	tx pgx.Tx,
	request *models.Product,
) (*models.Product, error) {
	ctxt := "ProductService-CreateProduct"
	response, err := q.productRepository.CreateProduct(ctx, tx, request)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCreateProduct")
	}
	return response, err
}

func (q *productService) UpdateProduct(
	ctx context.Context,
	tx pgx.Tx,
	request *models.Product,
) (*models.Product, error) {
	ctxt := "ProductService-UpdateProduct"
	response, err := q.productRepository.UpdateProduct(ctx, tx, request)
	if err != nil && !errors.Is(err, models.ErrProductNotFound) {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrUpdateProduct")
	}
	return response, err
}

func (q *productService) SaveProduct(
	ctx context.Context,
	tx pgx.Tx,
	request *models.Product,
) (*models.Product, error) {
	ctxt := "ProductService-SaveProduct"
	response, err := q.productRepository.SaveProduct(ctx, tx, request)
	if err != nil && !errors.Is(err, models.ErrProductNotFound) {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrSaveProduct")
	}
	return response, err
}

func (q *productService) ReplacePhoto(
	ctx context.Context,
	tx pgx.Tx,
	oldPhoto,
	newPhoto string,
) error {
	ctxt := "ProductService-ReplacePhoto"
	err := q.productRepository.ReplacePhoto(ctx, tx, oldPhoto, newPhoto)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrReplacePhoto")
	}
	return err
}
