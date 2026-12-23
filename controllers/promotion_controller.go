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

type promotionController struct {
	promotionService    services.PromotionService
	jsonWebTokenService services.JsonWebTokenService
	userService         services.UserService
	transactionService  services.TransactionService
}

func NewPromotionController(
	promotionService services.PromotionService,
	jsonWebTokenService services.JsonWebTokenService,
	userService services.UserService,
	transactionService services.TransactionService,
) *promotionController {
	return &promotionController{
		promotionService:    promotionService,
		jsonWebTokenService: jsonWebTokenService,
		userService:         userService,
		transactionService:  transactionService,
	}
}

func (q *promotionController) Mount(r fiber.Router) {
	sellerKeyAuth := middlewares.KeyAuthMiddleware(models.RoleSeller, q.userService, q.jsonWebTokenService)
	r.Group("/v1/seller", sellerKeyAuth).
		Get("", q.V1SellerIndex).
		Post("", q.V1SellerCreate).
		Get("/:id", q.V1SellerShow).
		Put("/:id", q.V1SellerUpdate).
		Delete("/:id", q.V1SellerDelete).
		Post("/:id/items", q.V1SellerCreateItem).
		Put("/:id/items/:item_id", q.V1SellerUpdateItem).
		Delete("/:id/items/:item_id", q.V1SellerDeleteItem)
	buyerKeyAuth := middlewares.KeyAuthMiddleware(models.RoleBuyer, q.userService, q.jsonWebTokenService)
	r.Group("/v1/buyer", buyerKeyAuth).
		Get("", q.V1BuyerIndex).
		Get("/:id", q.V1BuyerShow)
}

// @Summary		List promotions
// @Description	Promotions; `promotion_type` 0 promotion codes, 1 product promotions.
// @Tags			Seller: Promotions
// @Produce		json
// @Security		BearerAuth
// @Param			limit			query		integer	false	"rows per page, 1–100 (default 10)"
// @Param			page			query		integer	false	"page number, from 1 (default 1)"
// @Param			promotion_type	query		integer	false	"0 promotion code, 1 product promotion"
// @Param			q				query		string	false	"search keyword"
// @Param			sort_by			query		string	false	"field:direction, e.g. id:desc (repeatable)"
// @Success		200				{object}	helper.Response{data=models.Pagination{rows=[]models.Promotion}}
// @Failure		401				{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
// @Failure		422				{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
// @Router			/v1/seller/promotions [get]
func (q *promotionController) V1SellerIndex(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "PromotionController-V1SellerIndex"
	pagination := new(models.Pagination)
	request, err := sanitizers.FindPromotions(ctx, c)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindPromotions")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	rows, pagination, err := q.promotionService.FindPromotions(
		c,
		request.WithRecordStatuses(models.RecordStatusActive),
	)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindPromotions")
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

// @Summary		Add a promotion
// @Description	A promotion code (type 0) gives `discount` at checkout for a `code`, up to `quota_per_buyer` uses; a product
// @Description	promotion (type 1) prices chosen variants lower (add them with `POST .../items`). Both run between their
// @Description	dates.
// @Tags			Seller: Promotions
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			body	body		models.Promotion	true	"the request"
// @Success		201		{object}	helper.Response{data=models.Promotion}
// @Failure		401		{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
// @Failure		422		{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
// @Router			/v1/seller/promotions [post]
func (q *promotionController) V1SellerCreate(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "PromotionController-V1SellerCreate"
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	now := time.Now().In(time.Local)
	request, statusCode, err := sanitizers.ValidatePromotion(ctx, c, nil)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrValidatePromotion")
		return helper.NewResponse(statusCode).
			SetMessage(err.Error()).
			JSON(c)
	}
	if request.Code != nil {
		promotion, err := q.promotionService.FindPromotion(
			ctx,
			models.NewPromotionFilter().
				WithCodes(*request.Code),
		)
		if errors.Is(err, models.ErrPromotionNotFound) {
			promotion, err = nil, nil
		}
		if err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindPromotion")
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(err.Error()).
				JSON(c)
		}
		if promotion != nil {
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(models.ErrUniquePromotionCodeViolation.Error()).
				JSON(c)
		}
	}
	createdBy := currentUser.ID
	request.RecordStatus = models.RecordStatusActive
	request.CreatedBy = createdBy
	request.CreatedAt = models.NanoTime{Time: now}
	request.UpdatedBy = createdBy
	request.UpdatedAt = models.NanoTime{Time: now}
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
	response, err := q.promotionService.CreatePromotion(ctx, tx, request)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCreatePromotion")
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
		SetMessage("promotion created successfully").
		SetData(response).
		JSON(c)
}

