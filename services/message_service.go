package services

import (
	"context"
	"errors"
	"log/slog"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/roysitumorang/laukpauk/externals"
	"github.com/roysitumorang/laukpauk/helper"
	"github.com/roysitumorang/laukpauk/models"
	"github.com/roysitumorang/laukpauk/repositories"
)

type MessageService interface {
	FindMessages(
		ctx context.Context,
		request *models.MessageFilter,
	) ([]*models.Message, *models.Pagination, error)
	FindMessage(
		ctx context.Context,
		request *models.MessageFilter,
	) (*models.Message, error)
	CreateMessage(
		ctx context.Context,
		tx pgx.Tx,
		request *models.Message,
	) (*models.Message, error)
	UpdateMessage(
		ctx context.Context,
		tx pgx.Tx,
		request *models.Message,
	) (*models.Message, error)
	DeleteMessage(
		ctx context.Context,
		tx pgx.Tx,
		messageID uuid.UUID,
	) (int64, error)
	ConsumeMessage(
		ctx context.Context,
		topic models.Topic,
		payload models.TopicPayload,
	) error
	UpdateDeliveryStatus(
		ctx context.Context,
		providerMessageID,
		deliveryStatus string,
	) error
}

type messageService struct {
	messageRepository repositories.MessageRepository
	publisher         Publisher
	whatsappClient    *externals.WhatsappClient
	accountLockedTemplateName,
	accountLockedTemplateLanguage string
	// env MESSAGING_CHANNEL: messages go out through WhatsApp, or to the Telegram chat that proved the number
	messagingChannel       string
	telegramClient         *externals.TelegramClient
	telegramChatRepository repositories.TelegramChatRepository
}

func NewMessageService(
	messageRepository repositories.MessageRepository,
	publisher Publisher,
	whatsappClient *externals.WhatsappClient,
	accountLockedTemplateName,
	accountLockedTemplateLanguage string,
	messagingChannel string,
	telegramClient *externals.TelegramClient,
	telegramChatRepository repositories.TelegramChatRepository,
) MessageService {
	return &messageService{
		messageRepository:             messageRepository,
		publisher:                     publisher,
		whatsappClient:                whatsappClient,
		accountLockedTemplateName:     accountLockedTemplateName,
		accountLockedTemplateLanguage: accountLockedTemplateLanguage,
		messagingChannel:              messagingChannel,
		telegramClient:                telegramClient,
		telegramChatRepository:        telegramChatRepository,
	}
}

func (q *messageService) FindMessages(
	ctx context.Context,
	request *models.MessageFilter,
) ([]*models.Message, *models.Pagination, error) {
	ctxt := "MessageService-FindMessages"
	messages, total, pages, err := q.messageRepository.FindMessages(ctx, request)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindMessages")
		return nil, nil, err
	}
	n := len(messages)
	rows := make([]*models.Message, n)
	if n > 0 {
		copy(rows, messages)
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

func (q *messageService) FindMessage(
	ctx context.Context,
	request *models.MessageFilter,
) (*models.Message, error) {
	ctxt := "MessageService-FindMessage"
	response, err := q.messageRepository.FindMessage(ctx, request)
	if err != nil && !errors.Is(err, models.ErrMessageNotFound) {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindMessage")
	}
	return response, err
}

func (q *messageService) CreateMessage(
	ctx context.Context,
	tx pgx.Tx,
	request *models.Message,
) (*models.Message, error) {
	ctxt := "MessageService-CreateMessage"
	response, err := q.messageRepository.CreateMessage(ctx, tx, request)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCreateMessage")
		return nil, err
	}
	return response, nil
}

func (q *messageService) UpdateMessage(
	ctx context.Context,
	tx pgx.Tx,
	request *models.Message,
) (*models.Message, error) {
	ctxt := "MessageService-UpdateMessage"
	response, err := q.messageRepository.UpdateMessage(ctx, tx, request)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrUpdateMessage")
		return nil, err
	}
	return response, nil
}

func (q *messageService) DeleteMessage(
	ctx context.Context,
	tx pgx.Tx,
	messageID uuid.UUID,
) (int64, error) {
	ctxt := "MessageService-DeleteMessage"
	response, err := q.messageRepository.DeleteMessage(ctx, tx, messageID)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrDeleteMessage")
	}
	return response, err
}

