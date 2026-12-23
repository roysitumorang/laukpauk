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

type deliveryPlanController struct {
	deliveryPlanService services.DeliveryPlanService
	jsonWebTokenService services.JsonWebTokenService
	userService         services.UserService
}

func NewDeliveryPlanController(
	deliveryPlanService services.DeliveryPlanService,
	jsonWebTokenService services.JsonWebTokenService,
	userService services.UserService,
) *deliveryPlanController {
	return &deliveryPlanController{
		deliveryPlanService: deliveryPlanService,
		jsonWebTokenService: jsonWebTokenService,
		userService:         userService,
	}
}

func (q *deliveryPlanController) Mount(r fiber.Router) {
	sellerKeyAuth := middlewares.KeyAuthMiddleware(models.RoleSeller, q.userService, q.jsonWebTokenService)
	r.Group("/v1/seller", sellerKeyAuth).
		Get("", q.V1SellerIndex).
		Post("", q.V1SellerCreate).
		Get("/:id", q.V1SellerShow).
		Put("/:id", q.V1SellerUpdate).
		Delete("/:id", q.V1SellerDelete)
	buyerKeyAuth := middlewares.KeyAuthMiddleware(models.RoleBuyer, q.userService, q.jsonWebTokenService)
	r.Group("/v1/buyer", buyerKeyAuth).
		Get("/now", q.V1BuyerShow)
}

// @Summary		List delivery plans
// @Description	Delivery plans: from which date which delivery windows apply.
// @Tags			Seller: Delivery
// @Produce		json
// @Security		BearerAuth
// @Param			limit	query		integer	false	"rows per page, 1–100 (default 10)"
// @Param			page	query		integer	false	"page number, from 1 (default 1)"
// @Param			q		query		string	false	"search keyword"
// @Param			sort_by	query		string	false	"field:direction, e.g. id:desc (repeatable)"
// @Success		200		{object}	helper.Response{data=models.Pagination{rows=[]models.DeliveryPlan}}
// @Failure		401		{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
// @Failure		422		{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
// @Router			/v1/seller/delivery_plans [get]
func (q *deliveryPlanController) V1SellerIndex(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "DeliveryPlanController-V1SellerIndex"
	pagination := new(models.Pagination)
	request, err := sanitizers.FindDeliveryPlans(ctx, c)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindDeliveryPlans")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	rows, pagination, err := q.deliveryPlanService.FindDeliveryPlans(
		ctx,
		request.WithRecordStatuses(models.RecordStatusActive),
	)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindDeliveryPlans")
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

// @Summary		Add a delivery plan
// @Description	A plan applies from its start date and lists the delivery windows per weekday: order cut-off and delivery
// @Description	times.
// @Tags			Seller: Delivery
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			body	body		models.DeliveryPlan	true	"the request"
// @Success		201		{object}	helper.Response{data=models.DeliveryPlan}
// @Failure		401		{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
// @Failure		422		{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
// @Router			/v1/seller/delivery_plans [post]
func (q *deliveryPlanController) V1SellerCreate(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "DeliveryPlanController-V1SellerCreate"
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	request, statusCode, err := sanitizers.ValidateDeliveryPlan(ctx, c)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrValidateDeliveryPlan")
		return helper.NewResponse(statusCode).
			SetMessage(err.Error()).
			JSON(c)
	}
	deliveryPlan, err := q.deliveryPlanService.FindDeliveryPlan(
		ctx,
		models.NewDeliveryPlanFilter().
			WithRecordStatuses(models.RecordStatusActive).
			WithDeliveryWeekdays(request.Weekday).
			WithTransactionWindow(request.TransactionWindowMin.Time, request.TransactionWindowMax.Time),
	)
	if errors.Is(err, models.ErrDeliveryPlanNotFound) {
		deliveryPlan, err = nil, nil
	}
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindDeliveryPlan")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	if deliveryPlan != nil {
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(models.ErrUniqueDeliveryPlanTransactionWindowViolation.Error()).
			JSON(c)
	}
	now := time.Now()
	createdBy := currentUser.ID
	request.RecordStatus = models.RecordStatusActive
	request.CreatedBy = createdBy
	request.CreatedAt = models.NanoTime{Time: now}
	request.UpdatedBy = createdBy
	request.UpdatedAt = models.NanoTime{Time: now}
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
	response, err := q.deliveryPlanService.CreateDeliveryPlan(ctx, tx, request)
	if err != nil {
		if !errors.Is(err, models.ErrUniqueDeliveryPlanTransactionWindowViolation) {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCreateDeliveryPlan")
		}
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
	return helper.NewResponse(fiber.StatusCreated).
		SetMessage("delivery plan created successfully").
		SetData(response).
		JSON(c)
}