// @Summary		Show a promotion
// @Description	One promotion.
// @Tags			Seller: Promotions
// @Produce		json
// @Security		BearerAuth
// @Param			id	path		string	true	"the record's id (uuid)"
// @Success		200	{object}	helper.Response{data=models.Promotion}
// @Failure		401	{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
// @Failure		404	{object}	helper.Response	"not found"
// @Failure		422	{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
// @Router			/v1/seller/promotions/{id} [get]
func (q *promotionController) V1SellerShow(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "PromotionController-V1SellerShow"
	promotionID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrParse")
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(models.ErrPromotionNotFound.Error()).
			JSON(c)
	}
	response, err := q.promotionService.FindPromotion(
		ctx,
		models.NewPromotionFilter().
			WithRecordStatuses(models.RecordStatusActive).
			WithPromotionIDs(promotionID),
	)
	if errors.Is(err, models.ErrPromotionNotFound) {
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(models.ErrPromotionNotFound.Error()).
			JSON(c)
	}
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindPromotion")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	if response.PromotionType == models.PromotionTypeProduct {
		if err = q.promotionService.WithItems(ctx, false, response); err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrWithItems")
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(err.Error()).
				JSON(c)
		}
	}
	return helper.NewResponse(fiber.StatusOK).
		SetData(response).
		JSON(c)
}

// @Summary		Edit a promotion
// @Description	A promotion code (type 0) gives `discount` at checkout for a `code`, up to `quota_per_buyer` uses; a product
// @Description	promotion (type 1) prices chosen variants lower (add them with `POST .../items`). Both run between their
// @Description	dates. The whole record is sent.
// @Tags			Seller: Promotions
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			id		path		string				true	"the record's id (uuid)"
// @Param			body	body		models.Promotion	true	"the request"
// @Success		200		{object}	helper.Response{data=models.Promotion}
// @Failure		401		{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
// @Failure		404		{object}	helper.Response	"not found"
// @Failure		409		{object}	helper.Response	"conflicts with existing data (message says which)"
// @Failure		422		{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
// @Router			/v1/seller/promotions/{id} [put]
func (q *promotionController) V1SellerUpdate(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "PromotionController-V1SellerUpdate"
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	promotionID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrParse")
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(models.ErrPromotionNotFound.Error()).
			JSON(c)
	}
	promotion, err := q.promotionService.FindPromotion(
		ctx,
		models.NewPromotionFilter().
			WithRecordStatuses(models.RecordStatusActive).
			WithPromotionIDs(promotionID),
	)
	if errors.Is(err, models.ErrPromotionNotFound) {
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(models.ErrPromotionNotFound.Error()).
			JSON(c)
	}
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindPromotion")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	request, statusCode, err := sanitizers.ValidatePromotion(ctx, c, &promotion.PromotionType)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrValidatePromotion")
		return helper.NewResponse(statusCode).
			SetMessage(err.Error()).
			JSON(c)
	}
	if promotion.Code != nil && request.Code != nil && *promotion.Code != *request.Code {
		otherPromotion, err := q.promotionService.FindPromotion(
			ctx,
			models.NewPromotionFilter().
				WithCodes(*request.Code).
				WithExcludedPromotionIDs(promotion.ID),
		)
		if errors.Is(err, models.ErrPromotionNotFound) {
			otherPromotion, err = nil, nil
		}
		if err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindPromotion")
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(err.Error()).
				JSON(c)
		}
		if otherPromotion != nil {
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(models.ErrUniquePromotionCodeViolation.Error()).
				JSON(c)
		}
	}
	request.ID = promotion.ID
	request.RecordStatus = promotion.RecordStatus
	request.UpdatedBy = currentUser.ID
	request.UpdatedAt = models.NanoTime{Time: time.Now()}
	request.DeletedBy = nil
	request.DeletedAt = nil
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
	response, err := q.promotionService.UpdatePromotion(ctx, tx, request)
	if errors.Is(err, models.ErrPromotionItemOverlap) {
		// its items' new dates overlap another promotion of the same variants
		return helper.NewResponse(fiber.StatusConflict).
			SetMessage(err.Error()).
			JSON(c)
	}
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrUpdatePromotion")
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
		SetMessage("promotion updated successfully").
		SetData(response).
		JSON(c)
}

