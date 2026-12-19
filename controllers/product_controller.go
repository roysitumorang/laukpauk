package controllers

import (
	"context"
	"encoding/gob"
	"errors"
	"log/slog"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
	"uuid"

	"github.com/gofiber/fiber/v3"
	"github.com/jackc/pgx/v5"
	"github.com/roysitumorang/laukpauk/helper"
	"github.com/roysitumorang/laukpauk/middlewares"
	"github.com/roysitumorang/laukpauk/models"
	"github.com/roysitumorang/laukpauk/pools"
	"github.com/roysitumorang/laukpauk/repositories"
	"github.com/roysitumorang/laukpauk/sanitizers"
	"github.com/roysitumorang/laukpauk/services"
)

type productController struct {
	productCategoryService services.ProductCategoryService
	productService         services.ProductService
	productVariantService  services.ProductVariantService
	recipeItemService      services.RecipeItemService
	storage                fiber.Storage
	userService            services.UserService
	jsonWebTokenService    services.JsonWebTokenService
	settingService         services.SettingService
	photoService           services.PhotoService
	searchService          services.SearchService
}

func NewProductController(
	productCategoryService services.ProductCategoryService,
	productService services.ProductService,
	productVariantService services.ProductVariantService,
	recipeItemService services.RecipeItemService,
	storage fiber.Storage,
	userService services.UserService,
	jsonWebTokenService services.JsonWebTokenService,
	settingService services.SettingService,
	photoService services.PhotoService,
	searchService services.SearchService,
) *productController {
	return &productController{
		productCategoryService: productCategoryService,
		productService:         productService,
		productVariantService:  productVariantService,
		recipeItemService:      recipeItemService,
		storage:                storage,
		userService:            userService,
		jsonWebTokenService:    jsonWebTokenService,
		settingService:         settingService,
		photoService:           photoService,
		searchService:          searchService,
	}
}

func (q *productController) Mount(r fiber.Router) {
	sellerKeyAuth := middlewares.KeyAuthMiddleware(models.RoleSeller, q.userService, q.jsonWebTokenService)
	r.Group("/v1/seller", sellerKeyAuth).
		Get("", q.V1SellerIndex).
		Post("", q.V1SellerCreate).
		Get("/:id", q.V1SellerShow).
		Put("/:id", q.V1SellerUpdate).
		Delete("/:id", q.V1SellerDelete)
	buyerKeyAuth := middlewares.KeyAuthMiddleware(models.RoleBuyer, q.userService, q.jsonWebTokenService)
	optionalBuyerKeyAuth := middlewares.OptionalKeyAuthMiddleware(models.RoleBuyer, q.userService, q.jsonWebTokenService)
	r.Group("/v1/buyer").
		Get("", optionalBuyerKeyAuth, q.V1BuyerIndex).
		Get("/recently_viewed", buyerKeyAuth, q.V1BuyerRecentlyViewed).
		Delete("/recently_viewed", buyerKeyAuth, q.V1BuyerClearRecentlyViewed).
		Get("/buy_again", buyerKeyAuth, q.V1BuyerBuyAgain).
		Get("/for_you", buyerKeyAuth, q.V1BuyerForYou).
		Get("/bought_together", q.V1BuyerBoughtTogether).
		Post("/:id/views", buyerKeyAuth, q.V1BuyerView).
		Get("/:id", q.V1BuyerShow)
}

// V1BuyerRecentlyViewed lists the active products the signed-in buyer viewed, last viewed first ("Terakhir dilihat");
// limit: 1 to models.MaxProductHistoryLimit, models.DefaultProductHistoryLimit by default
//
//	@Summary		Recently viewed ("Terakhir dilihat")
//	@Description	The active products the buyer viewed, last viewed first. `limit` 1–30, 10 by default.
//	@Tags			Products
//	@Produce		json
//	@Security		BearerAuth
//	@Success		200	{object}	helper.Response{data=models.ProductRows}
//	@Failure		401	{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
//	@Failure		422	{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
//	@Router			/v1/buyer/products/recently_viewed [get]
func (q *productController) V1BuyerRecentlyViewed(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "ProductController-V1BuyerRecentlyViewed"
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	rows, err := q.productService.FindViewedProducts(ctx, currentUser.ID, productHistoryLimit(c))
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindViewedProducts")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	return q.productHistoryResponse(c, rows)
}

