package controllers

import (
	"context"
	"errors"
	"log/slog"
	"os"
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
}

func NewVoucherController(
	voucherService services.VoucherService,
	jsonWebTokenService services.JsonWebTokenService,
	userService services.UserService,
	transactionService services.TransactionService,
) *voucherController {
	return &voucherController{
		voucherService:      voucherService,
		jsonWebTokenService: jsonWebTokenService,
		userService:         userService,
		transactionService:  transactionService,
	}
}

func (q *voucherController) Mount(r fiber.Router) {
	sellerKeyAuth := middlewares.KeyAuthMiddleware(models.RoleSeller, q.userService, q.jsonWebTokenService)
	r.Group("/v1/seller", sellerKeyAuth).
		Get("", q.V1SellerIndex).
		Post("", q.V1SellerCreate).
		Get("/:id", q.V1SellerShow).
		Put("/:id", q.V1SellerUpdate).
		Put("/:id/photo", q.V1SellerUpdatePhoto).
		Delete("/:id", q.V1SellerDelete)
	buyerKeyAuth := middlewares.KeyAuthMiddleware(models.RoleBuyer, q.userService, q.jsonWebTokenService)
	r.Group("/v1/buyer", buyerKeyAuth).
		Get("", q.V1BuyerIndex).
		Get("/:id", q.V1BuyerShow)
}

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
	// photos are set through PUT /:id/photo
	request.Photo = os.Getenv("VOUCHER_DEFAULT_PHOTO")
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
	if err = tx.Commit(ctx); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCommit")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	return helper.NewResponse(fiber.StatusCreated).
		SetMessage("voucher created successfully").
		SetData(saved).
		JSON(c)
}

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
	return helper.NewResponse(fiber.StatusOK).
		SetData(voucher).
		JSON(c)
}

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
	// photos are set through PUT /:id/photo
	request.Photo = voucher.Photo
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
		SetMessage("voucher updated successfully").
		SetData(saved).
		JSON(c)
}

// V1SellerUpdatePhoto replaces a voucher's photo. The request body is the raw
// JPG, PNG or WEBP image; it is stored as WEBP.
func (q *voucherController) V1SellerUpdatePhoto(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "VoucherController-V1SellerUpdatePhoto"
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
	photo, mimetype, err := sanitizers.ValidatePhoto(c)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrValidatePhoto")
		return helper.NewResponse(fiber.StatusBadRequest).
			SetMessage(err.Error()).
			JSON(c)
	}
	oldPhoto := voucher.Photo
	newPhoto := helper.Sprintf("%s.webp", uuid.NewV4().String())
	voucher.Photo = newPhoto
	voucher.UpdatedBy = currentUser.ID
	voucher.UpdatedAt = models.NanoTime{Time: time.Now()}
	if err = helper.SavePhoto(photo, mimetype, newPhoto); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrSavePhoto")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	committed := false
	defer func() {
		if !committed {
			_ = os.Remove(helper.PhotoLocation(newPhoto))
		}
	}()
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
	response, err := q.voucherService.UpdateVoucher(ctx, tx, voucher)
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
	committed = true
	// an empty name would resolve to the photo directory itself
	if oldPhoto != "" && oldPhoto != os.Getenv("VOUCHER_DEFAULT_PHOTO") {
		if err = os.RemoveAll(helper.PhotoLocation(oldPhoto)); err != nil {
			// the new photo is already in place; a leftover file is only logged
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrRemoveAll")
		}
	}
	return helper.NewResponse(fiber.StatusOK).
		SetMessage("voucher photo updated successfully").
		SetData(response).
		JSON(c)
}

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
			voucher.Photo = voucher.PhotoPath(c.BaseURL())
			response = append(response, voucher)
		}
	}
	return helper.NewResponse(fiber.StatusOK).
		SetData(response).
		JSON(c)
}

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
	response.Photo = response.PhotoPath(c.BaseURL())
	return helper.NewResponse(fiber.StatusOK).
		SetData(response).
		JSON(c)
}
