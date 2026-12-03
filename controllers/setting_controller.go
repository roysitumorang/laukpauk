package controllers

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/jackc/pgx/v5"
	"github.com/roysitumorang/laukpauk/helper"
	"github.com/roysitumorang/laukpauk/middlewares"
	"github.com/roysitumorang/laukpauk/models"
	"github.com/roysitumorang/laukpauk/repositories"
	"github.com/roysitumorang/laukpauk/sanitizers"
	"github.com/roysitumorang/laukpauk/services"
)

type settingController struct {
	userService            services.UserService
	settingService         services.SettingService
	jsonWebTokenService    services.JsonWebTokenService
	photoService           services.PhotoService
	bannerService          services.BannerService
	productCategoryService services.ProductCategoryService
	productService         services.ProductService
	voucherService         services.VoucherService
	recipeService          services.RecipeService
}

func NewSettingController(
	userService services.UserService,
	settingService services.SettingService,
	jsonWebTokenService services.JsonWebTokenService,
	photoService services.PhotoService,
	bannerService services.BannerService,
	productCategoryService services.ProductCategoryService,
	productService services.ProductService,
	voucherService services.VoucherService,
	recipeService services.RecipeService,
) *settingController {
	return &settingController{
		userService:            userService,
		settingService:         settingService,
		jsonWebTokenService:    jsonWebTokenService,
		photoService:           photoService,
		bannerService:          bannerService,
		productCategoryService: productCategoryService,
		productService:         productService,
		voucherService:         voucherService,
		recipeService:          recipeService,
	}
}

func (q *settingController) Mount(r fiber.Router) {
	sellerKeyAuth := middlewares.KeyAuthMiddleware(models.RoleSeller, q.userService, q.jsonWebTokenService)
	r.Group("/v1/buyer").
		Get("", q.V1Show)
	r.Group("/v1/seller").
		Get("", q.V1Show).
		Post("", sellerKeyAuth, q.V1Update)
}

func (q *settingController) V1Show(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "SettingController-V1Show"
	response, err := q.settingService.FindSetting(ctx)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindSetting")
		return helper.NewResponse(fiber.StatusBadRequest).
			SetMessage(err.Error()).
			JSON(c)
	}
	return helper.NewResponse(fiber.StatusOK).
		SetData(response).
		JSON(c)
}

