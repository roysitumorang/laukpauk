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

type voucherController struct {
	voucherService      services.VoucherService
	jsonWebTokenService services.JsonWebTokenService
	userService         services.UserService
	transactionService  services.TransactionService
	settingService      services.SettingService
	photoService        services.PhotoService
}

func NewVoucherController(
	voucherService services.VoucherService,
	jsonWebTokenService services.JsonWebTokenService,
	userService services.UserService,
	transactionService services.TransactionService,
	settingService services.SettingService,
	photoService services.PhotoService,
) *voucherController {
	return &voucherController{
		voucherService:      voucherService,
		jsonWebTokenService: jsonWebTokenService,
		userService:         userService,
		transactionService:  transactionService,
		settingService:      settingService,
		photoService:        photoService,
	}
}

func (q *voucherController) Mount(r fiber.Router) {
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

// @Summary		List vouchers
// @Description	Vouchers.
// @Tags			Seller: Vouchers
// @Produce		json
// @Security		BearerAuth
// @Param			limit		query		integer	false	"rows per page, 1–100 (default 10)"
// @Param			page		query		integer	false	"page number, from 1 (default 1)"
// @Param			purchase	query		integer	false	"the cart total in rupiah: vouchers whose minimum purchase it reaches come first"
// @Param			q			query		string	false	"search keyword"
// @Param			sort_by		query		string	false	"field:direction, e.g. id:desc (repeatable)"
// @Success		200			{object}	helper.Response{data=models.Pagination{rows=[]models.Voucher}}
// @Failure		401			{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
// @Failure		422			{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
// @Router			/v1/seller/vouchers [get]
func (q *voucherController) V1SellerIndex(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "VoucherController-V1SellerIndex"
	pagination := new(models.Pagination)
	request, err := sanitizers.FindVouchers(ctx, c)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindVouchers")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	rows, pagination, err := q.voucherService.FindVouchers(
		c,
		request.WithRecordStatuses(models.RecordStatusActive),
	)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindVouchers")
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

// @Summary		Add a voucher
// @Description	A voucher (`voucher_type` 0 delivery, 1 shopping) takes `discount` off orders whose eligible items reach
// @Description	`minimum_purchase`, between its dates and daily times, up to `quota_per_buyer` uses; `target_audience` all
// @Description	buyers, new buyers, loyal buyers or early shoppers; `excluded_product_ids` don't count toward the minimum and get no discount.
// @Tags			Seller: Vouchers
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			body	body		models.Voucher	true	"the request"
// @Success		201		{object}	helper.Response{data=models.Voucher}
// @Failure		401		{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
// @Failure		422		{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
// @Router			/v1/seller/vouchers [post]
func (q *voucherController) V1SellerCreate(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "VoucherController-V1SellerCreate"
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	now := time.Now().In(time.Local)
	request, statusCode, err := sanitizers.ValidateVoucher(ctx, c)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrValidateVoucher")
		return helper.NewResponse(statusCode).
			SetMessage(err.Error()).
			JSON(c)
	}
	if request.Code != nil {
		voucher, err := q.voucherService.FindVoucher(
			ctx,
			models.NewVoucherFilter().
				WithCodes(*request.Code),
		)
		if err != nil && !errors.Is(err, models.ErrVoucherNotFound) {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindVoucher")
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(err.Error()).
				JSON(c)
		}
		if voucher != nil {
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(models.ErrUniqueVoucherCodeViolation.Error()).
				JSON(c)
		}
	}
	createdBy := currentUser.ID
	request.RecordStatus = models.RecordStatusActive
	request.CreatedBy = createdBy
	request.CreatedAt = models.NanoTime{Time: now}
	request.UpdatedBy = createdBy
	request.UpdatedAt = models.NanoTime{Time: now}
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
	if request.Photo != setting.VoucherDefaultPhoto {
		filenames = append(filenames, request.Photo)
	}
	var photos []*models.Photo
	if len(filenames) > 0 {
		if photos, _, err = q.photoService.FindPhotos(
			ctx,
			models.NewPhotoFilter().
				WithRecordStatuses(models.RecordStatusActive).
				WithTableNames("vouchers").
				WithTableIDs().
				WithFilenames(filenames...),
		); err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindPhotos")
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(err.Error()).
				JSON(c)
		}
		if request.Photo != setting.VoucherDefaultPhoto {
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
	saved, err := q.voucherService.CreateVoucher(ctx, tx, request)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCreateVoucher")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	nowNano := models.NanoTime{Time: time.Now()}
	request.ID = saved.ID
	if err = q.voucherService.ReplaceExcludedProducts(ctx, tx, request, nowNano); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrReplaceExcludedProducts")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	for _, photo := range photos {
		if photo.Filename != saved.Photo {
			photo.RecordStatus = models.RecordStatusDeleted
			photo.DeletedBy = &currentUser.ID
			photo.DeletedAt = &nowNano
		} else if photo.TableID == nil {
			photo.TableID = &saved.ID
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
	if err = q.voucherService.FindExcludedProducts(ctx, saved); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindExcludedProducts")
	}
	return helper.NewResponse(fiber.StatusCreated).
		SetMessage("voucher created successfully").
		SetData(saved).
		JSON(c)
}

// @Summary		Show a voucher
// @Description	One voucher.
// @Tags			Seller: Vouchers
// @Produce		json
// @Security		BearerAuth
// @Param			id	path		string	true	"the record's id (uuid)"
// @Success		200	{object}	helper.Response{data=models.Voucher}
// @Failure		401	{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
// @Failure		404	{object}	helper.Response	"not found"
// @Failure		422	{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
// @Router			/v1/seller/vouchers/{id} [get]
func (q *voucherController) V1SellerShow(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "VoucherController-V1SellerShow"
	voucherID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrParse")
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(models.ErrVoucherNotFound.Error()).
			JSON(c)
	}
	voucher, err := q.voucherService.FindVoucher(
		ctx,
		models.NewVoucherFilter().
			WithRecordStatuses(models.RecordStatusActive).
			WithVoucherIDs(voucherID),
	)
	if errors.Is(err, models.ErrVoucherNotFound) {
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(err.Error()).
			JSON(c)
	}
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindVoucher")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	if err = q.voucherService.FindExcludedProducts(ctx, voucher); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindExcludedProducts")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	return helper.NewResponse(fiber.StatusOK).
		SetData(voucher).
		JSON(c)
}

