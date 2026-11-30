package controllers

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"time"
	"uuid"

	"github.com/gofiber/fiber/v3"
	"github.com/jackc/pgx/v5"
	"github.com/roysitumorang/laukpauk/externals"
	"github.com/roysitumorang/laukpauk/helper"
	"github.com/roysitumorang/laukpauk/middlewares"
	"github.com/roysitumorang/laukpauk/models"
	"github.com/roysitumorang/laukpauk/repositories"
	"github.com/roysitumorang/laukpauk/sanitizers"
	"github.com/roysitumorang/laukpauk/services"
)

type (
	notificationController struct {
		notificationService services.NotificationService
		kafkaClient         *externals.KafkaClient
		userService         services.UserService
		jsonWebTokenService services.JsonWebTokenService
	}
)

func NewNotificationController(
	notificationService services.NotificationService,
	kafkaClient *externals.KafkaClient,
	userService services.UserService,
	jsonWebTokenService services.JsonWebTokenService,
) *notificationController {
	return &notificationController{
		notificationService: notificationService,
		kafkaClient:         kafkaClient,
		userService:         userService,
		jsonWebTokenService: jsonWebTokenService,
	}
}

func (q *notificationController) Mount(r fiber.Router) {
	sellerKeyAuth := middlewares.KeyAuthMiddleware(models.RoleSeller, q.userService, q.jsonWebTokenService)
	r.Group("/v1/seller", sellerKeyAuth).
		Get("", q.V1SellerIndex).
		Get("/outbox", q.V1SellerOutbox).
		Post("", q.V1SellerCreate).
		Get("/:id", q.V1SellerShow).
		Put("/:id", q.V1SellerUpdate).
		Put("/:id/photo", q.V1SellerUpdatePhoto).
		Put("/:id/send", q.V1SellerSend).
		Delete("/:id", q.V1SellerDelete).
		Post("/:id/read", q.V1SellerRead)
}

func (q *notificationController) V1SellerIndex(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "NotificationController-V1SellerIndex"
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	request, err := sanitizers.FindNotifications(ctx, c)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindNotifications")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	rows, pagination, err := q.notificationService.FindNotifications(
		ctx,
		request.WithUserIDs(currentUser.ID),
	)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindNotifications")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	pagination.Rows = make([]any, len(rows))
	for i := range rows {
		pagination.Rows[i] = rows[i]
	}
	return helper.NewResponse(fiber.StatusOK).
		SetData(pagination).
		JSON(c)
}

// V1SellerOutbox lists the notifications sellers write to buyers, drafts included.
// status=draft or status=queued narrows the list.
func (q *notificationController) V1SellerOutbox(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "NotificationController-V1SellerOutbox"
	request, err := sanitizers.FindNotifications(ctx, c)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindNotifications")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	request.WithNotificationTypes(models.NotificationTypeOther)
	switch c.Query("status") {
	case "draft":
		request.WithQueuedAtBlank(new(true))
		request.UrlValues.Set("status", "draft")
	case "queued":
		request.WithQueuedAtBlank(new(false))
		request.UrlValues.Set("status", "queued")
	}
	rows, pagination, err := q.notificationService.FindNotifications(ctx, request)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindNotifications")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	if err = q.attachRecipients(ctx, rows...); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrAttachRecipients")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	pagination.Rows = make([]any, len(rows))
	for i := range rows {
		pagination.Rows[i] = rows[i]
	}
	return helper.NewResponse(fiber.StatusOK).
		SetData(pagination).
		JSON(c)
}