// @Summary		Delete a promotion
// @Description	Deletes a promotion (soft delete: it leaves the lists).
// @Tags			Seller: Promotions
// @Produce		json
// @Security		BearerAuth
// @Param			id	path	string	true	"the record's id (uuid)"
// @Success		204	"No Content"
// @Failure		401	{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
// @Failure		404	{object}	helper.Response	"not found"
// @Failure		422	{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
// @Router			/v1/seller/promotions/{id} [delete]
func (q *promotionController) V1SellerDelete(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "PromotionController-V1SellerDelete"
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	promotionID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrParse")
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(models.ErrPromotionNotFound.Error()).
			JSON(c)
	}
	promotion, err := q.promotionService.FindPromotion(
		ctx,
		models.NewPromotionFilter().
			WithRecordStatuses(models.RecordStatusActive).
			WithPromotionIDs(promotionID),
	)
	if errors.Is(err, models.ErrPromotionNotFound) {
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(err.Error()).
			JSON(c)
	}
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindPromotion")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	if promotion.Code != nil {
		promotion.DeletedCode = new(*promotion.Code)
	}
	promotion.Code = nil
	promotion.RecordStatus = models.RecordStatusDeleted
	promotion.DeletedBy = &currentUser.ID
	promotion.DeletedAt = new(models.NanoTime{Time: time.Now()})
	promotion.DeletionReason = nil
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
	if _, err = q.promotionService.UpdatePromotion(ctx, tx, promotion); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrUpdatePromotion")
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
	return helper.NewResponse(fiber.StatusNoContent).
		SendStatus(c)
}

// V1BuyerIndex lists the product promotions running now (the Promo tab), each with its items that still have units
// and ready stock; bought marks the ones the buyer already bought. Promotion codes are never listed.
//
//	@Summary		Running promotions (Promo tab)
//	@Description	Product promotions running now, each with its items (a variant at `promo_price`) that still have units;
//	@Description	`bought` marks items this buyer already bought (one order per item per buyer). Promotion codes are never
//	@Description	listed.
//	@Tags			Promotions
//	@Produce		json
//	@Security		BearerAuth
//	@Param			limit			query		integer	false	"rows per page, 1–100 (default 10)"
//	@Param			page			query		integer	false	"page number, from 1 (default 1)"
//	@Param			promotion_type	query		integer	false	"0 promotion code, 1 product promotion"
//	@Param			q				query		string	false	"search keyword"
//	@Param			sort_by			query		string	false	"field:direction, e.g. id:desc (repeatable)"
//	@Success		200				{object}	helper.Response{data=[]models.Promotion}
//	@Failure		400				{object}	helper.Response	"the request can't be read: a missing or invalid field or parameter (message says which)"
//	@Failure		401				{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
//	@Router			/v1/buyer/promotions [get]
func (q *promotionController) V1BuyerIndex(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "PromotionController-V1BuyerIndex"
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	request, err := sanitizers.FindPromotions(ctx, c)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindPromotions")
		return helper.NewResponse(fiber.StatusBadRequest).
			SetMessage(err.Error()).
			JSON(c)
	}
	promotions, _, err := q.promotionService.FindPromotions(
		ctx,
		request.WithRecordStatuses(models.RecordStatusActive).
			WithPromotionTypes(models.PromotionTypeProduct).
			WithTransactionDatetime(time.Now()).
			WithLimit(0),
	)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindPromotions")
		return helper.NewResponse(fiber.StatusBadRequest).
			SetMessage(err.Error()).
			JSON(c)
	}
	if err = q.withBuyerItems(ctx, currentUser.ID, promotions...); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrWithBuyerItems")
		return helper.NewResponse(fiber.StatusBadRequest).
			SetMessage(err.Error()).
			JSON(c)
	}
	response := []*models.Promotion{}
	for _, promotion := range promotions {
		if len(promotion.Items) > 0 {
			response = append(response, promotion)
		}
	}
	return helper.NewResponse(fiber.StatusOK).
		SetData(response).
		JSON(c)
}