// V1BuyerBuyAgain lists the active products the signed-in buyer bought in completed orders, last bought first
// ("Beli lagi"); limit as V1BuyerRecentlyViewed
//
//	@Summary		Buy again ("Beli lagi")
//	@Description	The active products the buyer bought in completed orders, last bought first. `limit` as recently_viewed.
//	@Tags			Products
//	@Produce		json
//	@Security		BearerAuth
//	@Success		200	{object}	helper.Response{data=models.ProductRows}
//	@Failure		401	{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
//	@Failure		422	{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
//	@Router			/v1/buyer/products/buy_again [get]
func (q *productController) V1BuyerBuyAgain(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "ProductController-V1BuyerBuyAgain"
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	rows, err := q.productService.FindPurchasedProducts(ctx, currentUser.ID, productHistoryLimit(c))
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindPurchasedProducts")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	return q.productHistoryResponse(c, rows)
}

// V1BuyerForYou lists "Untuk Anda" for the signed-in buyer (ProductService.FindForYou); limit as
// V1BuyerRecentlyViewed
//
//	@Summary		For you ("Untuk Anda")
//	@Description	Products picked for the buyer from what they viewed, bought and searched, and what is popular. `limit` as
//	@Description	recently_viewed.
//	@Tags			Products
//	@Produce		json
//	@Security		BearerAuth
//	@Success		200	{object}	helper.Response{data=models.ProductRows}
//	@Failure		401	{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
//	@Failure		422	{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
//	@Router			/v1/buyer/products/for_you [get]
func (q *productController) V1BuyerForYou(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "ProductController-V1BuyerForYou"
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	rows, err := q.productService.FindForYou(ctx, currentUser.ID, productHistoryLimit(c))
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindForYou")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	return q.productHistoryResponse(c, rows)
}

// V1BuyerClearRecentlyViewed deletes what the signed-in buyer viewed
//
//	@Summary		Clear recently viewed
//	@Description	Forgets every product the buyer viewed.
//	@Tags			Products
//	@Produce		json
//	@Security		BearerAuth
//	@Success		204	"No Content"
//	@Failure		401	{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
//	@Failure		422	{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
//	@Router			/v1/buyer/products/recently_viewed [delete]
func (q *productController) V1BuyerClearRecentlyViewed(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "ProductController-V1BuyerClearRecentlyViewed"
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	if err = q.productService.ClearProductViews(ctx, currentUser.ID); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrClearProductViews")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	return helper.NewResponse(fiber.StatusNoContent).
		SendStatus(c)
}

// V1BuyerView counts a view of an active product's detail by the signed-in buyer (the app calls it when the detail
// opens; the detail itself stays public and cached)
//
//	@Summary		Count a product view
//	@Description	Counts that the signed-in buyer opened the product detail: it feeds "Terakhir dilihat" and "Untuk Anda".
//	@Tags			Products
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id	path	string	true	"the record's id (uuid)"
//	@Success		204	"No Content"
//	@Failure		401	{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
//	@Failure		404	{object}	helper.Response	"not found"
//	@Failure		422	{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
//	@Router			/v1/buyer/products/{id}/views [post]
func (q *productController) V1BuyerView(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "ProductController-V1BuyerView"
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	productID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrParse")
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(models.ErrProductNotFound.Error()).
			JSON(c)
	}
	if _, err = q.productService.FindProduct(
		ctx,
		models.NewProductFilter().
			WithRecordStatuses(models.RecordStatusActive).
			WithProductIDs(productID),
	); errors.Is(err, models.ErrProductNotFound) {
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(err.Error()).
			JSON(c)
	}
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindProduct")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	if err = q.productService.RecordProductView(ctx, currentUser.ID, productID); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrRecordProductView")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	return helper.NewResponse(fiber.StatusNoContent).
		SendStatus(c)
}

// productHistoryResponse answers rows as {"rows": [...]}, without cost prices
func (q *productController) productHistoryResponse(c fiber.Ctx, rows []*models.Product) error {
	response := make([]any, len(rows))
	for i, row := range rows {
		row.HideCostPrices()
		response[i] = row
	}
	return helper.NewResponse(fiber.StatusOK).
		SetData(map[string]any{"rows": response}).
		JSON(c)
}

func productHistoryLimit(c fiber.Ctx) int64 {
	limit, _ := strconv.ParseInt(c.Query("limit"), 10, 64)
	if limit <= 0 {
		return models.DefaultProductHistoryLimit
	}
	return min(limit, models.MaxProductHistoryLimit)
}