// V1SellerCreate saves a draft notification to a buyer. It is sent by PUT /:id/send,
// after an optional photo is set by PUT /:id/photo.
func (q *notificationController) V1SellerCreate(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "NotificationController-V1SellerCreate"
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	request, statusCode, err := sanitizers.ValidateNotification(ctx, c)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrValidateNotification")
		return helper.NewResponse(statusCode).
			SetMessage(err.Error()).
			JSON(c)
	}
	recipient, statusCode, err := q.findRecipient(ctx, request.UserID)
	if err != nil {
		return helper.NewResponse(statusCode).
			SetMessage(err.Error()).
			JSON(c)
	}
	request.NotificationType = models.NotificationTypeOther
	request.Link = nil
	request.LinkID = nil
	request.Photo = nil
	request.Params = map[string]string{}
	request.CreatedBy = currentUser.ID
	request.CreatedAt = models.NanoTime{Time: time.Now()}
	request.QueuedAt = nil
	request.SentAt = nil
	request.ReadAt = nil
	tx, err := repositories.BeginTx(ctx)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrBeginTx")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	defer func(ctx context.Context) {
		if err = tx.Rollback(ctx); errors.Is(err, pgx.ErrTxClosed) {
			err = nil
		}
		if err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrRollback")
		}
	}(ctx)
	notification, err := q.notificationService.CreateNotification(ctx, tx, request)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCreateNotification")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	if err = tx.Commit(ctx); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCommit")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	notification.Recipient = recipient
	return helper.NewResponse(fiber.StatusCreated).
		SetMessage("notification draft created successfully").
		SetData(notification).
		JSON(c)
}

func (q *notificationController) V1SellerShow(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "NotificationController-V1SellerShow"
	notification, statusCode, err := q.findOutboxNotification(c, false)
	if err != nil {
		return helper.NewResponse(statusCode).
			SetMessage(err.Error()).
			JSON(c)
	}
	if err = q.attachRecipients(ctx, notification); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrAttachRecipients")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	return helper.NewResponse(fiber.StatusOK).
		SetData(notification).
		JSON(c)
}

// V1SellerUpdate changes a draft's recipient, subject and body.
func (q *notificationController) V1SellerUpdate(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "NotificationController-V1SellerUpdate"
	notification, statusCode, err := q.findOutboxNotification(c, true)
	if err != nil {
		return helper.NewResponse(statusCode).
			SetMessage(err.Error()).
			JSON(c)
	}
	request, statusCode, err := sanitizers.ValidateNotification(ctx, c)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrValidateNotification")
		return helper.NewResponse(statusCode).
			SetMessage(err.Error()).
			JSON(c)
	}
	recipient, statusCode, err := q.findRecipient(ctx, request.UserID)
	if err != nil {
		return helper.NewResponse(statusCode).
			SetMessage(err.Error()).
			JSON(c)
	}
	notification.UserID = request.UserID
	notification.Subject = request.Subject
	notification.Body = request.Body
	response, statusCode, err := q.saveNotification(ctx, ctxt, notification)
	if err != nil {
		return helper.NewResponse(statusCode).
			SetMessage(err.Error()).
			JSON(c)
	}
	response.Recipient = recipient
	return helper.NewResponse(fiber.StatusOK).
		SetMessage("notification draft updated successfully").
		SetData(response).
		JSON(c)
}

// V1SellerUpdatePhoto replaces a draft's photo. The request body is the raw
// JPG, PNG or WEBP image; it is stored as WEBP.
func (q *notificationController) V1SellerUpdatePhoto(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "NotificationController-V1SellerUpdatePhoto"
	notification, statusCode, err := q.findOutboxNotification(c, true)
	if err != nil {
		return helper.NewResponse(statusCode).
			SetMessage(err.Error()).
			JSON(c)
	}
	photo, mimetype, err := sanitizers.ValidatePhoto(c)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrValidatePhoto")
		return helper.NewResponse(fiber.StatusBadRequest).
			SetMessage(err.Error()).
			JSON(c)
	}
	var oldPhoto string
	if notification.Photo != nil {
		oldPhoto = *notification.Photo
	}
	newPhoto := helper.Sprintf("%s.webp", uuid.NewV4().String())
	notification.Photo = &newPhoto
	if err = helper.SavePhoto(photo, mimetype, newPhoto); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrSavePhoto")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	response, statusCode, err := q.saveNotification(ctx, ctxt, notification)
	if err != nil {
		_ = os.Remove(helper.PhotoLocation(newPhoto))
		return helper.NewResponse(statusCode).
			SetMessage(err.Error()).
			JSON(c)
	}
	// an empty name would resolve to the photo directory itself
	if oldPhoto != "" {
		if err = os.RemoveAll(helper.PhotoLocation(oldPhoto)); err != nil {
			// the new photo is already in place; a leftover file is only logged
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrRemoveAll")
		}
	}
	return helper.NewResponse(fiber.StatusOK).
		SetMessage("notification photo updated successfully").
		SetData(response).
		JSON(c)
}

