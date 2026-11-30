package controllers

import (
	"context"
	"errors"
	"log/slog"
	"os"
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

type recipeController struct {
	recipeService         services.RecipeService
	recipeGuideService    services.RecipeGuideService
	recipeItemService     services.RecipeItemService
	productService        services.ProductService
	productVariantService services.ProductVariantService
	userService           services.UserService
	jsonWebTokenService   services.JsonWebTokenService
}

func NewRecipeController(
	recipeService services.RecipeService,
	recipeGuideService services.RecipeGuideService,
	recipeItemService services.RecipeItemService,
	productService services.ProductService,
	productVariantService services.ProductVariantService,
	userService services.UserService,
	jsonWebTokenService services.JsonWebTokenService,
) *recipeController {
	return &recipeController{
		recipeService:         recipeService,
		recipeGuideService:    recipeGuideService,
		recipeItemService:     recipeItemService,
		productService:        productService,
		productVariantService: productVariantService,
		userService:           userService,
		jsonWebTokenService:   jsonWebTokenService,
	}
}

func (q *recipeController) Mount(r fiber.Router) {
	sellerKeyAuth := middlewares.KeyAuthMiddleware(models.RoleSeller, q.userService, q.jsonWebTokenService)
	r.Group("/v1/seller", sellerKeyAuth).
		Get("", q.V1SellerIndex).
		Post("", q.V1SellerCreate).
		Get("/:id", q.V1SellerShow).
		Put("/:id", q.V1SellerUpdate).
		Put("/:id/photo", q.V1SellerUpdatePhoto).
		Delete("/:id", q.V1SellerDelete)
	r.Group("/v1/buyer").
		Get("", q.V1BuyerIndex).
		Get("/:id", q.V1BuyerShow)
}

func (q *recipeController) V1SellerIndex(c fiber.Ctx) (err error) {
	ctxt := "RecipeController-V1SellerIndex"
	ctx := c.Context()
	request, err := sanitizers.FindRecipes(ctx, c)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindRecipes")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	rows, pagination, err := q.recipeService.FindRecipes(
		ctx,
		request.WithRecordStatuses(models.RecordStatusActive),
	)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindRecipes")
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

func (q *recipeController) V1SellerCreate(c fiber.Ctx) (err error) {
	ctxt := "RecipeController-V1SellerCreate"
	ctx := c.Context()
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	request, statusCode, err := sanitizers.ValidateRecipe(ctx, c)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrValidateRecipe")
		return helper.NewResponse(statusCode).
			SetMessage(err.Error()).
			JSON(c)
	}
	// photos are set through PUT /:id/photo
	request.SetPhoto(os.Getenv("RECIPE_DEFAULT_PHOTO"))
	var recipe *models.Recipe
	if request.Name != nil {
		recipe, err = q.recipeService.FindRecipe(
			ctx,
			models.NewRecipeFilter().
				WithNames(*request.Name),
		)
		if errors.Is(err, models.ErrRecipeNotFound) {
			err = nil
		}
		if err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindRecipe")
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(err.Error()).
				JSON(c)
		}
	}
	now := time.Now()
	request.RecordStatus = models.RecordStatusActive
	request.CreatedBy = currentUser.ID
	request.CreatedAt = models.NanoTime{Time: now}
	request.UpdatedBy = currentUser.ID
	request.UpdatedAt = models.NanoTime{Time: now}
	if recipe != nil {
		if recipe.RecordStatus == models.RecordStatusActive {
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(models.ErrUniqueRecipeNameViolation.Error()).
				JSON(c)
		}
		request.ID = recipe.ID
		request.Name = recipe.DeletedName
		request.DeletedName = nil
		request.CreatedBy = recipe.CreatedBy
		request.CreatedAt = recipe.CreatedAt
		request.DeletedBy = nil
		request.DeletedAt = nil
		request.DeletionReason = nil
		request.SetPhoto(recipe.Photo)
	}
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
	response, err := q.recipeService.SaveRecipe(ctx, tx, request)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrSaveRecipe")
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
	return helper.NewResponse(fiber.StatusCreated).
		SetMessage("recipe created successfully").
		SetData(response).
		JSON(c)
}