// @Summary		List products
// @Description	All products, out-of-stock ones included; `q` searches, `product_category_id` narrows, pages with
// @Description	`next_row_no` (`data.next`).
// @Tags			Seller: Products
// @Produce		json
// @Security		BearerAuth
// @Param			limit				query		integer	false	"rows per page, 1–100 (default 10)"
// @Param			next_row_no			query		integer	false	"where the next page starts; use data.next rather than building it"
// @Param			product_category_id	query		string	false	"only this category (uuid)"
// @Param			q					query		string	false	"search keyword"
// @Param			sort_by				query		string	false	"field:direction, e.g. id:desc (repeatable)"
// @Success		200					{object}	helper.Response{data=models.InfiniteScroll{rows=[]models.Product}}
// @Failure		401					{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
// @Failure		422					{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
// @Router			/v1/seller/products [get]
func (q *productController) V1SellerIndex(c fiber.Ctx) (err error) {
	ctxt := "ProductController-V1SellerIndex"
	ctx := c.Context()
	request, err := sanitizers.FindProducts(ctx, c)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindProducts")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	rows, pagination, err := q.productService.FindProducts(
		ctx,
		request.WithRecordStatuses(models.RecordStatusActive),
	)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindProducts")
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

// @Summary		Add a product
// @Description	A product has a unique `name`, a `product_category_id`, a `description`, a `photo` (uploaded for products
// @Description	first) and `ready_stock`. A new product has no variant yet, so it can't be ready stock until one is added.
// @Tags			Seller: Products
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			body	body		models.Product	true	"the request"
// @Success		201		{object}	helper.Response{data=models.Product}
// @Failure		401		{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
// @Failure		404		{object}	helper.Response	"not found"
// @Failure		422		{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
// @Router			/v1/seller/products [post]
func (q *productController) V1SellerCreate(c fiber.Ctx) (err error) {
	ctxt := "ProductController-V1SellerCreate"
	ctx := c.Context()
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	request, statusCode, err := sanitizers.ValidateProduct(ctx, c)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrValidateProduct")
		return helper.NewResponse(statusCode).
			SetMessage(err.Error()).
			JSON(c)
	}
	// a new product has no variant yet: it becomes ready stock once one is added
	if request.ReadyStock {
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(models.ErrReadyStockWithoutVariant.Error()).
			JSON(c)
	}
	setting, err := q.settingService.FindSetting(ctx)
	if errors.Is(err, models.ErrSettingNotFound) {
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindSetting")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	var filenames []string
	if request.Photo != setting.ProductDefaultPhoto {
		filenames = append(filenames, request.Photo)
	}
	productCategory, err := q.productCategoryService.FindProductCategory(
		ctx,
		models.NewProductCategoryFilter().
			WithRecordStatuses(models.RecordStatusActive).
			WithProductCategoryIDs(request.ProductCategoryID),
	)
	if errors.Is(err, models.ErrProductCategoryNotFound) {
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage("category_id: not found").
			JSON(c)
	}
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindProductCategory")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	product, err := q.productService.FindProduct(
		ctx,
		models.NewProductFilter().
			WithNames(request.Name),
	)
	if errors.Is(err, models.ErrProductNotFound) {
		err = nil
	}
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindProduct")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	now := time.Now()
	request.RecordStatus = models.RecordStatusActive
	request.ProductCategoryName = productCategory.Name
	request.Hits = 0
	request.CreatedBy = currentUser.ID
	request.CreatedAt = models.NanoTime{Time: now}
	request.UpdatedBy = currentUser.ID
	request.UpdatedAt = models.NanoTime{Time: now}
	var productVariants []*models.ProductVariant
	var recipeItems []*models.RecipeItem
	if product != nil {
		if product.RecordStatus == models.RecordStatusActive {
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(models.ErrUniqueProductNameViolation.Error()).
				JSON(c)
		}
		request.ID = product.ID
		request.Name = product.Name
		request.CreatedBy = product.CreatedBy
		request.CreatedAt = product.CreatedAt
		request.DeletedBy = nil
		request.DeletedAt = nil
		request.DeletionReason = nil
		if product.Photo != setting.ProductDefaultPhoto {
			filenames = append(filenames, product.Photo)
			if request.Photo == setting.ProductDefaultPhoto {
				request.SetPhoto(product.Photo)
			}
		}
		if productVariants, _, err = q.productVariantService.FindProductVariants(
			ctx,
			models.NewProductVariantFilter().
				WithRecordStatuses(models.RecordStatusActive).
				WithProductIDs(product.ID),
		); err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindProductVariants")
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(err.Error()).
				JSON(c)
		}
		if recipeItems, _, err = q.recipeItemService.FindRecipeItems(
			ctx,
			models.NewRecipeItemFilter().
				WithProductIDs(product.ID),
		); err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindRecipeItems")
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(err.Error()).
				JSON(c)
		}
	}
	var photos []*models.Photo
	if len(filenames) > 0 {
		if photos, _, err = q.photoService.FindPhotos(
			ctx,
			models.NewPhotoFilter().
				WithRecordStatuses(models.RecordStatusActive).
				WithTableNames("products").
				WithTableIDs().
				WithFilenames(filenames...),
		); err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindPhotos")
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(err.Error()).
				JSON(c)
		}
		if request.Photo != setting.ProductDefaultPhoto {
			var found bool
			for _, photo := range photos {
				if found = photo.Filename == request.Photo; found {
					break
				}
			}
			if !found {
				return helper.NewResponse(fiber.StatusUnprocessableEntity).
					SetMessage("photo: not found").
					JSON(c)
			}
		}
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
	response, err := q.productService.SaveProduct(ctx, tx, request)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrSaveProduct")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	for _, productVariant := range productVariants {
		productVariant.ProductCategoryID = response.ProductCategoryID
		productVariant.ProductCategoryName = response.ProductCategoryName
		productVariant.ProductName = response.Name
		productVariant.ProductPhoto = response.Photo
		productVariant.ProductReadyStock = response.ReadyStock
		if _, err = q.productVariantService.UpdateProductVariant(ctx, tx, productVariant); err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrUpdateProductVariant")
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(err.Error()).
				JSON(c)
		}
	}
	for _, recipeItem := range recipeItems {
		recipeItem.ProductName = response.Name
		recipeItem.ProductPhoto = response.Photo
		recipeItem.ProductReadyStock = response.ReadyStock
		if _, err = q.recipeItemService.UpdateRecipeItem(ctx, tx, recipeItem); err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrUpdateRecipeItem")
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(err.Error()).
				JSON(c)
		}
	}
	nowNano := models.NanoTime{Time: time.Now()}
	for _, photo := range photos {
		if photo.Filename != response.Photo {
			photo.RecordStatus = models.RecordStatusDeleted
			photo.DeletedBy = &currentUser.ID
			photo.DeletedAt = &nowNano
		} else if photo.TableID == nil {
			photo.TableID = &response.ID
			photo.UpdatedBy = currentUser.ID
			photo.UpdatedAt = nowNano
		}
		if _, err = q.photoService.UpdatePhoto(ctx, tx, photo); err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrUpdatePhoto")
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
	return helper.NewResponse(fiber.StatusCreated).
		SetMessage("product created successfully").
		SetData(response).
		JSON(c)
}

