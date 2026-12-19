package controllers

import (
	"log/slog"

	"github.com/gofiber/fiber/v3"
	"github.com/roysitumorang/laukpauk/helper"
	"github.com/roysitumorang/laukpauk/middlewares"
	"github.com/roysitumorang/laukpauk/models"
	"github.com/roysitumorang/laukpauk/sanitizers"
	"github.com/roysitumorang/laukpauk/services"
)

type walletController struct {
	walletService       services.WalletService
	userService         services.UserService
	jsonWebTokenService services.JsonWebTokenService
}

func NewWalletController(
	walletService services.WalletService,
	userService services.UserService,
	jsonWebTokenService services.JsonWebTokenService,
) *walletController {
	return &walletController{
		walletService:       walletService,
		userService:         userService,
		jsonWebTokenService: jsonWebTokenService,
	}
}

func (q *walletController) Mount(r fiber.Router) {
	buyerKeyAuth := middlewares.KeyAuthMiddleware(models.RoleBuyer, q.userService, q.jsonWebTokenService)
	r.Group("/v1/buyer", buyerKeyAuth).
		Get("", q.V1BuyerIndex)
}

// V1BuyerIndex lists the signed-in buyer's wallet history, newest first; wallet_transfer_type filters it
// (0 payment, 1 cancellation refund, 2 revision refund, 3 payout, 4 payout rejected).
//
//	@Summary		Wallet history
//	@Description	The buyer's wallet movements, newest first: `wallet_transfer_type` 0 payment, 1 cancellation refund, 2
//	@Description	revision refund, 3 payout, 4 payout rejected. The balance is the profile's `wallet`.
//	@Tags			Wallet
//	@Produce		json
//	@Security		BearerAuth
//	@Param			before_id	query		string	false	"cursor: the id of the last row already shown; use data.links.next rather than building it"
//	@Param			limit		query		integer	false	"rows per page, 1–100 (default 10)"
//	@Success		200			{object}	helper.Response{data=models.CursorPage{rows=[]models.Wallet}}
//	@Failure		400			{object}	helper.Response	"the request can't be read: a missing or invalid field or parameter (message says which)"
//	@Failure		401			{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
//	@Failure		422			{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
//	@Router			/v1/buyer/wallets [get]
func (q *walletController) V1BuyerIndex(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "WalletController-V1BuyerIndex"
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	request, err := sanitizers.FindWallets(ctx, c)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindWalletsBeforeID")
		return helper.NewResponse(fiber.StatusBadRequest).
			SetMessage(err.Error()).
			JSON(c)
	}
	page, err := q.walletService.FindWalletsBeforeID(
		ctx,
		request.WithUserIDs(currentUser.ID),
	)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindWalletsBeforeID")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	return helper.NewResponse(fiber.StatusOK).
		SetData(page).
		JSON(c)
}