func (q *recipeController) V1SellerShow(c fiber.Ctx) (err error) {
	ctxt := "RecipeController-V1SellerShow"
	ctx := c.Context()
	recipeID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrParse")
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(models.ErrRecipeNotFound.Error()).
			JSON(c)
	}
	recipe, err := q.recipeService.FindRecipe(
		ctx,
		models.NewRecipeFilter().
			WithRecordStatuses(models.RecordStatusActive).
			WithRecipeIDs(recipeID),
	)
	if errors.Is(err, models.ErrRecipeNotFound) {
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(models.ErrRecipeNotFound.Error()).
			JSON(c)
	}
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindRecipe")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	if recipe.Guides, _, err = q.recipeGuideService.FindRecipeGuides(
		ctx,
		models.NewRecipeGuideFilter().
			WithRecipeIDs(recipe.ID).
			WithRecordStatuses(models.RecordStatusActive).
			WithSortings(models.DefaultAscendingSortBy),
	); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindRecipeGuides")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	if recipe.Items, _, err = q.recipeItemService.FindRecipeItems(
		ctx,
		models.NewRecipeItemFilter().
			WithRecipeIDs(recipe.ID).
			WithRecordStatuses(models.RecordStatusActive).
			WithSortings(models.DefaultAscendingSortBy),
	); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindRecipeItems")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	return helper.NewResponse(fiber.StatusOK).
		SetData(recipe).
		JSON(c)
}

func (q *recipeController) V1SellerUpdate(c fiber.Ctx) (err error) {
	ctxt := "RecipeController-V1SellerUpdate"
	ctx := c.Context()
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	recipeID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrParse")
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(models.ErrRecipeNotFound.Error()).
			JSON(c)
	}
	recipe, err := q.recipeService.FindRecipe(
		ctx,
		models.NewRecipeFilter().
			WithRecordStatuses(models.RecordStatusActive).
			WithRecipeIDs(recipeID),
	)
	if errors.Is(err, models.ErrRecipeNotFound) {
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(models.ErrRecipeNotFound.Error()).
			JSON(c)
	}
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindRecipe")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	request, statusCode, err := sanitizers.ValidateRecipe(ctx, c)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrValidateRecipe")
		return helper.NewResponse(statusCode).
			SetMessage(err.Error()).
			JSON(c)
	}
	// photos are set through PUT /:id/photo
	request.SetPhoto(recipe.Photo)
	if recipe.Name != nil && request.Name != nil && *recipe.Name != *request.Name {
		otherRecipe, err := q.recipeService.FindRecipe(
			ctx,
			models.NewRecipeFilter().
				WithNames(*request.Name).
				WithExcludedRecipeIDs(recipe.ID),
		)
		if err != nil && !errors.Is(err, models.ErrRecipeNotFound) {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindRecipe")
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(err.Error()).
				JSON(c)
		}
		if otherRecipe != nil {
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(models.ErrUniqueRecipeNameViolation.Error()).
				JSON(c)
		}
	}
	request.ID = recipe.ID
	request.RecordStatus = recipe.RecordStatus
	request.UpdatedBy = currentUser.ID
	request.UpdatedAt = models.NanoTime{Time: time.Now()}
	request.DeletedBy = nil
	request.DeletedAt = nil
	request.DeletionReason = nil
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
	response, err := q.recipeService.UpdateRecipe(ctx, tx, request)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrUpdateRecipe")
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
	return helper.NewResponse(fiber.StatusOK).
		SetMessage("recipe updated successfully").
		SetData(response).
		JSON(c)
}

// V1SellerUpdatePhoto replaces a recipe's photo. The request body is
// the raw JPG, PNG or WEBP image; it is stored as WEBP.
func (q *recipeController) V1SellerUpdatePhoto(c fiber.Ctx) (err error) {
	ctxt := "RecipeController-V1SellerUpdatePhoto"
	ctx := c.Context()
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	recipeID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrParse")
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(models.ErrRecipeNotFound.Error()).
			JSON(c)
	}
	recipe, err := q.recipeService.FindRecipe(
		ctx,
		models.NewRecipeFilter().
			WithRecordStatuses(models.RecordStatusActive).
			WithRecipeIDs(recipeID),
	)
	if errors.Is(err, models.ErrRecipeNotFound) {
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(err.Error()).
			JSON(c)
	}
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindRecipe")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	photo, mimetype, err := sanitizers.ValidatePhoto(c)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrValidatePhoto")
		return helper.NewResponse(fiber.StatusBadRequest).
			SetMessage(err.Error()).
			JSON(c)
	}
	oldPhoto := recipe.Photo
	newPhoto := helper.Sprintf("%s.webp", uuid.NewV4().String())
	recipe.Photo = newPhoto
	recipe.UpdatedBy = currentUser.ID
	recipe.UpdatedAt = models.NanoTime{Time: time.Now()}
	if err = helper.SavePhoto(photo, mimetype, newPhoto); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrSavePhoto")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	committed := false
	defer func() {
		if !committed {
			_ = os.Remove(helper.PhotoLocation(newPhoto))
		}
	}()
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
	response, err := q.recipeService.UpdateRecipe(ctx, tx, recipe)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrUpdateRecipe")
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
	committed = true
	// an empty name would resolve to the photo directory itself
	if oldPhoto != "" && oldPhoto != os.Getenv("RECIPE_DEFAULT_PHOTO") {
		if err = os.RemoveAll(helper.PhotoLocation(oldPhoto)); err != nil {
			// the new photo is already in place; a leftover file is only logged
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrRemoveAll")
		}
	}
	return helper.NewResponse(fiber.StatusOK).
		SetMessage("recipe photo updated successfully").
		SetData(response).
		JSON(c)
}