// @Summary		Edit a voucher
// @Description	A voucher (`voucher_type` 0 delivery, 1 shopping) takes `discount` off orders whose eligible items reach
// @Description	`minimum_purchase`, between its dates and daily times, up to `quota_per_buyer` uses; `target_audience` all
// @Description	buyers, new buyers, loyal buyers or early shoppers; `excluded_product_ids` don't count toward the minimum and get no discount.
// @Description	The whole record is sent.
// @Tags			Seller: Vouchers
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			id		path		string			true	"the record's id (uuid)"
// @Param			body	body		models.Voucher	true	"the request"
// @Success		200		{object}	helper.Response{data=models.Voucher}
// @Failure		401		{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
// @Failure		404		{object}	helper.Response	"not found"
// @Failure		422		{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
// @Router			/v1/seller/vouchers/{id} [put]
func (q *voucherController) V1SellerUpdate(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "VoucherController-V1SellerUpdate"
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	voucherID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrParse")
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(models.ErrVoucherNotFound.Error()).
			JSON(c)
	}
	voucher, err := q.voucherService.FindVoucher(
		ctx,
		models.NewVoucherFilter().
			WithRecordStatuses(models.RecordStatusActive).
			WithVoucherIDs(voucherID),
	)
	if errors.Is(err, models.ErrVoucherNotFound) {
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(err.Error()).
			JSON(c)
	}
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindVoucher")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	request, statusCode, err := sanitizers.ValidateVoucher(ctx, c)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrValidateVoucher")
		return helper.NewResponse(statusCode).
			SetMessage(err.Error()).
			JSON(c)
	}
	if voucher.Code != nil && request.Code != nil && *voucher.Code != *request.Code {
		otherVoucher, err := q.voucherService.FindVoucher(
			ctx,
			models.NewVoucherFilter().
				WithCodes(*request.Code).
				WithExcludedVoucherIDs(voucher.ID),
		)
		if err != nil && !errors.Is(err, models.ErrVoucherNotFound) {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindVoucher")
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(err.Error()).
				JSON(c)
		}
		if otherVoucher != nil {
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(models.ErrUniqueVoucherCodeViolation.Error()).
				JSON(c)
		}
	}
	request.ID = voucher.ID
	request.RecordStatus = voucher.RecordStatus
	request.UpdatedBy = currentUser.ID
	request.UpdatedAt = models.NanoTime{Time: time.Now()}
	request.DeletedBy = nil
	request.DeletedAt = nil
	request.DeletionReason = nil
	request.UserIDs = voucher.UserIDs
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
	if voucher.Photo != setting.VoucherDefaultPhoto {
		filenames = append(filenames, voucher.Photo)
	}
	if request.Photo != setting.VoucherDefaultPhoto &&
		request.Photo != voucher.Photo {
		filenames = append(filenames, request.Photo)
	}
	var photos []*models.Photo
	if len(filenames) > 0 {
		if photos, _, err = q.photoService.FindPhotos(
			ctx,
			models.NewPhotoFilter().
				WithRecordStatuses(models.RecordStatusActive).
				WithTableNames("vouchers").
				WithTableIDs(voucher.ID).
				WithFilenames(filenames...),
		); err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindPhotos")
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(err.Error()).
				JSON(c)
		}
		if request.Photo != setting.VoucherDefaultPhoto {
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
	saved, err := q.voucherService.UpdateVoucher(ctx, tx, request)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrUpdateVoucher")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	if err = q.voucherService.ReplaceExcludedProducts(ctx, tx, request, request.UpdatedAt); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrReplaceExcludedProducts")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	if saved.Photo != voucher.Photo {
		nowNano := models.NanoTime{Time: time.Now()}
		for _, photo := range photos {
			if photo.Filename != saved.Photo {
				photo.RecordStatus = models.RecordStatusDeleted
				photo.DeletedBy = &currentUser.ID
				photo.DeletedAt = &nowNano
			} else if photo.TableID == nil {
				photo.TableID = &saved.ID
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
	if err = q.voucherService.FindExcludedProducts(ctx, saved); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindExcludedProducts")
	}
	return helper.NewResponse(fiber.StatusOK).
		SetMessage("voucher updated successfully").
		SetData(saved).
		JSON(c)
}

// @Summary		Delete a voucher
// @Description	Deletes a voucher (soft delete: it leaves the lists).
// @Tags			Seller: Vouchers
// @Produce		json
// @Security		BearerAuth
// @Param			id	path		string	true	"the record's id (uuid)"
// @Success		200	{object}	helper.Response{data=models.Voucher}
// @Failure		401	{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
// @Failure		404	{object}	helper.Response	"not found"
// @Failure		422	{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
// @Router			/v1/seller/vouchers/{id} [delete]
func (q *voucherController) V1SellerDelete(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "VoucherController-V1SellerDelete"
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	voucherID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrParse")
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(models.ErrVoucherNotFound.Error()).
			JSON(c)
	}
	voucher, err := q.voucherService.FindVoucher(
		ctx,
		models.NewVoucherFilter().
			WithRecordStatuses(models.RecordStatusActive).
			WithVoucherIDs(voucherID),
	)
	if err != nil && !errors.Is(err, models.ErrVoucherNotFound) {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindVoucher")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	if voucher == nil {
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(models.ErrVoucherNotFound.Error()).
			JSON(c)
	}
	request := voucher
	if request.Code != nil {
		request.DeletedCode = new(*request.Code)
	}
	request.Code = nil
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
	saved, err := q.voucherService.UpdateVoucher(ctx, tx, request)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrUpdateVoucher")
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
		SetMessage("voucher deleted successfully").
		SetData(saved).
		JSON(c)
}

