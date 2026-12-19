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

type payoutController struct {
	payoutService       services.PayoutService
	userService         services.UserService
	jsonWebTokenService services.JsonWebTokenService
}

func NewPayoutController(
	payoutService services.PayoutService,
	userService services.UserService,
	jsonWebTokenService services.JsonWebTokenService,
) *payoutController {
	return &payoutController{
		payoutService:       payoutService,
		userService:         userService,
		jsonWebTokenService: jsonWebTokenService,
	}
}

func (q *payoutController) Mount(r fiber.Router) {
	buyerKeyAuth := middlewares.KeyAuthMiddleware(models.RoleBuyer, q.userService, q.jsonWebTokenService)
	r.Group("/v1/buyer", buyerKeyAuth).
		Get("", q.V1BuyerIndex).
		Post("", q.V1BuyerCreate).
		Get("/:id", q.V1BuyerShow)
	sellerKeyAuth := middlewares.KeyAuthMiddleware(models.RoleSeller, q.userService, q.jsonWebTokenService)
	r.Group("/v1/seller", sellerKeyAuth).
		Get("", q.V1SellerIndex).
		Get("/:id", q.V1SellerShow).
		Put("/:id/approve", q.V1SellerApprove).
		Put("/:id/reject", q.V1SellerReject)
}

// V1BuyerIndex lists the signed-in buyer's payouts, newest first; status filters them (0 pending, 1 approved,
// 2 rejected).
//
//	@Summary		My payouts
//	@Description	The buyer's payout requests, newest first (status 0 pending, 1 approved, 2 rejected).
//	@Tags			Wallet
//	@Produce		json
//	@Security		BearerAuth
//	@Param			before_id	query		string	false	"cursor: the id of the last row already shown; use data.links.next rather than building it"
//	@Param			limit		query		integer	false	"rows per page, 1–100 (default 10)"
//	@Success		200			{object}	helper.Response{data=models.CursorPage{rows=[]models.Payout}}
//	@Failure		400			{object}	helper.Response	"the request can't be read: a missing or invalid field or parameter (message says which)"
//	@Failure		401			{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
//	@Failure		422			{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
//	@Router			/v1/buyer/payouts [get]
func (q *payoutController) V1BuyerIndex(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "PayoutController-V1BuyerIndex"
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	request, err := sanitizers.FindPayouts(ctx, c)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindPayoutsBeforeID")
		return helper.NewResponse(fiber.StatusBadRequest).
			SetMessage(err.Error()).
			JSON(c)
	}
	page, err := q.payoutService.FindPayoutsBeforeID(ctx, request.WithUserIDs(currentUser.ID))
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindPayoutsBeforeID")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	return helper.NewResponse(fiber.StatusOK).
		SetData(page).
		JSON(c)
}

// V1BuyerCreate asks for a payout of wallet money to the buyer's bank account; the amount leaves the wallet now.
//
//	@Summary		Ask for a payout
//	@Description	Asks to transfer `amount` of wallet money to a bank account (`bank_name`, `bank_account_number`,
//	@Description	`bank_account_holder`). The amount leaves the wallet now and comes back if the seller rejects it. At least the
//	@Description	setting's `minimum_payout_amount`; one pending payout at a time.
//	@Tags			Wallet
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			body	body		models.PayoutRequest	true	"the request"
//	@Success		201		{object}	helper.Response{data=models.Payout}
//	@Failure		401		{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
//	@Failure		422		{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
//	@Router			/v1/buyer/payouts [post]
func (q *payoutController) V1BuyerCreate(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "PayoutController-V1BuyerCreate"
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	request, statusCode, err := sanitizers.ValidatePayoutRequest(ctx, c)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrValidatePayoutRequest")
		return helper.NewResponse(statusCode).
			SetMessage(err.Error()).
			JSON(c)
	}
	response, err := q.payoutService.RequestPayout(ctx, currentUser, request)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrRequestPayout")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	return helper.NewResponse(fiber.StatusCreated).
		SetMessage("payout requested successfully").
		SetData(response).
		JSON(c)
}

// @Summary		Show a payout
// @Description	One of the buyer's payouts.
// @Tags			Wallet
// @Produce		json
// @Security		BearerAuth
// @Param			id	path		string	true	"the record's id (uuid)"
// @Success		200	{object}	helper.Response{data=models.Payout}
// @Failure		401	{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
// @Failure		404	{object}	helper.Response	"not found"
// @Failure		422	{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
// @Router			/v1/buyer/payouts/{id} [get]
func (q *payoutController) V1BuyerShow(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "PayoutController-V1BuyerShow"
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	payoutID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrParse")
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(models.ErrPayoutNotFound.Error()).
			JSON(c)
	}
	payout, err := q.payoutService.FindPayout(
		ctx,
		models.NewPayoutFilter().
			WithPayoutIDs(payoutID).
			WithUserIDs(currentUser.ID),
	)
	if errors.Is(err, models.ErrPayoutNotFound) {
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(err.Error()).
			JSON(c)
	}
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindPayout")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	return helper.NewResponse(fiber.StatusOK).
		SetData(payout).
		JSON(c)
}

