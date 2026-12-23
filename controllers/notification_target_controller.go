package controllers

import (
	"context"
	"errors"
	"log/slog"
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
	notificationTargetController struct {
		notificationTargetService services.NotificationTargetService
		jsonWebTokenService       services.JsonWebTokenService
		userService               services.UserService
	}
)

func NewNotificationTargetController(
	notificationTargetService services.NotificationTargetService,
	jsonWebTokenService services.JsonWebTokenService,
	userService services.UserService,
) *notificationTargetController {
	return &notificationTargetController{
		notificationTargetService: notificationTargetService,
		jsonWebTokenService:       jsonWebTokenService,
		userService:               userService,
	}
}

func (q *notificationTargetController) Mount(r fiber.Router) {
	sellerKeyAuth := middlewares.KeyAuthMiddleware(models.RoleSeller, q.userService, q.jsonWebTokenService)
	buyerKeyAuth := middlewares.KeyAuthMiddleware(models.RoleBuyer, q.userService, q.jsonWebTokenService)
	r.Group("/v1/seller", sellerKeyAuth).
		Post("", q.V1SellerCreate).
		Delete("/:id", q.V1SellerDelete)
	r.Group("/v1/buyer", buyerKeyAuth).
		Post("", q.V1BuyerSave).
		Delete("/:id", q.V1BuyerDelete)
}

// @Summary		Register this browser for push
// @Description	Saves the browser's Firebase installation id (`fid`) so pushes reach it. Call after signing in.
// @Tags			Seller: Notifications
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			body	body		models.NotificationTarget	true	"the request"
// @Success		201		{object}	helper.Response{data=models.NotificationTarget}
// @Failure		401		{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
// @Failure		422		{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
// @Router			/v1/seller/notification_targets [post]
func (q *notificationTargetController) V1SellerCreate(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "NotificationTargetController-V1SellerCreate"
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	currentJsonWebToken, _ := c.Locals(models.CurrentJsonWebToken).(*models.JsonWebToken)
	request, statusCode, err := sanitizers.ValidateNotificationTarget(ctx, c)
	if err != nil {
		helper.LogError(ctx, err, ctxt, "ErrValidateNotificationTarget")
		return helper.NewResponse(statusCode).
			SetMessage(helper.ErrorMessage(err)).
			JSON(c)
	}
	now := time.Now()
	request.UserID = currentUser.ID
	request.JsonWebTokenID = currentJsonWebToken.ID
	request.CreatedAt = models.NanoTime{Time: now}
	request.UpdatedAt = models.NanoTime{Time: now}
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
	response, err := q.notificationTargetService.SaveNotificationTarget(ctx, tx, request)
	if err != nil {
		helper.LogError(ctx, err, ctxt, "ErrSaveNotificationTarget")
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
	return helper.NewResponse(fiber.StatusCreated).
		SetData(response).
		JSON(c)
}

// @Summary		Stop push to this browser
// @Description	Removes the browser by its Firebase installation id, before signing out.
// @Tags			Seller: Notifications
// @Produce		json
// @Security		BearerAuth
// @Param			id	path	string	true	"the browser's Firebase installation id (fid)"
// @Success		204	"No Content"
// @Failure		401	{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
// @Failure		422	{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
// @Router			/v1/seller/notification_targets/{id} [delete]
func (q *notificationTargetController) V1SellerDelete(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "NotificationTargetController-V1SellerDelete"
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	request := models.NewNotificationTargetFilter().
		WithUserIDs(currentUser.ID)
	notificationTargetID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		request.WithFirebaseInstallationIDs(c.Params("id"))
	} else {
		request.WithNotificationTargetIDs(notificationTargetID)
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
	if _, err = q.notificationTargetService.DeleteNotificationTarget(ctx, tx, request); err != nil {
		helper.LogError(ctx, err, ctxt, "ErrDeleteNotificationTarget")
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
	return helper.NewResponse(fiber.StatusNoContent).
		SendStatus(c)
}

// @Summary		Register this device for push
// @Description	Saves the device's Firebase installation id (`fid`) so pushes reach it. Call after signing in and whenever
// @Description	Firebase gives a new id.
// @Tags			Notifications
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			body	body		models.NotificationTarget	true	"the request"
// @Success		201		{object}	helper.Response{data=models.NotificationTarget}
// @Failure		401		{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
// @Failure		422		{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
// @Router			/v1/buyer/notification_targets [post]
func (q *notificationTargetController) V1BuyerSave(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "NotificationTargetController-V1BuyerSave"
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	currentJsonWebToken, _ := c.Locals(models.CurrentJsonWebToken).(*models.JsonWebToken)
	request, statusCode, err := sanitizers.ValidateNotificationTarget(ctx, c)
	if err != nil {
		helper.LogError(ctx, err, ctxt, "ErrValidateNotificationTarget")
		return helper.NewResponse(statusCode).
			SetMessage(helper.ErrorMessage(err)).
			JSON(c)
	}
	now := time.Now()
	request.UserID = currentUser.ID
	request.JsonWebTokenID = currentJsonWebToken.ID
	request.CreatedAt = models.NanoTime{Time: now}
	request.UpdatedAt = models.NanoTime{Time: now}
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
	response, err := q.notificationTargetService.SaveNotificationTarget(ctx, tx, request)
	if err != nil {
		helper.LogError(ctx, err, ctxt, "ErrSaveNotificationTarget")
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
	return helper.NewResponse(fiber.StatusCreated).
		SetData(response).
		JSON(c)
}

// @Summary		Stop push to this device
// @Description	Removes the device by its Firebase installation id, before signing out.
// @Tags			Notifications
// @Produce		json
// @Security		BearerAuth
// @Param			id	path	string	true	"the device's Firebase installation id (fid)"
// @Success		204	"No Content"
// @Failure		401	{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
// @Failure		422	{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
// @Router			/v1/buyer/notification_targets/{id} [delete]
func (q *notificationTargetController) V1BuyerDelete(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "NotificationTargetController-V1BuyerDelete"
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	request := models.NewNotificationTargetFilter().
		WithUserIDs(currentUser.ID)
	notificationTargetID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		request.WithFirebaseInstallationIDs(c.Params("id"))
	} else {
		request.WithNotificationTargetIDs(notificationTargetID)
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
	if _, err = q.notificationTargetService.DeleteNotificationTarget(ctx, tx, request); err != nil {
		helper.LogError(ctx, err, ctxt, "ErrDeleteNotificationTarget")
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
	return helper.NewResponse(fiber.StatusNoContent).
		SendStatus(c)
}
