package services

import (
	"context"
	"errors"
	"log/slog"
	"maps"
	"strconv"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/roysitumorang/laukpauk/externals"
	"github.com/roysitumorang/laukpauk/helper"
	"github.com/roysitumorang/laukpauk/models"
	"github.com/roysitumorang/laukpauk/repositories"
)

type NotificationService interface {
	FindNotifications(
		ctx context.Context,
		request *models.NotificationFilter,
	) ([]*models.Notification, *models.Pagination, error)
	FindNotificationsBeforeID(
		ctx context.Context,
		request *models.NotificationFilter,
	) (*models.CursorPage, error)
	FindNotification(
		ctx context.Context,
		request *models.NotificationFilter,
	) (*models.Notification, error)
	CreateNotification(
		ctx context.Context,
		tx pgx.Tx,
		request *models.Notification,
	) (*models.Notification, error)
	UpdateNotification(
		ctx context.Context,
		tx pgx.Tx,
		request *models.Notification,
	) (*models.Notification, error)
	DeleteNotification(
		ctx context.Context,
		tx pgx.Tx,
		notificationID uuid.UUID,
	) error
	MarkNotificationsRead(
		ctx context.Context,
		tx pgx.Tx,
		userID uuid.UUID,
	) (int64, error)
	ConsumeMessage(
		ctx context.Context,
		topic models.Topic,
		message models.TopicPayload,
	) error
}

type notificationService struct {
	notificationRepository       repositories.NotificationRepository
	notificationTargetRepository repositories.NotificationTargetRepository
	userRepository               repositories.UserRepository
	publisher                    Publisher
	fcmClient                    *externals.FcmClient
}

func NewNotificationService(
	notificationRepository repositories.NotificationRepository,
	notificationTargetRepository repositories.NotificationTargetRepository,
	userRepository repositories.UserRepository,
	publisher Publisher,
	fcmClient *externals.FcmClient,
) NotificationService {
	return &notificationService{
		notificationRepository:       notificationRepository,
		notificationTargetRepository: notificationTargetRepository,
		userRepository:               userRepository,
		publisher:                    publisher,
		fcmClient:                    fcmClient,
	}
}