// V1SellerSend queues a draft and hands it to the notification consumer, which pushes it to the buyer's devices.
func (q *notificationController) V1SellerSend(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "NotificationController-V1SellerSend"
	notification, statusCode, err := q.findOutboxNotification(c, true)
	if err != nil {
		return helper.NewResponse(statusCode).
			SetMessage(err.Error()).
			JSON(c)
	}
	notification.QueuedAt = new(models.NanoTime{Time: time.Now()})
	response, statusCode, err := q.saveNotification(ctx, ctxt, notification)
	if err != nil {
		return helper.NewResponse(statusCode).
			SetMessage(err.Error()).
			JSON(c)
	}
	if err = q.kafkaClient.Publish(ctx, models.TopicMessage{
		Topic: models.TopicNotification,
		Event: models.TopicNotificationEventSend,
		ID:    response.ID,
	}); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrPublish")
	}
	return helper.NewResponse(fiber.StatusOK).
		SetMessage("notification sent successfully").
		SetData(response).
		JSON(c)
}

// V1SellerDelete removes a draft and its photo.
func (q *notificationController) V1SellerDelete(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "NotificationController-V1SellerDelete"
	notification, statusCode, err := q.findOutboxNotification(c, true)
	if err != nil {
		return helper.NewResponse(statusCode).
			SetMessage(err.Error()).
			JSON(c)
	}
	tx, err := repositories.BeginTx(ctx)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrBeginTx")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	defer func(ctx context.Context) {
		if err = tx.Rollback(ctx); errors.Is(err, pgx.ErrTxClosed) {
			err = nil
		}
		if err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrRollback")
		}
	}(ctx)
	if err = q.notificationService.DeleteNotification(ctx, tx, notification.ID); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrDeleteNotification")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	if err = tx.Commit(ctx); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCommit")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	// an empty name would resolve to the photo directory itself
	if notification.Photo != nil && *notification.Photo != "" {
		if err = os.RemoveAll(helper.PhotoLocation(*notification.Photo)); err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrRemoveAll")
		}
	}
	return helper.NewResponse(fiber.StatusNoContent).
		SendStatus(c)
}

// findOutboxNotification finds a seller-written notification by the id in the path. With draftOnly, one that
// has been sent answers 409.
func (q *notificationController) findOutboxNotification(c fiber.Ctx, draftOnly bool) (*models.Notification, int, error) {
	ctx := c.Context()
	ctxt := "NotificationController-findOutboxNotification"
	notificationID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return nil, fiber.StatusNotFound, models.ErrNotificationNotFound
	}
	notification, err := q.notificationService.FindNotification(
		ctx,
		models.NewNotificationFilter().
			WithNotificationIDs(notificationID).
			WithNotificationTypes(models.NotificationTypeOther),
	)
	if errors.Is(err, models.ErrNotificationNotFound) {
		return nil, fiber.StatusNotFound, err
	}
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindNotification")
		return nil, fiber.StatusUnprocessableEntity, err
	}
	if draftOnly && notification.QueuedAt != nil {
		return nil, fiber.StatusConflict, models.ErrNotificationAlreadySent
	}
	return notification, fiber.StatusOK, nil
}

