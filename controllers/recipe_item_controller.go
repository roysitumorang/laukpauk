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

type recipeItemController struct {
	recipeService         services.RecipeService
	recipeItemService     services.RecipeItemService
	productService        services.ProductService
	productVariantService services.ProductVariantService
	userService           services.UserService
	jsonWebTokenService   services.JsonWebTokenService
}

func NewRecipeItemController(
	recipeService services.RecipeService,
	recipeItemService services.RecipeItemService,
	productService services.ProductService,
	productVariantService services.ProductVariantService,
	userService services.UserService,
	jsonWebTokenService services.JsonWebTokenService,
) *recipeItemController {
	return &recipeItemController{
		recipeService:         recipeService,
		recipeItemService:     recipeItemService,
		productService:        productService,
		productVariantService: productVariantService,
		userService:           userService,
		jsonWebTokenService:   jsonWebTokenService,
	}
}

func (q *recipeItemController) Mount(r fiber.Router) {
	sellerKeyAuth := middlewares.KeyAuthMiddleware(models.RoleSeller, q.userService, q.jsonWebTokenService)
	r.Group("/v1/seller", sellerKeyAuth).
		Post("", q.V1SellerCreate).
		Get("/:id", q.V1SellerShow).
		Put("/:id", q.V1SellerUpdate).
		Delete("/:id", q.V1SellerDelete)
}

// @Summary		Add a recipe ingredient
// @Description	An ingredient of a `recipe_id`: a `product_variant_id`, `quantity` and `note`; buyers add it to the cart from
// @Description	the recipe.
// @Tags			Seller: Content
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			body	body		models.RecipeItem	true	"the request"
// @Success		200		{object}	helper.Response{data=models.RecipeItem}
// @Failure		401		{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
// @Failure		422		{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
// @Router			/v1/seller/recipe_items [post]
func (q *recipeItemController) V1SellerCreate(c fiber.Ctx) (err error) {
	ctxt := "RecipeController-V1SellerCreate"
	ctx := c.Context()
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	request, statusCode, err := sanitizers.ValidateRecipeItem(ctx, c)
	if err != nil {
		helper.LogError(ctx, err, ctxt, "ErrValidateRecipeItem")
		return helper.NewResponse(statusCode).
			SetMessage(helper.ErrorMessage(err)).
			JSON(c)
	}
	recipe, err := q.recipeService.FindRecipe(
		ctx,
		models.NewRecipeFilter().
			WithRecordStatuses(models.RecordStatusActive).
			WithRecipeIDs(request.RecipeID),
	)
	if errors.Is(err, models.ErrRecipeNotFound) {
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage("recipe_id: not found").
			JSON(c)
	}
	if err != nil {
		helper.LogError(ctx, err, ctxt, "ErrFindRecipe")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(helper.ErrorMessage(err)).
			JSON(c)
	}
	variant, err := q.productVariantService.FindProductVariant(
		ctx,
		models.NewProductVariantFilter().
			WithRecordStatuses(models.RecordStatusActive).
			WithProductVariantIDs(request.ProductVariantID),
	)
	if errors.Is(err, models.ErrProductVariantNotFound) {
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage("product_variant_id: not found").
			JSON(c)
	}
	if err != nil {
		helper.LogError(ctx, err, ctxt, "ErrFindProductVariant")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(helper.ErrorMessage(err)).
			JSON(c)
	}
	product, err := q.productService.FindProduct(
		ctx,
		models.NewProductFilter().
			WithRecordStatuses(models.RecordStatusActive).
			WithProductIDs(variant.ProductID),
	)
	if errors.Is(err, models.ErrProductNotFound) {
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage("product_id: not found").
			JSON(c)
	}
	if err != nil {
		helper.LogError(ctx, err, ctxt, "ErrFindProduct")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(helper.ErrorMessage(err)).
			JSON(c)
	}
	request.ProductID = product.ID
	request.ProductName = product.Name
	request.ProductPhoto = product.Photo
	request.ProductReadyStock = product.ReadyStock
	request.ProductVariantStockUnit = variant.StockUnit
	recipeItem, err := q.recipeItemService.FindRecipeItem(
		ctx,
		models.NewRecipeItemFilter().
			WithRecipeIDs(recipe.ID).
			WithProductIDs(request.ProductID),
	)
	if errors.Is(err, models.ErrRecipeItemNotFound) {
		recipeItem, err = nil, nil
	}
	if err != nil {
		helper.LogError(ctx, err, ctxt, "ErrFindRecipeItem")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(helper.ErrorMessage(err)).
			JSON(c)
	}
	now := time.Now()
	request.RecordStatus = models.RecordStatusActive
	request.RecipeID = recipe.ID
	request.CreatedBy = currentUser.ID
	request.CreatedAt = models.NanoTime{Time: now}
	request.UpdatedBy = currentUser.ID
	request.UpdatedAt = models.NanoTime{Time: now}
	if recipeItem != nil {
		if recipeItem.RecordStatus == models.RecordStatusActive {
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(models.ErrUniqueRecipeItemProductIdViolation.Error()).
				JSON(c)
		}
		request.ID = recipeItem.ID
		request.CreatedBy = recipeItem.CreatedBy
		request.CreatedAt = recipeItem.CreatedAt
		request.DeletedBy = nil
		request.DeletedAt = nil
		request.DeletionReason = nil
	}
	tx, err := repositories.BeginTx(ctx)
	if err != nil {
		helper.LogError(ctx, err, ctxt, "ErrBeginTx")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(helper.ErrorMessage(err)).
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
	saved, err := q.recipeItemService.SaveRecipeItem(ctx, tx, request)
	if err != nil {
		helper.LogError(ctx, err, ctxt, "ErrSaveRecipeItem")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(helper.ErrorMessage(err)).
			JSON(c)
	}
	if err = tx.Commit(ctx); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCommit")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(helper.UnexpectedErrorMessage).
			JSON(c)
	}
	return helper.NewResponse(fiber.StatusOK).
		SetMessage("recipe item created successfully").
		SetData(saved).
		JSON(c)
}

