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

type PhotoService interface {
	FindPhotos(
		ctx context.Context,
		request *models.PhotoFilter,
	) ([]*models.Photo, *models.Pagination, error)
	FindPhoto(
		ctx context.Context,
		request *models.PhotoFilter,
	) (*models.Photo, error)
	CreatePhoto(
		ctx context.Context,
		tx pgx.Tx,
		request *models.Photo,
	) (*models.Photo, error)
	UpdatePhoto(
		ctx context.Context,
		tx pgx.Tx,
		request *models.Photo,
	) (*models.Photo, error)
}

type photoService struct {
	photoRepository repositories.PhotoRepository
}

func NewPhotoService(
	photoRepository repositories.PhotoRepository,
) PhotoService {
	return &photoService{
		photoRepository: photoRepository,
	}
}

func (q *photoService) FindPhotos(
	ctx context.Context,
	request *models.PhotoFilter,
) ([]*models.Photo, *models.Pagination, error) {
	ctxt := "PhotoService-FindPhotos"
	photos, total, pages, err := q.photoRepository.FindPhotos(ctx, request)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindPhotos")
		return nil, nil, err
	}
	n := len(photos)
	rows := make([]*models.Photo, n)
	if n > 0 {
		copy(rows, photos)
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

func (q *photoService) FindPhoto(
	ctx context.Context,
	request *models.PhotoFilter,
) (*models.Photo, error) {
	ctxt := "PhotoService-FindPhoto"
	response, err := q.photoRepository.FindPhoto(ctx, request)
	if err != nil && !errors.Is(err, models.ErrPhotoNotFound) {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindPhoto")
	}
	return response, err
}

func (q *photoService) CreatePhoto(
	ctx context.Context,
	tx pgx.Tx,
	request *models.Photo,
) (*models.Photo, error) {
	ctxt := "PhotoService-CreatePhoto"
	response, err := q.photoRepository.CreatePhoto(ctx, tx, request)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCreatePhoto")
	}
	return response, err
}

func (q *photoService) UpdatePhoto(
	ctx context.Context,
	tx pgx.Tx,
	request *models.Photo,
) (*models.Photo, error) {
	ctxt := "PhotoService-UpdatePhoto"
	response, err := q.photoRepository.UpdatePhoto(ctx, tx, request)
	if err != nil && !errors.Is(err, models.ErrPhotoNotFound) {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrUpdatePhoto")
	}
	return response, err
}
