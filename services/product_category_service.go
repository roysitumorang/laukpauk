package services

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/roysitumorang/laukpauk/models"
	"github.com/roysitumorang/laukpauk/repositories"
)

type ProductCategoryService interface {
	FindProductCategories(
		ctx context.Context,
		request *models.ProductCategoryFilter,
	) ([]*models.ProductCategory, *models.Pagination, error)
	FindProductCategory(
		ctx context.Context,
		request *models.ProductCategoryFilter,
	) (*models.ProductCategory, error)
	CreateProductCategory(
		ctx context.Context,
		tx pgx.Tx,
		request *models.ProductCategory,
	) (*models.ProductCategory, error)
	UpdateProductCategory(
		ctx context.Context,
		tx pgx.Tx,
		request *models.ProductCategory,
	) (*models.ProductCategory, error)
	SaveProductCategory(
		ctx context.Context,
		tx pgx.Tx,
		request *models.ProductCategory,
	) (*models.ProductCategory, error)
	ReplacePhoto(
		ctx context.Context,
		tx pgx.Tx,
		oldPhoto,
		newPhoto string,
	) error
}

type productCategoryService struct {
	productCategoryRepository repositories.ProductCategoryRepository
}

func NewProductCategoryService(
	productCategoryRepository repositories.ProductCategoryRepository,
) ProductCategoryService {
	return &productCategoryService{
		productCategoryRepository: productCategoryRepository,
	}
}

func (q *productCategoryService) FindProductCategories(
	ctx context.Context,
	request *models.ProductCategoryFilter,
) ([]*models.ProductCategory, *models.Pagination, error) {
	productCategories, total, pages, err := q.productCategoryRepository.FindProductCategories(ctx, request)
	if err != nil {
		return nil, nil, err
	}
	n := len(productCategories)
	rows := make([]*models.ProductCategory, n)
	if n > 0 {
		copy(rows, productCategories)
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

func (q *productCategoryService) FindProductCategory(
	ctx context.Context,
	request *models.ProductCategoryFilter,
) (*models.ProductCategory, error) {
	return q.productCategoryRepository.FindProductCategory(ctx, request)
}

func (q *productCategoryService) CreateProductCategory(
	ctx context.Context,
	tx pgx.Tx,
	request *models.ProductCategory,
) (*models.ProductCategory, error) {
	return q.productCategoryRepository.CreateProductCategory(ctx, tx, request)
}

func (q *productCategoryService) UpdateProductCategory(
	ctx context.Context,
	tx pgx.Tx,
	request *models.ProductCategory,
) (*models.ProductCategory, error) {
	return q.productCategoryRepository.UpdateProductCategory(ctx, tx, request)
}

func (q *productCategoryService) SaveProductCategory(
	ctx context.Context,
	tx pgx.Tx,
	request *models.ProductCategory,
) (*models.ProductCategory, error) {
	return q.productCategoryRepository.SaveProductCategory(ctx, tx, request)
}

func (q *productCategoryService) ReplacePhoto(
	ctx context.Context,
	tx pgx.Tx,
	oldPhoto,
	newPhoto string,
) error {
	return q.productCategoryRepository.ReplacePhoto(ctx, tx, oldPhoto, newPhoto)
}
