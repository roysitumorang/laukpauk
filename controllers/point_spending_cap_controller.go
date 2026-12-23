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

type pointSpendingCapController struct {
	pointSpendingCapService services.PointSpendingCapService
	jsonWebTokenService     services.JsonWebTokenService
	userService             services.UserService
}

func NewPointSpendingCapController(
	pointSpendingCapService services.PointSpendingCapService,
	jsonWebTokenService services.JsonWebTokenService,
	userService services.UserService,
) *pointSpendingCapController {
	return &pointSpendingCapController{
		pointSpendingCapService: pointSpendingCapService,
		jsonWebTokenService:     jsonWebTokenService,
		userService:             userService,
	}
}

func (q *pointSpendingCapController) Mount(r fiber.Router) {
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

// @Summary		List point spending caps
// @Description	The most points an order can spend, by order total.
// @Tags			Seller: Points
// @Produce		json
// @Security		BearerAuth
// @Param			limit	query		integer	false	"rows per page, 1–100 (default 10)"
// @Param			page	query		integer	false	"page number, from 1 (default 1)"
// @Param			q		query		string	false	"search keyword"
// @Param			sort_by	query		string	false	"field:direction, e.g. id:desc (repeatable)"
// @Success		200		{object}	helper.Response{data=models.Pagination{rows=[]models.PointSpendingCap}}
// @Failure		401		{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
// @Failure		422		{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
// @Router			/v1/seller/point_spending_caps [get]
func (q *pointSpendingCapController) V1SellerIndex(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "PointSpendingCapController-V1SellerIndex"
	request, err := sanitizers.FindPointSpendingCaps(ctx, c)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindPointSpendingCaps")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	rows, pagination, err := q.pointSpendingCapService.FindPointSpendingCaps(
		ctx,
		request.WithRecordStatuses(models.RecordStatusActive),
	)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindPointSpendingCaps")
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

// @Summary		Add a point spending cap
// @Description	A cap allows `points` on orders from `minimum_purchase` up.
// @Tags			Seller: Points
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			body	body		models.PointSpendingCap	true	"the request"
// @Success		200		{object}	helper.Response{data=models.PointSpendingCap}
// @Failure		401		{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
// @Failure		422		{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
// @Router			/v1/seller/point_spending_caps [post]
func (q *pointSpendingCapController) V1SellerCreate(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "PointSpendingCapController-V1SellerCreate"
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	request, statusCode, err := sanitizers.ValidatePointSpendingCap(ctx, c)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrValidatePointSpendingCap")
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
	pointSpendingCap, err := q.pointSpendingCapService.FindPointSpendingCap(
		ctx,
		models.NewPointSpendingCapFilter().
			WithShoppingCost(request.MinimumShoppingCost, request.MaximumShoppingCost),
	)
	if err != nil && !errors.Is(err, models.ErrPointSpendingCapNotFound) {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindPointSpendingCap")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	if err == nil {
		if pointSpendingCap.RecordStatus == models.RecordStatusActive {
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(models.ErrPointSpendingCapShoppingCostOverlapping.Error()).
				JSON(c)
		}
		request.ID = pointSpendingCap.ID
		request.DeletedBy = nil
		request.DeletedAt = nil
		request.DeletionReason = nil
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
	saved, err := q.pointSpendingCapService.SavePointSpendingCap(ctx, tx, request)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrSavePointSpendingCap")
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
		SetMessage("point spending cap created successfully").
		SetData(saved).
		JSON(c)
}

// @Summary		Show a point spending cap
// @Description	One point spending cap.
// @Tags			Seller: Points
// @Produce		json
// @Security		BearerAuth
// @Param			id	path		string	true	"the record's id (uuid)"
// @Success		200	{object}	helper.Response{data=models.PointSpendingCap}
// @Failure		401	{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
// @Failure		404	{object}	helper.Response	"not found"
// @Failure		422	{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
// @Router			/v1/seller/point_spending_caps/{id} [get]
func (q *pointSpendingCapController) V1SellerShow(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "PointSpendingCapController-V1SellerShow"
	pointSpendingCapID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrParse")
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(models.ErrPointSpendingCapNotFound.Error()).
			JSON(c)
	}
	pointSpendingCap, err := q.pointSpendingCapService.FindPointSpendingCap(
		ctx,
		models.NewPointSpendingCapFilter().
			WithRecordStatuses(models.RecordStatusActive).
			WithPointSpendingCapIDs(pointSpendingCapID),
	)
	if err != nil && !errors.Is(err, models.ErrPointSpendingCapNotFound) {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindPointSpendingCap")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	if errors.Is(err, models.ErrPointSpendingCapNotFound) {
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(models.ErrPointSpendingCapNotFound.Error()).
			JSON(c)
	}
	return helper.NewResponse(fiber.StatusOK).
		SetData(pointSpendingCap).
		JSON(c)
}

// @Summary		Edit a point spending cap
// @Description	A cap allows `points` on orders from `minimum_purchase` up. The whole record is sent.
// @Tags			Seller: Points
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			id		path		string					true	"the record's id (uuid)"
// @Param			body	body		models.PointSpendingCap	true	"the request"
// @Success		200		{object}	helper.Response{data=models.PointSpendingCap}
// @Failure		401		{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
// @Failure		404		{object}	helper.Response	"not found"
// @Failure		422		{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
// @Router			/v1/seller/point_spending_caps/{id} [put]
func (q *pointSpendingCapController) V1SellerUpdate(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "PointSpendingCapController-V1SellerUpdate"
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	pointSpendingCapID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrParse")
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(models.ErrPointSpendingCapNotFound.Error()).
			JSON(c)
	}
	pointSpendingCap, err := q.pointSpendingCapService.FindPointSpendingCap(
		ctx,
		models.NewPointSpendingCapFilter().
			WithRecordStatuses(models.RecordStatusActive).
			WithPointSpendingCapIDs(pointSpendingCapID),
	)
	if err != nil && !errors.Is(err, models.ErrPointSpendingCapNotFound) {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindPointSpendingCap")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	if errors.Is(err, models.ErrPointSpendingCapNotFound) {
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(models.ErrPointSpendingCapNotFound.Error()).
			JSON(c)
	}
	request, statusCode, err := sanitizers.ValidatePointSpendingCap(ctx, c)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrValidatePointSpendingCap")
		return helper.NewResponse(statusCode).
			SetMessage(err.Error()).
			JSON(c)
	}
	if pointSpendingCap.MinimumShoppingCost != request.MinimumShoppingCost ||
		pointSpendingCap.MaximumShoppingCost != request.MaximumShoppingCost {
		_, err := q.pointSpendingCapService.FindPointSpendingCap(
			ctx,
			models.NewPointSpendingCapFilter().
				WithShoppingCost(request.MinimumShoppingCost, request.MaximumShoppingCost).
				WithExcludedPointSpendingCapIDs(pointSpendingCap.ID),
		)
		if err != nil && !errors.Is(err, models.ErrPointSpendingCapNotFound) {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindPointSpendingCap")
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(err.Error()).
				JSON(c)
		}
		if err == nil {
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(models.ErrPointSpendingCapShoppingCostOverlapping.Error()).
				JSON(c)
		}
	}
	request.ID = pointSpendingCap.ID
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
	saved, err := q.pointSpendingCapService.UpdatePointSpendingCap(ctx, tx, request)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrUpdatePointSpendingCap")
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
		SetMessage("point spending cap updated successfully").
		SetData(saved).
		JSON(c)
}