// @Summary		Vouchers I can use
// @Description	Vouchers valid now for this buyer, with how many uses are left (`quota_per_buyer`) and the products they
// @Description	exclude. `purchase` (the cart total) puts those it reaches first.
// @Tags			Vouchers
// @Produce		json
// @Security		BearerAuth
// @Param			limit		query		integer	false	"rows per page, 1–100 (default 10)"
// @Param			page		query		integer	false	"page number, from 1 (default 1)"
// @Param			purchase	query		integer	false	"the cart total in rupiah: vouchers whose minimum purchase it reaches come first"
// @Param			q			query		string	false	"search keyword"
// @Param			sort_by		query		string	false	"field:direction, e.g. id:desc (repeatable)"
// @Success		200			{object}	helper.Response{data=[]models.Voucher}
// @Failure		400			{object}	helper.Response	"the request can't be read: a missing or invalid field or parameter (message says which)"
// @Failure		401			{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
// @Router			/v1/buyer/vouchers [get]
func (q *voucherController) V1BuyerIndex(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "VoucherController-V1BuyerIndex"
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	request, err := sanitizers.FindVouchers(ctx, c)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindVouchers")
		return helper.NewResponse(fiber.StatusBadRequest).
			SetMessage(err.Error()).
			JSON(c)
	}
	now := time.Now()
	vouchers, _, err := q.voucherService.FindVouchers(
		ctx,
		request.WithRecordStatuses(models.RecordStatusActive).
			WithUserIDs(currentUser.ID).
			WithTransactionDatetime(now),
	)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindVouchers")
		return helper.NewResponse(fiber.StatusBadRequest).
			SetMessage(err.Error()).
			JSON(c)
	}
	n := len(vouchers)
	var response []*models.Voucher
	if n == 0 {
		return helper.NewResponse(fiber.StatusOK).
			SetData(response).
			JSON(c)
	}
	voucherIDs := make([]uuid.UUID, n)
	for i := range vouchers {
		voucherIDs[i] = vouchers[i].ID
	}
	mapVouchersUsages, err := q.transactionService.FindVouchersUsages(
		ctx,
		currentUser.ID,
		voucherIDs...,
	)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindVouchersUsages")
		return helper.NewResponse(fiber.StatusBadRequest).
			SetMessage(err.Error()).
			JSON(c)
	}
	for _, voucher := range vouchers {
		if voucher.Usages = mapVouchersUsages[voucher.ID]; voucher.Usages < voucher.QuotaPerBuyer {
			response = append(response, voucher)
		}
	}
	// the app checks a voucher against the cart: the items of these products don't count
	if err = q.voucherService.FindExcludedProductIDs(ctx, response); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindExcludedProductIDs")
		return helper.NewResponse(fiber.StatusBadRequest).
			SetMessage(err.Error()).
			JSON(c)
	}
	return helper.NewResponse(fiber.StatusOK).
		SetData(response).
		JSON(c)
}

