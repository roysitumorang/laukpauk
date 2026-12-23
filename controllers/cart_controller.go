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

type (
	cartController struct {
		userService           services.UserService
		productVariantService services.ProductVariantService
		cartService           services.CartService
		jsonWebTokenService   services.JsonWebTokenService
	}
)

func NewCartController(
	userService services.UserService,
	productVariantService services.ProductVariantService,
	cartService services.CartService,
	jsonWebTokenService services.JsonWebTokenService,
) *cartController {
	return &cartController{
		userService:           userService,
		productVariantService: productVariantService,
		cartService:           cartService,
		jsonWebTokenService:   jsonWebTokenService,
	}
}

func (q *cartController) Mount(r fiber.Router) {
	buyerKeyAuth := middlewares.KeyAuthMiddleware(models.RoleBuyer, q.userService, q.jsonWebTokenService)
	r.Group("/v1/buyer", buyerKeyAuth).
		Get("", q.V1BuyerIndex).
		Post("", q.V1BuyerSave)
}

// @Summary		The cart
// @Description	The buyer's cart with each line's variant, quantity, price and note, the total, and the gift the total reached
// @Description	(if gifts are on). An empty cart answers no items.
// @Tags			Cart
// @Produce		json
// @Security		BearerAuth
// @Success		200	{object}	helper.Response{data=models.Cart}
// @Failure		400	{object}	helper.Response	"the request can't be read: a missing or invalid field or parameter (message says which)"
// @Failure		401	{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
// @Router			/v1/buyer/cart [get]
func (q *cartController) V1BuyerIndex(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "CartController-V1BuyerIndex"
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	response, err := q.cartService.FindCart(
		ctx,
		models.NewCartFilter().
			WithUserIDs(currentUser.ID),
	)
	if err != nil && !errors.Is(err, models.ErrCartNotFound) {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindCart")
		return helper.NewResponse(fiber.StatusBadRequest).
			SetMessage(err.Error()).
			JSON(c)
	}
	if errors.Is(err, models.ErrCartNotFound) {
		response = &models.Cart{
			UserID: &currentUser.ID,
		}
		return helper.NewResponse(fiber.StatusOK).
			SetData(response).
			JSON(c)
	}
	return helper.NewResponse(fiber.StatusOK).
		SetData(response).
		JSON(c)
}

// @Summary		Save the cart
// @Description	Replaces the cart with `items` (`product_variant_id`, `quantity`, `note`); a quantity of 0 removes a line.
// @Description	Answers the saved cart, priced now. Checkout later orders the lines the buyer kept checked; the rest stay in
// @Description	the cart.
// @Tags			Cart
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			body	body		models.Cart	true	"the request"
// @Success		200		{object}	helper.Response{data=models.Cart}
// @Failure		400		{object}	helper.Response	"the request can't be read: a missing or invalid field or parameter (message says which)"
// @Failure		401		{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
// @Failure		422		{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
// @Router			/v1/buyer/cart [post]
func (q *cartController) V1BuyerSave(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "CartController-V1BuyerSave"
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	request, statusCode, err := sanitizers.ValidateCart(ctx, c)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrValidateCart")
		return helper.NewResponse(statusCode).
			SetMessage(err.Error()).
			JSON(c)
	}
	productVariantIDs := make([]uuid.UUID, len(request.Items))
	for i := range request.Items {
		productVariantIDs[i] = request.Items[i].ProductVariantID
	}
	productVariants, _, err := q.productVariantService.FindProductVariants(
		ctx,
		models.NewProductVariantFilter().
			WithRecordStatuses(models.RecordStatusActive).
			WithProductVariantIDs(productVariantIDs...),
	)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindProductVariants")
		return helper.NewResponse(statusCode).
			SetMessage(err.Error()).
			JSON(c)
	}
	mapProductVariantIDs := make(map[uuid.UUID]*models.ProductVariant, len(productVariants))
	for _, productVariant := range productVariants {
		mapProductVariantIDs[productVariant.ID] = productVariant
	}
	now := time.Now().In(time.Local)
	cartItems := make([]*models.CartItem, 0, len(request.Items))
	var skippedProductVariantIDs []uuid.UUID
	for i, cartItem := range request.Items {
		productVariant, ok := mapProductVariantIDs[cartItem.ProductVariantID]
		if !ok || !productVariant.ProductReadyStock {
			if request.SkipUnavailable {
				skippedProductVariantIDs = append(skippedProductVariantIDs, cartItem.ProductVariantID)
				continue
			}
			return helper.NewResponse(fiber.StatusBadRequest).
				SetMessage(helper.Sprintf("items[%d].product_variant_id: not found or out of stock", i)).
				JSON(c)
		}
		cartItem.ProductCategoryID = productVariant.ProductCategoryID
		cartItem.ProductCategoryName = productVariant.ProductCategoryName
		cartItem.ProductID = productVariant.ProductID
		cartItem.ProductName = productVariant.ProductName
		cartItem.ProductPhoto = productVariant.ProductPhoto
		cartItem.ProductReadyStock = productVariant.ProductReadyStock
		cartItem.StockUnit = productVariant.StockUnit
		cartItem.CostPrice = productVariant.CostPrice
		cartItem.SellingPrice = productVariant.SellingPrice
		cartItem.DiscountType = productVariant.DiscountType
		cartItem.DiscountRate = productVariant.DiscountRate
		cartItem.DiscountMinimumQuantity = productVariant.DiscountMinimumQuantity
		cartItem.DiscountAmount = productVariant.DiscountAmount
		cartItem.SalePrice = productVariant.SalePrice
		cartItem.Description = productVariant.Description
		cartItem.CreatedAt = models.NanoTime{Time: now}
		cartItem.UpdatedAt = models.NanoTime{Time: now}
		cartItems = append(cartItems, cartItem)
	}
	request.Items = cartItems
	request.UserID = &currentUser.ID
	request.CreatedAt = models.NanoTime{Time: now}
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
	response, err := q.cartService.SaveCart(ctx, tx, request)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrSaveCart")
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
	response.SkippedProductVariantIDs = skippedProductVariantIDs
	return helper.NewResponse(fiber.StatusOK).
		SetData(response).
		JSON(c)
}
