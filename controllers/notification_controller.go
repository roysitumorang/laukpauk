package controllers

import (
	"context"
	"errors"
	"log/slog"
	"strings"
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
		photoService        services.PhotoService
	}
)

func NewNotificationController(
	notificationService services.NotificationService,
	kafkaClient *externals.KafkaClient,
	userService services.UserService,
	jsonWebTokenService services.JsonWebTokenService,
	photoService services.PhotoService,
) *notificationController {
	return &notificationController{
		notificationService: notificationService,
		kafkaClient:         kafkaClient,
		userService:         userService,
		jsonWebTokenService: jsonWebTokenService,
		photoService:        photoService,
	}
}

func (q *notificationController) Mount(r fiber.Router) {
	sellerKeyAuth := middlewares.KeyAuthMiddleware(models.RoleSeller, q.userService, q.jsonWebTokenService)
	r.Group("/v1/seller", sellerKeyAuth).
		Get("", q.V1SellerIndex).
		Get("/outbox", q.V1SellerOutbox).
		Post("", q.V1SellerCreate).
		Put("/read", q.V1ReadAll).
		Get("/:id", q.V1SellerShow).
		Put("/:id", q.V1SellerUpdate).
		Put("/:id/send", q.V1SellerSend).
		Delete("/:id", q.V1SellerDelete).
		Post("/:id/read", q.V1SellerRead)
	buyerKeyAuth := middlewares.KeyAuthMiddleware(models.RoleBuyer, q.userService, q.jsonWebTokenService)
	r.Group("/v1/buyer", buyerKeyAuth).
		Get("", q.V1BuyerIndex).
		Put("/read", q.V1ReadAll).
		Get("/:id", q.V1BuyerShow)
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
	if len(rows) > 0 {
		userIDs := make([]uuid.UUID, 0, len(rows))
		for _, row := range rows {
			userIDs = append(userIDs, row.UserID)
		}
		var users []*models.User
		if users, _, err = q.userService.FindUsers(ctx, models.NewUserFilter().WithUserIDs(userIDs...)); err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindUsers")
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(err.Error()).
				JSON(c)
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
		for _, row := range rows {
			row.Recipient = recipients[row.UserID]
		}
	}
	pagination.Rows = make([]any, len(rows))
	for i := range rows {
		pagination.Rows[i] = rows[i]
	}
	return helper.NewResponse(fiber.StatusOK).
		SetData(pagination).
		JSON(c)
}

// V1SellerCreate saves a draft notification to a buyer. It is sent by PUT /:id/send.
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
	user, err := q.userService.FindUser(
		ctx,
		models.NewUserFilter().
			WithRoles(models.RoleBuyer).
			WithStatuses(models.UserStatusActive).
			WithUserIDs(request.UserID),
	)
	if errors.Is(err, models.ErrUserNotFound) {
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage("user_id: not found").
			JSON(c)
	}
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindUser")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	recipient := &models.NotificationRecipient{
		ID:          user.ID,
		Name:        user.Name,
		Username:    user.Username,
		MobilePhone: user.MobilePhone,
	}
	var requestPhoto string
	if request.Photo != nil {
		requestPhoto = strings.TrimSpace(*request.Photo)
	}
	var filenames []string
	if requestPhoto != "" {
		filenames = append(filenames, requestPhoto)
	}
	var photos []*models.Photo
	if len(filenames) > 0 {
		if photos, _, err = q.photoService.FindPhotos(
			ctx,
			models.NewPhotoFilter().
				WithRecordStatuses(models.RecordStatusActive).
				WithTableNames("notifications").
				WithTableIDs().
				WithFilenames(filenames...),
		); err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindPhotos")
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(err.Error()).
				JSON(c)
		}
		if requestPhoto != "" {
			var found bool
			for _, photo := range photos {
				if found = photo.Filename == requestPhoto; found {
					break
				}
			}
			if !found {
				return helper.NewResponse(fiber.StatusUnprocessableEntity).
					SetMessage("photo: not found").
					JSON(c)
			}
		}
	}
	request.NotificationType = models.NotificationTypeOther
	request.Link = nil
	request.LinkID = nil
	request.Photo = nil
	if requestPhoto != "" {
		request.Photo = &requestPhoto
	}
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
	nowNano := models.NanoTime{Time: time.Now()}
	for _, photo := range photos {
		if photo.Filename != requestPhoto {
			photo.RecordStatus = models.RecordStatusDeleted
			photo.DeletedBy = &currentUser.ID
			photo.DeletedAt = &nowNano
		} else if photo.TableID == nil {
			photo.TableID = &notification.ID
			photo.UpdatedBy = currentUser.ID
			photo.UpdatedAt = nowNano
		}
		if _, err = q.photoService.UpdatePhoto(ctx, tx, photo); err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrUpdatePhoto")
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(err.Error()).
				JSON(c)
		}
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
	notificationID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(models.ErrNotificationNotFound.Error()).
			JSON(c)
	}
	notification, err := q.notificationService.FindNotification(
		ctx,
		models.NewNotificationFilter().
			WithNotificationIDs(notificationID).
			WithNotificationTypes(models.NotificationTypeOther),
	)
	if errors.Is(err, models.ErrNotificationNotFound) {
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(err.Error()).
			JSON(c)
	}
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindNotification")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	users, _, err := q.userService.FindUsers(ctx, models.NewUserFilter().WithUserIDs(notification.UserID))
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindUsers")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	for _, user := range users {
		notification.Recipient = &models.NotificationRecipient{
			ID:          user.ID,
			Name:        user.Name,
			Username:    user.Username,
			MobilePhone: user.MobilePhone,
		}
	}
	return helper.NewResponse(fiber.StatusOK).
		SetData(notification).
		JSON(c)
}

