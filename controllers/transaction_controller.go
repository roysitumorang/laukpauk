package controllers

import (
	"bytes"
	"context"
	_ "embed"
	"errors"
	"html/template"
	"log/slog"
	"strconv"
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

type transactionController struct {
	transactionService  services.TransactionService
	jsonWebTokenService services.JsonWebTokenService
	publisher           services.Publisher
	userService         services.UserService
}

func NewTransactionController(
	transactionService services.TransactionService,
	jsonWebTokenService services.JsonWebTokenService,
	publisher services.Publisher,
	userService services.UserService,
) *transactionController {
	return &transactionController{
		transactionService:  transactionService,
		jsonWebTokenService: jsonWebTokenService,
		publisher:           publisher,
		userService:         userService,
	}
}

func (q *transactionController) Mount(r fiber.Router) {
	buyerKeyAuth := middlewares.KeyAuthMiddleware(models.RoleBuyer, q.userService, q.jsonWebTokenService)
	r.Group("/v1/buyer").
		Get("", buyerKeyAuth, q.V1BuyerIndex).
		Post("", buyerKeyAuth, q.V1BuyerCreate).
		Get("/:id", buyerKeyAuth, q.V1BuyerShow).
		Get("/:id/invoice", buyerKeyAuth, q.V1BuyerInvoice).
		Put("/:id/cancel", buyerKeyAuth, q.V1BuyerCancel).
		Put("/:id/receive", buyerKeyAuth, q.V1BuyerReceive).
		Post("/:id/simulate_payment", buyerKeyAuth, q.V1BuyerSimulatePayment)
	sellerKeyAuth := middlewares.KeyAuthMiddleware(models.RoleSeller, q.userService, q.jsonWebTokenService)
	r.Group("/v1/seller", sellerKeyAuth).
		Get("", q.V1SellerIndex).
		Get("/:id", q.V1SellerShow).
		Get("/:id/invoice", q.V1SellerInvoice).
		Put("/:id/cancel", q.V1SellerCancel).
		Put("/:id/process", q.V1SellerProcess).
		Put("/:id/ship", q.V1SellerShip).
		Put("/:id/complete", q.V1SellerComplete)

}

// @Summary		My orders
// @Description	The buyer's orders, newest first. `status` (0 pending payment, 1 paid, 3 processed, 4 shipped, 7 completed, 8
// @Description	cancelled) and `created_at_start`/`created_at_end` narrow it.
// @Tags			Orders
// @Produce		json
// @Security		BearerAuth
// @Param			created_at_end		query		string	false	"created at or before (RFC 3339)"
// @Param			created_at_start	query		string	false	"created at or after (RFC 3339)"
// @Param			limit				query		integer	false	"rows per page, 1–100 (default 10)"
// @Param			page				query		integer	false	"page number, from 1 (default 1)"
// @Param			q					query		string	false	"search keyword"
// @Param			sort_by				query		string	false	"field:direction, e.g. id:desc (repeatable)"
// @Param			status				query		string	false	"only this status"
// @Success		200					{object}	helper.Response{data=models.Pagination{rows=[]models.Transaction}}
// @Failure		400					{object}	helper.Response	"the request can't be read: a missing or invalid field or parameter (message says which)"
// @Failure		401					{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
// @Router			/v1/buyer/transactions [get]
func (q *transactionController) V1BuyerIndex(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "TransactionController-V1BuyerIndex"
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	request, err := sanitizers.FindTransactions(ctx, c)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindTransactions")
		return helper.NewResponse(fiber.StatusBadRequest).
			SetMessage(err.Error()).
			JSON(c)
	}
	rows, pagination, err := q.transactionService.FindTransactions(
		ctx,
		request.WithUserIDs(currentUser.ID),
	)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindTransactions")
		return helper.NewResponse(fiber.StatusBadRequest).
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

// @Summary		Check out (create an order)
// @Description	Creates an order from the cart's checked items (`items`: `cart_item_id`, `product_variant_id`, `quantity`,
// @Description	`buyer_note`), the `delivery_address_id`, a delivery window, a `payment_channel_id`, and optionally a voucher,
// @Description	a promotion code, points and wallet. Prices, stock, the voucher and the gift are checked again here; anything
// @Description	that changed answers 422 with the reason. The answer carries the payment to make (`payment`: virtual account
// @Description	number, QR string or a page to open) and `payment_due_date`; unpaid orders are cancelled after it. The
// @Description	unchecked cart items stay in the cart. Needs a confirmed mobile phone.
// @Tags			Orders
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			body	body		models.Transaction	true	"the request"
// @Success		201		{object}	helper.Response{data=models.Transaction}
// @Failure		401		{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
// @Failure		404		{object}	helper.Response	"the address, channel or a variant is gone"
// @Failure		422		{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
// @Router			/v1/buyer/transactions [post]
func (q *transactionController) V1BuyerCreate(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "TransactionController-V1BuyerCreate"
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	request, statusCode, err := sanitizers.ValidateTransaction(ctx, c)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrValidateTransaction")
		c.Response().SetStatusCode(statusCode)
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(err.Error()).
			JSON(c)
	}
	request.UserID = currentUser.ID
	response, notificationIDs, err := q.transactionService.CreateTransaction(ctx, currentUser, request)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCreateTransaction")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	q.transactionService.PublishNotifications(ctx, notificationIDs...)
	return helper.NewResponse(fiber.StatusCreated).
		SetMessage("transaction created successfully").
		SetData(response).
		JSON(c)
}

