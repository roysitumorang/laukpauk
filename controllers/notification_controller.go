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
		publisher           services.Publisher
		userService         services.UserService
		jsonWebTokenService services.JsonWebTokenService
		photoService        services.PhotoService
	}
)

func NewNotificationController(
	notificationService services.NotificationService,
	publisher services.Publisher,
	userService services.UserService,
	jsonWebTokenService services.JsonWebTokenService,
	photoService services.PhotoService,
) *notificationController {
	return &notificationController{
		notificationService: notificationService,
		publisher:           publisher,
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

// @Summary		List notifications
// @Description	The seller's own inbox (order events), newest first; `unread=true` for unread ones.
// @Tags			Seller: Notifications
// @Produce		json
// @Security		BearerAuth
// @Param			before_id	query		string	false	"cursor: the id of the last row already shown; use data.links.next rather than building it"
// @Param			limit		query		integer	false	"rows per page, 1–100 (default 10)"
// @Param			page		query		integer	false	"page number, from 1 (default 1)"
// @Param			q			query		string	false	"search keyword"
// @Param			sort_by		query		string	false	"field:direction, e.g. id:desc (repeatable)"
// @Param			unread		query		boolean	false	"true: unread ones only"
// @Success		200			{object}	helper.Response{data=models.Pagination{rows=[]models.Notification}}
// @Failure		401			{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
// @Failure		422			{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
// @Router			/v1/seller/notifications [get]
func (q *notificationController) V1SellerIndex(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "NotificationController-V1SellerIndex"
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	request, err := sanitizers.FindNotifications(ctx, c)
	if err != nil {
		helper.LogError(ctx, err, ctxt, "ErrFindNotifications")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(helper.ErrorMessage(err)).
			JSON(c)
	}
	rows, pagination, err := q.notificationService.FindNotifications(
		ctx,
		request.WithUserIDs(currentUser.ID),
	)
	if err != nil {
		helper.LogError(ctx, err, ctxt, "ErrFindNotifications")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(helper.ErrorMessage(err)).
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
//
//	@Summary		Notifications to buyers
//	@Description	The notifications sellers write to buyers, drafts included; `status` draft or queued narrows it.
//	@Tags			Seller: Notifications
//	@Produce		json
//	@Security		BearerAuth
//	@Param			before_id	query		string	false	"cursor: the id of the last row already shown; use data.links.next rather than building it"
//	@Param			limit		query		integer	false	"rows per page, 1–100 (default 10)"
//	@Param			page		query		integer	false	"page number, from 1 (default 1)"
//	@Param			q			query		string	false	"search keyword"
//	@Param			sort_by		query		string	false	"field:direction, e.g. id:desc (repeatable)"
//	@Param			status		query		string	false	"only this status"
//	@Param			unread		query		boolean	false	"true: unread ones only"
//	@Success		200			{object}	helper.Response{data=models.Pagination{rows=[]models.Notification}}
//	@Failure		401			{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
//	@Failure		422			{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
//	@Router			/v1/seller/notifications/outbox [get]
func (q *notificationController) V1SellerOutbox(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "NotificationController-V1SellerOutbox"
	request, err := sanitizers.FindNotifications(ctx, c)
	if err != nil {
		helper.LogError(ctx, err, ctxt, "ErrFindNotifications")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(helper.ErrorMessage(err)).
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
		helper.LogError(ctx, err, ctxt, "ErrFindNotifications")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(helper.ErrorMessage(err)).
			JSON(c)
	}
	if len(rows) > 0 {
		userIDs := make([]uuid.UUID, 0, len(rows))
		for _, row := range rows {
			userIDs = append(userIDs, row.UserID)
		}
		var users []*models.User
		if users, _, err = q.userService.FindUsers(ctx, models.NewUserFilter().WithUserIDs(userIDs...)); err != nil {
			helper.LogError(ctx, err, ctxt, "ErrFindUsers")
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(helper.ErrorMessage(err)).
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
//
//	@Summary		Add a notification
//	@Description	A notification to buyers starts as a draft: `subject`, `body`, an optional `photo` and `link`, and the
//	@Description	recipients (all buyers or chosen ones). Send it with `PUT .../send`.
//	@Tags			Seller: Notifications
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			body	body		models.Notification	true	"the request"
//	@Success		201		{object}	helper.Response{data=models.Notification}
//	@Failure		401		{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
//	@Failure		422		{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
//	@Router			/v1/seller/notifications [post]
func (q *notificationController) V1SellerCreate(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "NotificationController-V1SellerCreate"
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	request, statusCode, err := sanitizers.ValidateNotification(ctx, c)
	if err != nil {
		helper.LogError(ctx, err, ctxt, "ErrValidateNotification")
		return helper.NewResponse(statusCode).
			SetMessage(helper.ErrorMessage(err)).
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
		helper.LogError(ctx, err, ctxt, "ErrFindUser")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(helper.ErrorMessage(err)).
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
			helper.LogError(ctx, err, ctxt, "ErrFindPhotos")
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(helper.ErrorMessage(err)).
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
		helper.LogError(ctx, err, ctxt, "ErrBeginTx")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(helper.ErrorMessage(err)).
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
		helper.LogError(ctx, err, ctxt, "ErrCreateNotification")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(helper.ErrorMessage(err)).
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
			helper.LogError(ctx, err, ctxt, "ErrUpdatePhoto")
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(helper.ErrorMessage(err)).
				JSON(c)
		}
	}
	if err = tx.Commit(ctx); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCommit")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(helper.UnexpectedErrorMessage).
			JSON(c)
	}
	notification.Recipient = recipient
	return helper.NewResponse(fiber.StatusCreated).
		SetMessage("notification draft created successfully").
		SetData(notification).
		JSON(c)
}

// @Summary		Show a notification
// @Description	One notification.
// @Tags			Seller: Notifications
// @Produce		json
// @Security		BearerAuth
// @Param			id	path		string	true	"the record's id (uuid)"
// @Success		200	{object}	helper.Response{data=models.Notification}
// @Failure		401	{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
// @Failure		404	{object}	helper.Response	"not found"
// @Failure		422	{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
// @Router			/v1/seller/notifications/{id} [get]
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
			SetMessage(helper.ErrorMessage(err)).
			JSON(c)
	}
	if err != nil {
		helper.LogError(ctx, err, ctxt, "ErrFindNotification")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(helper.ErrorMessage(err)).
			JSON(c)
	}
	users, _, err := q.userService.FindUsers(ctx, models.NewUserFilter().WithUserIDs(notification.UserID))
	if err != nil {
		helper.LogError(ctx, err, ctxt, "ErrFindUsers")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(helper.ErrorMessage(err)).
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
//
//	@Summary		Edit a notification
//	@Description	A notification to buyers starts as a draft: `subject`, `body`, an optional `photo` and `link`, and the
//	@Description	recipients (all buyers or chosen ones). Send it with `PUT .../send`. The whole record is sent.
//	@Tags			Seller: Notifications
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id		path		string				true	"the record's id (uuid)"
//	@Param			body	body		models.Notification	true	"the request"
//	@Success		200		{object}	helper.Response{data=models.Notification}
//	@Failure		401		{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
//	@Failure		404		{object}	helper.Response	"not found"
//	@Failure		409		{object}	helper.Response	"conflicts with existing data (message says which)"
//	@Failure		422		{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
//	@Router			/v1/seller/notifications/{id} [put]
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
			SetMessage(helper.ErrorMessage(err)).
			JSON(c)
	}
	if err != nil {
		helper.LogError(ctx, err, ctxt, "ErrFindNotification")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(helper.ErrorMessage(err)).
			JSON(c)
	}
	if notification.QueuedAt != nil {
		return helper.NewResponse(fiber.StatusConflict).
			SetMessage(models.ErrNotificationAlreadySent.Error()).
			JSON(c)
	}
	request, statusCode, err := sanitizers.ValidateNotification(ctx, c)
	if err != nil {
		helper.LogError(ctx, err, ctxt, "ErrValidateNotification")
		return helper.NewResponse(statusCode).
			SetMessage(helper.ErrorMessage(err)).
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
		helper.LogError(ctx, err, ctxt, "ErrFindUser")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(helper.ErrorMessage(err)).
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
			helper.LogError(ctx, err, ctxt, "ErrFindPhotos")
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(helper.ErrorMessage(err)).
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
		helper.LogError(ctx, err, ctxt, "ErrBeginTx")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(helper.ErrorMessage(err)).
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
		helper.LogError(ctx, err, ctxt, "ErrUpdateNotification")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(helper.ErrorMessage(err)).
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
				helper.LogError(ctx, err, ctxt, "ErrUpdatePhoto")
				return helper.NewResponse(fiber.StatusUnprocessableEntity).
					SetMessage(helper.ErrorMessage(err)).
					JSON(c)
			}
		}
	}
	if err = tx.Commit(ctx); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCommit")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(helper.UnexpectedErrorMessage).
			JSON(c)
	}
	response.Recipient = recipient
	return helper.NewResponse(fiber.StatusOK).
		SetMessage("notification draft updated successfully").
		SetData(response).
		JSON(c)
}

