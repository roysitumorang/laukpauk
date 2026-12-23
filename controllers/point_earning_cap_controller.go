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

type pointEarningCapController struct {
	pointEarningCapService services.PointEarningCapService
	jsonWebTokenService    services.JsonWebTokenService
	userService            services.UserService
}

func NewPointEarningCapController(
	pointEarningCapService services.PointEarningCapService,
	jsonWebTokenService services.JsonWebTokenService,
	userService services.UserService,
) *pointEarningCapController {
	return &pointEarningCapController{
		pointEarningCapService: pointEarningCapService,
		jsonWebTokenService:    jsonWebTokenService,
		userService:            userService,
	}
}

func (q *pointEarningCapController) Mount(r fiber.Router) {
	sellerKeyAuth := middlewares.KeyAuthMiddleware(models.RoleSeller, q.userService, q.jsonWebTokenService)
	r.Group("/v1/seller", sellerKeyAuth).
		Get("", q.V1SellerIndex).
		Post("", q.V1SellerCreate).
		Get("/:id", q.V1SellerShow).
		Put("/:id", q.V1SellerUpdate).
		Delete("/:id", q.V1SellerDelete)
	buyerKeyAuth := middlewares.KeyAuthMiddleware(models.RoleBuyer, q.userService, q.jsonWebTokenService)
	r.Group("/v1/buyer", buyerKeyAuth).
		Get("", q.V1BuyerIndex)
}

// @Summary		List point earning caps
// @Description	The most points an order can earn, by order total.
// @Tags			Seller: Points
// @Produce		json
// @Security		BearerAuth
// @Param			limit	query		integer	false	"rows per page, 1–100 (default 10)"
// @Param			page	query		integer	false	"page number, from 1 (default 1)"
// @Param			q		query		string	false	"search keyword"
// @Param			sort_by	query		string	false	"field:direction, e.g. id:desc (repeatable)"
// @Success		200		{object}	helper.Response{data=models.Pagination{rows=[]models.PointEarningCap}}
// @Failure		401		{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
// @Failure		422		{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
// @Router			/v1/seller/point_earning_caps [get]
func (q *pointEarningCapController) V1SellerIndex(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "PointEarningCapController-V1SellerIndex"
	request, err := sanitizers.FindPointEarningCaps(ctx, c)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindPointEarningCaps")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	rows, pagination, err := q.pointEarningCapService.FindPointEarningCaps(
		ctx,
		request.WithRecordStatuses(models.RecordStatusActive),
	)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindPointEarningCaps")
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