// @Summary		Show a product
// @Description	One product.
// @Tags			Seller: Products
// @Produce		json
// @Security		BearerAuth
// @Param			id	path		string	true	"the record's id (uuid)"
// @Success		200	{object}	helper.Response{data=models.Product}
// @Failure		401	{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
// @Failure		404	{object}	helper.Response	"not found"
// @Failure		422	{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
// @Router			/v1/seller/products/{id} [get]
func (q *productController) V1SellerShow(c fiber.Ctx) (err error) {
	ctxt := "ProductController-V1SellerShow"
	ctx := c.Context()
	productID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrParse")
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(models.ErrProductNotFound.Error()).
			JSON(c)
	}
	response, err := q.productService.FindProduct(
		ctx,
		models.NewProductFilter().
			WithRecordStatuses(models.RecordStatusActive).
			WithProductIDs(productID),
	)
	if errors.Is(err, models.ErrProductNotFound) {
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(err.Error()).
			JSON(c)
	}
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindProduct")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	if response.Variants, _, err = q.productVariantService.FindProductVariants(
		ctx,
		models.NewProductVariantFilter().
			WithRecordStatuses(models.RecordStatusActive).
			WithProductIDs(response.ID),
	); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindProductVariants")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	return helper.NewResponse(fiber.StatusOK).
		SetData(response).
		JSON(c)
}