// V1SellerSend queues a draft and hands it to the notification consumer, which pushes it to the buyer's devices.
//
//	@Summary		Send a draft
//	@Description	Queues a draft notification: the background job pushes it to the buyers' devices and puts it in their inboxes.
//	@Description	Sent once (409 again).
//	@Tags			Seller: Notifications
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id	path		string	true	"the record's id (uuid)"
//	@Success		200	{object}	helper.Response{data=models.Notification}
//	@Failure		401	{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
//	@Failure		404	{object}	helper.Response	"not found"
//	@Failure		409	{object}	helper.Response	"already sent"
//	@Failure		422	{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
//	@Router			/v1/seller/notifications/{id}/send [put]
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
			SetMessage(helper.ErrorMessage(err)).
			JSON(c)
	}
	if err != nil {
		helper.LogError(ctx, err, ctxt, "ErrFindNotification")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(helper.ErrorMessage(err)).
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
		helper.LogError(ctx, err, ctxt, "ErrBeginTx")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(helper.ErrorMessage(err)).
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
		helper.LogError(ctx, err, ctxt, "ErrUpdateNotification")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(helper.ErrorMessage(err)).
			JSON(c)
	}
	if err = q.publisher.Publish(ctx, tx, models.TopicPayload{
		Topic: models.TopicNotification,
		Event: models.TopicNotificationEventSend,
		ID:    response.ID,
	}); err != nil {
		helper.LogError(ctx, err, ctxt, "ErrPublish")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(helper.ErrorMessage(err)).
			JSON(c)
	}
	if err = tx.Commit(ctx); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCommit")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(helper.UnexpectedErrorMessage).
			JSON(c)
	}
	q.publisher.Wake()
	return helper.NewResponse(fiber.StatusOK).
		SetMessage("notification sent successfully").
		SetData(response).
		JSON(c)
}

