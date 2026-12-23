package services

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/roysitumorang/laukpauk/models"
	"github.com/roysitumorang/laukpauk/repositories"
)

type RecipeGuideService interface {
	FindRecipeGuides(
		ctx context.Context,
		request *models.RecipeGuideFilter,
	) ([]*models.RecipeGuide, *models.Pagination, error)
	FindRecipeGuide(
		ctx context.Context,
		request *models.RecipeGuideFilter,
	) (*models.RecipeGuide, error)
	CreateRecipeGuide(
		ctx context.Context,
		tx pgx.Tx,
		request *models.RecipeGuide,
	) (*models.RecipeGuide, error)
	UpdateRecipeGuide(
		ctx context.Context,
		tx pgx.Tx,
		request *models.RecipeGuide,
	) (*models.RecipeGuide, error)
}

type recipeGuideService struct {
	recipeGuideRepository repositories.RecipeGuideRepository
}

func NewRecipeGuideService(
	recipeGuideRepository repositories.RecipeGuideRepository,
) RecipeGuideService {
	return &recipeGuideService{
		recipeGuideRepository: recipeGuideRepository,
	}
}

func (q *recipeGuideService) FindRecipeGuides(
	ctx context.Context,
	request *models.RecipeGuideFilter,
) ([]*models.RecipeGuide, *models.Pagination, error) {
	recipeGuides, total, pages, err := q.recipeGuideRepository.FindRecipeGuides(ctx, request)
	if err != nil {
		return nil, nil, err
	}
	n := len(recipeGuides)
	rows := make([]*models.RecipeGuide, n)
	if n > 0 {
		copy(rows, recipeGuides)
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

func (q *recipeGuideService) FindRecipeGuide(
	ctx context.Context,
	request *models.RecipeGuideFilter,
) (*models.RecipeGuide, error) {
	return q.recipeGuideRepository.FindRecipeGuide(ctx, request)
}

func (q *recipeGuideService) CreateRecipeGuide(
	ctx context.Context,
	tx pgx.Tx,
	request *models.RecipeGuide,
) (*models.RecipeGuide, error) {
	return q.recipeGuideRepository.CreateRecipeGuide(ctx, tx, request)
}

func (q *recipeGuideService) UpdateRecipeGuide(
	ctx context.Context,
	tx pgx.Tx,
	request *models.RecipeGuide,
) (*models.RecipeGuide, error) {
	return q.recipeGuideRepository.UpdateRecipeGuide(ctx, tx, request)
}