func (q *settingController) V1Update(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "SettingController-V1Update"
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	request, statusCode, err := sanitizers.ValidateSetting(ctx, c)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrValidateSetting")
		return helper.NewResponse(statusCode).
			SetMessage(err.Error()).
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
	now := time.Now()
	nowNano := models.NanoTime{Time: now}
	request.UpdatedBy = currentUser.ID
	request.UpdatedAt = nowNano
	var filenames []string
	var sellers []*models.User
	if setting.SellerDefaultPhoto != request.SellerDefaultPhoto {
		filenames = append(filenames, setting.SellerDefaultPhoto)
		sellers, _, err = q.userService.FindUsers(
			ctx,
			models.NewUserFilter().
				WithPhoto(setting.SellerDefaultPhoto),
		)
		if err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindUsers")
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(err.Error()).
				JSON(c)
		}
	}
	var buyers []*models.User
	if setting.BuyerDefaultPhoto != request.BuyerDefaultPhoto {
		filenames = append(filenames, setting.BuyerDefaultPhoto)
		buyers, _, err = q.userService.FindUsers(
			ctx,
			models.NewUserFilter().
				WithPhoto(setting.BuyerDefaultPhoto),
		)
		if err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindUsers")
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(err.Error()).
				JSON(c)
		}
	}
	var banners []*models.Banner
	if setting.BannerDefaultPhoto != request.BannerDefaultPhoto {
		filenames = append(filenames, setting.BannerDefaultPhoto)
		banners, _, err = q.bannerService.FindBanners(
			ctx,
			models.NewBannerFilter().
				WithPhoto(setting.BannerDefaultPhoto),
		)
		if err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindBanners")
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(err.Error()).
				JSON(c)
		}
	}
	var productCategories []*models.ProductCategory
	if setting.ProductCategoryDefaultPhoto != request.ProductCategoryDefaultPhoto {
		filenames = append(filenames, setting.ProductCategoryDefaultPhoto)
		productCategories, _, err = q.productCategoryService.FindProductCategories(
			ctx,
			models.NewProductCategoryFilter().
				WithPhoto(setting.ProductCategoryDefaultPhoto),
		)
		if err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindProductCategories")
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(err.Error()).
				JSON(c)
		}
	}
	var products []*models.Product
	if setting.ProductDefaultPhoto != request.ProductDefaultPhoto {
		filenames = append(filenames, setting.ProductDefaultPhoto)
		products, _, err = q.productService.FindProducts(
			ctx,
			models.NewProductFilter().
				WithPhoto(setting.ProductDefaultPhoto),
		)
		if err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindProducts")
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(err.Error()).
				JSON(c)
		}
	}
	var vouchers []*models.Voucher
	if setting.VoucherDefaultPhoto != request.VoucherDefaultPhoto {
		filenames = append(filenames, setting.VoucherDefaultPhoto)
		vouchers, _, err = q.voucherService.FindVouchers(
			ctx,
			models.NewVoucherFilter().
				WithPhoto(setting.VoucherDefaultPhoto),
		)
		if err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindVouchers")
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(err.Error()).
				JSON(c)
		}
	}
	var recipes []*models.Recipe
	if setting.RecipeDefaultPhoto != request.RecipeDefaultPhoto {
		filenames = append(filenames, setting.RecipeDefaultPhoto)
		recipes, _, err = q.recipeService.FindRecipes(
			ctx,
			models.NewRecipeFilter().
				WithPhoto(setting.RecipeDefaultPhoto),
		)
		if err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindRecipes")
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(err.Error()).
				JSON(c)
		}
	}
	var photos []*models.Photo
	if len(filenames) > 0 {
		photos, _, err = q.photoService.FindPhotos(
			ctx,
			models.NewPhotoFilter().
				WithRecordStatuses(models.RecordStatusActive).
				WithFilenames(filenames...),
		)
		if err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindPhotos")
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(err.Error()).
				JSON(c)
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
	response, err := q.settingService.UpdateSetting(ctx, tx, request)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrUpdateSetting")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	for _, photo := range photos {
		photo.RecordStatus = models.RecordStatusDeleted
		photo.DeletedBy = &currentUser.ID
		photo.DeletedAt = &nowNano
		if _, err = q.photoService.UpdatePhoto(ctx, tx, photo); err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrUpdatePhoto")
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(err.Error()).
				JSON(c)
		}
	}
	for _, seller := range sellers {
		seller.Photo = response.SellerDefaultPhoto
		if _, err = q.userService.UpdateUser(ctx, tx, seller); err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrUpdateUser")
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(err.Error()).
				JSON(c)
		}
	}
	for _, buyer := range buyers {
		buyer.Photo = response.BuyerDefaultPhoto
		if _, err = q.userService.UpdateUser(ctx, tx, buyer); err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrUpdateUser")
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(err.Error()).
				JSON(c)
		}
	}
	for _, banner := range banners {
		banner.Photo = response.BannerDefaultPhoto
		if _, err = q.bannerService.UpdateBanner(ctx, tx, banner); err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrUpdateBanner")
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(err.Error()).
				JSON(c)
		}
	}
	for _, productCategory := range productCategories {
		productCategory.Photo = response.ProductCategoryDefaultPhoto
		if _, err = q.productCategoryService.UpdateProductCategory(ctx, tx, productCategory); err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrUpdateProductCategory")
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(err.Error()).
				JSON(c)
		}
	}
	for _, product := range products {
		product.Photo = response.ProductDefaultPhoto
		if _, err = q.productService.UpdateProduct(ctx, tx, product); err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrUpdateProduct")
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(err.Error()).
				JSON(c)
		}
	}
	for _, voucher := range vouchers {
		voucher.Photo = response.VoucherDefaultPhoto
		if _, err = q.voucherService.UpdateVoucher(ctx, tx, voucher); err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrUpdateVoucher")
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(err.Error()).
				JSON(c)
		}
	}
	for _, recipe := range recipes {
		recipe.Photo = response.RecipeDefaultPhoto
		if _, err = q.recipeService.UpdateRecipe(ctx, tx, recipe); err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrUpdateRecipe")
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
	return helper.NewResponse(fiber.StatusOK).
		SetData(response).
		JSON(c)
}