// V1BuyerSimulatePayment settles the buyer's unpaid order as if paid, for testing: only when the order's payment
// gateway is in test mode (Kasera: a kp_test_ key), never with real money. It answers 202 at once; the gateway's
// payment notification then marks the order paid, usually within seconds. 422: the order isn't waiting for its
// payment, or the gateway can't simulate (not in test mode).
//
//	@Summary		Simulate paying (testing only)
//	@Description	Pays an unpaid order as if the buyer did, only when the gateway is in test mode (Kasera: a kp_test_ key).
//	@Description	Answers **202** at once; the gateway's webhook marks the order paid within seconds. 422 when the order isn't
//	@Description	waiting for payment or the gateway is live.
//	@Tags			Orders
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id	path		string	true	"the record's id (uuid)"
//	@Success		202	{object}	helper.Response
//	@Failure		400	{object}	helper.Response	"the request can't be read: a missing or invalid field or parameter (message says which)"
//	@Failure		401	{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
//	@Failure		404	{object}	helper.Response	"not found"
//	@Failure		422	{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
//	@Router			/v1/buyer/transactions/{id}/simulate_payment [post]
func (q *transactionController) V1BuyerSimulatePayment(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "TransactionController-V1BuyerSimulatePayment"
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	transactionID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(models.ErrTransactionNotFound.Error()).
			JSON(c)
	}
	transaction, err := q.transactionService.FindTransaction(
		c,
		models.NewTransactionFilter().
			WithUserIDs(currentUser.ID).
			WithTransactionIDs(transactionID),
	)
	if errors.Is(err, models.ErrTransactionNotFound) {
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(models.ErrTransactionNotFound.Error()).
			JSON(c)
	}
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindTransaction")
		return helper.NewResponse(fiber.StatusBadRequest).
			SetMessage(err.Error()).
			JSON(c)
	}
	if err = q.transactionService.SimulatePayment(ctx, transaction); err != nil {
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	return helper.NewResponse(fiber.StatusAccepted).
		SetMessage("payment simulated: the order turns paid when the payment gateway's notification arrives").
		JSON(c)
}

// @Summary		Order detail
// @Description	One of the buyer's orders with its items, payment, delivery and history times.
// @Tags			Orders
// @Produce		json
// @Security		BearerAuth
// @Param			id	path		string	true	"the record's id (uuid)"
// @Success		200	{object}	helper.Response{data=models.Transaction}
// @Failure		400	{object}	helper.Response	"the request can't be read: a missing or invalid field or parameter (message says which)"
// @Failure		401	{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
// @Failure		404	{object}	helper.Response	"not found"
// @Router			/v1/buyer/transactions/{id} [get]
func (q *transactionController) V1BuyerShow(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "TransactionController-V1BuyerShow"
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	transactionID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrParse")
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(models.ErrTransactionNotFound.Error()).
			JSON(c)
	}
	response, err := q.transactionService.FindTransaction(
		c,
		models.NewTransactionFilter().
			WithUserIDs(currentUser.ID).
			WithTransactionIDs(transactionID),
	)
	if errors.Is(err, models.ErrTransactionNotFound) {
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(models.ErrTransactionNotFound.Error()).
			JSON(c)
	}
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindTransaction")
		return helper.NewResponse(fiber.StatusBadRequest).
			SetMessage(err.Error()).
			JSON(c)
	}
	return helper.NewResponse(fiber.StatusOK).
		SetData(response).
		JSON(c)
}