func (q *messageService) ConsumeMessage(
	ctx context.Context,
	topic models.Topic,
	payload models.TopicPayload,
) error {
	ctxt := "MessageService-ConsumeMessage"
	if topic != models.TopicMessage || payload.Event != models.TopicMessageEventSend {
		return nil
	}
	message, err := q.messageRepository.FindMessage(
		ctx,
		models.NewMessageFilter().
			WithMessageIDs(payload.ID).
			WithDeliveryStatusBlank(),
	)
	if errors.Is(err, models.ErrMessageNotFound) {
		return nil
	}
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindMessage")
		return err
	}
	var providerMessageID, deliveryStatus string
	if q.messagingChannel == models.MessagingChannelTelegram {
		providerMessageID, err = q.sendTelegram(ctx, message)
		deliveryStatus = externals.TelegramStatusSent
	} else {
		// a warning starts a conversation, so it needs an approved template; text only arrives within 24 hours of
		// the user writing to the business number
		var response *externals.WhatsappResponse
		if message.MessageType == models.MessageTypeAccountLocked {
			response, err = q.whatsappClient.SendTemplate(
				ctx,
				message.MobilePhone,
				q.accountLockedTemplateName,
				q.accountLockedTemplateLanguage,
			)
		} else {
			response, err = q.whatsappClient.SendText(ctx, message.MobilePhone, message.Body, false)
		}
		if err == nil {
			providerMessageID = response.MessageID()
		}
		deliveryStatus = externals.WhatsappStatusAccepted
	}
	now := models.NanoTime{Time: time.Now()}
	message.Channel = new(q.channel())
	if err != nil {
		// not resent: a number without WhatsApp (or without a Telegram chat), a refused message or a missing setting
		// fails the same way
		helper.Log(ctx, slog.LevelError, helper.Sprintf("message %s to %s: %s", message.ID, message.MobilePhone, err.Error()), ctxt, "ErrSend")
		message.DeliveryStatus = new(externals.WhatsappStatusFailed)
	} else {
		message.ProviderMessageID = &providerMessageID
		message.DeliveryStatus = &deliveryStatus
		message.SentAt = &now
	}
	message.UpdatedAt = now
	tx, err := repositories.BeginTx(ctx)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrBeginTx")
		return err
	}
	defer func(ctx context.Context) {
		if err = tx.Rollback(ctx); errors.Is(err, pgx.ErrTxClosed) {
			err = nil
		}
		if err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrRollback")
		}
	}(ctx)
	if _, err = q.messageRepository.UpdateMessage(ctx, tx, message); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrUpdateMessage")
		return err
	}
	if err = tx.Commit(ctx); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCommit")
		return err
	}
	return nil
}

// channel is MESSAGING_CHANNEL, whatsapp when unset
func (q *messageService) channel() string {
	if q.messagingChannel == models.MessagingChannelTelegram {
		return models.MessagingChannelTelegram
	}
	return models.MessagingChannelWhatsapp
}

// sendTelegram sends the message to the Telegram chat that proved its number: an account locked warning as
// models.TelegramAccountLockedText (Telegram has no templates), any other message as its body
func (q *messageService) sendTelegram(ctx context.Context, message *models.Message) (string, error) {
	chatID, err := q.telegramChatRepository.FindChatID(ctx, message.MobilePhone)
	if err != nil {
		return "", err
	}
	text := message.Body
	if message.MessageType == models.MessageTypeAccountLocked {
		text = models.TelegramAccountLockedText
	}
	return q.telegramClient.SendText(ctx, chatID, text)
}

// UpdateDeliveryStatus stores a WhatsApp delivery status on the message sent as providerMessageID. Statuses only
// move forward (see MessageRepository.UpdateDeliveryStatus); a status for a message that isn't ours changes nothing.
func (q *messageService) UpdateDeliveryStatus(
	ctx context.Context,
	providerMessageID,
	deliveryStatus string,
) error {
	ctxt := "MessageService-UpdateDeliveryStatus"
	tx, err := repositories.BeginTx(ctx)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrBeginTx")
		return err
	}
	defer func(ctx context.Context) {
		if err = tx.Rollback(ctx); errors.Is(err, pgx.ErrTxClosed) {
			err = nil
		}
		if err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrRollback")
		}
	}(ctx)
	if _, err = q.messageRepository.UpdateDeliveryStatus(
		ctx,
		tx,
		providerMessageID,
		deliveryStatus,
		models.NanoTime{Time: time.Now()},
	); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrUpdateDeliveryStatus")
		return err
	}
	if err = tx.Commit(ctx); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCommit")
		return err
	}
	return nil
}