// withBuyerItems fills in the promotions' available items, with full photo URLs and whether the buyer bought them.
func (q *promotionController) withBuyerItems(ctx context.Context, buyerID uuid.UUID, promotions ...*models.Promotion) error {
	if err := q.promotionService.WithItems(ctx, true, promotions...); err != nil {
		return err
	}
	var itemIDs []uuid.UUID
	for _, promotion := range promotions {
		for _, item := range promotion.Items {
			itemIDs = append(itemIDs, item.ID)
		}
	}
	bought, err := q.promotionService.FindBoughtPromotionItemIDs(ctx, buyerID, itemIDs...)
	if err != nil {
		return err
	}
	for _, promotion := range promotions {
		for _, item := range promotion.Items {
			_, ok := bought[item.ID]
			item.Bought = &ok
		}
	}
	return nil
}

// @Summary		Show a promotion
// @Description	A running product promotion by id, or a promotion code by its `code` (entered at checkout), with how often
// @Description	this buyer used it.
// @Tags			Promotions
// @Produce		json
// @Security		BearerAuth
// @Param			id	path		string	true	"the record's id (uuid)"
// @Success		200	{object}	helper.Response{data=models.Promotion}
// @Failure		400	{object}	helper.Response	"the request can't be read: a missing or invalid field or parameter (message says which)"
// @Failure		401	{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
// @Failure		404	{object}	helper.Response	"not found"
// @Router			/v1/buyer/promotions/{id} [get]
func (q *promotionController) V1BuyerShow(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "PromotionController-V1BuyerShow"
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	now := time.Now()
	request := models.NewPromotionFilter().
		WithRecordStatuses(models.RecordStatusActive).
		WithTransactionDatetime(now)
	promotionCode := c.Params("id")
	promotionID, err := uuid.Parse(promotionCode)
	if err != nil {
		// a code the buyer typed at checkout
		request.WithCodes(promotionCode).
			WithPromotionTypes(models.PromotionTypeCode)
	} else {
		request.WithPromotionIDs(promotionID)
	}
	response, err := q.promotionService.FindPromotion(ctx, request)
	if errors.Is(err, models.ErrPromotionNotFound) {
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(models.ErrPromotionNotFound.Error()).
			JSON(c)
	}
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindPromotion")
		return helper.NewResponse(fiber.StatusBadRequest).
			SetMessage(err.Error()).
			JSON(c)
	}
	if response.PromotionType == models.PromotionTypeProduct {
		// a product promotion of the Promo tab, with its available items
		if err = q.withBuyerItems(ctx, currentUser.ID, response); err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrWithBuyerItems")
			return helper.NewResponse(fiber.StatusBadRequest).
				SetMessage(err.Error()).
				JSON(c)
		}
		return helper.NewResponse(fiber.StatusOK).
			SetData(response).
			JSON(c)
	}
	mapPromotionsUsages, err := q.transactionService.FindPromotionsUsages(
		ctx,
		currentUser.ID,
		response.ID,
	)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindPromotionsUsages")
		return helper.NewResponse(fiber.StatusBadRequest).
			SetMessage(err.Error()).
			JSON(c)
	}
	if response.Usages = mapPromotionsUsages[response.ID]; response.Usages >= response.QuotaPerBuyer {
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(models.ErrPromotionNotFound.Error()).
			JSON(c)
	}
	return helper.NewResponse(fiber.StatusOK).
		SetData(response).
		JSON(c)
}

