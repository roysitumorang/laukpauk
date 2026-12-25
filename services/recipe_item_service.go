package services

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/roysitumorang/laukpauk/models"
	"github.com/roysitumorang/laukpauk/repositories"
)

type RecipeItemService interface {
	FindRecipeItems(
		ctx context.Context,
		request *models.RecipeItemFilter,
	) ([]*models.RecipeItem, *models.Pagination, error)
	FindRecipeItem(
		ctx context.Context,
		request *models.RecipeItemFilter,
	) (*models.RecipeItem, error)
	CreateRecipeItem(
		ctx context.Context,
		tx pgx.Tx,
		request *models.RecipeItem,
	) (*models.RecipeItem, error)
	UpdateRecipeItem(
		ctx context.Context,
		tx pgx.Tx,
		request *models.RecipeItem,
	) (*models.RecipeItem, error)
	SaveRecipeItem(
		ctx context.Context,
		tx pgx.Tx,
		request *models.RecipeItem,
	) (*models.RecipeItem, error)
	ReplaceProductPhoto(
		ctx context.Context,
		tx pgx.Tx,
		oldProductPhoto,
		newProductPhoto string,
	) error
}

type recipeItemService struct {
	recipeItemRepository repositories.RecipeItemRepository
}

func NewRecipeItemService(
	recipeItemRepository repositories.RecipeItemRepository,
) RecipeItemService {
	return &recipeItemService{
		recipeItemRepository: recipeItemRepository,
	}
}

func (q *recipeItemService) FindRecipeItems(
	ctx context.Context,
	request *models.RecipeItemFilter,
) ([]*models.RecipeItem, *models.Pagination, error) {
	recipeItems, total, pages, err := q.recipeItemRepository.FindRecipeItems(ctx, request)
	if err != nil {
		return nil, nil, err
	}
	n := len(recipeItems)
	rows := make([]*models.RecipeItem, n)
	if n > 0 {
		copy(rows, recipeItems)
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

func (q *recipeItemService) FindRecipeItem(
	ctx context.Context,
	request *models.RecipeItemFilter,
) (*models.RecipeItem, error) {
	return q.recipeItemRepository.FindRecipeItem(ctx, request)
}

func (q *recipeItemService) CreateRecipeItem(
	ctx context.Context,
	tx pgx.Tx,
	request *models.RecipeItem,
) (*models.RecipeItem, error) {
	return q.recipeItemRepository.CreateRecipeItem(ctx, tx, request)
}

func (q *recipeItemService) UpdateRecipeItem(
	ctx context.Context,
	tx pgx.Tx,
	request *models.RecipeItem,
) (*models.RecipeItem, error) {
	return q.recipeItemRepository.UpdateRecipeItem(ctx, tx, request)
}

func (q *recipeItemService) SaveRecipeItem(
	ctx context.Context,
	tx pgx.Tx,
	request *models.RecipeItem,
) (*models.RecipeItem, error) {
	return q.recipeItemRepository.SaveRecipeItem(ctx, tx, request)
}

func (q *recipeItemService) ReplaceProductPhoto(
	ctx context.Context,
	tx pgx.Tx,
	oldProductPhoto,
	newProductPhoto string,
) error {
	return q.recipeItemRepository.ReplaceProductPhoto(ctx, tx, oldProductPhoto, newProductPhoto)
}