// @Summary		Cancel an order
// @Description	An unpaid order is cancelled at once. A paid one asks the seller to cancel (sub status cancellation_requested)
// @Description	with a required `reason`; the seller approves or refuses. Refunds go to the wallet and points back to the
// @Description	buyer.
// @Tags			Orders
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			id		path		string							true	"the record's id (uuid)"
// @Param			body	body		models.TransactionCancellation	true	"the request"
// @Success		200		{object}	helper.Response{data=models.Transaction}
// @Failure		400		{object}	helper.Response	"the request can't be read: a missing or invalid field or parameter (message says which)"
// @Failure		401		{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
// @Failure		404		{object}	helper.Response	"not found"
// @Failure		422		{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
// @Router			/v1/buyer/transactions/{id}/cancel [put]
func (q *transactionController) V1BuyerCancel(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "TransactionController-V1BuyerCancel"
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	transactionID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrParse")
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(models.ErrTransactionNotFound.Error()).
			JSON(c)
	}
	transaction, err := q.transactionService.FindTransaction(
		c,
		models.NewTransactionFilter().
			WithUserIDs(currentUser.ID).
			WithTransactionIDs(transactionID).
			WithTransactionStatuses(models.TransactionStatusPaid),
	)
	if errors.Is(err, models.ErrTransactionNotFound) {
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(err.Error()).
			JSON(c)
	}
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindTransaction")
		return helper.NewResponse(fiber.StatusBadRequest).
			SetMessage(err.Error()).
			JSON(c)
	}
	request, statusCode, err := sanitizers.ValidateTransactionCancellation(ctx, c)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrValidateTransactionCancellation")
		return helper.NewResponse(statusCode).
			SetMessage(err.Error()).
			JSON(c)
	}
	transaction.CancellationReason = &request.Reason
	response, err := q.transactionService.RequestCancellation(ctx, transaction)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrRequestCancellation")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	return helper.NewResponse(fiber.StatusOK).
		SetData(response).
		JSON(c)
}

// V1BuyerReceive confirms a shipped transaction arrived, once: plainly (sub status received) or with a complaint
// (sub status complained), which keeps it from being completed automatically.
//
//	@Summary		Confirm an order arrived
//	@Description	Confirms a shipped order arrived, once: plainly, or with a `complaint` text. A complaint keeps the order from
//	@Description	completing automatically; the seller calls the buyer, then completes or cancels it.
//	@Tags			Orders
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id		path		string						true	"the record's id (uuid)"
//	@Param			body	body		models.TransactionReceipt	true	"the request"
//	@Success		200		{object}	helper.Response{data=models.Transaction}
//	@Failure		400		{object}	helper.Response	"the request can't be read: a missing or invalid field or parameter (message says which)"
//	@Failure		401		{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
//	@Failure		404		{object}	helper.Response	"not found"
//	@Failure		422		{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
//	@Router			/v1/buyer/transactions/{id}/receive [put]
func (q *transactionController) V1BuyerReceive(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "TransactionController-V1BuyerReceive"
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	transactionID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrParse")
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(models.ErrTransactionNotFound.Error()).
			JSON(c)
	}
	transaction, err := q.transactionService.FindTransaction(
		ctx,
		models.NewTransactionFilter().
			WithUserIDs(currentUser.ID).
			WithTransactionIDs(transactionID).
			WithTransactionStatuses(models.TransactionStatusShipped).
			WithTransactionSubStatuses(models.TransactionStatusShipped),
	)
	if errors.Is(err, models.ErrTransactionNotFound) {
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(err.Error()).
			JSON(c)
	}
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindTransaction")
		return helper.NewResponse(fiber.StatusBadRequest).
			SetMessage(err.Error()).
			JSON(c)
	}
	request, statusCode, err := sanitizers.ValidateTransactionReceipt(ctx, c)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrValidateTransactionReceipt")
		return helper.NewResponse(statusCode).
			SetMessage(err.Error()).
			JSON(c)
	}
	now := time.Now()
	message := "transaction received successfully"
	transaction.SubStatus = models.TransactionSubStatusReceived
	if request.Complaint != "" {
		message = "complaint sent successfully"
		transaction.SubStatus = models.TransactionSubStatusComplained
		transaction.Complaint = &request.Complaint
	}
	transaction.ReceivedAt = new(models.NanoTime{Time: now})
	transaction.UpdatedAt = models.NanoTime{Time: now}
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
	response, err := q.transactionService.UpdateTransaction(ctx, tx, transaction)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrUpdateTransaction")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	event := models.TransactionEventReceived
	if response.SubStatus == models.TransactionSubStatusComplained {
		event = models.TransactionEventComplained
	}
	notificationIDs, err := q.transactionService.NotifyTransaction(ctx, tx, response, event, currentUser.ID)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrNotifyTransaction")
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
	q.transactionService.PublishNotifications(ctx, notificationIDs...)
	return helper.NewResponse(fiber.StatusOK).
		SetMessage(message).
		SetData(response).
		JSON(c)
}