// findProductPromotion reads an active product promotion for its item endpoints; it answers the error response itself
// and returns nil then.
func (q *promotionController) findProductPromotion(c fiber.Ctx, ctxt string) (*models.Promotion, error) {
	ctx := c.Context()
	promotionID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return nil, helper.NewResponse(fiber.StatusNotFound).
			SetMessage(models.ErrPromotionNotFound.Error()).
			JSON(c)
	}
	promotion, err := q.promotionService.FindPromotion(
		ctx,
		models.NewPromotionFilter().
			WithRecordStatuses(models.RecordStatusActive).
			WithPromotionIDs(promotionID),
	)
	if errors.Is(err, models.ErrPromotionNotFound) {
		return nil, helper.NewResponse(fiber.StatusNotFound).
			SetMessage(err.Error()).
			JSON(c)
	}
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindPromotion")
		return nil, helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	if promotion.PromotionType != models.PromotionTypeProduct {
		return nil, helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage("promotion_type: only product promotions have items").
			JSON(c)
	}
	return promotion, nil
}

// findPromotionItem reads an active item of promotion; like findProductPromotion, it answers errors itself.
func (q *promotionController) findPromotionItem(c fiber.Ctx, ctxt string, promotion *models.Promotion) (*models.PromotionItem, error) {
	ctx := c.Context()
	itemID, err := uuid.Parse(c.Params("item_id"))
	if err != nil {
		return nil, helper.NewResponse(fiber.StatusNotFound).
			SetMessage(models.ErrPromotionItemNotFound.Error()).
			JSON(c)
	}
	item, err := q.promotionService.FindPromotionItem(
		ctx,
		models.NewPromotionItemFilter().
			WithPromotionIDs(promotion.ID).
			WithPromotionItemIDs(itemID).
			WithRecordStatuses(models.RecordStatusActive),
	)
	if errors.Is(err, models.ErrPromotionItemNotFound) {
		return nil, helper.NewResponse(fiber.StatusNotFound).
			SetMessage(err.Error()).
			JSON(c)
	}
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindPromotionItem")
		return nil, helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	return item, nil
}

// savePromotionItem saves item in its own transaction and answers: 409 for a variant already in another promotion
// at overlapping dates, 422 for a variant that is gone or a promotion_discount at or above its sale price.
func (q *promotionController) savePromotionItem(c fiber.Ctx, ctxt string, promotion *models.Promotion, item *models.PromotionItem, statusCode int, message string) (err error) {
	ctx := c.Context()
	tx, err := repositories.BeginTx(ctx)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrBeginTx")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	defer func(ctx context.Context) {
		if err := tx.Rollback(ctx); err != nil && !errors.Is(err, pgx.ErrTxClosed) {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrRollback")
		}
	}(ctx)
	response, err := q.promotionService.SavePromotionItem(ctx, tx, promotion, item)
	switch {
	case errors.Is(err, models.ErrPromotionItemOverlap):
		return helper.NewResponse(fiber.StatusConflict).
			SetMessage(err.Error()).
			JSON(c)
	case errors.Is(err, models.ErrProductVariantNotFound):
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage("product_variant_id: not found").
			JSON(c)
	case err != nil:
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
	return helper.NewResponse(statusCode).
		SetMessage(message).
		SetData(response).
		JSON(c)
}

// V1SellerCreateItem adds a variant to a product promotion: product_variant_id, promotion_discount (rupiah off each
// unit's sale_price), max_quantity_per_buyer, total_quantity and description.
//
//	@Summary		Add a variant to a promotion
//	@Description	Adds a variant to a product promotion: `product_variant_id`, `promotion_discount` (rupiah off each unit),
//	@Description	`max_quantity_per_buyer`, `total_quantity`. A variant can be in one promotion at a time (409 for overlapping
//	@Description	dates).
//	@Tags			Seller: Promotions
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id		path		string					true	"the record's id (uuid)"
//	@Param			body	body		models.PromotionItem	true	"the request"
//	@Success		201		{object}	helper.Response{data=models.Promotion}
//	@Failure		401		{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
//	@Failure		409		{object}	helper.Response	"the variant is in another promotion at the same time"
//	@Failure		422		{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
//	@Router			/v1/seller/promotions/{id}/items [post]
func (q *promotionController) V1SellerCreateItem(c fiber.Ctx) (err error) {
	ctxt := "PromotionController-V1SellerCreateItem"
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	promotion, err := q.findProductPromotion(c, ctxt)
	if promotion == nil {
		return err
	}
	request, statusCode, err := sanitizers.ValidatePromotionItem(c.Context(), c)
	if err != nil {
		return helper.NewResponse(statusCode).
			SetMessage(err.Error()).
			JSON(c)
	}
	now := models.NanoTime{Time: time.Now()}
	request.RecordStatus = models.RecordStatusActive
	request.CreatedBy = currentUser.ID
	request.CreatedAt = now
	request.UpdatedBy = currentUser.ID
	request.UpdatedAt = now
	return q.savePromotionItem(c, ctxt, promotion, request, fiber.StatusCreated, "promotion item created successfully")
}