// @Summary		Edit a product
// @Description	A product has a unique `name`, a `product_category_id`, a `description`, a `photo` (uploaded for products
// @Description	first) and `ready_stock`. A new product has no variant yet, so it can't be ready stock until one is added. The
// @Description	whole record is sent.
// @Tags			Seller: Products
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			id		path		string			true	"the record's id (uuid)"
// @Param			body	body		models.Product	true	"the request"
// @Success		200		{object}	helper.Response{data=models.Product}
// @Failure		401		{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
// @Failure		404		{object}	helper.Response	"not found"
// @Failure		422		{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
// @Router			/v1/seller/products/{id} [put]
func (q *productController) V1SellerUpdate(c fiber.Ctx) (err error) {
	ctxt := "ProductController-V1SellerUpdate"
	ctx := c.Context()
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	productID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrParse")
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(models.ErrProductNotFound.Error()).
			JSON(c)
	}
	product, err := q.productService.FindProduct(
		ctx,
		models.NewProductFilter().
			WithRecordStatuses(models.RecordStatusActive).
			WithProductIDs(productID),
	)
	if errors.Is(err, models.ErrProductNotFound) {
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(err.Error()).
			JSON(c)
	}
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindProduct")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	request, statusCode, err := sanitizers.ValidateProduct(ctx, c)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrValidateProduct")
		return helper.NewResponse(statusCode).
			SetMessage(err.Error()).
			JSON(c)
	}
	if request.ReadyStock {
		_, err = q.productVariantService.FindProductVariant(
			ctx,
			models.NewProductVariantFilter().
				WithProductIDs(product.ID).
				WithRecordStatuses(models.RecordStatusActive),
		)
		if errors.Is(err, models.ErrProductVariantNotFound) {
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(models.ErrReadyStockWithoutVariant.Error()).
				JSON(c)
		}
		if err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindProductVariant")
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(err.Error()).
				JSON(c)
		}
	}
	setting, err := q.settingService.FindSetting(ctx)
	if errors.Is(err, models.ErrSettingNotFound) {
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindSetting")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	var filenames []string
	if product.Photo != setting.ProductDefaultPhoto {
		filenames = append(filenames, product.Photo)
	}
	if request.Photo != setting.ProductDefaultPhoto &&
		request.Photo != product.Photo {
		filenames = append(filenames, request.Photo)
	}
	var photos []*models.Photo
	if len(filenames) > 0 {
		if photos, _, err = q.photoService.FindPhotos(
			ctx,
			models.NewPhotoFilter().
				WithRecordStatuses(models.RecordStatusActive).
				WithTableNames("products").
				WithTableIDs(product.ID).
				WithFilenames(filenames...),
		); err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindPhotos")
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(err.Error()).
				JSON(c)
		}
		if request.Photo != setting.ProductDefaultPhoto {
			var found bool
			for _, photo := range photos {
				if found = photo.Filename == request.Photo; found {
					break
				}
			}
			if !found {
				return helper.NewResponse(fiber.StatusUnprocessableEntity).
					SetMessage("photo: not found").
					JSON(c)
			}
		}
	}
	productCategory, err := q.productCategoryService.FindProductCategory(
		ctx,
		models.NewProductCategoryFilter().
			WithRecordStatuses(models.RecordStatusActive).
			WithProductCategoryIDs(request.ProductCategoryID),
	)
	if errors.Is(err, models.ErrProductCategoryNotFound) {
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage("category_id: not found").
			JSON(c)
	}
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindProductCategory")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	if product.Name != request.Name {
		otherProduct, err := q.productService.FindProduct(
			ctx,
			models.NewProductFilter().
				WithNames(request.Name).
				WithExcludedProductIDs(product.ID),
		)
		if err != nil && !errors.Is(err, models.ErrProductNotFound) {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindProduct")
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(err.Error()).
				JSON(c)
		}
		if otherProduct != nil {
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(models.ErrUniqueProductNameViolation.Error()).
				JSON(c)
		}
	}
	request.ID = product.ID
	request.RecordStatus = product.RecordStatus
	request.ProductCategoryName = productCategory.Name
	request.Hits = product.Hits
	request.LowestSellingPrice = product.LowestSellingPrice
	request.UpdatedBy = currentUser.ID
	request.UpdatedAt = models.NanoTime{Time: time.Now()}
	request.DeletedBy = nil
	request.DeletedAt = nil
	request.DeletionReason = nil
	productVariants, _, err := q.productVariantService.FindProductVariants(
		ctx,
		models.NewProductVariantFilter().
			WithRecordStatuses(models.RecordStatusActive).
			WithProductIDs(product.ID),
	)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindProductVariants")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	recipeItems, _, err := q.recipeItemService.FindRecipeItems(
		ctx,
		models.NewRecipeItemFilter().
			WithProductIDs(product.ID),
	)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindRecipeItems")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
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
	response, err := q.productService.UpdateProduct(ctx, tx, request)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrUpdateProduct")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	for _, productVariant := range productVariants {
		productVariant.ProductCategoryID = response.ProductCategoryID
		productVariant.ProductCategoryName = response.ProductCategoryName
		productVariant.ProductName = response.Name
		productVariant.ProductPhoto = response.Photo
		productVariant.ProductReadyStock = response.ReadyStock
		if _, err = q.productVariantService.UpdateProductVariant(ctx, tx, productVariant); err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrUpdateProductVariant")
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(err.Error()).
				JSON(c)
		}
	}
	for _, recipeItem := range recipeItems {
		recipeItem.ProductName = response.Name
		recipeItem.ProductPhoto = response.Photo
		recipeItem.ProductReadyStock = response.ReadyStock
		if _, err = q.recipeItemService.UpdateRecipeItem(ctx, tx, recipeItem); err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrUpdateRecipeItem")
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(err.Error()).
				JSON(c)
		}
	}
	if response.Photo != product.Photo {
		nowNano := models.NanoTime{Time: time.Now()}
		for _, photo := range photos {
			if photo.Filename != response.Photo {
				photo.RecordStatus = models.RecordStatusDeleted
				photo.DeletedBy = &currentUser.ID
				photo.DeletedAt = &nowNano
			} else if photo.TableID == nil {
				photo.TableID = &response.ID
				photo.UpdatedBy = currentUser.ID
				photo.UpdatedAt = nowNano
			}
			if _, err = q.photoService.UpdatePhoto(ctx, tx, photo); err != nil {
				helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrUpdatePhoto")
				return helper.NewResponse(fiber.StatusUnprocessableEntity).
					SetMessage(err.Error()).
					JSON(c)
			}
		}
	}
	if err = tx.Commit(ctx); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCommit")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	return helper.NewResponse(fiber.StatusOK).
		SetMessage("product updated successfully").
		SetData(response).
		JSON(c)
}