// @Summary		Show a voucher
// @Description	One voucher with its rules: `minimum_purchase` (excluded products don't count toward it), `discount`, dates
// @Description	and the excluded products.
// @Tags			Vouchers
// @Produce		json
// @Security		BearerAuth
// @Param			id	path		string	true	"the record's id (uuid)"
// @Success		200	{object}	helper.Response{data=models.Voucher}
// @Failure		400	{object}	helper.Response	"the request can't be read: a missing or invalid field or parameter (message says which)"
// @Failure		401	{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
// @Failure		404	{object}	helper.Response	"not found"
// @Router			/v1/buyer/vouchers/{id} [get]
func (q *voucherController) V1BuyerShow(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "VoucherController-V1BuyerShow"
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	voucherID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrParse")
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(models.ErrVoucherNotFound.Error()).
			JSON(c)
	}
	now := time.Now()
	response, err := q.voucherService.FindVoucher(
		ctx,
		models.NewVoucherFilter().
			WithRecordStatuses(models.RecordStatusActive).
			WithUserIDs(currentUser.ID).
			WithTransactionDatetime(now).
			WithVoucherIDs(voucherID),
	)
	if errors.Is(err, models.ErrVoucherNotFound) {
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(models.ErrVoucherNotFound.Error()).
			JSON(c)
	}
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindVoucher")
		return helper.NewResponse(fiber.StatusBadRequest).
			SetMessage(err.Error()).
			JSON(c)
	}
	mapVouchersUsages, err := q.transactionService.FindVouchersUsages(
		ctx,
		currentUser.ID,
		response.ID,
	)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindVouchersUsages")
		return helper.NewResponse(fiber.StatusBadRequest).
			SetMessage(err.Error()).
			JSON(c)
	}
	if response.Usages = mapVouchersUsages[response.ID]; response.Usages >= response.QuotaPerBuyer {
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(models.ErrVoucherNotFound.Error()).
			JSON(c)
	}
	if err = q.voucherService.FindExcludedProducts(ctx, response); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindExcludedProducts")
		return helper.NewResponse(fiber.StatusBadRequest).
			SetMessage(err.Error()).
			JSON(c)
	}
	return helper.NewResponse(fiber.StatusOK).
		SetData(response).
		JSON(c)
}