// @Summary		Show a delivery plan
// @Description	One delivery plan.
// @Tags			Seller: Delivery
// @Produce		json
// @Security		BearerAuth
// @Param			id	path		string	true	"the record's id (uuid)"
// @Success		200	{object}	helper.Response{data=models.DeliveryPlan}
// @Failure		401	{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
// @Failure		404	{object}	helper.Response	"not found"
// @Failure		422	{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
// @Router			/v1/seller/delivery_plans/{id} [get]
func (q *deliveryPlanController) V1SellerShow(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "DeliveryPlanController-V1SellerShow"
	deliveryPlanID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrParse")
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(models.ErrDeliveryPlanNotFound.Error()).
			JSON(c)
	}
	deliveryPlan, err := q.deliveryPlanService.FindDeliveryPlan(
		ctx,
		models.NewDeliveryPlanFilter().
			WithRecordStatuses(models.RecordStatusActive).
			WithDeliveryPlanIDs(deliveryPlanID),
	)
	if errors.Is(err, models.ErrDeliveryPlanNotFound) {
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(err.Error()).
			JSON(c)
	}
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindDeliveryPlan")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	return helper.NewResponse(fiber.StatusOK).
		SetData(deliveryPlan).
		JSON(c)
}

// @Summary		Edit a delivery plan
// @Description	A plan applies from its start date and lists the delivery windows per weekday: order cut-off and delivery
// @Description	times. The whole record is sent.
// @Tags			Seller: Delivery
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			id		path		string				true	"the record's id (uuid)"
// @Param			body	body		models.DeliveryPlan	true	"the request"
// @Success		200		{object}	helper.Response{data=models.DeliveryPlan}
// @Failure		401		{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
// @Failure		404		{object}	helper.Response	"not found"
// @Failure		422		{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
// @Router			/v1/seller/delivery_plans/{id} [put]
func (q *deliveryPlanController) V1SellerUpdate(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "DeliveryPlanController-V1SellerUpdate"
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	deliveryPlanID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrParse")
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(models.ErrDeliveryPlanNotFound.Error()).
			JSON(c)
	}
	deliveryPlan, err := q.deliveryPlanService.FindDeliveryPlan(
		ctx,
		models.NewDeliveryPlanFilter().
			WithRecordStatuses(models.RecordStatusActive).
			WithDeliveryPlanIDs(deliveryPlanID),
	)
	if errors.Is(err, models.ErrDeliveryPlanNotFound) {
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(err.Error()).
			JSON(c)
	}
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindDeliveryPlan")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	request, statusCode, err := sanitizers.ValidateDeliveryPlan(ctx, c)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrValidateDeliveryPlan")
		return helper.NewResponse(statusCode).
			SetMessage(err.Error()).
			JSON(c)
	}
	if deliveryPlan.Weekday != request.Weekday ||
		deliveryPlan.TransactionWindowMin != request.TransactionWindowMin ||
		deliveryPlan.TransactionWindowMax != request.TransactionWindowMax {
		otherDeliveryPlan, err := q.deliveryPlanService.FindDeliveryPlan(
			ctx,
			models.NewDeliveryPlanFilter().
				WithRecordStatuses(models.RecordStatusActive).
				WithDeliveryWeekdays(request.Weekday).
				WithTransactionWindow(request.TransactionWindowMin.Time, request.TransactionWindowMax.Time).
				WithExcludedDeliveryPlanIDs(deliveryPlan.ID),
		)
		if errors.Is(err, models.ErrDeliveryPlanNotFound) {
			otherDeliveryPlan, err = nil, nil
		}
		if err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindDeliveryPlan")
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(err.Error()).
				JSON(c)
		}
		if otherDeliveryPlan != nil {
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(models.ErrUniqueDeliveryPlanTransactionWindowViolation.Error()).
				JSON(c)
		}
	}
	request.ID = deliveryPlan.ID
	request.RecordStatus = deliveryPlan.RecordStatus
	request.UpdatedBy = currentUser.ID
	request.UpdatedAt = models.NanoTime{Time: time.Now()}
	request.DeletedBy = nil
	request.DeletedAt = nil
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
	response, err := q.deliveryPlanService.UpdateDeliveryPlan(ctx, tx, request)
	if err != nil {
		if !errors.Is(err, models.ErrUniqueDeliveryPlanTransactionWindowViolation) {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrUpdateDeliveryPlan")
		}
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
		SetMessage("delivery plan updated successfully").
		SetData(response).
		JSON(c)
}

