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