// @Summary		Show a recipe ingredient
// @Description	One recipe ingredient.
// @Tags			Seller: Content
// @Produce		json
// @Security		BearerAuth
// @Param			id	path		string	true	"the record's id (uuid)"
// @Success		200	{object}	helper.Response{data=models.RecipeItem}
// @Failure		401	{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
// @Failure		404	{object}	helper.Response	"not found"
// @Failure		422	{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
// @Router			/v1/seller/recipe_items/{id} [get]
func (q *recipeItemController) V1SellerShow(c fiber.Ctx) (err error) {
	ctxt := "RecipeController-V1SellerShow"
	ctx := c.Context()
	recipeItemID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		helper.LogError(ctx, err, ctxt, "ErrParse")
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(models.ErrRecipeItemNotFound.Error()).
			JSON(c)
	}
	response, err := q.recipeItemService.FindRecipeItem(
		ctx,
		models.NewRecipeItemFilter().
			WithRecordStatuses(models.RecordStatusActive).
			WithRecipeItemIDs(recipeItemID),
	)
	if errors.Is(err, models.ErrRecipeItemNotFound) {
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(helper.ErrorMessage(err)).
			JSON(c)
	}
	if err != nil {
		helper.LogError(ctx, err, ctxt, "ErrFindRecipeItem")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(helper.ErrorMessage(err)).
			JSON(c)
	}
	return helper.NewResponse(fiber.StatusOK).
		SetData(response).
		JSON(c)
}

