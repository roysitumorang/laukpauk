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

type SettingService interface {
	FindSetting(
		ctx context.Context,
	) (*models.Setting, error)
	UpdateSetting(
		ctx context.Context,
		tx pgx.Tx,
		request *models.Setting,
	) (*models.Setting, error)
	ReplaceDefaultPhotos(
		ctx context.Context,
		tx pgx.Tx,
		previous,
		current *models.Setting,
	) error
}

type settingService struct {
	settingRepository repositories.SettingRepository
}

func NewSettingService(
	settingRepository repositories.SettingRepository,
) SettingService {
	return &settingService{
		settingRepository: settingRepository,
	}
}

func (q *settingService) FindSetting(
	ctx context.Context,
) (*models.Setting, error) {
	ctxt := "SettingService-FindSetting"
	response, err := q.settingRepository.FindSetting(ctx)
	if err != nil && !errors.Is(err, models.ErrSettingNotFound) {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindSetting")
	}
	return response, err
}

func (q *settingService) UpdateSetting(
	ctx context.Context,
	tx pgx.Tx,
	request *models.Setting,
) (*models.Setting, error) {
	ctxt := "SettingService-UpdateSetting"
	response, err := q.settingRepository.UpdateSetting(ctx, tx, request)
	if err != nil && !errors.Is(err, models.ErrSettingNotFound) {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrUpdateSetting")
	}
	return response, err
}

func (q *settingService) ReplaceDefaultPhotos(
	ctx context.Context,
	tx pgx.Tx,
	previous,
	current *models.Setting,
) error {
	ctxt := "SettingService-ReplaceDefaultPhotos"
	err := q.settingRepository.ReplaceDefaultPhotos(ctx, tx, previous, current)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrReplaceDefaultPhotos")
	}
	return err
}