// @Summary		Delete a product
// @Description	Soft-deletes the product: it leaves every list; orders keep their copies.
// @Tags			Seller: Products
// @Produce		json
// @Security		BearerAuth
// @Param			id	path	string	true	"the record's id (uuid)"
// @Success		204	"No Content"
// @Failure		401	{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
// @Failure		404	{object}	helper.Response	"not found"
// @Failure		422	{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
// @Router			/v1/seller/products/{id} [delete]
func (q *productController) V1SellerDelete(c fiber.Ctx) (err error) {
	ctxt := "ProductController-V1SellerDelete"
	ctx := c.Context()
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	productID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrParse")
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(models.ErrProductNotFound.Error()).
			JSON(c)
	}
	request, err := q.productService.FindProduct(
		ctx,
		models.NewProductFilter().
			WithRecordStatuses(models.RecordStatusActive).
			WithProductIDs(productID),
	)
	if errors.Is(err, models.ErrProductNotFound) {
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(err.Error()).
			JSON(c)
	}
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindProduct")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	request.RecordStatus = models.RecordStatusDeleted
	request.DeletedBy = &currentUser.ID
	request.DeletedAt = new(models.NanoTime{Time: time.Now()})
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
	if _, err = q.productService.UpdateProduct(ctx, tx, request); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrUpdateProduct")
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

// @Summary		List or search products
// @Description	The products a buyer can order now (active, ready stock). `q` searches by relevance, tolerating typos; a
// @Description	signed-in buyer (optional token) sees familiar products first. `product_category_id` narrows to a category;
// @Description	`sort_by` one of lowest_selling_price, orders_30_days, hits or id with :asc/:desc. Pages with `next_row_no`:
// @Description	follow `data.next` until null. Prices for lists are `lowest_selling_price` ("Mulai" in the app).
// @Tags			Products
// @Produce		json
// @Security		BearerAuth
// @Param			limit				query		integer	false	"rows per page, 1–100 (default 10)"
// @Param			next_row_no			query		integer	false	"where the next page starts; use data.next rather than building it"
// @Param			product_category_id	query		string	false	"only this category (uuid)"
// @Param			q					query		string	false	"search keyword"
// @Param			sort_by				query		string	false	"field:direction, e.g. id:desc (repeatable)"
// @Success		200					{object}	helper.Response{data=models.InfiniteScroll{rows=[]models.Product}}
// @Failure		400					{object}	helper.Response	"the request can't be read: a missing or invalid field or parameter (message says which)"
// @Router			/v1/buyer/products [get]
func (q *productController) V1BuyerIndex(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "ProductController-V1BuyerIndex"
	request, err := sanitizers.FindProducts(ctx, c)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindProducts")
		return helper.NewResponse(fiber.StatusBadRequest).
			SetMessage(err.Error()).
			JSON(c)
	}
	// a signed-in buyer (an optional JWT) sees familiar products first in the relevance order (the search history
	// is kept by POST /v1/buyer/search_histories: the app searches while the buyer types)
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	if currentUser != nil && slices.ContainsFunc(request.Sortings, func(s models.Sorting) bool {
		return s.Field == models.SortingFieldRelevance
	}) {
		if err = q.productService.Personalize(ctx, request, currentUser.ID); err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrPersonalize")
			return helper.NewResponse(fiber.StatusBadRequest).
				SetMessage(err.Error()).
				JSON(c)
		}
	}
	infiniteScroll, err := q.productService.FindProductsFromRow(
		ctx,
		request.WithRecordStatuses(models.RecordStatusActive).
			WithReadyStock(new(true)),
	)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindProductsFromRow")
		return helper.NewResponse(fiber.StatusBadRequest).
			SetMessage(err.Error()).
			JSON(c)
	}
	for i := range infiniteScroll.Rows {
		row, ok := infiniteScroll.Rows[i].(*models.Product)
		if ok {
			row.HideCostPrices()
		}
		infiniteScroll.Rows[i] = row
	}
	if request.Keyword != "" && request.FromRowNo == nil && len(infiniteScroll.Rows) == 0 {
		// a search that found nothing, for the seller's report; failing to count it doesn't fail the search
		_ = q.searchService.RecordSearchMiss(ctx, request.Keyword)
	}
	return helper.NewResponse(fiber.StatusOK).
		SetData(infiniteScroll).
		JSON(c)
}