// V1SellerDelete removes a draft and its photo.
//
//	@Summary		Delete a notification
//	@Description	Only drafts can be deleted.
//	@Tags			Seller: Notifications
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id	path	string	true	"the record's id (uuid)"
//	@Success		204	"No Content"
//	@Failure		401	{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
//	@Failure		404	{object}	helper.Response	"not found"
//	@Failure		409	{object}	helper.Response	"conflicts with existing data (message says which)"
//	@Failure		422	{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
//	@Router			/v1/seller/notifications/{id} [delete]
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
			SetMessage(helper.ErrorMessage(err)).
			JSON(c)
	}
	if err != nil {
		helper.LogError(ctx, err, ctxt, "ErrFindNotification")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(helper.ErrorMessage(err)).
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
			helper.LogError(ctx, err, ctxt, "ErrFindPhotos")
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(helper.ErrorMessage(err)).
				JSON(c)
		}
	}
	tx, err := repositories.BeginTx(ctx)
	if err != nil {
		helper.LogError(ctx, err, ctxt, "ErrBeginTx")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(helper.ErrorMessage(err)).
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
		helper.LogError(ctx, err, ctxt, "ErrDeleteNotification")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(helper.ErrorMessage(err)).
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
			helper.LogError(ctx, err, ctxt, "ErrUpdatePhoto")
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(helper.ErrorMessage(err)).
				JSON(c)
		}
	}
	if err = tx.Commit(ctx); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCommit")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(helper.UnexpectedErrorMessage).
			JSON(c)
	}
	return helper.NewResponse(fiber.StatusNoContent).
		SendStatus(c)
}

