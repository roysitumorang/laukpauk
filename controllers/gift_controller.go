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

// Gifts (legacy gift): the seller adds, edits and deletes them; buyers see the ones valid now while
// setting.gift_enabled. A cart gets one on its changes (CartService), and the order takes it.
type giftController struct {
	giftService         services.GiftService
	settingService      services.SettingService
	photoService        services.PhotoService
	jsonWebTokenService services.JsonWebTokenService
	userService         services.UserService
}

func NewGiftController(
	giftService services.GiftService,
	settingService services.SettingService,
	photoService services.PhotoService,
	jsonWebTokenService services.JsonWebTokenService,
	userService services.UserService,
) *giftController {
	return &giftController{
		giftService:         giftService,
		settingService:      settingService,
		photoService:        photoService,
		jsonWebTokenService: jsonWebTokenService,
		userService:         userService,
	}
}

func (q *giftController) Mount(r fiber.Router) {
	sellerKeyAuth := middlewares.KeyAuthMiddleware(models.RoleSeller, q.userService, q.jsonWebTokenService)
	r.Group("/v1/seller", sellerKeyAuth).
		Get("", q.V1SellerIndex).
		Post("", q.V1SellerCreate).
		Get("/:id", q.V1SellerShow).
		Put("/:id", q.V1SellerUpdate).
		Delete("/:id", q.V1SellerDelete)
	buyerKeyAuth := middlewares.KeyAuthMiddleware(models.RoleBuyer, q.userService, q.jsonWebTokenService)
	r.Group("/v1/buyer", buyerKeyAuth).
		Get("", q.V1BuyerIndex).
		Get("/:id", q.V1BuyerShow)
}

// @Summary		List gifts
// @Description	Gifts given with orders.
// @Tags			Seller: Gifts
// @Produce		json
// @Security		BearerAuth
// @Param			limit	query		integer	false	"rows per page, 1–100 (default 10)"
// @Param			page	query		integer	false	"page number, from 1 (default 1)"
// @Param			q		query		string	false	"search keyword"
// @Param			sort_by	query		string	false	"field:direction, e.g. id:desc (repeatable)"
// @Success		200		{object}	helper.Response{data=models.Pagination{rows=[]models.Gift}}
// @Failure		401		{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
// @Failure		422		{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
// @Router			/v1/seller/gifts [get]
func (q *giftController) V1SellerIndex(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "GiftController-V1SellerIndex"
	request, err := sanitizers.FindGifts(ctx, c)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindGifts")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	rows, pagination, err := q.giftService.FindGifts(ctx, request.WithRecordStatuses(models.RecordStatusActive))
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindGifts")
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

// findActiveGift answers the active gift of the :id param, or a 404 response
func (q *giftController) findActiveGift(c fiber.Ctx, ctxt string, filter *models.GiftFilter) (*models.Gift, error) {
	ctx := c.Context()
	giftID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return nil, helper.NewResponse(fiber.StatusNotFound).
			SetMessage(models.ErrGiftNotFound.Error()).
			JSON(c)
	}
	gift, err := q.giftService.FindGift(ctx, filter.WithRecordStatuses(models.RecordStatusActive).WithGiftIDs(giftID))
	if errors.Is(err, models.ErrGiftNotFound) {
		return nil, helper.NewResponse(fiber.StatusNotFound).
			SetMessage(err.Error()).
			JSON(c)
	}
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindGift")
		return nil, helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	return gift, nil
}

// @Summary		Show a gift
// @Description	One gift.
// @Tags			Seller: Gifts
// @Produce		json
// @Security		BearerAuth
// @Param			id	path		string	true	"the record's id (uuid)"
// @Success		200	{object}	helper.Response{data=models.Gift}
// @Failure		401	{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
// @Router			/v1/seller/gifts/{id} [get]
func (q *giftController) V1SellerShow(c fiber.Ctx) (err error) {
	gift, err := q.findActiveGift(c, "GiftController-V1SellerShow", models.NewGiftFilter())
	if gift == nil {
		return err
	}
	return helper.NewResponse(fiber.StatusOK).
		SetData(gift).
		JSON(c)
}

