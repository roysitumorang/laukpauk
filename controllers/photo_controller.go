package controllers

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"log/slog"
	"time"
	"uuid"

	"github.com/gabriel-vasile/mimetype"
	"github.com/gofiber/fiber/v3"
	"github.com/jackc/pgx/v5"
	"github.com/roysitumorang/laukpauk/helper"
	"github.com/roysitumorang/laukpauk/middlewares"
	"github.com/roysitumorang/laukpauk/models"
	"github.com/roysitumorang/laukpauk/repositories"
	"github.com/roysitumorang/laukpauk/services"
)

type photoController struct {
	photoService        services.PhotoService
	userService         services.UserService
	jsonWebTokenService services.JsonWebTokenService
}

func NewPhotoController(
	photoService services.PhotoService,
	userService services.UserService,
	jsonWebTokenService services.JsonWebTokenService,
) *photoController {
	return &photoController{
		photoService:        photoService,
		userService:         userService,
		jsonWebTokenService: jsonWebTokenService,
	}
}

func (q *photoController) Mount(r fiber.Router) {
	sellerKeyAuth := middlewares.KeyAuthMiddleware(models.RoleSeller, q.userService, q.jsonWebTokenService)
	r.Group("/v1/seller", sellerKeyAuth).
		Post("/:table_name", q.V1SellerCreate)
}

func (q *photoController) V1SellerCreate(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "PhotoController-V1SellerCreate"
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	request := &models.Photo{}
	request.TableName = c.Params("table_name")
	if request.TableName != "product_categories" {
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage("table_name: invalid").
			JSON(c)
	}
	body := c.Body()
	if request.Bytesize = int64(len(body)); request.Bytesize == 0 {
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage("photo: is required").
			JSON(c)
	}
	request.Mimetype = mimetype.Detect(body).String()
	if request.Mimetype != "image/jpeg" &&
		request.Mimetype != "image/png" &&
		request.Mimetype != "image/webp" {
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage("photo: invalid JPG/PNG/WEBP file").
			JSON(c)
	}
	checksum := sha256.Sum256(body)
	request.Checksum = hex.EncodeToString(checksum[:])
	for {
		request.Filename = helper.Sprintf("%s.webp", uuid.NewV4().String())
		_, err = q.photoService.FindPhoto(
			ctx,
			models.NewPhotoFilter().
				WithFilenames(request.Filename),
		)
		if errors.Is(err, models.ErrPhotoNotFound) {
			err = nil
			break
		}
		if err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindPhoto")
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(err.Error()).
				JSON(c)
		}
	}
	if err = helper.SavePhoto(body, request.Mimetype, request.Filename); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrSavePhoto")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	now := time.Now()
	nowNano := models.NanoTime{Time: now}
	createdBy := currentUser.ID
	request.RecordStatus = models.RecordStatusActive
	request.Mimetype = "image/webp"
	request.CreatedBy = createdBy
	request.CreatedAt = nowNano
	request.UpdatedBy = createdBy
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
	response, err := q.photoService.CreatePhoto(ctx, tx, request)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCreatePhoto")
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
		SetMessage("photo created successfully").
		SetData(response).
		JSON(c)
}