// @Summary		List orders
// @Description	All orders, newest first. `status` and `created_at_start`/`created_at_end` narrow it; `q` matches any part of
// @Description	the reference number.
// @Tags			Seller: Orders
// @Produce		json
// @Security		BearerAuth
// @Param			created_at_end		query		string	false	"created at or before (RFC 3339)"
// @Param			created_at_start	query		string	false	"created at or after (RFC 3339)"
// @Param			limit				query		integer	false	"rows per page, 1–100 (default 10)"
// @Param			page				query		integer	false	"page number, from 1 (default 1)"
// @Param			q					query		string	false	"search keyword"
// @Param			sort_by				query		string	false	"field:direction, e.g. id:desc (repeatable)"
// @Param			status				query		string	false	"only this status"
// @Success		200					{object}	helper.Response{data=models.Pagination{rows=[]models.Transaction}}
// @Failure		401					{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
// @Failure		422					{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
// @Router			/v1/seller/transactions [get]
func (q *transactionController) V1SellerIndex(c fiber.Ctx) (err error) {
	ctxt := "TransactionController-V1SellerIndex"
	ctx := c.Context()
	request, err := sanitizers.FindTransactions(ctx, c)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindTransactions")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	rows, pagination, err := q.transactionService.FindTransactions(
		ctx,
		request,
	)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindTransactions")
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

// @Summary		Show an order
// @Description	One order with its items, buyer, payment and delivery.
// @Tags			Seller: Orders
// @Produce		json
// @Security		BearerAuth
// @Param			id	path		string	true	"the record's id (uuid)"
// @Success		200	{object}	helper.Response{data=models.Transaction}
// @Failure		401	{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
// @Failure		404	{object}	helper.Response	"not found"
// @Failure		422	{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
// @Router			/v1/seller/transactions/{id} [get]
func (q *transactionController) V1SellerShow(c fiber.Ctx) (err error) {
	ctxt := "TransactionController-V1SellerShow"
	ctx := c.Context()
	transactionID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrParse")
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(models.ErrTransactionNotFound.Error()).
			JSON(c)
	}
	response, err := q.transactionService.FindTransaction(
		ctx,
		models.NewTransactionFilter().
			WithTransactionIDs(transactionID),
	)
	if errors.Is(err, models.ErrTransactionNotFound) {
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(models.ErrTransactionNotFound.Error()).
			JSON(c)
	}
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindTransaction")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	return helper.NewResponse(fiber.StatusOK).
		SetData(response).
		JSON(c)
}

// @Summary		Cancel an order
// @Description	Cancels an order: approves the buyer's cancellation request, or cancels after a complaint. Money paid goes to
// @Description	the buyer's wallet and spent points come back.
// @Tags			Seller: Orders
// @Produce		json
// @Security		BearerAuth
// @Param			id	path		string	true	"the record's id (uuid)"
// @Success		200	{object}	helper.Response{data=models.Transaction}
// @Failure		401	{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
// @Failure		404	{object}	helper.Response	"not found"
// @Failure		422	{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
// @Router			/v1/seller/transactions/{id}/cancel [put]
func (q *transactionController) V1SellerCancel(c fiber.Ctx) (err error) {
	ctxt := "TransactionController-V1SellerCancel"
	ctx := c.Context()
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	transactionID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrParse")
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(models.ErrTransactionNotFound.Error()).
			JSON(c)
	}
	transaction, err := q.transactionService.FindTransaction(
		ctx,
		models.NewTransactionFilter().
			WithTransactionIDs(transactionID).
			WithTransactionSubStatuses(
				models.TransactionSubStatusCancellationRequested,
				models.TransactionSubStatusComplained,
			),
	)
	if errors.Is(err, models.ErrTransactionNotFound) {
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(err.Error()).
			JSON(c)
	}
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindTransaction")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	transaction.Status = models.TransactionStatusCancelled
	transaction.SubStatus = models.TransactionStatusCancelled
	transaction.CancelledBy = &currentUser.ID
	transaction.CancelledAt = new(models.NanoTime{Time: time.Now().In(time.Local)})
	response, err := q.transactionService.CancelTransaction(ctx, transaction)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCancelTransaction")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	return helper.NewResponse(fiber.StatusOK).
		SetMessage("transaction cancelled successfully").
		SetData(response).
		JSON(c)
}

