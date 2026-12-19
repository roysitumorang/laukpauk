package controllers

import (
	"log/slog"

	"github.com/gofiber/fiber/v3"
	"github.com/roysitumorang/laukpauk/helper"
	"github.com/roysitumorang/laukpauk/middlewares"
	"github.com/roysitumorang/laukpauk/models"
	"github.com/roysitumorang/laukpauk/services"
)

// statisticController answers the seller dashboard (models.Dashboard)
type statisticController struct {
	statisticService    services.StatisticService
	jsonWebTokenService services.JsonWebTokenService
	userService         services.UserService
}

func NewStatisticController(
	statisticService services.StatisticService,
	jsonWebTokenService services.JsonWebTokenService,
	userService services.UserService,
) *statisticController {
	return &statisticController{
		statisticService:    statisticService,
		jsonWebTokenService: jsonWebTokenService,
		userService:         userService,
	}
}

func (q *statisticController) Mount(r fiber.Router) {
	sellerKeyAuth := middlewares.KeyAuthMiddleware(models.RoleSeller, q.userService, q.jsonWebTokenService)
	r.Group("/v1/seller/dashboard", sellerKeyAuth).
		Get("", q.V1SellerDashboard)
}

// V1SellerDashboard answers the store's buyers, orders and profit of a period: period_start and period_end (RFC 3339,
// required; only their days count, in the store's time zone, both included) and interval (day or month; empty: by
// day up to 62 days). The numbers are recomputed every few minutes, so the latest orders show a little later
// (updated_at says when).
//
//	@Summary		The shop's numbers
//	@Description	Buyers, orders, sales and profit for `period_start`–`period_end` (days in the shop's time zone, both
//	@Description	included), by `interval`. Recomputed every few minutes, so the newest orders show a little later.
//	@Tags			Seller: Dashboard
//	@Produce		json
//	@Security		BearerAuth
//	@Param			interval		query		string	false	"day or month (default: by day up to 62 days, else by month)"
//	@Param			period_end		query		string	true	"last day, RFC 3339; required"
//	@Param			period_start	query		string	true	"first day, RFC 3339 (e.g. 2026-12-01T00:00:00+07:00); required"
//	@Success		200				{object}	helper.Response{data=models.Dashboard}
//	@Failure		400				{object}	helper.Response	"the request can't be read: a missing or invalid field or parameter (message says which)"
//	@Failure		401				{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
//	@Failure		422				{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
//	@Router			/v1/seller/dashboard [get]
func (q *statisticController) V1SellerDashboard(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "StatisticController-V1SellerDashboard"
	period, err := models.ParseStatisticPeriod(c.Query("period_start"), c.Query("period_end"), c.Query("interval"))
	if err != nil {
		return helper.NewResponse(fiber.StatusBadRequest).
			SetMessage(err.Error()).
			JSON(c)
	}
	response, err := q.statisticService.FindDashboard(ctx, period)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindDashboard")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	return helper.NewResponse(fiber.StatusOK).
		SetData(response).
		JSON(c)
}