// V1SellerIndex lists every buyer's payouts, newest first; status filters them.
//
//	@Summary		List payouts
//	@Description	Buyers' payout requests, newest first; `status` 0 pending, 1 approved, 2 rejected.
//	@Tags			Seller: Payouts
//	@Produce		json
//	@Security		BearerAuth
//	@Param			before_id	query		string	false	"cursor: the id of the last row already shown; use data.links.next rather than building it"
//	@Param			limit		query		integer	false	"rows per page, 1–100 (default 10)"
//	@Success		200			{object}	helper.Response{data=models.CursorPage{rows=[]models.Payout}}
//	@Failure		400			{object}	helper.Response	"the request can't be read: a missing or invalid field or parameter (message says which)"
//	@Failure		401			{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
//	@Failure		422			{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
//	@Router			/v1/seller/payouts [get]
func (q *payoutController) V1SellerIndex(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "PayoutController-V1SellerIndex"
	request, err := sanitizers.FindPayouts(ctx, c)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindPayouts")
		return helper.NewResponse(fiber.StatusBadRequest).
			SetMessage(err.Error()).
			JSON(c)
	}
	rows, pagination, err := q.payoutService.FindPayouts(ctx, request)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindPayouts")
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

// @Summary		Show a payout
// @Description	One payout.
// @Tags			Seller: Payouts
// @Produce		json
// @Security		BearerAuth
// @Param			id	path		string	true	"the record's id (uuid)"
// @Success		200	{object}	helper.Response{data=models.Payout}
// @Failure		401	{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
// @Failure		404	{object}	helper.Response	"not found"
// @Failure		422	{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
// @Router			/v1/seller/payouts/{id} [get]
func (q *payoutController) V1SellerShow(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "PayoutController-V1SellerShow"
	payoutID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrParse")
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(models.ErrPayoutNotFound.Error()).
			JSON(c)
	}
	payout, err := q.payoutService.FindPayout(ctx, models.NewPayoutFilter().WithPayoutIDs(payoutID))
	if errors.Is(err, models.ErrPayoutNotFound) {
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(err.Error()).
			JSON(c)
	}
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindPayout")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	return helper.NewResponse(fiber.StatusOK).
		SetData(payout).
		JSON(c)
}

// V1SellerApprove: the seller transferred a pending payout; transfer_reference is the bank's reference.
//
//	@Summary		Approve a payout
//	@Description	After transferring the money, approves a pending payout with the bank's `transfer_reference`.
//	@Tags			Seller: Payouts
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id		path		string					true	"the record's id (uuid)"
//	@Param			body	body		models.PayoutApproval	true	"the request"
//	@Success		200		{object}	helper.Response{data=models.Payout}
//	@Failure		401		{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
//	@Failure		404		{object}	helper.Response	"not found"
//	@Failure		422		{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
//	@Router			/v1/seller/payouts/{id}/approve [put]
func (q *payoutController) V1SellerApprove(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "PayoutController-V1SellerApprove"
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	payoutID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrParse")
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(models.ErrPayoutNotFound.Error()).
			JSON(c)
	}
	payout, err := q.payoutService.FindPayout(
		ctx,
		models.NewPayoutFilter().
			WithPayoutIDs(payoutID).
			WithPayoutStatuses(models.PayoutStatusPending),
	)
	if errors.Is(err, models.ErrPayoutNotFound) {
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(err.Error()).
			JSON(c)
	}
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindPayout")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	request, statusCode, err := sanitizers.ValidatePayoutApproval(ctx, c)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrValidatePayoutApproval")
		return helper.NewResponse(statusCode).
			SetMessage(err.Error()).
			JSON(c)
	}
	response, err := q.payoutService.ApprovePayout(ctx, payout, currentUser.ID, request)
	if errors.Is(err, models.ErrPayoutNotFound) {
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(err.Error()).
			JSON(c)
	}
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrApprovePayout")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	return helper.NewResponse(fiber.StatusOK).
		SetMessage("payout approved successfully").
		SetData(response).
		JSON(c)
}

// V1SellerReject rejects a pending payout with a reason; the amount goes back to the buyer's wallet.
//
//	@Summary		Reject a payout
//	@Description	Rejects a pending payout with a `rejection_reason`; the amount goes back to the buyer's wallet.
//	@Tags			Seller: Payouts
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id		path		string					true	"the record's id (uuid)"
//	@Param			body	body		models.PayoutRejection	true	"the request"
//	@Success		200		{object}	helper.Response{data=models.Payout}
//	@Failure		401		{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
//	@Failure		404		{object}	helper.Response	"not found"
//	@Failure		422		{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
//	@Router			/v1/seller/payouts/{id}/reject [put]
func (q *payoutController) V1SellerReject(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "PayoutController-V1SellerReject"
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	payoutID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrParse")
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(models.ErrPayoutNotFound.Error()).
			JSON(c)
	}
	payout, err := q.payoutService.FindPayout(
		ctx,
		models.NewPayoutFilter().
			WithPayoutIDs(payoutID).
			WithPayoutStatuses(models.PayoutStatusPending),
	)
	if errors.Is(err, models.ErrPayoutNotFound) {
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(err.Error()).
			JSON(c)
	}
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindPayout")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	request, statusCode, err := sanitizers.ValidatePayoutRejection(ctx, c)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrValidatePayoutRejection")
		return helper.NewResponse(statusCode).
			SetMessage(err.Error()).
			JSON(c)
	}
	response, err := q.payoutService.RejectPayout(ctx, payout, currentUser.ID, request)
	if errors.Is(err, models.ErrPayoutNotFound) {
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(err.Error()).
			JSON(c)
	}
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrRejectPayout")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	return helper.NewResponse(fiber.StatusOK).
		SetMessage("payout rejected successfully").
		SetData(response).
		JSON(c)
}
