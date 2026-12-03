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
	if setting.SellerDefaultPhoto != request.SellerDefaultPhoto {
		filenames = append(filenames, setting.SellerDefaultPhoto)
	}
	if setting.BuyerDefaultPhoto != request.BuyerDefaultPhoto {
		filenames = append(filenames, setting.BuyerDefaultPhoto)
	}
	if setting.BannerDefaultPhoto != request.BannerDefaultPhoto {
		filenames = append(filenames, setting.BannerDefaultPhoto)
	}
	if setting.ProductCategoryDefaultPhoto != request.ProductCategoryDefaultPhoto {
		filenames = append(filenames, setting.ProductCategoryDefaultPhoto)
	}
	if setting.ProductDefaultPhoto != request.ProductDefaultPhoto {
		filenames = append(filenames, setting.ProductDefaultPhoto)
	}
	if setting.VoucherDefaultPhoto != request.VoucherDefaultPhoto {
		filenames = append(filenames, setting.VoucherDefaultPhoto)
	}
	if setting.RecipeDefaultPhoto != request.RecipeDefaultPhoto {
		filenames = append(filenames, setting.RecipeDefaultPhoto)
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