// @Summary		Process an order
// @Description	Starts preparing a paid order (status processed). `items` can revise quantities (e.g. out of stock): the
// @Description	difference is refunded to the buyer's wallet (`revision_refund`). The buyer is notified.
// @Tags			Seller: Orders
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			id		path		string						true	"the record's id (uuid)"
// @Param			body	body		models.TransactionRevision	true	"the request"
// @Success		200		{object}	helper.Response{data=models.Transaction}
// @Failure		401		{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
// @Failure		404		{object}	helper.Response	"not found"
// @Failure		422		{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
// @Router			/v1/seller/transactions/{id}/process [put]
func (q *transactionController) V1SellerProcess(c fiber.Ctx) (err error) {
	ctxt := "TransactionController-V1SellerProcess"
	ctx := c.Context()
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	transactionID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrParse")
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(models.ErrTransactionNotFound.Error()).
			JSON(c)
	}
	transaction, err := q.transactionService.FindTransaction(
		ctx,
		models.NewTransactionFilter().
			WithTransactionIDs(transactionID).
			WithTransactionStatuses(models.TransactionStatusPaid),
	)
	if errors.Is(err, models.ErrTransactionNotFound) {
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(err.Error()).
			JSON(c)
	}
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindTransaction")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	request, statusCode, err := sanitizers.ValidateTransactionRevision(ctx, c)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrValidateTransactionRevision")
		return helper.NewResponse(statusCode).
			SetMessage(err.Error()).
			JSON(c)
	}
	n := len(transaction.Items)
	mapTransactionItemIDs := make(map[uuid.UUID]int, n)
	for i, transactionItem := range transaction.Items {
		mapTransactionItemIDs[transactionItem.ID] = i
	}
	for i, requestItem := range request.Items {
		j, ok := mapTransactionItemIDs[requestItem.ID]
		if !ok {
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(helper.Sprintf("items[%d].id: not found", i)).
				JSON(c)
		}
		transactionItem := transaction.Items[j]
		if requestItem.Quantity > transactionItem.Quantity {
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(helper.Sprintf("items[%d].quantity: cannot exceed %d", i, transactionItem.Quantity)).
				JSON(c)
		} else if requestItem.Quantity < transactionItem.Quantity && requestItem.RevisionNote == "" {
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(helper.Sprintf("items[%d].revision_note: is required", i)).
				JSON(c)
		}
		// the ordered quantity stays; Revise and the repository work from the revised one
		transactionItem.RevisedQuantity = requestItem.Quantity
		transactionItem.OutOfStock = transactionItem.RevisedQuantity == 0
		transactionItem.RevisionNote = requestItem.RevisionNote
		transaction.Items[j] = transactionItem
	}
	transaction.Revise()
	now := time.Now()
	transaction.Status = models.TransactionStatusProcessed
	transaction.SubStatus = models.TransactionStatusProcessed
	transaction.ProcessedBy = &currentUser.ID
	transaction.ProcessedAt = new(models.NanoTime{Time: now})
	transaction.UpdatedAt = models.NanoTime{Time: now}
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
	response, err := q.transactionService.UpdateTransaction(ctx, tx, transaction)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrUpdateTransaction")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	notificationIDs, err := q.transactionService.NotifyTransaction(ctx, tx, response, models.TransactionEventProcessed, currentUser.ID)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrNotifyTransaction")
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
	q.transactionService.PublishNotifications(ctx, notificationIDs...)
	return helper.NewResponse(fiber.StatusOK).
		SetMessage("transaction processed successfully").
		SetData(response).
		JSON(c)
}

// @Summary		Ship an order
// @Description	Marks a processed order shipped, with the actual delivery cost. The buyer is notified and can confirm it
// @Description	arrived.
// @Tags			Seller: Orders
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			id		path		string						true	"the record's id (uuid)"
// @Param			body	body		models.TransactionShipment	true	"the request"
// @Success		200		{object}	helper.Response{data=models.Transaction}
// @Failure		401		{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
// @Failure		404		{object}	helper.Response	"not found"
// @Failure		422		{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
// @Router			/v1/seller/transactions/{id}/ship [put]
func (q *transactionController) V1SellerShip(c fiber.Ctx) (err error) {
	ctxt := "TransactionController-V1SellerShip"
	ctx := c.Context()
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	transactionID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrParse")
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(models.ErrTransactionNotFound.Error()).
			JSON(c)
	}
	transaction, err := q.transactionService.FindTransaction(
		ctx,
		models.NewTransactionFilter().
			WithTransactionIDs(transactionID).
			WithTransactionStatuses(models.TransactionStatusProcessed),
	)
	if errors.Is(err, models.ErrTransactionNotFound) {
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(err.Error()).
			JSON(c)
	}
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindTransaction")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	request, statusCode, err := sanitizers.ValidateTransactionShipment(ctx, c)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrValidateTransactionShipment")
		return helper.NewResponse(statusCode).
			SetMessage(err.Error()).
			JSON(c)
	}
	now := time.Now()
	transaction.Status = models.TransactionStatusShipped
	transaction.SubStatus = models.TransactionStatusShipped
	transaction.ShippedBy = &currentUser.ID
	transaction.ShippedAt = new(models.NanoTime{Time: now})
	transaction.DeliveryActualCost = request.DeliveryActualCost
	transaction.UpdatedAt = models.NanoTime{Time: now}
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
	response, err := q.transactionService.UpdateTransaction(ctx, tx, transaction)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrUpdateTransaction")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	notificationIDs, err := q.transactionService.NotifyTransaction(ctx, tx, response, models.TransactionEventShipped, currentUser.ID)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrNotifyTransaction")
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
	q.transactionService.PublishNotifications(ctx, notificationIDs...)
	return helper.NewResponse(fiber.StatusOK).
		SetMessage("transaction shipped successfully").
		SetData(response).
		JSON(c)
}

