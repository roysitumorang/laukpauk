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
	userService         services.UserService
	settingService      services.SettingService
	jsonWebTokenService services.JsonWebTokenService
	photoService        services.PhotoService
}

func NewSettingController(
	userService services.UserService,
	settingService services.SettingService,
	jsonWebTokenService services.JsonWebTokenService,
	photoService services.PhotoService,
) *settingController {
	return &settingController{
		userService:         userService,
		settingService:      settingService,
		jsonWebTokenService: jsonWebTokenService,
		photoService:        photoService,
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
	defaultPhotos := []struct {
		attribute,
		tableName,
		previous,
		current string
	}{
		{"seller_default_photo", "users", setting.SellerDefaultPhoto, request.SellerDefaultPhoto},
		{"buyer_default_photo", "users", setting.BuyerDefaultPhoto, request.BuyerDefaultPhoto},
		{"banner_default_photo", "banners", setting.BannerDefaultPhoto, request.BannerDefaultPhoto},
		{"product_category_default_photo", "product_categories", setting.ProductCategoryDefaultPhoto, request.ProductCategoryDefaultPhoto},
		{"product_default_photo", "products", setting.ProductDefaultPhoto, request.ProductDefaultPhoto},
		{"voucher_default_photo", "vouchers", setting.VoucherDefaultPhoto, request.VoucherDefaultPhoto},
		{"recipe_default_photo", "recipes", setting.RecipeDefaultPhoto, request.RecipeDefaultPhoto},
	}
	var filenames []string
	for _, defaultPhoto := range defaultPhotos {
		if defaultPhoto.current != defaultPhoto.previous {
			filenames = append(filenames, defaultPhoto.previous, defaultPhoto.current)
		}
	}
	var photos []*models.Photo
	if len(filenames) > 0 {
		if photos, _, err = q.photoService.FindPhotos(
			ctx,
			models.NewPhotoFilter().
				WithRecordStatuses(models.RecordStatusActive).
				WithTableIDs().
				WithFilenames(filenames...),
		); err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindPhotos")
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(err.Error()).
				JSON(c)
		}
		for _, defaultPhoto := range defaultPhotos {
			if defaultPhoto.current == defaultPhoto.previous {
				continue
			}
			var found bool
			for _, photo := range photos {
				if found = photo.Filename == defaultPhoto.current && photo.TableName == defaultPhoto.tableName; found {
					break
				}
			}
			if !found {
				return helper.NewResponse(fiber.StatusUnprocessableEntity).
					SetMessage(defaultPhoto.attribute + ": not found").
					JSON(c)
			}
		}
	}
	now := time.Now()
	nowNano := models.NanoTime{Time: now}
	request.UpdatedBy = currentUser.ID
	request.UpdatedAt = nowNano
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
	if err = q.settingService.ReplaceDefaultPhotos(ctx, tx, setting, response); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrReplaceDefaultPhotos")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	for _, photo := range photos {
		for _, defaultPhoto := range defaultPhotos {
			if defaultPhoto.current != defaultPhoto.previous &&
				photo.Filename == defaultPhoto.previous &&
				photo.TableName == defaultPhoto.tableName {
				photo.RecordStatus = models.RecordStatusDeleted
				photo.DeletedBy = &currentUser.ID
				photo.DeletedAt = &nowNano
				if _, err = q.photoService.UpdatePhoto(ctx, tx, photo); err != nil {
					helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrUpdatePhoto")
					return helper.NewResponse(fiber.StatusUnprocessableEntity).
						SetMessage(err.Error()).
						JSON(c)
				}
				break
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
		SetData(response).
		JSON(c)
}
