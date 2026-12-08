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
}

type messageService struct {
	messageRepository repositories.MessageRepository
	kafkaClient       *externals.KafkaClient
	zenzivaClient     *externals.ZenzivaClient
}

func NewMessageService(
	messageRepository repositories.MessageRepository,
	kafkaClient *externals.KafkaClient,
	zenzivaClient *externals.ZenzivaClient,
) MessageService {
	return &messageService{
		messageRepository: messageRepository,
		kafkaClient:       kafkaClient,
		zenzivaClient:     zenzivaClient,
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
	if topic != models.TopicMessage {
		return nil
	}
	switch payload.Event {
	case models.TopicMessageEventSend:
		message, err := q.messageRepository.FindMessage(
			ctx,
			models.NewMessageFilter().
				WithMessageIDs(payload.ID).
				WithDeliveryStatusBlank(),
		)
		if err != nil && errors.Is(err, models.ErrMessageNotFound) {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindMessage")
			return err
		}
		if message == nil {
			return nil
		}
		var providerMessageID *int64
		if message.MessageType != models.MessageTypeText {
			code, err := helper.Decrypt(message.Body)
			if err != nil {
				helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrDecrypt")
				return err
			}
			var otpMessage string
			switch message.MessageType {
			case models.MessageTypeMobilePhoneConfirmation:
				otpMessage = helper.Sprintf("Use %s to confirm your mobile number. If you did not sign up, ignore this message.", code)
			case models.MessageTypeUnlock:
				otpMessage = helper.Sprintf("Your account was locked after too many failed sign-in attempts. Use %s to unlock it.", code)
			case models.MessageTypePasswordReset:
				otpMessage = helper.Sprintf("Use %s to reset your password. If you did not ask for it, ignore this message.", code)
			}
			if providerMessageID, err = q.zenzivaClient.SendOTP(ctx, message.MobilePhone, otpMessage); err != nil {
				helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrSendOTP")
				return err
			}
		} else if providerMessageID, err = q.zenzivaClient.SendSMS(ctx, message.MobilePhone, message.Body); err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrSendSMS")
			return err
		}
		if providerMessageID == nil {
			return nil
		}
		message.ProviderMessageID = providerMessageID
		message.SentAt = new(models.NanoTime{Time: time.Now()})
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
	case models.TopicMessageEventCheckReport:
		message, err := q.messageRepository.FindMessage(
			ctx,
			models.NewMessageFilter().
				WithMessageIDs(payload.ID).
				WithDeliveryStatusBlank(),
		)
		if err != nil && errors.Is(err, models.ErrMessageNotFound) {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindMessage")
			return err
		}
		if message == nil ||
			message.ProviderMessageID == nil {
			return nil
		}
		deliveryStatus, err := q.zenzivaClient.CheckReport(ctx, *message.ProviderMessageID)
		if err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCheckReport")
			return err
		}
		if deliveryStatus == nil {
			return nil
		}
		message.DeliveryStatus = deliveryStatus
		message.UpdatedAt = models.NanoTime{Time: time.Now()}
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
	}
	return nil
}