// @Summary		Complete an order
// @Description	Completes a received (or complained) order: points are given and the order is final. Orders received without a
// @Description	complaint also complete on their own after a few days.
// @Tags			Seller: Orders
// @Produce		json
// @Security		BearerAuth
// @Param			id	path		string	true	"the record's id (uuid)"
// @Success		200	{object}	helper.Response{data=models.Transaction}
// @Failure		401	{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
// @Failure		404	{object}	helper.Response	"not found"
// @Failure		422	{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
// @Router			/v1/seller/transactions/{id}/complete [put]
func (q *transactionController) V1SellerComplete(c fiber.Ctx) (err error) {
	ctxt := "TransactionController-V1SellerComplete"
	ctx := c.Context()
	transactionID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrParse")
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(models.ErrTransactionNotFound.Error()).
			JSON(c)
	}
	transaction, err := q.transactionService.FindTransaction(
		ctx,
		models.NewTransactionFilter().
			WithTransactionIDs(transactionID).
			WithTransactionStatuses(models.TransactionStatusShipped),
	)
	if errors.Is(err, models.ErrTransactionNotFound) {
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(err.Error()).
			JSON(c)
	}
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindTransaction")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	response, err := q.transactionService.CompleteTransaction(ctx, transaction)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCompleteTransaction")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	return helper.NewResponse(fiber.StatusOK).
		SetMessage("transaction completed successfully").
		SetData(response).
		JSON(c)
}

// V1BuyerInvoice answers the invoice page (HTML) of one of the buyer's orders.
//
//	@Summary		Order invoice
//	@Description	The invoice of one of the buyer's orders as an HTML page.
//	@Tags			Orders
//	@Produce		html
//	@Security		BearerAuth
//	@Param			id	path		string			true	"the record's id (uuid)"
//	@Success		200	{string}	string			"an HTML page"
//	@Failure		401	{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
//	@Router			/v1/buyer/transactions/{id}/invoice [get]
func (q *transactionController) V1BuyerInvoice(c fiber.Ctx) error {
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	return q.invoice(c, "TransactionController-V1BuyerInvoice", &currentUser.ID)
}

// V1SellerInvoice answers the invoice page (HTML) of any order.
//
//	@Summary		Order invoice
//	@Description	Any order's invoice as an HTML page.
//	@Tags			Seller: Orders
//	@Produce		html
//	@Security		BearerAuth
//	@Param			id	path		string			true	"the record's id (uuid)"
//	@Success		200	{string}	string			"an HTML page"
//	@Failure		401	{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
//	@Router			/v1/seller/transactions/{id}/invoice [get]
func (q *transactionController) V1SellerInvoice(c fiber.Ctx) error {
	return q.invoice(c, "TransactionController-V1SellerInvoice", nil)
}

// invoice answers the invoice page of the path's transaction, one of buyerID's when given.
func (q *transactionController) invoice(c fiber.Ctx, ctxt string, buyerID *uuid.UUID) error {
	ctx := c.Context()
	transactionID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(models.ErrTransactionNotFound.Error()).
			JSON(c)
	}
	filter := models.NewTransactionFilter().WithTransactionIDs(transactionID)
	if buyerID != nil {
		filter.WithUserIDs(*buyerID)
	}
	transaction, err := q.transactionService.FindTransaction(ctx, filter)
	if errors.Is(err, models.ErrTransactionNotFound) {
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(err.Error()).
			JSON(c)
	}
	if err != nil {
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	if err = sendInvoice(c, transaction); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrSendInvoice")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	return nil
}

// An order's invoice as an HTML page (legacy Transaksi::invoice, a PDF): the buyer and the seller app open it, and
// print or save it as PDF from there.

//go:embed templates/invoice.html
var invoiceHTML string

var invoiceTemplate = template.Must(template.New("invoice").Parse(invoiceHTML))

var invoiceMonths = [...]string{
	"Januari", "Februari", "Maret", "April", "Mei", "Juni",
	"Juli", "Agustus", "September", "Oktober", "November", "Desember",
}

var invoiceDays = [...]string{"Minggu", "Senin", "Selasa", "Rabu", "Kamis", "Jumat", "Sabtu"}

