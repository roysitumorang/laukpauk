package services

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/roysitumorang/laukpauk/models"
	"github.com/roysitumorang/laukpauk/repositories"
)

type RecipeService interface {
	FindRecipes(
		ctx context.Context,
		request *models.RecipeFilter,
	) ([]*models.Recipe, *models.Pagination, error)
	FindRecipe(
		ctx context.Context,
		request *models.RecipeFilter,
	) (*models.Recipe, error)
	CreateRecipe(
		ctx context.Context,
		tx pgx.Tx,
		request *models.Recipe,
	) (*models.Recipe, error)
	UpdateRecipe(
		ctx context.Context,
		tx pgx.Tx,
		request *models.Recipe,
	) (*models.Recipe, error)
	SaveRecipe(
		ctx context.Context,
		tx pgx.Tx,
		request *models.Recipe,
	) (*models.Recipe, error)
	ReplacePhoto(
		ctx context.Context,
		tx pgx.Tx,
		oldPhoto,
		newPhoto string,
	) error
}

type recipeService struct {
	recipeRepository repositories.RecipeRepository
}

func NewRecipeService(
	recipeRepository repositories.RecipeRepository,
) RecipeService {
	return &recipeService{
		recipeRepository: recipeRepository,
	}
}

func (q *recipeService) FindRecipes(
	ctx context.Context,
	request *models.RecipeFilter,
) ([]*models.Recipe, *models.Pagination, error) {
	recipes, total, pages, err := q.recipeRepository.FindRecipes(ctx, request)
	if err != nil {
		return nil, nil, err
	}
	n := len(recipes)
	rows := make([]*models.Recipe, n)
	if n > 0 {
		copy(rows, recipes)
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

func (q *recipeService) FindRecipe(
	ctx context.Context,
	request *models.RecipeFilter,
) (*models.Recipe, error) {
	return q.recipeRepository.FindRecipe(ctx, request)
}

func (q *recipeService) CreateRecipe(
	ctx context.Context,
	tx pgx.Tx,
	request *models.Recipe,
) (*models.Recipe, error) {
	return q.recipeRepository.CreateRecipe(ctx, tx, request)
}

func (q *recipeService) UpdateRecipe(
	ctx context.Context,
	tx pgx.Tx,
	request *models.Recipe,
) (*models.Recipe, error) {
	return q.recipeRepository.UpdateRecipe(ctx, tx, request)
}

func (q *recipeService) SaveRecipe(
	ctx context.Context,
	tx pgx.Tx,
	request *models.Recipe,
) (*models.Recipe, error) {
	return q.recipeRepository.SaveRecipe(ctx, tx, request)
}

func (q *recipeService) ReplacePhoto(
	ctx context.Context,
	tx pgx.Tx,
	oldPhoto,
	newPhoto string,
) error {
	return q.recipeRepository.ReplacePhoto(ctx, tx, oldPhoto, newPhoto)
}