// @Summary		Mark one read
// @Description	Marks one of the seller's own notifications read.
// @Tags			Seller: Notifications
// @Produce		json
// @Security		BearerAuth
// @Param			id	path		string	true	"the record's id (uuid)"
// @Success		200	{object}	helper.Response{data=models.Notification}
// @Failure		401	{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
// @Failure		404	{object}	helper.Response	"not found"
// @Failure		422	{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
// @Router			/v1/seller/notifications/{id}/read [post]
func (q *notificationController) V1SellerRead(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "NotificationController-V1SellerRead"
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	notificationID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		helper.LogError(ctx, err, ctxt, "ErrParse")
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
		helper.LogError(ctx, err, ctxt, "ErrFindNotification")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(helper.ErrorMessage(err)).
			JSON(c)
	}
	if errors.Is(err, models.ErrNotificationNotFound) {
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(models.ErrNotificationNotFound.Error()).
			JSON(c)
	}
	notification.ReadAt = new(models.NanoTime{Time: time.Now()})
	tx, err := repositories.BeginTx(ctx)
	if err != nil {
		helper.LogError(ctx, err, ctxt, "ErrBeginTx")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(helper.ErrorMessage(err)).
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
		helper.LogError(ctx, err, ctxt, "ErrUpdateNotification")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(helper.ErrorMessage(err)).
			JSON(c)
	}
	if err = tx.Commit(ctx); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCommit")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(helper.UnexpectedErrorMessage).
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
//
//	@Summary		My notifications
//	@Description	The buyer's inbox, newest first. `unread=true` leaves the read ones out; `notification_type` (repeatable:
//	@Description	transaction, voucher, wallet, other) narrows it. The unread count is the profile's `unread_notifications`.
//	@Tags			Notifications
//	@Produce		json
//	@Security		BearerAuth
//	@Param			notification_type	query		string	false	"only this type (repeatable)"
//	@Param			before_id			query		string	false	"cursor: the id of the last row already shown; use data.links.next rather than building it"
//	@Param			limit				query		integer	false	"rows per page, 1–100 (default 10)"
//	@Param			unread				query		boolean	false	"true: unread ones only"
//	@Success		200					{object}	helper.Response{data=models.CursorPage{rows=[]models.Notification}}
//	@Failure		401					{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
//	@Failure		422					{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
//	@Router			/v1/buyer/notifications [get]
func (q *notificationController) V1BuyerIndex(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "NotificationController-V1BuyerIndex"
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	request, err := sanitizers.FindNotifications(ctx, c)
	if err != nil {
		helper.LogError(ctx, err, ctxt, "ErrFindNotificationsBeforeID")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(helper.ErrorMessage(err)).
			JSON(c)
	}
	request.WithUserIDs(currentUser.ID).
		WithQueuedAtBlank(new(false))
	page, err := q.notificationService.FindNotificationsBeforeID(ctx, request)
	if err != nil {
		helper.LogError(ctx, err, ctxt, "ErrFindNotificationsBeforeID")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(helper.ErrorMessage(err)).
			JSON(c)
	}
	return helper.NewResponse(fiber.StatusOK).
		SetData(page).
		JSON(c)
}

