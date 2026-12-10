package controllers

import (
	"context"
	"errors"
	"log/slog"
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

type transactionController struct {
	transactionService  services.TransactionService
	jsonWebTokenService services.JsonWebTokenService
	kafkaClient         *externals.KafkaClient
	userService         services.UserService
}

func NewTransactionController(
	transactionService services.TransactionService,
	jsonWebTokenService services.JsonWebTokenService,
	kafkaClient *externals.KafkaClient,
	userService services.UserService,
) *transactionController {
	return &transactionController{
		transactionService:  transactionService,
		jsonWebTokenService: jsonWebTokenService,
		kafkaClient:         kafkaClient,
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
		Post("/pay", q.V1Pay).
		Put("/:id/cancel", buyerKeyAuth, q.V1BuyerCancel).
		Put("/:id/receive", buyerKeyAuth, q.V1BuyerReceive)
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

func (q *transactionController) V1Pay(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "TransactionController-V1Pay"
	request, statusCode, err := sanitizers.ValidateTransactionPayment(ctx, c)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrValidateTransactionPayment")
		return helper.NewResponse(statusCode).
			SetMessage(err.Error()).
			JSON(c)
	}
	transactionID, err := uuid.Parse(request.PaymentCapture.Value.Data.ReferenceID)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrParse")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	transaction, err := q.transactionService.FindTransaction(
		ctx,
		models.NewTransactionFilter().
			WithTransactionIDs(transactionID).
			WithTransactionStatuses(models.TransactionStatusPending),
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
	if transaction.PaymentStatus = &request.PaymentCapture.Value.Data.Status; *transaction.PaymentStatus == "SUCCEEDED" {
		transaction.Status = models.TransactionStatusPaid
		transaction.SubStatus = models.TransactionStatusPaid
		transaction.PaidAt = &request.PaymentCapture.Value.Data.Created
	} else {
		transaction.PaymentFailureCode = &request.PaymentFailure.Value.Data.FailureCode
	}
	transaction.PaymentCapturedAt = &request.PaymentCapture.Value.Data.Created
	transaction.PaymentID = &request.PaymentCapture.Value.Data.PaymentID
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
	// the sellers hear of an order once it is paid
	var notificationIDs []uuid.UUID
	if response.Status == models.TransactionStatusPaid {
		if notificationIDs, err = q.transactionService.NotifyTransaction(ctx, tx, response, models.TransactionEventPaid, response.UserID); err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrNotifyTransaction")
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
	q.transactionService.PublishNotifications(ctx, notificationIDs...)
	return helper.NewResponse(fiber.StatusNoContent).
		SendStatus(c)
}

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
func (q *transactionController) V1BuyerInvoice(c fiber.Ctx) error {
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	return q.invoice(c, "TransactionController-V1BuyerInvoice", &currentUser.ID)
}

// V1SellerInvoice answers the invoice page (HTML) of any order.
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
