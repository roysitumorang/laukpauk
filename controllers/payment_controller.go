package controllers

import (
	"errors"
	"log/slog"

	"github.com/gofiber/fiber/v3"
	"github.com/roysitumorang/laukpauk/externals"
	"github.com/roysitumorang/laukpauk/helper"
	"github.com/roysitumorang/laukpauk/models"
	"github.com/roysitumorang/laukpauk/services"
)

// paymentController receives the payment gateways' webhooks: POST /v1/payments/{xendit|kasera|doku}, each
// authenticated the gateway's way. Every gateway's endpoint stays mounted, so orders created before a switch of
// PAYMENT_GATEWAY still get paid.
type paymentController struct {
	transactionService services.TransactionService
}

func NewPaymentController(transactionService services.TransactionService) *paymentController {
	return &paymentController{transactionService: transactionService}
}

func (q *paymentController) Mount(r fiber.Router) {
	r.Post("/v1/:gateway", q.V1Notification)
}

// V1Notification answers 200 once the notification is applied (or changes nothing), so the gateway stops sending
// it; 401 when it is not authenticated, 400 when it can't be read, 404 for an unknown order, 422 when it doesn't
// match the order (another gateway or payment request, another amount). Other errors answer 500, so the gateway
// sends it again later.
func (q *paymentController) V1Notification(c fiber.Ctx) error {
	ctx := c.Context()
	ctxt := "PaymentController-V1Notification"
	gateway, ok := models.MapPaymentGateways[c.Params("gateway")]
	if !ok {
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage("payment gateway: not found").
			JSON(c)
	}
	err := q.transactionService.ReceivePayment(ctx, gateway, func(key string) string { return c.Get(key) }, c.Body())
	switch {
	case err == nil:
		return helper.NewResponse(fiber.StatusOK).
			JSON(c)
	case errors.Is(err, externals.ErrPaymentNotificationUnauthenticated):
		helper.Log(ctx, slog.LevelWarn, err.Error(), ctxt, "ErrUnauthenticated")
		return helper.NewResponse(fiber.StatusUnauthorized).
			SetMessage(err.Error()).
			JSON(c)
	case errors.Is(err, externals.ErrPaymentNotificationInvalid):
		return helper.NewResponse(fiber.StatusBadRequest).
			SetMessage(err.Error()).
			JSON(c)
	case errors.Is(err, models.ErrTransactionNotFound):
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(err.Error()).
			JSON(c)
	case errors.Is(err, services.ErrPaymentMismatch):
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	default:
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrReceivePayment")
		return helper.NewResponse(fiber.StatusInternalServerError).
			SetMessage(err.Error()).
			JSON(c)
	}
}