// V1SellerUpdate changes a draft's recipient, subject and body.
func (q *notificationController) V1SellerUpdate(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "NotificationController-V1SellerUpdate"
	notificationID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(models.ErrNotificationNotFound.Error()).
			JSON(c)
	}
	notification, err := q.notificationService.FindNotification(
		ctx,
		models.NewNotificationFilter().
			WithNotificationIDs(notificationID).
			WithNotificationTypes(models.NotificationTypeOther),
	)
	if errors.Is(err, models.ErrNotificationNotFound) {
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(err.Error()).
			JSON(c)
	}
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindNotification")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	if notification.QueuedAt != nil {
		return helper.NewResponse(fiber.StatusConflict).
			SetMessage(models.ErrNotificationAlreadySent.Error()).
			JSON(c)
	}
	request, statusCode, err := sanitizers.ValidateNotification(ctx, c)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrValidateNotification")
		return helper.NewResponse(statusCode).
			SetMessage(err.Error()).
			JSON(c)
	}
	user, err := q.userService.FindUser(
		ctx,
		models.NewUserFilter().
			WithRoles(models.RoleBuyer).
			WithStatuses(models.UserStatusActive).
			WithUserIDs(request.UserID),
	)
	if errors.Is(err, models.ErrUserNotFound) {
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage("user_id: not found").
			JSON(c)
	}
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindUser")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	recipient := &models.NotificationRecipient{
		ID:          user.ID,
		Name:        user.Name,
		Username:    user.Username,
		MobilePhone: user.MobilePhone,
	}
	var requestPhoto string
	if request.Photo != nil {
		requestPhoto = strings.TrimSpace(*request.Photo)
	}
	var currentPhoto string
	if notification.Photo != nil {
		currentPhoto = strings.TrimSpace(*notification.Photo)
	}
	var filenames []string
	if currentPhoto != "" {
		filenames = append(filenames, currentPhoto)
	}
	if requestPhoto != "" &&
		requestPhoto != currentPhoto {
		filenames = append(filenames, requestPhoto)
	}
	var photos []*models.Photo
	if len(filenames) > 0 {
		if photos, _, err = q.photoService.FindPhotos(
			ctx,
			models.NewPhotoFilter().
				WithRecordStatuses(models.RecordStatusActive).
				WithTableNames("notifications").
				WithTableIDs(notification.ID).
				WithFilenames(filenames...),
		); err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindPhotos")
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(err.Error()).
				JSON(c)
		}
		if requestPhoto != "" {
			var found bool
			for _, photo := range photos {
				if found = photo.Filename == requestPhoto; found {
					break
				}
			}
			if !found {
				return helper.NewResponse(fiber.StatusUnprocessableEntity).
					SetMessage("photo: not found").
					JSON(c)
			}
		}
	}
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	notification.UserID = request.UserID
	notification.Subject = request.Subject
	notification.Body = request.Body
	notification.Photo = nil
	if requestPhoto != "" {
		notification.Photo = &requestPhoto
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
	response, err := q.notificationService.UpdateNotification(ctx, tx, notification)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrUpdateNotification")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	if requestPhoto != currentPhoto {
		nowNano := models.NanoTime{Time: time.Now()}
		for _, photo := range photos {
			if photo.Filename != requestPhoto {
				photo.RecordStatus = models.RecordStatusDeleted
				photo.DeletedBy = &currentUser.ID
				photo.DeletedAt = &nowNano
			} else if photo.TableID == nil {
				photo.TableID = &response.ID
				photo.UpdatedBy = currentUser.ID
				photo.UpdatedAt = nowNano
			}
			if _, err = q.photoService.UpdatePhoto(ctx, tx, photo); err != nil {
				helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrUpdatePhoto")
				return helper.NewResponse(fiber.StatusUnprocessableEntity).
					SetMessage(err.Error()).
					JSON(c)
			}
		}
	}
	if err = tx.Commit(ctx); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCommit")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	response.Recipient = recipient
	return helper.NewResponse(fiber.StatusOK).
		SetMessage("notification draft updated successfully").
		SetData(response).
		JSON(c)
}