// @Summary		Product detail
// @Description	One product with its variants (each a `stock_unit` and price, promotion prices included), and "Produk Serupa"
// @Description	(similar products) and "Sering dibeli bersamaan" (bought together). Public and cacheable; the app counts the
// @Description	view separately with `POST .../views`.
// @Tags			Products
// @Produce		json
// @Param			id	path		string	true	"the record's id (uuid)"
// @Success		200	{object}	helper.Response{data=models.Product}
// @Failure		400	{object}	helper.Response	"the request can't be read: a missing or invalid field or parameter (message says which)"
// @Failure		404	{object}	helper.Response	"not found"
// @Router			/v1/buyer/products/{id} [get]
func (q *productController) V1BuyerShow(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "ProductController-V1BuyerShow"
	productID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrParse")
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(models.ErrProductNotFound.Error()).
			JSON(c)
	}
	productCache, err := q.storage.GetWithContext(ctx, c.Path())
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrGetWithContext")
		return helper.NewResponse(fiber.StatusBadRequest).
			SetMessage(err.Error()).
			JSON(c)
	}
	buffer := pools.BufferPool.Get()
	defer func() {
		buffer.Reset()
		pools.BufferPool.Put(buffer)
	}()
	response := &models.Product{}
	if productCache == nil {
		if response, err = q.productService.FindProduct(
			ctx,
			models.NewProductFilter().
				WithRecordStatuses(models.RecordStatusActive).
				WithProductIDs(productID),
		); errors.Is(err, models.ErrProductNotFound) || response == nil {
			return helper.NewResponse(fiber.StatusNotFound).
				SetMessage(err.Error()).
				JSON(c)
		}
		if err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindProduct")
			return helper.NewResponse(fiber.StatusBadRequest).
				SetMessage(err.Error()).
				JSON(c)
		}
		variants, _, err := q.productVariantService.FindProductVariants(
			ctx,
			models.NewProductVariantFilter().
				WithRecordStatuses(models.RecordStatusActive).
				WithProductIDs(response.ID),
		)
		if err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindProductVariants")
			return helper.NewResponse(fiber.StatusBadRequest).
				SetMessage(err.Error()).
				JSON(c)
		}
		response.Variants = make([]*models.ProductVariant, len(variants))
		copy(response.Variants, variants)
	} else {
		_, _ = buffer.Write(productCache)
		if err = gob.NewDecoder(buffer).Decode(&response); err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrDecode")
			return helper.NewResponse(fiber.StatusBadRequest).
				SetMessage(err.Error()).
				JSON(c)
		}
	}
	hitsKey := helper.Sprintf("%s-hits", c.Path())
	hitsCache, err := q.storage.GetWithContext(ctx, hitsKey)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrGetWithContext")
		return helper.NewResponse(fiber.StatusBadRequest).
			SetMessage(err.Error()).
			JSON(c)
	}
	if hitsCache != nil {
		buffer.Reset()
		_, _ = buffer.Write(hitsCache)
		if err = gob.NewDecoder(buffer).Decode(&response.Hits); err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrDecode")
			return helper.NewResponse(fiber.StatusBadRequest).
				SetMessage(err.Error()).
				JSON(c)
		}
	}
	var counter atomic.Int64
	counter.Store(response.Hits)
	counter.Add(1)
	if hits := counter.Load(); hits%10 != 0 {
		response.Hits = hits
	} else {
		product, err := q.productService.FindProduct(
			ctx,
			models.NewProductFilter().
				WithRecordStatuses(models.RecordStatusActive).
				WithProductIDs(productID),
		)
		if errors.Is(err, models.ErrProductNotFound) || product == nil {
			return helper.NewResponse(fiber.StatusNotFound).
				SetMessage(err.Error()).
				JSON(c)
		}
		if err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindProduct")
			return helper.NewResponse(fiber.StatusBadRequest).
				SetMessage(err.Error()).
				JSON(c)
		}
		tx, err := repositories.BeginTx(ctx)
		if err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrBeginTx")
			return helper.NewResponse(fiber.StatusBadRequest).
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
		product.Hits = hits
		response, err = q.productService.UpdateProduct(ctx, tx, product)
		if errors.Is(err, models.ErrProductNotFound) || response == nil {
			return helper.NewResponse(fiber.StatusNotFound).
				SetMessage(err.Error()).
				JSON(c)
		}
		if err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrUpdateProduct")
			return helper.NewResponse(fiber.StatusBadRequest).
				SetMessage(err.Error()).
				JSON(c)
		}
		if err = tx.Commit(ctx); err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCommit")
			return helper.NewResponse(fiber.StatusBadRequest).
				SetMessage(err.Error()).
				JSON(c)
		}
		variants, _, err := q.productVariantService.FindProductVariants(
			ctx,
			models.NewProductVariantFilter().
				WithRecordStatuses(models.RecordStatusActive).
				WithProductIDs(response.ID),
		)
		if err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindProductVariants")
			return helper.NewResponse(fiber.StatusBadRequest).
				SetMessage(err.Error()).
				JSON(c)
		}
		response.Variants = make([]*models.ProductVariant, len(variants))
		copy(response.Variants, variants)
	}
	buffer.Reset()
	if err = gob.NewEncoder(buffer).Encode(response); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrEncode")
		return helper.NewResponse(fiber.StatusBadRequest).
			SetMessage(err.Error()).
			JSON(c)
	}
	productCache = buffer.Bytes()
	if err = q.storage.SetWithContext(ctx, c.Path(), productCache, 0); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrSetWithContext")
		return helper.NewResponse(fiber.StatusBadRequest).
			SetMessage(err.Error()).
			JSON(c)
	}
	buffer.Reset()
	if err = gob.NewEncoder(buffer).Encode(response.Hits); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrEncode")
		return helper.NewResponse(fiber.StatusBadRequest).
			SetMessage(err.Error()).
			JSON(c)
	}
	hitsCache = buffer.Bytes()
	if err = q.storage.SetWithContext(ctx, hitsKey, hitsCache, 0); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrSetWithContext")
		return helper.NewResponse(fiber.StatusBadRequest).
			SetMessage(err.Error()).
			JSON(c)
	}
	// not cached with the product: stock changes more often than the product
	otherProducts, err := q.productService.FindSimilarProducts(ctx, response)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindSimilarProducts")
		return helper.NewResponse(fiber.StatusBadRequest).
			SetMessage(err.Error()).
			JSON(c)
	}
	response.OtherProducts = otherProducts
	boughtTogether, err := q.productService.FindBoughtTogether(ctx, response.ID)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindBoughtTogether")
		return helper.NewResponse(fiber.StatusBadRequest).
			SetMessage(err.Error()).
			JSON(c)
	}
	for _, product := range boughtTogether {
		product.HideCostPrices()
	}
	response.BoughtTogether = boughtTogether
	return helper.NewResponse(fiber.StatusOK).
		SetData(response.HideCostPrices()).
		JSON(c)
}