type invoiceItem struct {
	Name, StockUnit, BuyerNote, RevisionNote string
	Promo, OutOfStock, Revised               bool
	Quantity, RevisedQuantity                int64
	UnitPrice, Subtotal, RevisedSubtotal     string
}

type invoiceLine struct {
	Label, Note, Amount string
	Grand               bool
}

type invoice struct {
	ReferenceNumber, CreatedAt, Status, StatusClass                       string
	RecipientName, RecipientMobilePhone, DeliveryDatetime                 string
	DeliveryStreetAddress, DeliveryStreetAddressNote, DeliveryInstruction string
	PaymentMethod, PaymentStatus, PaymentStatusClass, PaidAt              string
	BuyerNote, CancellationReason, Complaint                              string
	Items                                                                 []invoiceItem
	Totals, Revision, Refunds                                             []invoiceLine
}

// rupiah formats an amount as "Rp12.500" ("−Rp12.500" when negative).
func rupiah(amount int64) string {
	sign := ""
	if amount < 0 {
		sign, amount = "−", -amount
	}
	digits := strconv.FormatInt(amount, 10)
	var sb strings.Builder
	for i, d := range digits {
		if i > 0 && (len(digits)-i)%3 == 0 {
			sb.WriteByte('.')
		}
		sb.WriteRune(d)
	}
	return sign + "Rp" + sb.String()
}

// invoiceTime formats a time in Indonesian, e.g. "Kamis, 10 Desember 2026 18:53"; empty for the zero time.
func invoiceTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	t = t.Local()
	return invoiceDays[t.Weekday()] + ", " + strconv.Itoa(t.Day()) + " " + invoiceMonths[t.Month()-1] + " " +
		strconv.Itoa(t.Year()) + " " + t.Format("15:04")
}

func invoiceStatus(transaction *models.Transaction) (string, string) {
	switch transaction.SubStatus {
	case models.TransactionSubStatusCancellationRequested:
		return "Minta dibatalkan", ""
	case models.TransactionSubStatusReceived:
		return "Diterima", "ok"
	case models.TransactionSubStatusComplained:
		return "Dikomplain", "bad"
	}
	switch transaction.Status {
	case models.TransactionStatusPending:
		return "Menunggu pembayaran", ""
	case models.TransactionStatusPaid:
		return "Dibayar", "ok"
	case models.TransactionStatusProcessed:
		return "Diproses", "ok"
	case models.TransactionStatusShipped:
		return "Dikirim", "ok"
	case models.TransactionStatusCompleted:
		return "Selesai", "ok"
	case models.TransactionStatusCancelled:
		return "Dibatalkan", "bad"
	}
	return transaction.Status.String(), ""
}