// @Summary		Delete a point spending cap
// @Description	Deletes a point spending cap (soft delete: it leaves the lists).
// @Tags			Seller: Points
// @Produce		json
// @Security		BearerAuth
// @Param			id	path		string	true	"the record's id (uuid)"
// @Success		200	{object}	helper.Response{data=models.PointSpendingCap}
// @Failure		401	{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
// @Failure		404	{object}	helper.Response	"not found"
// @Failure		422	{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
// @Router			/v1/seller/point_spending_caps/{id} [delete]
func (q *pointSpendingCapController) V1SellerDelete(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "PointSpendingCapController-V1SellerDelete"
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	pointSpendingCapID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrParse")
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(models.ErrPointSpendingCapNotFound.Error()).
			JSON(c)
	}
	request, err := q.pointSpendingCapService.FindPointSpendingCap(
		ctx,
		models.NewPointSpendingCapFilter().
			WithRecordStatuses(models.RecordStatusActive).
			WithPointSpendingCapIDs(pointSpendingCapID),
	)
	if err != nil && !errors.Is(err, models.ErrPointSpendingCapNotFound) {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindPointSpendingCap")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	if errors.Is(err, models.ErrPointSpendingCapNotFound) {
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(models.ErrPointSpendingCapNotFound.Error()).
			JSON(c)
	}
	request.RecordStatus = models.RecordStatusDeleted
	request.DeletedBy = &currentUser.ID
	request.DeletedAt = new(models.NanoTime{Time: time.Now()})
	request.DeletionReason = nil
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
	saved, err := q.pointSpendingCapService.UpdatePointSpendingCap(ctx, tx, request)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrUpdatePointSpendingCap")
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
		SetMessage("point spending cap deleted successfully").
		SetData(saved).
		JSON(c)
}

// @Summary		Point spending caps
// @Description	The most points an order can spend, by order total.
// @Tags			Checkout
// @Produce		json
// @Security		BearerAuth
// @Success		200	{object}	helper.Response{data=[]models.PointSpendingCap}
// @Failure		400	{object}	helper.Response	"the request can't be read: a missing or invalid field or parameter (message says which)"
// @Failure		401	{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
// @Router			/v1/buyer/point_spending_caps [get]
func (q *pointSpendingCapController) V1BuyerIndex(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "PointSpendingCapController-V1BuyerIndex"
	response, _, err := q.pointSpendingCapService.FindPointSpendingCaps(
		ctx,
		models.NewPointSpendingCapFilter().
			WithRecordStatuses(models.RecordStatusActive),
	)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindPointSpendingCaps")
		return helper.NewResponse(fiber.StatusBadRequest).
			SetMessage(err.Error()).
			JSON(c)
	}
	return helper.NewResponse(fiber.StatusOK).
		SetData(response).
		JSON(c)
}