// V1SellerSend queues a draft and hands it to the notification consumer, which pushes it to the buyer's devices.
func (q *notificationController) V1SellerSend(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "NotificationController-V1SellerSend"
	notificationID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(models.ErrNotificationNotFound.Error()).
			JSON(c)
	}
	notification, err := q.notificationService.FindNotification(
		ctx,
		models.NewNotificationFilter().
			WithNotificationIDs(notificationID).
			WithNotificationTypes(models.NotificationTypeOther),
	)
	if errors.Is(err, models.ErrNotificationNotFound) {
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(err.Error()).
			JSON(c)
	}
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindNotification")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	if notification.QueuedAt != nil {
		return helper.NewResponse(fiber.StatusConflict).
			SetMessage(models.ErrNotificationAlreadySent.Error()).
			JSON(c)
	}
	notification.QueuedAt = new(models.NanoTime{Time: time.Now()})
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
	response, err := q.notificationService.UpdateNotification(ctx, tx, notification)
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
	if err = q.kafkaClient.Publish(ctx, models.TopicPayload{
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
	notificationID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(models.ErrNotificationNotFound.Error()).
			JSON(c)
	}
	notification, err := q.notificationService.FindNotification(
		ctx,
		models.NewNotificationFilter().
			WithNotificationIDs(notificationID).
			WithNotificationTypes(models.NotificationTypeOther),
	)
	if errors.Is(err, models.ErrNotificationNotFound) {
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(err.Error()).
			JSON(c)
	}
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindNotification")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	if notification.QueuedAt != nil {
		return helper.NewResponse(fiber.StatusConflict).
			SetMessage(models.ErrNotificationAlreadySent.Error()).
			JSON(c)
	}
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	var currentPhoto string
	if notification.Photo != nil {
		currentPhoto = strings.TrimSpace(*notification.Photo)
	}
	var filenames []string
	if currentPhoto != "" {
		filenames = append(filenames, currentPhoto)
	}
	var photos []*models.Photo
	if len(filenames) > 0 {
		if photos, _, err = q.photoService.FindPhotos(
			ctx,
			models.NewPhotoFilter().
				WithRecordStatuses(models.RecordStatusActive).
				WithTableNames("notifications").
				WithTableIDs(notification.ID).
				WithFilenames(filenames...),
		); err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindPhotos")
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(err.Error()).
				JSON(c)
		}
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
	nowNano := models.NanoTime{Time: time.Now()}
	for _, photo := range photos {
		if photo.Filename != "" {
			photo.RecordStatus = models.RecordStatusDeleted
			photo.DeletedBy = &currentUser.ID
			photo.DeletedAt = &nowNano
		} else if photo.TableID == nil {
			photo.TableID = &notification.ID
			photo.UpdatedBy = currentUser.ID
			photo.UpdatedAt = nowNano
		}
		if _, err = q.photoService.UpdatePhoto(ctx, tx, photo); err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrUpdatePhoto")
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(err.Error()).
				JSON(c)
		}
	}
	if err = tx.Commit(ctx); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCommit")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	return helper.NewResponse(fiber.StatusNoContent).
		SendStatus(c)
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

