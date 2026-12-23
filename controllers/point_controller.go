package controllers

import (
	"errors"
	"log/slog"
	"uuid"

	"github.com/gofiber/fiber/v3"
	"github.com/roysitumorang/laukpauk/helper"
	"github.com/roysitumorang/laukpauk/middlewares"
	"github.com/roysitumorang/laukpauk/models"
	"github.com/roysitumorang/laukpauk/sanitizers"
	"github.com/roysitumorang/laukpauk/services"
)

type pointController struct {
	pointService        services.PointService
	userService         services.UserService
	jsonWebTokenService services.JsonWebTokenService
}

func NewPointController(
	pointService services.PointService,
	userService services.UserService,
	jsonWebTokenService services.JsonWebTokenService,
) *pointController {
	return &pointController{
		pointService:        pointService,
		userService:         userService,
		jsonWebTokenService: jsonWebTokenService,
	}
}

func (q *pointController) Mount(r fiber.Router) {
	sellerKeyAuth := middlewares.KeyAuthMiddleware(models.RoleSeller, q.userService, q.jsonWebTokenService)
	r.Group("/v1/seller", sellerKeyAuth).
		Get("", q.V1SellerIndex).
		Get("/:id", q.V1SellerShow)
	buyerKeyAuth := middlewares.KeyAuthMiddleware(models.RoleBuyer, q.userService, q.jsonWebTokenService)
	r.Group("/v1/buyer", buyerKeyAuth).
		Get("", q.V1BuyerIndex)
}

// V1BuyerIndex lists the signed-in buyer's points history, newest first; point_type filters it (0 referral,
// 1 shopping, 2 spent on a transaction, 3 given back when that transaction is cancelled).
//
//	@Summary		Points history
//	@Description	The buyer's points, newest first: `point_type` 0 referral, 1 shopping, 2 spent on an order, 3 given back when
//	@Description	that order is cancelled. The balance is the profile's `points`.
//	@Tags			Points
//	@Produce		json
//	@Security		BearerAuth
//	@Param			before_id	query		string	false	"cursor: the id of the last row already shown; use data.links.next rather than building it"
//	@Param			limit		query		integer	false	"rows per page, 1–100 (default 10)"
//	@Success		200			{object}	helper.Response{data=models.CursorPage{rows=[]models.Point}}
//	@Failure		400			{object}	helper.Response	"the request can't be read: a missing or invalid field or parameter (message says which)"
//	@Failure		401			{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
//	@Failure		422			{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
//	@Router			/v1/buyer/points [get]
func (q *pointController) V1BuyerIndex(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "PointController-V1BuyerIndex"
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	request, err := sanitizers.FindPoints(ctx, c)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindPointsBeforeID")
		return helper.NewResponse(fiber.StatusBadRequest).
			SetMessage(err.Error()).
			JSON(c)
	}
	page, err := q.pointService.FindPointsBeforeID(
		ctx,
		request.
			WithRecordStatuses(models.RecordStatusActive).
			WithUserIDs(currentUser.ID),
	)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindPointsBeforeID")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	return helper.NewResponse(fiber.StatusOK).
		SetData(page).
		JSON(c)
}

// @Summary		List points
// @Description	Every buyer's points history, newest first (read-only: sellers don't give points by hand).
// @Tags			Seller: Points
// @Produce		json
// @Security		BearerAuth
// @Param			before_id	query		string	false	"cursor: the id of the last row already shown; use data.links.next rather than building it"
// @Param			limit		query		integer	false	"rows per page, 1–100 (default 10)"
// @Success		200			{object}	helper.Response{data=models.CursorPage{rows=[]models.Point}}
// @Failure		401			{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
// @Failure		422			{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
// @Router			/v1/seller/points [get]
func (q *pointController) V1SellerIndex(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "PointController-V1SellerIndex"
	request, err := sanitizers.FindPoints(ctx, c)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindPoints")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	rows, pagination, err := q.pointService.FindPoints(
		ctx,
		request.WithRecordStatuses(models.RecordStatusActive),
	)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindPoints")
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

// @Summary		Show a point
// @Description	One point.
// @Tags			Seller: Points
// @Produce		json
// @Security		BearerAuth
// @Param			id	path		string	true	"the record's id (uuid)"
// @Success		200	{object}	helper.Response{data=models.Point}
// @Failure		401	{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
// @Failure		404	{object}	helper.Response	"not found"
// @Failure		422	{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
// @Router			/v1/seller/points/{id} [get]
func (q *pointController) V1SellerShow(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "PointController-V1SellerShow"
	pointID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrParse")
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(models.ErrPointNotFound.Error()).
			JSON(c)
	}
	point, err := q.pointService.FindPoint(
		ctx,
		models.NewPointFilter().
			WithRecordStatuses(models.RecordStatusActive).
			WithPointIDs(pointID),
	)
	if err != nil && !errors.Is(err, models.ErrPointNotFound) {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindPoint")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	if errors.Is(err, models.ErrPointNotFound) {
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(models.ErrPointNotFound.Error()).
			JSON(c)
	}
	return helper.NewResponse(fiber.StatusOK).
		SetData(point).
		JSON(c)
}