// @Summary		Add a gift
// @Description	A gift goes free with an order whose items reach `minimum_purchase`, between `valid_from` and `valid_until`,
// @Description	up to `quota` orders. Gifts are switched on in the settings.
// @Tags			Seller: Gifts
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			body	body		models.Gift	true	"the request"
// @Success		201		{object}	helper.Response{data=models.Gift}
// @Failure		401		{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
// @Failure		422		{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
// @Router			/v1/seller/gifts [post]
func (q *giftController) V1SellerCreate(c fiber.Ctx) (err error) {
	return q.save(c, nil)
}

// @Summary		Edit a gift
// @Description	A gift goes free with an order whose items reach `minimum_purchase`, between `valid_from` and `valid_until`,
// @Description	up to `quota` orders. Gifts are switched on in the settings. The whole record is sent.
// @Tags			Seller: Gifts
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			id		path		string		true	"the record's id (uuid)"
// @Param			body	body		models.Gift	true	"the request"
// @Success		200		{object}	helper.Response{data=models.Gift}
// @Failure		401		{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
// @Failure		422		{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
// @Router			/v1/seller/gifts/{id} [put]
func (q *giftController) V1SellerUpdate(c fiber.Ctx) (err error) {
	gift, err := q.findActiveGift(c, "GiftController-V1SellerUpdate", models.NewGiftFilter())
	if gift == nil {
		return err
	}
	return q.save(c, gift)
}