// @Summary		Edit a recipe ingredient
// @Description	An ingredient of a `recipe_id`: a `product_variant_id`, `quantity` and `note`; buyers add it to the cart from
// @Description	the recipe. The whole record is sent.
// @Tags			Seller: Content
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			id		path		string				true	"the record's id (uuid)"
// @Param			body	body		models.RecipeItem	true	"the request"
// @Success		200		{object}	helper.Response{data=models.RecipeItem}
// @Failure		401		{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
// @Failure		404		{object}	helper.Response	"not found"
// @Failure		422		{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
// @Router			/v1/seller/recipe_items/{id} [put]
func (q *recipeItemController) V1SellerUpdate(c fiber.Ctx) (err error) {
	ctxt := "RecipeController-V1SellerUpdate"
	ctx := c.Context()
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	recipeItemID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		helper.LogError(ctx, err, ctxt, "ErrParse")
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(models.ErrRecipeItemNotFound.Error()).
			JSON(c)
	}
	request, statusCode, err := sanitizers.ValidateRecipeItem(ctx, c)
	if err != nil {
		helper.LogError(ctx, err, ctxt, "ErrValidateRecipeItem")
		return helper.NewResponse(statusCode).
			SetMessage(helper.ErrorMessage(err)).
			JSON(c)
	}
	recipeItem, err := q.recipeItemService.FindRecipeItem(
		ctx,
		models.NewRecipeItemFilter().
			WithRecordStatuses(models.RecordStatusActive).
			WithRecipeItemIDs(recipeItemID),
	)
	if errors.Is(err, models.ErrRecipeItemNotFound) {
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(helper.ErrorMessage(err)).
			JSON(c)
	}
	if err != nil {
		helper.LogError(ctx, err, ctxt, "ErrFindRecipeItem")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(helper.ErrorMessage(err)).
			JSON(c)
	}
	variant, err := q.productVariantService.FindProductVariant(
		ctx,
		models.NewProductVariantFilter().
			WithRecordStatuses(models.RecordStatusActive).
			WithProductVariantIDs(recipeItem.ProductVariantID),
	)
	if errors.Is(err, models.ErrProductVariantNotFound) {
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage("product_variant_id: not found").
			JSON(c)
	}
	if err != nil {
		helper.LogError(ctx, err, ctxt, "ErrFindProductVariant")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(helper.ErrorMessage(err)).
			JSON(c)
	}
	product, err := q.productService.FindProduct(
		ctx,
		models.NewProductFilter().
			WithRecordStatuses(models.RecordStatusActive).
			WithProductIDs(variant.ProductID),
	)
	if errors.Is(err, models.ErrProductNotFound) {
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage("product_id: not found").
			JSON(c)
	}
	if err != nil {
		helper.LogError(ctx, err, ctxt, "ErrFindProduct")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(helper.ErrorMessage(err)).
			JSON(c)
	}
	request.ID = recipeItem.ID
	request.RecordStatus = recipeItem.RecordStatus
	request.ProductVariantID = recipeItem.ProductVariantID
	request.ProductID = product.ID
	request.ProductName = product.Name
	request.ProductPhoto = product.Photo
	request.ProductReadyStock = product.ReadyStock
	request.ProductVariantStockUnit = variant.StockUnit
	request.UpdatedBy = currentUser.ID
	request.UpdatedAt = models.NanoTime{Time: time.Now()}
	request.DeletedBy = nil
	request.DeletedAt = nil
	request.DeletionReason = nil
	tx, err := repositories.BeginTx(ctx)
	if err != nil {
		helper.LogError(ctx, err, ctxt, "ErrBeginTx")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(helper.ErrorMessage(err)).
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
	response, err := q.recipeItemService.UpdateRecipeItem(ctx, tx, request)
	if err != nil {
		helper.LogError(ctx, err, ctxt, "ErrUpdateRecipeItem")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(helper.ErrorMessage(err)).
			JSON(c)
	}
	if err = tx.Commit(ctx); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCommit")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(helper.UnexpectedErrorMessage).
			JSON(c)
	}
	return helper.NewResponse(fiber.StatusOK).
		SetMessage("recipe item updated successfully").
		SetData(response).
		JSON(c)
}

// @Summary		Delete a recipe ingredient
// @Description	Deletes a recipe ingredient (soft delete: it leaves the lists).
// @Tags			Seller: Content
// @Produce		json
// @Security		BearerAuth
// @Param			id	path	string	true	"the record's id (uuid)"
// @Success		204	"No Content"
// @Failure		401	{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
// @Failure		404	{object}	helper.Response	"not found"
// @Failure		422	{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
// @Router			/v1/seller/recipe_items/{id} [delete]
func (q *recipeItemController) V1SellerDelete(c fiber.Ctx) (err error) {
	ctxt := "RecipeController-V1SellerDelete"
	ctx := c.Context()
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	recipeItemID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		helper.LogError(ctx, err, ctxt, "ErrParse")
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(models.ErrRecipeItemNotFound.Error()).
			JSON(c)
	}
	recipeItem, err := q.recipeItemService.FindRecipeItem(
		ctx,
		models.NewRecipeItemFilter().
			WithRecordStatuses(models.RecordStatusActive).
			WithRecipeItemIDs(recipeItemID),
	)
	if errors.Is(err, models.ErrRecipeItemNotFound) {
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(helper.ErrorMessage(err)).
			JSON(c)
	}
	if err != nil {
		helper.LogError(ctx, err, ctxt, "ErrFindRecipeItem")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(helper.ErrorMessage(err)).
			JSON(c)
	}
	recipeItem.RecordStatus = models.RecordStatusDeleted
	recipeItem.DeletedBy = new(currentUser.ID)
	recipeItem.DeletedAt = new(models.NanoTime{Time: time.Now()})
	recipeItem.DeletionReason = nil
	tx, err := repositories.BeginTx(ctx)
	if err != nil {
		helper.LogError(ctx, err, ctxt, "ErrBeginTx")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(helper.ErrorMessage(err)).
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
	if _, err = q.recipeItemService.UpdateRecipeItem(ctx, tx, recipeItem); err != nil {
		helper.LogError(ctx, err, ctxt, "ErrUpdateRecipeItem")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(helper.ErrorMessage(err)).
			JSON(c)
	}
	if err = tx.Commit(ctx); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCommit")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(helper.UnexpectedErrorMessage).
			JSON(c)
	}
	return helper.NewResponse(fiber.StatusNoContent).
		SendStatus(c)
}