// V1BuyerShow returns one of the buyer's notifications and marks it read (taking it off unread_notifications);
// reading it again changes nothing.
//
//	@Summary		Open a notification
//	@Description	One notification; opening it marks it read (the unread count goes down). Its `link` (e.g.
//	@Description	`/transactions/<id>`) says what the app opens.
//	@Tags			Notifications
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id	path		string	true	"the record's id (uuid)"
//	@Success		200	{object}	helper.Response{data=models.Notification}
//	@Failure		401	{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
//	@Failure		404	{object}	helper.Response	"not found"
//	@Failure		422	{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
//	@Router			/v1/buyer/notifications/{id} [get]
func (q *notificationController) V1BuyerShow(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "NotificationController-V1BuyerShow"
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	notificationID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		helper.LogError(ctx, err, ctxt, "ErrParse")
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
		helper.LogError(ctx, err, ctxt, "ErrFindNotification")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(helper.ErrorMessage(err)).
			JSON(c)
	}
	if errors.Is(err, models.ErrNotificationNotFound) {
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(models.ErrNotificationNotFound.Error()).
			JSON(c)
	}
	if notification.ReadAt == nil {
		notification.ReadAt = new(models.NanoTime{Time: time.Now()})
		tx, err := repositories.BeginTx(ctx)
		if err != nil {
			helper.LogError(ctx, err, ctxt, "ErrBeginTx")
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(helper.ErrorMessage(err)).
				JSON(c)
		}
		defer func(ctx context.Context) {
			if err := tx.Rollback(ctx); err != nil && !errors.Is(err, pgx.ErrTxClosed) {
				helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrRollback")
			}
		}(ctx)
		if notification, err = q.notificationService.UpdateNotification(ctx, tx, notification); err != nil {
			helper.LogError(ctx, err, ctxt, "ErrUpdateNotification")
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(helper.ErrorMessage(err)).
				JSON(c)
		}
		// a data-only push of the unread count to the user's devices
		if err = q.publisher.Publish(ctx, tx, models.TopicPayload{
			Topic: models.TopicNotification,
			Event: models.TopicNotificationEventBadge,
			ID:    currentUser.ID,
		}); err != nil {
			helper.LogError(ctx, err, ctxt, "ErrPublish")
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(helper.ErrorMessage(err)).
				JSON(c)
		}
		if err = tx.Commit(ctx); err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCommit")
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(helper.UnexpectedErrorMessage).
				JSON(c)
		}
		q.publisher.Wake()
	}
	return helper.NewResponse(fiber.StatusOK).
		SetData(notification).
		JSON(c)
}

// V1ReadAll marks all of the signed-in user's (buyer or seller) notifications read; unread_notifications goes down
// by as many.
//
//	@Summary		Mark all read
//	@Description	Marks all of the signed-in user's notifications read: `data.read` is how many.
//	@Tags			Seller: Notifications
//	@Produce		json
//	@Security		BearerAuth
//	@Success		200	{object}	helper.Response{data=models.ReadCount}
//	@Failure		401	{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
//	@Failure		422	{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
//	@Router			/v1/seller/notifications/read [put]
//	@Router			/v1/buyer/notifications/read [put]
func (q *notificationController) V1ReadAll(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "NotificationController-V1ReadAll"
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	tx, err := repositories.BeginTx(ctx)
	if err != nil {
		helper.LogError(ctx, err, ctxt, "ErrBeginTx")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(helper.ErrorMessage(err)).
			JSON(c)
	}
	defer func(ctx context.Context) {
		if err := tx.Rollback(ctx); err != nil && !errors.Is(err, pgx.ErrTxClosed) {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrRollback")
		}
	}(ctx)
	n, err := q.notificationService.MarkNotificationsRead(ctx, tx, currentUser.ID)
	if err != nil {
		helper.LogError(ctx, err, ctxt, "ErrMarkNotificationsRead")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(helper.ErrorMessage(err)).
			JSON(c)
	}
	if n > 0 {
		// a data-only push of the unread count to the user's devices
		if err = q.publisher.Publish(ctx, tx, models.TopicPayload{
			Topic: models.TopicNotification,
			Event: models.TopicNotificationEventBadge,
			ID:    currentUser.ID,
		}); err != nil {
			helper.LogError(ctx, err, ctxt, "ErrPublish")
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(helper.ErrorMessage(err)).
				JSON(c)
		}
	}
	if err = tx.Commit(ctx); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCommit")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(helper.UnexpectedErrorMessage).
			JSON(c)
	}
	if n > 0 {
		q.publisher.Wake()
	}
	return helper.NewResponse(fiber.StatusOK).
		SetMessage("notifications marked as read successfully").
		SetData(map[string]int64{"read": n}).
		JSON(c)
}