// V1BuyerBoughtTogether lists the products often bought with product_ids (comma-separated, at most
// models.MaxBoughtTogetherProductIDs: the cart's products), best first, without them, as {"rows": [...]}
//
//	@Summary		Often bought together
//	@Description	Products often bought with `product_ids` (the cart's products, comma-separated), best first, without them.
//	@Description	Shown under the cart.
//	@Tags			Products
//	@Produce		json
//	@Param			product_ids	query		string	false	"comma-separated product ids (the cart's products), at most 20"
//	@Success		200			{object}	helper.Response{data=models.ProductRows}
//	@Failure		400			{object}	helper.Response	"the request can't be read: a missing or invalid field or parameter (message says which)"
//	@Failure		422			{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
//	@Router			/v1/buyer/products/bought_together [get]
func (q *productController) V1BuyerBoughtTogether(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "ProductController-V1BuyerBoughtTogether"
	var productIDs []uuid.UUID
	for value := range strings.SplitSeq(c.Query("product_ids"), ",") {
		if value = strings.TrimSpace(value); value == "" {
			continue
		}
		productID, err := uuid.Parse(value)
		if err != nil {
			return helper.NewResponse(fiber.StatusBadRequest).
				SetMessage("product_ids: invalid").
				JSON(c)
		}
		if !slices.Contains(productIDs, productID) {
			productIDs = append(productIDs, productID)
		}
	}
	if len(productIDs) > models.MaxBoughtTogetherProductIDs {
		return helper.NewResponse(fiber.StatusBadRequest).
			SetMessage(helper.Sprintf("product_ids: at most %d", models.MaxBoughtTogetherProductIDs)).
			JSON(c)
	}
	rows, err := q.productService.FindBoughtTogether(ctx, productIDs...)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindBoughtTogether")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	return q.productHistoryResponse(c, rows)
}