// V1BuyerIndex lists the buyer's notifications (queued ones: drafts never show), newest first. unread=true leaves
// the read ones out; notification_type (repeatable) narrows the list. The unread count is the profile's
// unread_notifications.
func (q *notificationController) V1BuyerIndex(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "NotificationController-V1BuyerIndex"
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	request, err := sanitizers.FindNotifications(ctx, c)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindNotifications")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	request.WithUserIDs(currentUser.ID).
		WithQueuedAtBlank(new(false))
	rows, pagination, err := q.notificationService.FindNotifications(ctx, request)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindNotifications")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	pagination.Rows = make([]any, len(rows))
	for i := range rows {
		if rows[i].Photo != nil {
			rows[i].Photo = new(rows[i].PhotoPath(c.BaseURL()))
		}
		pagination.Rows[i] = rows[i]
	}
	return helper.NewResponse(fiber.StatusOK).
		SetData(pagination).
		JSON(c)
}

// V1BuyerShow returns one of the buyer's notifications and marks it read (taking it off unread_notifications);
// reading it again changes nothing.
func (q *notificationController) V1BuyerShow(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "NotificationController-V1BuyerShow"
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
			WithQueuedAtBlank(new(false)),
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
	if notification.ReadAt == nil {
		notification.ReadAt = new(models.NanoTime{Time: time.Now()})
		tx, err := repositories.BeginTx(ctx)
		if err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrBeginTx")
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(err.Error()).
				JSON(c)
		}
		defer func(ctx context.Context) {
			if err := tx.Rollback(ctx); err != nil && !errors.Is(err, pgx.ErrTxClosed) {
				helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrRollback")
			}
		}(ctx)
		if notification, err = q.notificationService.UpdateNotification(ctx, tx, notification); err != nil {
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
		q.publishBadge(ctx, currentUser.ID)
	}
	if notification.Photo != nil {
		notification.Photo = new(notification.PhotoPath(c.BaseURL()))
	}
	return helper.NewResponse(fiber.StatusOK).
		SetData(notification).
		JSON(c)
}

// V1ReadAll marks all of the signed-in user's (buyer or seller) notifications read; unread_notifications goes down
// by as many.
func (q *notificationController) V1ReadAll(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "NotificationController-V1ReadAll"
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	tx, err := repositories.BeginTx(ctx)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrBeginTx")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	defer func(ctx context.Context) {
		if err := tx.Rollback(ctx); err != nil && !errors.Is(err, pgx.ErrTxClosed) {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrRollback")
		}
	}(ctx)
	n, err := q.notificationService.MarkNotificationsRead(ctx, tx, currentUser.ID)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrMarkNotificationsRead")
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
	if n > 0 {
		q.publishBadge(ctx, currentUser.ID)
	}
	return helper.NewResponse(fiber.StatusOK).
		SetMessage("notifications marked as read successfully").
		SetData(map[string]int64{"read": n}).
		JSON(c)
}

// publishBadge asks for a data-only push of the user's unread_notifications to their devices, after a committed
// read; a failure is logged, the read stands.
func (q *notificationController) publishBadge(ctx context.Context, userID uuid.UUID) {
	ctxt := "NotificationController-publishBadge"
	if err := q.kafkaClient.Publish(ctx, models.TopicPayload{
		Topic: models.TopicNotification,
		Event: models.TopicNotificationEventBadge,
		ID:    userID,
	}); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrPublish")
	}
}