// V1SellerUpdateItem changes an item's variant, promotion_discount, quantities or description; total_quantity cannot
// go below what was sold.
//
//	@Summary		Edit a promotion item
//	@Description	Changes an item's variant, discount or quantities; `total_quantity` can't go below what was sold.
//	@Tags			Seller: Promotions
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id		path		string					true	"the record's id (uuid)"
//	@Param			item_id	path		string					true	"the item's id (uuid)"
//	@Param			body	body		models.PromotionItem	true	"the request"
//	@Success		200		{object}	helper.Response{data=models.Promotion}
//	@Failure		401		{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
//	@Failure		422		{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
//	@Router			/v1/seller/promotions/{id}/items/{item_id} [put]
func (q *promotionController) V1SellerUpdateItem(c fiber.Ctx) (err error) {
	ctxt := "PromotionController-V1SellerUpdateItem"
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	promotion, err := q.findProductPromotion(c, ctxt)
	if promotion == nil {
		return err
	}
	item, err := q.findPromotionItem(c, ctxt, promotion)
	if item == nil {
		return err
	}
	request, statusCode, err := sanitizers.ValidatePromotionItem(c.Context(), c)
	if err != nil {
		return helper.NewResponse(statusCode).
			SetMessage(err.Error()).
			JSON(c)
	}
	if request.TotalQuantity < item.SoldQuantity {
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage("total_quantity: cannot be below sold_quantity").
			JSON(c)
	}
	item.ProductVariantID = request.ProductVariantID
	item.PromotionDiscount = request.PromotionDiscount
	item.MaxQuantityPerBuyer = request.MaxQuantityPerBuyer
	item.TotalQuantity = request.TotalQuantity
	item.Description = request.Description
	item.UpdatedBy = currentUser.ID
	item.UpdatedAt = models.NanoTime{Time: time.Now()}
	return q.savePromotionItem(c, ctxt, promotion, item, fiber.StatusOK, "promotion item updated successfully")
}

// V1SellerDeleteItem takes an item out of its promotion; orders that bought it keep pointing to it.
//
//	@Summary		Remove a promotion item
//	@Description	Takes an item out of its promotion; orders that bought it keep it.
//	@Tags			Seller: Promotions
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id		path	string	true	"the record's id (uuid)"
//	@Param			item_id	path	string	true	"the item's id (uuid)"
//	@Success		204		"No Content"
//	@Failure		401		{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
//	@Failure		422		{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
//	@Router			/v1/seller/promotions/{id}/items/{item_id} [delete]
func (q *promotionController) V1SellerDeleteItem(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "PromotionController-V1SellerDeleteItem"
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	promotion, err := q.findProductPromotion(c, ctxt)
	if promotion == nil {
		return err
	}
	item, err := q.findPromotionItem(c, ctxt, promotion)
	if item == nil {
		return err
	}
	tx, err := repositories.BeginTx(ctx)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrBeginTx")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	defer func(ctx context.Context) {
		if err := tx.Rollback(ctx); err != nil && !errors.Is(err, pgx.ErrTxClosed) {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrRollback")
		}
	}(ctx)
	if _, err = q.promotionService.DeletePromotionItem(ctx, tx, item, currentUser.ID, nil); err != nil {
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
	return helper.NewResponse(fiber.StatusNoContent).
		SendStatus(c)
}
