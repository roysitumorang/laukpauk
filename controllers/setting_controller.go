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
	productVariantService  services.ProductVariantService
	voucherService         services.VoucherService
	recipeService          services.RecipeService
	recipeItemService      services.RecipeItemService
}

func NewSettingController(
	userService services.UserService,
	settingService services.SettingService,
	jsonWebTokenService services.JsonWebTokenService,
	photoService services.PhotoService,
	bannerService services.BannerService,
	productCategoryService services.ProductCategoryService,
	productService services.ProductService,
	productVariantService services.ProductVariantService,
	voucherService services.VoucherService,
	recipeService services.RecipeService,
	recipeItemService services.RecipeItemService,
) *settingController {
	return &settingController{
		userService:            userService,
		settingService:         settingService,
		jsonWebTokenService:    jsonWebTokenService,
		photoService:           photoService,
		bannerService:          bannerService,
		productCategoryService: productCategoryService,
		productService:         productService,
		productVariantService:  productVariantService,
		voucherService:         voucherService,
		recipeService:          recipeService,
		recipeItemService:      recipeItemService,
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

// @Summary		Shop settings (buyer)
// @Description	What the app needs from the settings: delivery cost per km, minimum payout, default photos, referral points,
// @Description	whether gifts are on, and so on.
// @Tags			Settings
// @Produce		json
// @Success		200	{object}	helper.Response{data=models.Setting}
// @Failure		400	{object}	helper.Response	"the request can't be read: a missing or invalid field or parameter (message says which)"
// @Router			/v1/buyer/setting [get]
// @Router			/v1/seller/setting [get]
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

// @Summary		Save the shop settings
// @Description	Saves the settings. A changed default photo moves every record still on the old one to the new one.
// @Tags			Seller: Settings
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			body	body		models.Setting	true	"the request"
// @Success		200		{object}	helper.Response{data=models.Setting}
// @Failure		401		{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
// @Failure		422		{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
// @Router			/v1/seller/setting [post]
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
	var oldfilenames []string
	var newFilenames []string
	if setting.SellerDefaultPhoto != request.SellerDefaultPhoto {
		oldfilenames = append(oldfilenames, setting.SellerDefaultPhoto)
		newFilenames = append(newFilenames, request.SellerDefaultPhoto)
	}
	if setting.BuyerDefaultPhoto != request.BuyerDefaultPhoto {
		oldfilenames = append(oldfilenames, setting.BuyerDefaultPhoto)
		newFilenames = append(newFilenames, request.BuyerDefaultPhoto)
	}
	if setting.BannerDefaultPhoto != request.BannerDefaultPhoto {
		oldfilenames = append(oldfilenames, setting.BannerDefaultPhoto)
		newFilenames = append(newFilenames, request.BannerDefaultPhoto)
	}
	if setting.ProductCategoryDefaultPhoto != request.ProductCategoryDefaultPhoto {
		oldfilenames = append(oldfilenames, setting.ProductCategoryDefaultPhoto)
		newFilenames = append(newFilenames, request.ProductCategoryDefaultPhoto)
	}
	if setting.ProductDefaultPhoto != request.ProductDefaultPhoto {
		oldfilenames = append(oldfilenames, setting.ProductDefaultPhoto)
		newFilenames = append(newFilenames, request.ProductDefaultPhoto)
	}
	if setting.VoucherDefaultPhoto != request.VoucherDefaultPhoto {
		oldfilenames = append(oldfilenames, setting.VoucherDefaultPhoto)
		newFilenames = append(newFilenames, request.VoucherDefaultPhoto)
	}
	if setting.RecipeDefaultPhoto != request.RecipeDefaultPhoto {
		oldfilenames = append(oldfilenames, setting.RecipeDefaultPhoto)
		newFilenames = append(newFilenames, request.RecipeDefaultPhoto)
	}
	var oldPhotos []*models.Photo
	if len(oldfilenames) > 0 {
		if oldPhotos, _, err = q.photoService.FindPhotos(
			ctx,
			models.NewPhotoFilter().
				WithRecordStatuses(models.RecordStatusActive).
				WithTableNames("setting").
				WithTableIDs(setting.ID).
				WithFilenames(oldfilenames...),
		); err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindPhotos")
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(err.Error()).
				JSON(c)
		}
	}
	var newPhotos []*models.Photo
	mapNewPhotos := map[string]struct{}{}
	if len(newFilenames) > 0 {
		if newPhotos, _, err = q.photoService.FindPhotos(
			ctx,
			models.NewPhotoFilter().
				WithRecordStatuses(models.RecordStatusActive).
				WithTableNames("setting").
				WithTableIDs(setting.ID).
				WithFilenames(newFilenames...),
		); err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindPhotos")
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(err.Error()).
				JSON(c)
		}
		for _, newPhoto := range newPhotos {
			mapNewPhotos[newPhoto.Filename] = struct{}{}
		}
	}
	if setting.SellerDefaultPhoto != request.SellerDefaultPhoto {
		if _, ok := mapNewPhotos[request.SellerDefaultPhoto]; !ok {
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage("seller_default_photo: not found").
				JSON(c)
		}
	}
	if setting.BuyerDefaultPhoto != request.BuyerDefaultPhoto {
		if _, ok := mapNewPhotos[request.BuyerDefaultPhoto]; !ok {
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage("buyer_default_photo: not found").
				JSON(c)
		}
	}
	if setting.BannerDefaultPhoto != request.BannerDefaultPhoto {
		if _, ok := mapNewPhotos[request.BannerDefaultPhoto]; !ok {
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage("banner_default_photo: not found").
				JSON(c)
		}
	}
	if setting.ProductCategoryDefaultPhoto != request.ProductCategoryDefaultPhoto {
		if _, ok := mapNewPhotos[request.ProductCategoryDefaultPhoto]; !ok {
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage("product_category_default_photo: not found").
				JSON(c)
		}
	}
	if setting.ProductDefaultPhoto != request.ProductDefaultPhoto {
		if _, ok := mapNewPhotos[request.ProductDefaultPhoto]; !ok {
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage("product_default_photo: not found").
				JSON(c)
		}
	}
	if setting.VoucherDefaultPhoto != request.VoucherDefaultPhoto {
		if _, ok := mapNewPhotos[request.VoucherDefaultPhoto]; !ok {
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage("voucher_default_photo: not found").
				JSON(c)
		}
	}
	if setting.RecipeDefaultPhoto != request.RecipeDefaultPhoto {
		if _, ok := mapNewPhotos[request.RecipeDefaultPhoto]; !ok {
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage("recipe_default_photo: not found").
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
	for _, photo := range oldPhotos {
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
	for _, photo := range newPhotos {
		photo.TableID = &setting.ID
		photo.UpdatedBy = currentUser.ID
		photo.UpdatedAt = nowNano
		if _, err = q.photoService.UpdatePhoto(ctx, tx, photo); err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrUpdatePhoto")
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(err.Error()).
				JSON(c)
		}
	}
	if setting.SellerDefaultPhoto != response.SellerDefaultPhoto {
		if err = q.userService.ReplacePhoto(
			ctx,
			tx,
			models.RoleSeller,
			setting.SellerDefaultPhoto,
			response.SellerDefaultPhoto,
		); err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrReplacePhoto")
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(err.Error()).
				JSON(c)
		}
	}
	if setting.BuyerDefaultPhoto != response.BuyerDefaultPhoto {
		if err = q.userService.ReplacePhoto(
			ctx,
			tx,
			models.RoleBuyer,
			setting.BuyerDefaultPhoto,
			response.BuyerDefaultPhoto,
		); err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrReplacePhoto")
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(err.Error()).
				JSON(c)
		}
	}
	if setting.BannerDefaultPhoto != response.BannerDefaultPhoto {
		if err = q.bannerService.ReplacePhoto(
			ctx,
			tx,
			setting.BannerDefaultPhoto,
			response.BannerDefaultPhoto,
		); err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrReplacePhoto")
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(err.Error()).
				JSON(c)
		}
	}
	if setting.ProductCategoryDefaultPhoto != response.ProductCategoryDefaultPhoto {
		if err = q.productCategoryService.ReplacePhoto(
			ctx,
			tx,
			setting.ProductCategoryDefaultPhoto,
			response.ProductCategoryDefaultPhoto,
		); err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrReplacePhoto")
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(err.Error()).
				JSON(c)
		}
	}
	if setting.ProductDefaultPhoto != response.ProductDefaultPhoto {
		if err = q.productService.ReplacePhoto(
			ctx,
			tx,
			setting.ProductDefaultPhoto,
			response.ProductDefaultPhoto,
		); err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrReplacePhoto")
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(err.Error()).
				JSON(c)
		}
		if err = q.productVariantService.ReplaceProductPhoto(
			ctx,
			tx,
			setting.ProductDefaultPhoto,
			response.ProductDefaultPhoto,
		); err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrReplaceProductPhoto")
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(err.Error()).
				JSON(c)
		}
		if err = q.recipeItemService.ReplaceProductPhoto(
			ctx,
			tx,
			setting.ProductDefaultPhoto,
			response.ProductDefaultPhoto,
		); err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrReplaceProductPhoto")
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(err.Error()).
				JSON(c)
		}
	}
	if setting.VoucherDefaultPhoto != response.VoucherDefaultPhoto {
		if err = q.voucherService.ReplacePhoto(
			ctx,
			tx,
			setting.VoucherDefaultPhoto,
			response.VoucherDefaultPhoto,
		); err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrReplacePhoto")
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(err.Error()).
				JSON(c)
		}
	}
	if setting.RecipeDefaultPhoto != response.RecipeDefaultPhoto {
		if err = q.recipeService.ReplacePhoto(
			ctx,
			tx,
			setting.RecipeDefaultPhoto,
			response.RecipeDefaultPhoto,
		); err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrReplacePhoto")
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