func (q *notificationService) FindNotifications(
	ctx context.Context,
	request *models.NotificationFilter,
) ([]*models.Notification, *models.Pagination, error) {
	notifications, total, pages, err := q.notificationRepository.FindNotifications(ctx, request)
	if err != nil {
		return nil, nil, err
	}
	n := len(notifications)
	rows := make([]*models.Notification, n)
	if n > 0 {
		copy(rows, notifications)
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

// FindNotificationsBeforeID returns a page of notifications, newest first, whose links.next continues after its last row (before_id).
func (q *notificationService) FindNotificationsBeforeID(
	ctx context.Context,
	request *models.NotificationFilter,
) (*models.CursorPage, error) {
	notifications, nextBeforeID, err := q.notificationRepository.FindNotificationsBeforeID(ctx, request)
	if err != nil {
		return nil, err
	}
	page, err := models.NewCursorPage(request.Limit, nextBeforeID, request.PaginationURL, request.UrlValues, len(notifications))
	if err != nil {
		return nil, err
	}
	for i := range notifications {
		page.Rows[i] = notifications[i]
	}
	return page, nil
}

func (q *notificationService) FindNotification(
	ctx context.Context,
	request *models.NotificationFilter,
) (*models.Notification, error) {
	return q.notificationRepository.FindNotification(ctx, request)
}

func (q *notificationService) CreateNotification(
	ctx context.Context,
	tx pgx.Tx,
	request *models.Notification,
) (*models.Notification, error) {
	response, err := q.notificationRepository.CreateNotification(ctx, tx, request)
	if err != nil {
		return nil, err
	}
	if err = q.userRepository.AddUnreadNotifications(ctx, tx, response.UserID, unread(response)); err != nil {
		return nil, err
	}
	return response, nil
}

func (q *notificationService) UpdateNotification(
	ctx context.Context,
	tx pgx.Tx,
	request *models.Notification,
) (*models.Notification, error) {
	// locked first, so a concurrent change of the same notification (two reads) counts once
	current, err := q.notificationRepository.LockNotification(ctx, tx, request.ID)
	if err != nil {
		return nil, err
	}
	response, err := q.notificationRepository.UpdateNotification(ctx, tx, request)
	if err != nil {
		return nil, err
	}
	if err = q.userRepository.AddUnreadNotifications(ctx, tx, response.UserID, unread(response)-unread(current)); err != nil {
		return nil, err
	}
	return response, nil
}

func (q *notificationService) DeleteNotification(
	ctx context.Context,
	tx pgx.Tx,
	notificationID uuid.UUID,
) error {
	current, err := q.notificationRepository.LockNotification(ctx, tx, notificationID)
	if err != nil {
		return err
	}
	if err = q.notificationRepository.DeleteNotification(ctx, tx, notificationID); err != nil {
		return err
	}
	return q.userRepository.AddUnreadNotifications(ctx, tx, current.UserID, -unread(current))
}

func (q *notificationService) ConsumeMessage(
	ctx context.Context,
	topic models.Topic,
	message models.TopicPayload,
) error {
	ctxt := "NotificationService-ConsumeMessage"
	if topic != models.TopicNotification {
		return nil
	}
	switch message.Event {
	case models.TopicNotificationEventSend:
		notification, err := q.notificationRepository.FindNotification(
			ctx,
			models.NewNotificationFilter().
				WithNotificationIDs(message.ID).
				WithQueuedAtBlank(new(false)).
				WithSentAtBlank(new(true)),
		)
		// gone, a draft, or already sent: nothing to do
		if errors.Is(err, models.ErrNotificationNotFound) {
			return nil
		}
		if err != nil {
			return err
		}
		notificationTargets, _, _, err := q.notificationTargetRepository.FindNotificationTargets(
			ctx,
			models.NewNotificationTargetFilter().
				WithUserIDs(notification.UserID),
		)
		if err != nil {
			return err
		}
		if len(notificationTargets) == 0 {
			return nil
		}
		var photo string
		if notification.Photo != nil {
			photo = *notification.Photo
		}
		// the recipient's badge count rides along, so the apps set it without asking for the profile
		data := make(map[string]string, len(notification.Params)+1)
		maps.Copy(data, notification.Params)
		user, err := q.userRepository.FindUser(ctx, models.NewUserFilter().WithUserIDs(notification.UserID))
		if err != nil {
			return err
		}
		data["unread_notifications"] = strconv.FormatInt(user.UnreadNotifications, 10)
		for _, notificationTarget := range notificationTargets {
			if _, err = q.fcmClient.Send(
				ctx,
				notificationTarget.FirebaseInstallationID,
				notification.Subject,
				notification.Body,
				photo,
				data,
			); err != nil {
				return err
			}
		}
		notification.SentAt = new(models.NanoTime{Time: time.Now()})
		tx, err := repositories.BeginTx(ctx)
		if err != nil {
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
		if _, err = q.notificationRepository.UpdateNotification(ctx, tx, notification); err != nil {
			return err
		}
		if err = tx.Commit(ctx); err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCommit")
			return helper.Unexpected(err)
		}
	case models.TopicNotificationEventBadge:
		user, err := q.userRepository.FindUser(ctx, models.NewUserFilter().WithUserIDs(message.ID))
		if errors.Is(err, models.ErrUserNotFound) {
			return nil
		}
		if err != nil {
			return err
		}
		// buyers only: the Android app handles a data-only push in the background. The seller app is a web app,
		// where a push must show a notification; it reads the profile again when its tab gets the focus.
		if user.Role != models.RoleBuyer {
			return nil
		}
		notificationTargets, _, _, err := q.notificationTargetRepository.FindNotificationTargets(
			ctx,
			models.NewNotificationTargetFilter().
				WithUserIDs(user.ID),
		)
		if err != nil {
			return err
		}
		data := map[string]string{
			"type":                 "badge",
			"unread_notifications": strconv.FormatInt(user.UnreadNotifications, 10),
		}
		for _, notificationTarget := range notificationTargets {
			if _, err = q.fcmClient.Send(ctx, notificationTarget.FirebaseInstallationID, "", "", "", data); err != nil {
				return err
			}
		}
	}
	return nil
}

// unread is 1 for a notification its user can see (queued) and has not read: what users.unread_notifications counts.
func unread(notification *models.Notification) int64 {
	if notification.QueuedAt != nil && notification.ReadAt == nil {
		return 1
	}
	return 0
}

// MarkNotificationsRead marks all of the user's queued, unread notifications read, and takes as many off their
// unread_notifications.
func (q *notificationService) MarkNotificationsRead(
	ctx context.Context,
	tx pgx.Tx,
	userID uuid.UUID,
) (int64, error) {
	n, err := q.notificationRepository.MarkNotificationsRead(ctx, tx, userID, models.NanoTime{Time: time.Now()})
	if err != nil {
		return 0, err
	}
	if err = q.userRepository.AddUnreadNotifications(ctx, tx, userID, -n); err != nil {
		return 0, err
	}
	return n, nil
}