func (q *recipeController) V1SellerDelete(c fiber.Ctx) (err error) {
	ctxt := "RecipeController-V1SellerDelete"
	ctx := c.Context()
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	recipeID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrParse")
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(models.ErrRecipeNotFound.Error()).
			JSON(c)
	}
	recipe, err := q.recipeService.FindRecipe(
		ctx,
		models.NewRecipeFilter().
			WithRecordStatuses(models.RecordStatusActive).
			WithRecipeIDs(recipeID),
	)
	if errors.Is(err, models.ErrRecipeNotFound) {
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(models.ErrRecipeNotFound.Error()).
			JSON(c)
	}
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindRecipe")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	recipe.RecordStatus = models.RecordStatusDeleted
	if recipe.Name != nil {
		recipe.DeletedName = new(*recipe.Name)
	}
	recipe.Name = nil
	recipe.DeletedBy = &currentUser.ID
	recipe.DeletedAt = new(models.NanoTime{Time: time.Now()})
	recipe.DeletionReason = nil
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
	if _, err = q.recipeService.UpdateRecipe(ctx, tx, recipe); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrUpdateRecipe")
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
	return helper.NewResponse(fiber.StatusNoContent).
		SendStatus(c)
}

func (q *recipeController) V1BuyerIndex(c fiber.Ctx) (err error) {
	ctxt := "RecipeController-V1BuyerIndex"
	ctx := c.Context()
	request, err := sanitizers.FindRecipes(ctx, c)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindRecipes")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	rows, pagination, err := q.recipeService.FindRecipes(
		ctx,
		request.WithRecordStatuses(models.RecordStatusActive),
	)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindRecipes")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	pagination.Rows = make([]any, len(rows))
	for i := range rows {
		rows[i].Photo = rows[i].PhotoPath(c.BaseURL())
		pagination.Rows[i] = rows[i]
	}
	return helper.NewResponse(fiber.StatusOK).
		SetData(pagination).
		JSON(c)
}

func (q *recipeController) V1BuyerShow(c fiber.Ctx) (err error) {
	ctxt := "RecipeController-V1BuyerShow"
	ctx := c.Context()
	recipeID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrParse")
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(models.ErrRecipeNotFound.Error()).
			JSON(c)
	}
	response, err := q.recipeService.FindRecipe(
		ctx,
		models.NewRecipeFilter().
			WithRecordStatuses(models.RecordStatusActive).
			WithRecipeIDs(recipeID),
	)
	if errors.Is(err, models.ErrRecipeNotFound) {
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(models.ErrRecipeNotFound.Error()).
			JSON(c)
	}
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindRecipe")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	if response.Guides, _, err = q.recipeGuideService.FindRecipeGuides(
		ctx,
		models.NewRecipeGuideFilter().
			WithRecipeIDs(response.ID).
			WithRecordStatuses(models.RecordStatusActive).
			WithSortings(models.DefaultAscendingSortBy),
	); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindRecipeGuides")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	if response.Items, _, err = q.recipeItemService.FindRecipeItems(
		ctx,
		models.NewRecipeItemFilter().
			WithRecipeIDs(response.ID).
			WithRecordStatuses(models.RecordStatusActive).
			WithSortings(models.DefaultAscendingSortBy),
	); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindRecipeItems")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	response.Photo = response.PhotoPath(c.BaseURL())
	for i := range response.Items {
		response.Items[i].ProductPhoto = response.Items[i].ProductPhotoPath(c.BaseURL())
	}
	return helper.NewResponse(fiber.StatusOK).
		SetData(response).
		JSON(c)
}