// findRecipient checks that a notification goes to an active buyer.
func (q *notificationController) findRecipient(ctx context.Context, userID uuid.UUID) (*models.NotificationRecipient, int, error) {
	ctxt := "NotificationController-findRecipient"
	user, err := q.userService.FindUser(
		ctx,
		models.NewUserFilter().
			WithRoles(models.RoleBuyer).
			WithStatuses(models.UserStatusActive).
			WithUserIDs(userID),
	)
	if errors.Is(err, models.ErrUserNotFound) {
		return nil, fiber.StatusUnprocessableEntity, errors.New("user_id: not found")
	}
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindUser")
		return nil, fiber.StatusUnprocessableEntity, err
	}
	return &models.NotificationRecipient{
		ID:          user.ID,
		Name:        user.Name,
		Username:    user.Username,
		MobilePhone: user.MobilePhone,
	}, fiber.StatusOK, nil
}

// attachRecipients fills in each notification's recipient with one user query.
func (q *notificationController) attachRecipients(ctx context.Context, notifications ...*models.Notification) error {
	if len(notifications) == 0 {
		return nil
	}
	userIDs := make([]uuid.UUID, 0, len(notifications))
	for _, notification := range notifications {
		userIDs = append(userIDs, notification.UserID)
	}
	users, _, err := q.userService.FindUsers(ctx, models.NewUserFilter().WithUserIDs(userIDs...))
	if err != nil {
		return err
	}
	recipients := make(map[uuid.UUID]*models.NotificationRecipient, len(users))
	for _, user := range users {
		recipients[user.ID] = &models.NotificationRecipient{
			ID:          user.ID,
			Name:        user.Name,
			Username:    user.Username,
			MobilePhone: user.MobilePhone,
		}
	}
	for _, notification := range notifications {
		notification.Recipient = recipients[notification.UserID]
	}
	return nil
}

// saveNotification writes a notification's changes in their own transaction.
func (q *notificationController) saveNotification(
	ctx context.Context,
	ctxt string,
	notification *models.Notification,
) (*models.Notification, int, error) {
	tx, err := repositories.BeginTx(ctx)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrBeginTx")
		return nil, fiber.StatusUnprocessableEntity, err
	}
	defer func(ctx context.Context) {
		if err = tx.Rollback(ctx); errors.Is(err, pgx.ErrTxClosed) {
			err = nil
		}
		if err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrRollback")
		}
	}(ctx)
	response, err := q.notificationService.UpdateNotification(ctx, tx, notification)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrUpdateNotification")
		return nil, fiber.StatusUnprocessableEntity, err
	}
	if err = tx.Commit(ctx); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCommit")
		return nil, fiber.StatusUnprocessableEntity, err
	}
	return response, fiber.StatusOK, nil
}

func (q *notificationController) V1SellerRead(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "NotificationController-V1SellerRead"
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	notificationID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrParse")
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(models.ErrNotificationNotFound.Error()).
			JSON(c)
	}
	notification, err := q.notificationService.FindNotification(
		ctx,
		models.NewNotificationFilter().
			WithUserIDs(currentUser.ID).
			WithNotificationIDs(notificationID).
			WithReadAtBlank(new(true)),
	)
	if err != nil && !errors.Is(err, models.ErrNotificationNotFound) {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindNotification")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	if notification == nil {
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(models.ErrNotificationNotFound.Error()).
			JSON(c)
	}
	notification.ReadAt = new(models.NanoTime{Time: time.Now()})
	tx, err := repositories.BeginTx(ctx)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrBeginTx")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	defer func(ctx context.Context) {
		if err = tx.Rollback(ctx); errors.Is(err, pgx.ErrTxClosed) {
			err = nil
		}
		if err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrRollback")
		}
	}(ctx)
	saved, err := q.notificationService.UpdateNotification(ctx, tx, notification)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrUpdateNotification")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	if err = tx.Commit(ctx); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCommit")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	return helper.NewResponse(fiber.StatusOK).
		SetMessage("notification marked as read successfully").
		SetData(saved).
		JSON(c)
}