func newInvoice(transaction *models.Transaction) *invoice {
	response := &invoice{
		ReferenceNumber:           transaction.ReferenceNumber,
		CreatedAt:                 invoiceTime(transaction.CreatedAt.Time),
		RecipientName:             transaction.RecipientName,
		RecipientMobilePhone:      transaction.RecipientMobilePhone,
		DeliveryDatetime:          invoiceTime(transaction.DeliveryDatetime.Time),
		DeliveryStreetAddress:     transaction.DeliveryStreetAddress,
		DeliveryStreetAddressNote: transaction.DeliveryStreetAddressNote,
		DeliveryInstruction:       transaction.DeliveryInstruction,
		BuyerNote:                 transaction.BuyerNote,
	}
	response.Status, response.StatusClass = invoiceStatus(transaction)
	if transaction.CancellationReason != nil {
		response.CancellationReason = *transaction.CancellationReason
	}
	if transaction.Complaint != nil {
		response.Complaint = *transaction.Complaint
	}
	switch {
	case transaction.PaymentChannelName != nil && *transaction.PaymentChannelName != "":
		response.PaymentMethod = *transaction.PaymentChannelName
	case transaction.PaymentAmount == 0:
		response.PaymentMethod = "Dompet / poin"
	default:
		response.PaymentMethod = "-"
	}
	switch {
	case transaction.PaidAt != nil:
		response.PaymentStatus, response.PaymentStatusClass = "LUNAS", "ok"
		response.PaidAt = invoiceTime(transaction.PaidAt.Time)
	case transaction.Status == models.TransactionStatusCancelled:
		response.PaymentStatus, response.PaymentStatusClass = "BATAL", "bad"
	default:
		response.PaymentStatus = "BELUM DIBAYAR"
	}
	// processed orders were checked: quantities may have changed and items run out
	checked := transaction.ProcessedAt != nil
	for _, item := range transaction.Items {
		quantity := item.Quantity
		if checked {
			quantity = item.RevisedQuantity
		}
		response.Items = append(response.Items, invoiceItem{
			Name:            item.ProductName,
			StockUnit:       item.StockUnit,
			BuyerNote:       item.BuyerNote,
			RevisionNote:    item.RevisionNote,
			Promo:           item.PromotionItemID != nil,
			OutOfStock:      item.OutOfStock,
			Revised:         checked && (item.RevisedQuantity != item.Quantity || item.RevisedSubtotal != item.Subtotal),
			Quantity:        item.Quantity,
			RevisedQuantity: item.RevisedQuantity,
			UnitPrice:       rupiah(item.UnitPrice(max(1, quantity))),
			Subtotal:        rupiah(item.Subtotal),
			RevisedSubtotal: rupiah(item.RevisedSubtotal),
		})
	}
	// the amounts as ordered, in the order CalculateDiscount takes them: they add up to payment_amount
	response.Totals = append(response.Totals,
		invoiceLine{Label: "Total belanja", Amount: rupiah(transaction.ShoppingCost)},
		invoiceLine{Label: "Ongkos kirim", Amount: rupiah(transaction.DeliveryEstimatedCost)},
	)
	discounts := transaction.PromotionDiscount
	if transaction.PromotionDiscount > 0 {
		line := invoiceLine{Label: "Potongan kode promo", Amount: rupiah(-transaction.PromotionDiscount)}
		if transaction.PromotionCode != nil {
			line.Note = *transaction.PromotionCode
		}
		response.Totals = append(response.Totals, line)
	}
	if transaction.PointsDiscounted && transaction.PointsDiscount > 0 {
		discounts += transaction.PointsDiscount
		response.Totals = append(response.Totals, invoiceLine{Label: "Pemakaian poin", Amount: rupiah(-transaction.PointsDiscount)})
	} else if transaction.VoucherID != nil && transaction.VoucherType != nil && transaction.VoucherDiscount > 0 {
		label, used := "Potongan voucher ongkir", min(transaction.VoucherDiscount, transaction.DeliveryEstimatedCost)
		if *transaction.VoucherType == models.VoucherTypeShoppingCost {
			// at most the subtotal of the items the voucher applies to, as CalculateDiscount takes it
			label, used = "Potongan voucher belanja", min(transaction.VoucherDiscount, max(0, transaction.ShoppingCost-transaction.PromotionDiscount), transaction.VoucherEligibleShoppingCost(false))
		}
		discounts += used
		response.Totals = append(response.Totals, invoiceLine{Label: label, Amount: rupiah(-used)})
	}
	// what the dompet paid when ordering: the rest of the costs after the discounts above
	if wallet := transaction.ShoppingCost + transaction.DeliveryEstimatedCost - discounts - transaction.PaymentAmount; transaction.WalletDiscounted && wallet > 0 {
		response.Totals = append(response.Totals, invoiceLine{Label: "Dibayar dengan dompet", Amount: rupiah(-wallet)})
	}
	response.Totals = append(response.Totals, invoiceLine{Label: "Total pembayaran", Amount: rupiah(transaction.PaymentAmount), Grand: true})
	if checked && (transaction.RevisedShoppingCost != transaction.ShoppingCost || transaction.RevisionRefund != 0) {
		response.Revision = []invoiceLine{
			{Label: "Total belanja", Amount: rupiah(transaction.RevisedShoppingCost)},
			{Label: "Total pembayaran", Amount: rupiah(transaction.RevisedPaymentAmount)},
		}
		if transaction.RevisionRefund > 0 {
			note := "Masuk ke dompet saat pesanan selesai"
			if transaction.CompletedAt != nil {
				note = "Sudah masuk ke dompet"
			}
			response.Revision = append(response.Revision, invoiceLine{Label: "Dikembalikan", Note: note, Amount: rupiah(transaction.RevisionRefund), Grand: true})
		}
	}
	if transaction.Status == models.TransactionStatusCancelled {
		if transaction.CancellationRefund > 0 {
			response.Refunds = append(response.Refunds, invoiceLine{Label: "Ke dompet", Amount: rupiah(transaction.CancellationRefund)})
		}
		if transaction.PointsRefund > 0 {
			response.Refunds = append(response.Refunds, invoiceLine{Label: "Poin", Amount: strconv.FormatInt(transaction.PointsRefund, 10) + " poin"})
		}
	}
	return response
}

// sendInvoice answers the invoice page of a transaction (with its items).
func sendInvoice(c fiber.Ctx, transaction *models.Transaction) error {
	var page bytes.Buffer
	if err := invoiceTemplate.Execute(&page, newInvoice(transaction)); err != nil {
		return err
	}
	c.Set(fiber.HeaderContentType, fiber.MIMETextHTMLCharsetUTF8)
	c.Set(fiber.HeaderCacheControl, "no-store")
	return c.Status(fiber.StatusOK).Send(page.Bytes())
}
