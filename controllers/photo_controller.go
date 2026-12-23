package controllers

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"image"
	"image/jpeg"
	"image/png"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"time"
	"uuid"

	"github.com/gabriel-vasile/mimetype"
	"github.com/gofiber/fiber/v3"
	"github.com/jackc/pgx/v5"
	"github.com/kolesa-team/go-webp/decoder"
	"github.com/kolesa-team/go-webp/encoder"
	"github.com/kolesa-team/go-webp/webp"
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
	buyerKeyAuth := middlewares.KeyAuthMiddleware(models.RoleBuyer, q.userService, q.jsonWebTokenService)
	r.Group("/v1/buyer", buyerKeyAuth).
		Post("/:table_name", q.V1BuyerCreate)
}

// @Summary		Upload a photo (seller)
// @Description	Uploads an image as the raw request body (Content-Type image/jpeg, image/png or image/webp) for a table (e.g.
// @Description	`products`, `users`, `banners`). It is stored as WebP with a 400 px copy for lists (`<name>_thumb.webp`); save
// @Description	the returned `filename` on the record next.
// @Tags			Photos
// @Accept			image/jpeg,image/png,image/webp
// @Produce		json
// @Security		BearerAuth
// @Param			table_name	path		string	true	"the table the photo is for, e.g. products"
// @Param			image		body		string	true	"the image file itself as the request body"
// @Success		201			{object}	helper.Response{data=models.Photo}
// @Failure		401			{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
// @Router			/v1/seller/photos/{table_name} [post]
func (q *photoController) V1SellerCreate(c fiber.Ctx) error {
	return q.createPhoto(c, models.RoleSeller, "PhotoController-V1SellerCreate")
}

// @Summary		Upload a photo (buyer)
// @Description	Uploads an image as the raw request body (Content-Type image/jpeg, image/png or image/webp) for a table (e.g.
// @Description	`products`, `users`, `banners`). It is stored as WebP with a 400 px copy for lists (`<name>_thumb.webp`); save
// @Description	the returned `filename` on the record next.
// @Tags			Photos
// @Accept			image/jpeg,image/png,image/webp
// @Produce		json
// @Security		BearerAuth
// @Param			table_name	path		string	true	"the table the photo is for, e.g. products"
// @Param			image		body		string	true	"the image file itself as the request body"
// @Success		201			{object}	helper.Response{data=models.Photo}
// @Failure		401			{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
// @Router			/v1/buyer/photos/{table_name} [post]
func (q *photoController) V1BuyerCreate(c fiber.Ctx) error {
	return q.createPhoto(c, models.RoleBuyer, "PhotoController-V1BuyerCreate")
}