// @Summary		Add a point earning cap
// @Description	A cap gives `points` to orders from `minimum_purchase` up.
// @Tags			Seller: Points
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			body	body		models.PointEarningCap	true	"the request"
// @Success		200		{object}	helper.Response{data=models.PointEarningCap}
// @Failure		401		{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
// @Failure		422		{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
// @Router			/v1/seller/point_earning_caps [post]
func (q *pointEarningCapController) V1SellerCreate(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "PointEarningCapController-V1SellerCreate"
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	request, statusCode, err := sanitizers.ValidatePointEarningCap(ctx, c)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrValidatePointEarningCap")
		return helper.NewResponse(statusCode).
			SetMessage(err.Error()).
			JSON(c)
	}
	createdBy := currentUser.ID
	now := time.Now()
	request.RecordStatus = models.RecordStatusActive
	request.CreatedBy = createdBy
	request.CreatedAt = models.NanoTime{Time: now}
	request.UpdatedBy = createdBy
	request.UpdatedAt = models.NanoTime{Time: now}
	if request.MinimumShoppingCost > 0 && request.MaximumShoppingCost > 0 {
		pointEarningCap, err := q.pointEarningCapService.FindPointEarningCap(
			ctx,
			models.NewPointEarningCapFilter().
				WithShoppingCost(request.MinimumShoppingCost, request.MaximumShoppingCost),
		)
		if err != nil && !errors.Is(err, models.ErrPointEarningCapNotFound) {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindPointEarningCap")
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(err.Error()).
				JSON(c)
		}
		if err == nil {
			if pointEarningCap.RecordStatus == models.RecordStatusActive {
				return helper.NewResponse(fiber.StatusUnprocessableEntity).
					SetMessage(models.ErrPointEarningCapShoppingCostOverlapping.Error()).
					JSON(c)
			}
			request.ID = pointEarningCap.ID
			request.DeletedBy = nil
			request.DeletedAt = nil
			request.DeletionReason = nil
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
	saved, err := q.pointEarningCapService.SavePointEarningCap(ctx, tx, request)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrSavePointEarningCap")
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
		SetMessage("point earning cap created successfully").
		SetData(saved).
		JSON(c)
}

// @Summary		Show a point earning cap
// @Description	One point earning cap.
// @Tags			Seller: Points
// @Produce		json
// @Security		BearerAuth
// @Param			id	path		string	true	"the record's id (uuid)"
// @Success		200	{object}	helper.Response{data=models.PointEarningCap}
// @Failure		401	{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
// @Failure		404	{object}	helper.Response	"not found"
// @Failure		422	{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
// @Router			/v1/seller/point_earning_caps/{id} [get]
func (q *pointEarningCapController) V1SellerShow(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "PointEarningCapController-V1SellerShow"
	pointEarningCapID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrParse")
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(models.ErrPointEarningCapNotFound.Error()).
			JSON(c)
	}
	pointEarningCap, err := q.pointEarningCapService.FindPointEarningCap(
		ctx,
		models.NewPointEarningCapFilter().
			WithRecordStatuses(models.RecordStatusActive).
			WithPointEarningCapIDs(pointEarningCapID),
	)
	if err != nil && !errors.Is(err, models.ErrPointEarningCapNotFound) {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindPointEarningCap")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	if errors.Is(err, models.ErrPointEarningCapNotFound) {
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(models.ErrPointEarningCapNotFound.Error()).
			JSON(c)
	}
	return helper.NewResponse(fiber.StatusOK).
		SetData(pointEarningCap).
		JSON(c)
}

// @Summary		Edit a point earning cap
// @Description	A cap gives `points` to orders from `minimum_purchase` up. The whole record is sent.
// @Tags			Seller: Points
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			id		path		string					true	"the record's id (uuid)"
// @Param			body	body		models.PointEarningCap	true	"the request"
// @Success		200		{object}	helper.Response{data=models.PointEarningCap}
// @Failure		401		{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
// @Failure		404		{object}	helper.Response	"not found"
// @Failure		422		{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
// @Router			/v1/seller/point_earning_caps/{id} [put]
func (q *pointEarningCapController) V1SellerUpdate(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "PointEarningCapController-V1SellerUpdate"
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	pointEarningCapID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrParse")
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(models.ErrPointEarningCapNotFound.Error()).
			JSON(c)
	}
	pointEarningCap, err := q.pointEarningCapService.FindPointEarningCap(
		ctx,
		models.NewPointEarningCapFilter().
			WithRecordStatuses(models.RecordStatusActive).
			WithPointEarningCapIDs(pointEarningCapID),
	)
	if err != nil && !errors.Is(err, models.ErrPointEarningCapNotFound) {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindPointEarningCap")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	if errors.Is(err, models.ErrPointEarningCapNotFound) {
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(models.ErrPointEarningCapNotFound.Error()).
			JSON(c)
	}
	request, statusCode, err := sanitizers.ValidatePointEarningCap(ctx, c)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrValidatePointEarningCap")
		return helper.NewResponse(statusCode).
			SetMessage(err.Error()).
			JSON(c)
	}
	if (pointEarningCap.MinimumShoppingCost != request.MinimumShoppingCost) &&
		(pointEarningCap.MaximumShoppingCost != request.MaximumShoppingCost) {
		_, err := q.pointEarningCapService.FindPointEarningCap(
			ctx,
			models.NewPointEarningCapFilter().
				WithShoppingCost(request.MinimumShoppingCost, request.MaximumShoppingCost).
				WithExcludedPointEarningCapIDs(pointEarningCap.ID),
		)
		if err != nil && !errors.Is(err, models.ErrPointEarningCapNotFound) {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindPointEarningCap")
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(err.Error()).
				JSON(c)
		}
		if err == nil {
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(models.ErrPointEarningCapShoppingCostOverlapping.Error()).
				JSON(c)
		}
	}
	request.ID = pointEarningCap.ID
	request.UpdatedBy = currentUser.ID
	request.UpdatedAt = models.NanoTime{Time: time.Now()}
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
	saved, err := q.pointEarningCapService.UpdatePointEarningCap(ctx, tx, request)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrUpdatePointEarningCap")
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
		SetMessage("point earning cap updated successfully").
		SetData(saved).
		JSON(c)
}

