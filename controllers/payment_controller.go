package controllers

import (
	"errors"
	"log/slog"
	"strings"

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
	r.Post("/v1/:gateway/token", q.V1Token)
}

// webhookRequest is the gateway's request as received: the path as the gateway called it (before the rewrite), which
// DOKU signs.
func webhookRequest(c fiber.Ctx) externals.PaymentWebhookRequest {
	path := c.OriginalURL()
	if i := strings.IndexByte(path, '?'); i >= 0 {
		path = path[:i]
	}
	return externals.PaymentWebhookRequest{
		Method: c.Method(),
		Path:   path,
		Header: func(key string) string { return c.Get(key) },
		Body:   c.Body(),
	}
}

// V1Token answers a gateway's request for an access token, in the gateway's own format (DOKU SNAP: POST
// /v1/payments/doku/token, set as the token URL in DOKU's dashboard).
//
//	@Summary		Payment gateway access token
//	@Description	DOKU SNAP asks for an access token here before notifying (set as the token URL in DOKU's dashboard); answered
//	@Description	in DOKU's own format.
//	@Tags			Webhooks
//	@Accept			json
//	@Produce		json
//	@Param			gateway	path		string	true	"doku"
//	@Param			body	body		object	true	"the sender's own format"
//	@Success		200		{object}	object
//	@Failure		404		{object}	helper.Response	"not found"
//	@Failure		422		{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
//	@Router			/v1/payments/{gateway}/token [post]
func (q *paymentController) V1Token(c fiber.Ctx) error {
	gateway, ok := models.MapPaymentGateways[c.Params("gateway")]
	if !ok {
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage("payment gateway: not found").
			JSON(c)
	}
	status, body := q.transactionService.IssuePaymentToken(c.Context(), gateway, webhookRequest(c))
	return c.Status(status).JSON(body)
}

// V1Notification answers 200 once the notification is applied (or changes nothing), so the gateway stops sending
// it; 401 when it is not authenticated, 400 when it can't be read, 404 for an unknown order, 422 when it doesn't
// match the order (another gateway or payment request, another amount). Other errors answer 500, so the gateway
// sends it again later.
//
//	@Summary		Payment notification
//	@Description	Called by the payment gateway (`gateway`: xendit, kasera or doku) when a payment is paid, failed or expired;
//	@Description	each is authenticated its own way (Xendit's callback token, Kasera's signature header, DOKU's SNAP signature).
//	@Description	200 once applied (or already applied), so the gateway stops retrying; 401 unauthenticated; 400 unreadable; 404
//	@Description	unknown order; 422 when it doesn't match the order. Other errors answer 500 so the gateway tries again.
//	@Tags			Webhooks
//	@Accept			json
//	@Produce		json
//	@Param			gateway	path		string	true	"xendit, kasera or doku"
//	@Param			body	body		object	true	"the sender's own format"
//	@Success		200		{object}	helper.Response
//	@Failure		400		{object}	helper.Response	"the request can't be read: a missing or invalid field or parameter (message says which)"
//	@Failure		401		{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
//	@Failure		404		{object}	helper.Response	"not found"
//	@Failure		422		{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
//	@Router			/v1/payments/{gateway} [post]
func (q *paymentController) V1Notification(c fiber.Ctx) error {
	ctx := c.Context()
	ctxt := "PaymentController-V1Notification"
	gateway, ok := models.MapPaymentGateways[c.Params("gateway")]
	if !ok {
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage("payment gateway: not found").
			JSON(c)
	}
	err := q.transactionService.ReceivePayment(ctx, gateway, webhookRequest(c))
	switch {
	case err == nil:
		return helper.NewResponse(fiber.StatusOK).
			JSON(c)
	case errors.Is(err, externals.ErrPaymentNotificationUnauthenticated):
		helper.Log(ctx, slog.LevelWarn, err.Error(), ctxt, "ErrUnauthenticated")
		return helper.NewResponse(fiber.StatusUnauthorized).
			SetMessage(helper.ErrorMessage(err)).
			JSON(c)
	case errors.Is(err, externals.ErrPaymentNotificationInvalid):
		return helper.NewResponse(fiber.StatusBadRequest).
			SetMessage(helper.ErrorMessage(err)).
			JSON(c)
	case errors.Is(err, models.ErrTransactionNotFound):
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(helper.ErrorMessage(err)).
			JSON(c)
	case errors.Is(err, services.ErrPaymentMismatch):
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(helper.ErrorMessage(err)).
			JSON(c)
	default:
		helper.LogError(ctx, err, ctxt, "ErrReceivePayment")
		return helper.NewResponse(fiber.StatusInternalServerError).
			SetMessage(helper.ErrorMessage(err)).
			JSON(c)
	}
}
