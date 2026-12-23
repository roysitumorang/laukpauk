package services

import (
	"context"

	"github.com/jackc/pgx/v5"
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
}

type settingService struct {
	settingRepository repositories.SettingRepository
	// env MESSAGING_CHANNEL, answered as the setting's messaging_channel
	messagingChannel string
}

func NewSettingService(
	settingRepository repositories.SettingRepository,
	messagingChannel string,
) SettingService {
	return &settingService{
		settingRepository: settingRepository,
		messagingChannel:  messagingChannel,
	}
}

func (q *settingService) FindSetting(
	ctx context.Context,
) (*models.Setting, error) {
	response, err := q.settingRepository.FindSetting(ctx)
	if response != nil {
		response.MessagingChannel = q.messagingChannel
	}
	return response, err
}

func (q *settingService) UpdateSetting(
	ctx context.Context,
	tx pgx.Tx,
	request *models.Setting,
) (*models.Setting, error) {
	response, err := q.settingRepository.UpdateSetting(ctx, tx, request)
	if response != nil {
		response.MessagingChannel = q.messagingChannel
	}
	return response, err
}