// @Summary		Delete a point earning cap
// @Description	Deletes a point earning cap (soft delete: it leaves the lists).
// @Tags			Seller: Points
// @Produce		json
// @Security		BearerAuth
// @Param			id	path		string	true	"the record's id (uuid)"
// @Success		200	{object}	helper.Response{data=models.PointEarningCap}
// @Failure		401	{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
// @Failure		404	{object}	helper.Response	"not found"
// @Failure		422	{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
// @Router			/v1/seller/point_earning_caps/{id} [delete]
func (q *pointEarningCapController) V1SellerDelete(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "PointEarningCapController-V1SellerDelete"
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	pointEarningCapID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrParse")
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(models.ErrPointEarningCapNotFound.Error()).
			JSON(c)
	}
	pointEarningCap, err := q.pointEarningCapService.FindPointEarningCap(
		ctx,
		models.NewPointEarningCapFilter().
			WithRecordStatuses(models.RecordStatusActive).
			WithPointEarningCapIDs(pointEarningCapID),
	)
	if err != nil && !errors.Is(err, models.ErrPointEarningCapNotFound) {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindPointEarningCap")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	if errors.Is(err, models.ErrPointEarningCapNotFound) {
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(models.ErrPointEarningCapNotFound.Error()).
			JSON(c)
	}
	pointEarningCap.RecordStatus = models.RecordStatusDeleted
	pointEarningCap.DeletedBy = &currentUser.ID
	pointEarningCap.DeletedAt = new(models.NanoTime{Time: time.Now()})
	pointEarningCap.DeletionReason = nil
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
	saved, err := q.pointEarningCapService.UpdatePointEarningCap(ctx, tx, pointEarningCap)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrUpdatePointEarningCap")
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
		SetMessage("point earning cap deleted successfully").
		SetData(saved).
		JSON(c)
}

// @Summary		Point earning caps
// @Description	The most points an order can earn, by order total.
// @Tags			Points
// @Produce		json
// @Security		BearerAuth
// @Success		200	{object}	helper.Response{data=[]models.PointEarningCap}
// @Failure		400	{object}	helper.Response	"the request can't be read: a missing or invalid field or parameter (message says which)"
// @Failure		401	{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
// @Router			/v1/buyer/point_earning_caps [get]
func (q *pointEarningCapController) V1BuyerIndex(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "PointEarningCapController-V1BuyerIndex"
	response, _, err := q.pointEarningCapService.FindPointEarningCaps(
		ctx,
		models.NewPointEarningCapFilter().
			WithRecordStatuses(models.RecordStatusActive),
	)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindPointEarningCaps")
		return helper.NewResponse(fiber.StatusBadRequest).
			SetMessage(err.Error()).
			JSON(c)
	}
	return helper.NewResponse(fiber.StatusOK).
		SetData(response).
		JSON(c)
}
