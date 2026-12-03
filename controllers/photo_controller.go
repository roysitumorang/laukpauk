package controllers

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"log/slog"
	"os"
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
	if request.TableName != "product_categories" &&
		request.TableName != "banners" &&
		request.TableName != "users" &&
		request.TableName != "products" &&
		request.TableName != "vouchers" &&
		request.TableName != "recipes" &&
		request.TableName != "notifications" &&
		request.TableName != "setting" {
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage("table_name: invalid").
			JSON(c)
	}
	body := c.Body()
	if len(body) == 0 {
		return helper.NewResponse(fiber.StatusBadRequest).
			SetMessage("photo: is required").
			JSON(c)
	}
	request.Mimetype = mimetype.Detect(body).String()
	if request.Mimetype != "image/jpeg" &&
		request.Mimetype != "image/png" &&
		request.Mimetype != "image/webp" {
		return helper.NewResponse(fiber.StatusBadRequest).
			SetMessage("photo: invalid JPG/PNG/WEBP file").
			JSON(c)
	}
	request.Filename = helper.Sprintf("%s.webp", uuid.NewV4().String())
	dst := helper.PhotoLocation(request.Filename)
	if err = os.WriteFile(dst, body, 0644); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrWriteFile")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	committed := false
	defer func() {
		if !committed {
			_ = os.Remove(dst)
		}
	}()
	switch request.Mimetype {
	case "image/jpeg":
		if err = helper.Jpeg2Webp(dst, dst); err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrJpeg2Webp")
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(err.Error()).
				JSON(c)
		}
	case "image/png":
		if err = helper.Png2Webp(dst, dst); err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrPng2Webp")
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(err.Error()).
				JSON(c)
		}
	}
	if err = os.Chmod(dst, 0644); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrChmod")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	file, err := os.Open(dst)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrOpen")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	defer func() {
		_ = file.Close()
	}()
	buffer := make([]byte, 512)
	n, err := io.ReadFull(file, buffer)
	if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
		err = nil
	}
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrReadFull")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	hasher := sha256.New()
	_, _ = hasher.Write(buffer[:n])
	remainingBytes, err := io.Copy(hasher, file)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCopy")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	now := time.Now()
	nowNano := models.NanoTime{Time: now}
	createdBy := currentUser.ID
	request.RecordStatus = models.RecordStatusActive
	request.Mimetype = "image/webp"
	request.Bytesize = int64(n) + remainingBytes
	request.Checksum = hex.EncodeToString(hasher.Sum(nil))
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
	committed = true
	return helper.NewResponse(fiber.StatusCreated).
		SetMessage("photo created successfully").
		SetData(response).
		JSON(c)
}