// save creates a gift (current nil) or updates current, and links its photo (an uploaded photo of the gifts table)
// to it, deleting the one it replaced
func (q *giftController) save(c fiber.Ctx, current *models.Gift) (err error) {
	ctx := c.Context()
	ctxt := "GiftController-save"
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	request, statusCode, err := sanitizers.ValidateGift(ctx, c)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrValidateGift")
		return helper.NewResponse(statusCode).
			SetMessage(err.Error()).
			JSON(c)
	}
	now := models.NanoTime{Time: time.Now()}
	request.RecordStatus = models.RecordStatusActive
	request.UpdatedBy = currentUser.ID
	request.UpdatedAt = now
	request.DeletedBy = nil
	request.DeletedAt = nil
	var oldPhoto *string
	if current == nil {
		request.CreatedBy = currentUser.ID
		request.CreatedAt = now
	} else {
		request.ID = current.ID
		request.CreatedBy = current.CreatedBy
		request.CreatedAt = current.CreatedAt
		oldPhoto = current.Photo
	}
	photoChanged := !equalPhotos(oldPhoto, request.Photo)
	var filenames []string
	if photoChanged {
		if oldPhoto != nil {
			filenames = append(filenames, *oldPhoto)
		}
		if request.Photo != nil {
			filenames = append(filenames, *request.Photo)
		}
	}
	var photos []*models.Photo
	if len(filenames) > 0 {
		filter := models.NewPhotoFilter().
			WithRecordStatuses(models.RecordStatusActive).
			WithTableNames("gifts").
			WithFilenames(filenames...)
		if current == nil {
			filter.WithTableIDs()
		} else {
			filter.WithTableIDs(current.ID)
		}
		if photos, _, err = q.photoService.FindPhotos(ctx, filter); err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindPhotos")
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(err.Error()).
				JSON(c)
		}
		if request.Photo != nil {
			var found bool
			for _, photo := range photos {
				if found = photo.Filename == *request.Photo; found {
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
	var saved *models.Gift
	if current == nil {
		saved, err = q.giftService.CreateGift(ctx, tx, request)
	} else {
		saved, err = q.giftService.UpdateGift(ctx, tx, request)
	}
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrSaveGift")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	for _, photo := range photos {
		if saved.Photo == nil || photo.Filename != *saved.Photo {
			photo.RecordStatus = models.RecordStatusDeleted
			photo.DeletedBy = &currentUser.ID
			photo.DeletedAt = &now
		} else if photo.TableID == nil {
			photo.TableID = &saved.ID
			photo.UpdatedBy = currentUser.ID
			photo.UpdatedAt = now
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
	if current == nil {
		return helper.NewResponse(fiber.StatusCreated).
			SetMessage("gift created successfully").
			SetData(saved).
			JSON(c)
	}
	return helper.NewResponse(fiber.StatusOK).
		SetMessage("gift updated successfully").
		SetData(saved).
		JSON(c)
}

func equalPhotos(a, b *string) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
}

// V1SellerDelete deletes the gift (record_status): carts holding it lose it at their next change, and orders keep
// their copy.
//
//	@Summary		Delete a gift
//	@Description	Deletes a gift (soft delete: it leaves the lists).
//	@Tags			Seller: Gifts
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id	path		string	true	"the record's id (uuid)"
//	@Success		200	{object}	helper.Response{data=models.Gift}
//	@Failure		401	{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
//	@Failure		422	{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
//	@Router			/v1/seller/gifts/{id} [delete]
func (q *giftController) V1SellerDelete(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "GiftController-V1SellerDelete"
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	gift, err := q.findActiveGift(c, ctxt, models.NewGiftFilter())
	if gift == nil {
		return err
	}
	now := models.NanoTime{Time: time.Now()}
	gift.RecordStatus = models.RecordStatusDeleted
	gift.UpdatedBy = currentUser.ID
	gift.UpdatedAt = now
	gift.DeletedBy = &currentUser.ID
	gift.DeletedAt = &now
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
	saved, err := q.giftService.UpdateGift(ctx, tx, gift)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrUpdateGift")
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
		SetMessage("gift deleted successfully").
		SetData(saved).
		JSON(c)
}

// giftsEnabled answers setting.gift_enabled, or an error response
func (q *giftController) giftsEnabled(c fiber.Ctx, ctxt string) (bool, error) {
	ctx := c.Context()
	setting, err := q.settingService.FindSetting(ctx)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindSetting")
		return false, helper.NewResponse(fiber.StatusBadRequest).
			SetMessage(err.Error()).
			JSON(c)
	}
	return setting.GiftEnabled, nil
}

// V1BuyerIndex lists the gifts valid now, the lowest minimum purchase first (legacy Gift/getGift); none while gifts
// are off
//
//	@Summary		Gifts
//	@Description	The gifts valid now, the lowest minimum purchase first: an order whose items reach a gift's `minimum_purchase`
//	@Description	gets it free. Empty while gifts are off (setting).
//	@Tags			Checkout
//	@Produce		json
//	@Security		BearerAuth
//	@Success		200	{object}	helper.Response{data=[]models.Gift}
//	@Failure		400	{object}	helper.Response	"the request can't be read: a missing or invalid field or parameter (message says which)"
//	@Failure		401	{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
//	@Router			/v1/buyer/gifts [get]
func (q *giftController) V1BuyerIndex(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "GiftController-V1BuyerIndex"
	enabled, err := q.giftsEnabled(c, ctxt)
	if err != nil {
		return err
	}
	response := []*models.Gift{}
	if !enabled {
		return helper.NewResponse(fiber.StatusOK).
			SetData(response).
			JSON(c)
	}
	gifts, _, err := q.giftService.FindGifts(
		ctx,
		models.NewGiftFilter().
			WithRecordStatuses(models.RecordStatusActive).
			WithValidAt(models.NanoTime{Time: time.Now()}).
			WithSortings(
				models.Sorting{Field: models.GiftSortingFieldMinimumPurchase, Direction: models.SortingDirectionAsc},
				models.Sorting{Field: "created_at", Direction: models.SortingDirectionAsc},
			),
	)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindGifts")
		return helper.NewResponse(fiber.StatusBadRequest).
			SetMessage(err.Error()).
			JSON(c)
	}
	response = append(response, gifts...)
	return helper.NewResponse(fiber.StatusOK).
		SetData(response).
		JSON(c)
}

// @Summary		Show a gift
// @Description	One gift valid now.
// @Tags			Checkout
// @Produce		json
// @Security		BearerAuth
// @Param			id	path		string	true	"the record's id (uuid)"
// @Success		200	{object}	helper.Response{data=models.Gift}
// @Failure		401	{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
// @Failure		404	{object}	helper.Response	"not found"
// @Router			/v1/buyer/gifts/{id} [get]
func (q *giftController) V1BuyerShow(c fiber.Ctx) (err error) {
	ctxt := "GiftController-V1BuyerShow"
	enabled, err := q.giftsEnabled(c, ctxt)
	if err != nil {
		return err
	}
	if !enabled {
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(models.ErrGiftNotFound.Error()).
			JSON(c)
	}
	gift, err := q.findActiveGift(c, ctxt, models.NewGiftFilter().WithValidAt(models.NanoTime{Time: time.Now()}))
	if gift == nil {
		return err
	}
	return helper.NewResponse(fiber.StatusOK).
		SetData(gift).
		JSON(c)
}