// @Summary		Delete a delivery plan
// @Description	Deletes a delivery plan (soft delete: it leaves the lists).
// @Tags			Seller: Delivery
// @Produce		json
// @Security		BearerAuth
// @Param			id	path	string	true	"the record's id (uuid)"
// @Success		204	"No Content"
// @Failure		401	{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
// @Failure		404	{object}	helper.Response	"not found"
// @Failure		422	{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
// @Router			/v1/seller/delivery_plans/{id} [delete]
func (q *deliveryPlanController) V1SellerDelete(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "DeliveryPlanController-V1SellerDelete"
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	deliveryPlanID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrParse")
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(models.ErrDeliveryPlanNotFound.Error()).
			JSON(c)
	}
	deliveryPlan, err := q.deliveryPlanService.FindDeliveryPlan(
		ctx,
		models.NewDeliveryPlanFilter().
			WithRecordStatuses(models.RecordStatusActive).
			WithDeliveryPlanIDs(deliveryPlanID),
	)
	if errors.Is(err, models.ErrDeliveryPlanNotFound) {
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(err.Error()).
			JSON(c)
	}
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindDeliveryPlan")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	deliveryPlan.RecordStatus = models.RecordStatusDeleted
	deliveryPlan.DeletedBy = &currentUser.ID
	deliveryPlan.DeletedAt = new(models.NanoTime{Time: time.Now()})
	deliveryPlan.DeletionReason = nil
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
	if _, err = q.deliveryPlanService.UpdateDeliveryPlan(ctx, tx, deliveryPlan); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrUpdateDeliveryPlan")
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
	return helper.NewResponse(fiber.StatusNoContent).
		SendStatus(c)
}

// @Summary		Delivery schedule
// @Description	The delivery plan in force now: the days and time windows an order placed now can be delivered in, for the
// @Description	schedule picker at checkout.
// @Tags			Checkout
// @Produce		json
// @Security		BearerAuth
// @Success		200	{object}	helper.Response{data=models.DeliveryPlan}
// @Failure		400	{object}	helper.Response	"the request can't be read: a missing or invalid field or parameter (message says which)"
// @Failure		401	{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
// @Failure		404	{object}	helper.Response	"not found"
// @Router			/v1/buyer/delivery_plans/now [get]
func (q *deliveryPlanController) V1BuyerShow(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "DeliveryPlanController-V1BuyerShow"
	now := time.Now().In(time.Local)
	response, err := q.deliveryPlanService.FindDeliveryPlan(
		ctx,
		models.NewDeliveryPlanFilter().
			WithRecordStatuses(models.RecordStatusActive).
			WithTransactionDatetime(now),
	)
	if errors.Is(err, models.ErrDeliveryPlanNotFound) {
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(models.ErrDeliveryPlanNotFound.Error()).
			JSON(c)
	}
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindDeliveryPlan")
		return helper.NewResponse(fiber.StatusBadRequest).
			SetMessage(err.Error()).
			JSON(c)
	}
	return helper.NewResponse(fiber.StatusOK).
		SetData(response).
		JSON(c)
}
