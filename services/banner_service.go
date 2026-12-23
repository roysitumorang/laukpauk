package services

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/roysitumorang/laukpauk/models"
	"github.com/roysitumorang/laukpauk/repositories"
)

type BannerService interface {
	FindBanners(
		ctx context.Context,
		request *models.BannerFilter,
	) ([]*models.Banner, *models.Pagination, error)
	FindBanner(
		ctx context.Context,
		request *models.BannerFilter,
	) (*models.Banner, error)
	CreateBanner(
		ctx context.Context,
		tx pgx.Tx,
		request *models.Banner,
	) (*models.Banner, error)
	UpdateBanner(
		ctx context.Context,
		tx pgx.Tx,
		request *models.Banner,
	) (*models.Banner, error)
	ReplacePhoto(
		ctx context.Context,
		tx pgx.Tx,
		oldPhoto,
		newPhoto string,
	) error
}

type bannerService struct {
	bannerRepository repositories.BannerRepository
}

func NewBannerService(
	bannerRepository repositories.BannerRepository,
) BannerService {
	return &bannerService{
		bannerRepository: bannerRepository,
	}
}

func (q *bannerService) FindBanners(
	ctx context.Context,
	request *models.BannerFilter,
) ([]*models.Banner, *models.Pagination, error) {
	banners, total, pages, err := q.bannerRepository.FindBanners(ctx, request)
	if err != nil {
		return nil, nil, err
	}
	n := len(banners)
	rows := make([]*models.Banner, n)
	if n > 0 {
		copy(rows, banners)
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

func (q *bannerService) FindBanner(
	ctx context.Context,
	request *models.BannerFilter,
) (*models.Banner, error) {
	return q.bannerRepository.FindBanner(ctx, request)
}

func (q *bannerService) CreateBanner(
	ctx context.Context,
	tx pgx.Tx,
	request *models.Banner,
) (*models.Banner, error) {
	return q.bannerRepository.CreateBanner(ctx, tx, request)
}

func (q *bannerService) UpdateBanner(
	ctx context.Context,
	tx pgx.Tx,
	request *models.Banner,
) (*models.Banner, error) {
	return q.bannerRepository.UpdateBanner(ctx, tx, request)
}

func (q *bannerService) ReplacePhoto(
	ctx context.Context,
	tx pgx.Tx,
	oldPhoto,
	newPhoto string,
) error {
	return q.bannerRepository.ReplacePhoto(ctx, tx, oldPhoto, newPhoto)
}