// createPhoto saves an uploaded JPG/PNG/WEBP (the raw body) as WEBP for a table's photo. Sellers upload for their
// tables; a buyer only uploads their own profile photo (users), which is theirs from the start.
func (q *photoController) createPhoto(c fiber.Ctx, role, ctxt string) (err error) {
	ctx := c.Context()
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	request := &models.Photo{}
	request.TableName = c.Params("table_name")
	if role == models.RoleBuyer {
		if request.TableName != "users" {
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage("table_name: invalid").
				JSON(c)
		}
		request.TableID = &currentUser.ID
	} else if request.TableName != "product_categories" &&
		request.TableName != "banners" &&
		request.TableName != "users" &&
		request.TableName != "products" &&
		request.TableName != "vouchers" &&
		request.TableName != "gifts" &&
		request.TableName != "recipes" &&
		request.TableName != "notifications" &&
		request.TableName != "content_items" &&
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
	location := helper.PhotoLocation(request.Filename)
	tmp, err := os.CreateTemp(filepath.Dir(location), "*.tmp")
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCreateTemp")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(helper.UnexpectedErrorMessage).
			JSON(c)
	}
	tmpFile := tmp.Name()
	defer func() {
		_ = tmp.Close()
		_ = os.Remove(tmpFile)
	}()
	hasher := sha256.New()
	multiWriter := io.MultiWriter(tmp, hasher)
	// the decoded photo, for its small copy
	var decoded image.Image
	switch request.Mimetype {
	case "image/jpeg":
		photo, err := jpeg.Decode(bytes.NewReader(body))
		if err != nil {
			helper.Log(ctx, slog.LevelWarn, err.Error(), ctxt, "ErrDecode")
			return helper.NewResponse(fiber.StatusBadRequest).
				SetMessage("photo: invalid JPG/PNG/WEBP file").
				JSON(c)
		}
		decoded = photo
		options, err := encoder.NewLossyEncoderOptions(encoder.PresetDefault, 80)
		if err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrNewLossyEncoderOptions")
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(helper.UnexpectedErrorMessage).
				JSON(c)
		}
		if err = webp.Encode(multiWriter, photo, options); err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrEncode")
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(helper.UnexpectedErrorMessage).
				JSON(c)
		}
	case "image/png":
		photo, err := png.Decode(bytes.NewReader(body))
		if err != nil {
			helper.Log(ctx, slog.LevelWarn, err.Error(), ctxt, "ErrDecode")
			return helper.NewResponse(fiber.StatusBadRequest).
				SetMessage("photo: invalid JPG/PNG/WEBP file").
				JSON(c)
		}
		decoded = photo
		options, err := encoder.NewLossyEncoderOptions(encoder.PresetDefault, 80)
		if err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrNewLossyEncoderOptions")
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(helper.UnexpectedErrorMessage).
				JSON(c)
		}
		if err = webp.Encode(multiWriter, photo, options); err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrEncode")
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(helper.UnexpectedErrorMessage).
				JSON(c)
		}
	default:
		if decoded, err = webp.Decode(bytes.NewReader(body), &decoder.Options{}); err != nil {
			helper.Log(ctx, slog.LevelWarn, err.Error(), ctxt, "ErrDecode")
			return helper.NewResponse(fiber.StatusBadRequest).
				SetMessage("photo: invalid JPG/PNG/WEBP file").
				JSON(c)
		}
		if _, err = multiWriter.Write(body); err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrWrite")
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(helper.UnexpectedErrorMessage).
				JSON(c)
		}
	}
	if err = tmp.Sync(); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrSync")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(helper.UnexpectedErrorMessage).
			JSON(c)
	}
	fileInfo, err := tmp.Stat()
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrStat")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(helper.UnexpectedErrorMessage).
			JSON(c)
	}
	request.Bytesize = fileInfo.Size()
	if err = tmp.Close(); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrClose")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(helper.UnexpectedErrorMessage).
			JSON(c)
	}
	if err = os.Chmod(tmpFile, 0644); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrChmod")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(helper.UnexpectedErrorMessage).
			JSON(c)
	}
	if err = os.Rename(tmpFile, location); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrRename")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(helper.UnexpectedErrorMessage).
			JSON(c)
	}
	// the small copy for lists and tiles; without one, clients show the photo itself
	thumbnailLocation := helper.PhotoLocation(helper.PhotoThumbnailFilename(request.Filename))
	committed := false
	defer func() {
		if !committed {
			_ = os.Remove(location)
			_ = os.Remove(thumbnailLocation)
		}
	}()
	thumbnailOptions, err := encoder.NewLossyEncoderOptions(encoder.PresetDefault, 75)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrNewLossyEncoderOptions")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(helper.UnexpectedErrorMessage).
			JSON(c)
	}
	var thumbnail bytes.Buffer
	if err = webp.Encode(&thumbnail, helper.Thumbnail(decoded, helper.PhotoThumbnailWidth), thumbnailOptions); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrEncodeThumbnail")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(helper.UnexpectedErrorMessage).
			JSON(c)
	}
	if err = os.WriteFile(thumbnailLocation, thumbnail.Bytes(), 0644); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrWriteFileThumbnail")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(helper.UnexpectedErrorMessage).
			JSON(c)
	}
	now := time.Now()
	nowNano := models.NanoTime{Time: now}
	createdBy := currentUser.ID
	request.RecordStatus = models.RecordStatusActive
	request.Mimetype = "image/webp"
	request.Checksum = hex.EncodeToString(hasher.Sum(nil))
	request.CreatedBy = createdBy
	request.CreatedAt = nowNano
	request.UpdatedBy = createdBy
	request.UpdatedAt = nowNano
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
	response, err := q.photoService.CreatePhoto(ctx, tx, request)
	if err != nil {
		helper.LogError(ctx, err, ctxt, "ErrCreatePhoto")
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
	committed = true
	return helper.NewResponse(fiber.StatusCreated).
		SetMessage("photo created successfully").
		SetData(response).
		JSON(c)
}
