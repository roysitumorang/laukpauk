package controllers

import (
	"context"
	"errors"
	"log/slog"
	"strings"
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

// searchController lets the seller keep the product search's synonym groups and see the searches that found nothing
type searchController struct {
	searchService       services.SearchService
	jsonWebTokenService services.JsonWebTokenService
	userService         services.UserService
}

func NewSearchController(
	searchService services.SearchService,
	jsonWebTokenService services.JsonWebTokenService,
	userService services.UserService,
) *searchController {
	return &searchController{
		searchService:       searchService,
		jsonWebTokenService: jsonWebTokenService,
		userService:         userService,
	}
}

func (q *searchController) Mount(r fiber.Router) {
	sellerKeyAuth := middlewares.KeyAuthMiddleware(models.RoleSeller, q.userService, q.jsonWebTokenService)
	r.Group("/v1/seller/synonyms", sellerKeyAuth).
		Get("", q.V1SellerSynonymIndex).
		Post("", q.V1SellerSynonymCreate).
		Get("/:id", q.V1SellerSynonymShow).
		Put("/:id", q.V1SellerSynonymUpdate).
		Delete("/:id", q.V1SellerSynonymDelete)
	r.Group("/v1/seller/misses", sellerKeyAuth).
		Get("", q.V1SellerMissIndex).
		Delete("/:id", q.V1SellerMissDelete)
	buyerKeyAuth := middlewares.KeyAuthMiddleware(models.RoleBuyer, q.userService, q.jsonWebTokenService)
	r.Group("/v1/buyer/histories", buyerKeyAuth).
		Get("", q.V1BuyerHistoryIndex).
		Post("", q.V1BuyerHistoryCreate).
		Delete("", q.V1BuyerHistoryClear).
		Delete("/:id", q.V1BuyerHistoryDelete)
}

// V1BuyerHistoryIndex lists the signed-in buyer's last searches, last first, as {"rows": [...]}
//
//	@Summary		My searches
//	@Description	The buyer's last searches, last first, shown under the search bar.
//	@Tags			Search
//	@Produce		json
//	@Security		BearerAuth
//	@Success		200	{object}	helper.Response{data=models.SearchHistoryRows}
//	@Failure		401	{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
//	@Failure		422	{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
//	@Router			/v1/buyer/search_histories [get]
func (q *searchController) V1BuyerHistoryIndex(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "SearchController-V1BuyerHistoryIndex"
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	rows, err := q.searchService.FindSearchHistories(ctx, currentUser.ID)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindSearchHistories")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	if rows == nil {
		rows = []*models.SearchHistory{}
	}
	return helper.NewResponse(fiber.StatusOK).
		SetData(map[string]any{"rows": rows}).
		JSON(c)
}

// V1BuyerHistoryCreate keeps a search the signed-in buyer submitted ({"keyword": "..."}, normalized; 400 when blank)
// in their history, and answers their history as V1BuyerHistoryIndex
//
//	@Summary		Keep a search
//	@Description	Keeps a submitted search (`{"keyword": "bayam"}`, normalized; 400 when blank) and answers the history as GET
//	@Description	does.
//	@Tags			Search
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			body	body		object	true	"the sender's own format"
//	@Success		200		{object}	helper.Response{data=models.SearchHistoryRows}
//	@Failure		400		{object}	helper.Response	"the request can't be read: a missing or invalid field or parameter (message says which)"
//	@Failure		401		{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
//	@Failure		422		{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
//	@Router			/v1/buyer/search_histories [post]
func (q *searchController) V1BuyerHistoryCreate(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "SearchController-V1BuyerHistoryCreate"
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	var request struct {
		Keyword string `json:"keyword"`
	}
	if err = c.Bind().Body(&request); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrBody")
		return helper.NewResponse(fiber.StatusBadRequest).
			SetMessage(err.Error()).
			JSON(c)
	}
	if models.NormalizeProductKeyword(request.Keyword) == "" {
		return helper.NewResponse(fiber.StatusBadRequest).
			SetMessage("keyword: is required").
			JSON(c)
	}
	if err = q.searchService.RecordSearchHistory(ctx, currentUser.ID, request.Keyword); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrRecordSearchHistory")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	return q.V1BuyerHistoryIndex(c)
}

// V1BuyerHistoryClear deletes every search of the signed-in buyer
//
//	@Summary		Clear my searches
//	@Description	Deletes every search of the buyer.
//	@Tags			Search
//	@Produce		json
//	@Security		BearerAuth
//	@Success		204	"No Content"
//	@Failure		401	{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
//	@Failure		422	{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
//	@Router			/v1/buyer/search_histories [delete]
func (q *searchController) V1BuyerHistoryClear(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "SearchController-V1BuyerHistoryClear"
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	if err = q.searchService.ClearSearchHistories(ctx, currentUser.ID); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrClearSearchHistories")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	return helper.NewResponse(fiber.StatusNoContent).
		SendStatus(c)
}

// V1BuyerHistoryDelete deletes one search of the signed-in buyer (404 for another buyer's)
//
//	@Summary		Delete one search
//	@Description	Deletes one search of the buyer (404 for another buyer's).
//	@Tags			Search
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id	path	string	true	"the record's id (uuid)"
//	@Success		204	"No Content"
//	@Failure		401	{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
//	@Failure		404	{object}	helper.Response	"not found"
//	@Failure		422	{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
//	@Router			/v1/buyer/search_histories/{id} [delete]
func (q *searchController) V1BuyerHistoryDelete(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "SearchController-V1BuyerHistoryDelete"
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	searchHistoryID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrParse")
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(models.ErrSearchHistoryNotFound.Error()).
			JSON(c)
	}
	if err = q.searchService.DeleteSearchHistory(ctx, currentUser.ID, searchHistoryID); errors.Is(err, models.ErrSearchHistoryNotFound) {
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(err.Error()).
			JSON(c)
	}
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrDeleteSearchHistory")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	return helper.NewResponse(fiber.StatusNoContent).
		SendStatus(c)
}

// @Summary		List synonyms
// @Description	Words searched as other words (e.g. "kol" as "kubis").
// @Tags			Seller: Search
// @Produce		json
// @Security		BearerAuth
// @Param			q		query		string	false	"search keyword"
// @Param			sort_by	query		string	false	"field:direction, e.g. id:desc (repeatable)"
// @Success		200		{object}	helper.Response{data=models.Pagination{rows=[]models.SearchSynonym}}
// @Failure		401		{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
// @Failure		422		{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
// @Router			/v1/seller/search_synonyms [get]
func (q *searchController) V1SellerSynonymIndex(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "SearchController-V1SellerSynonymIndex"
	request, err := sanitizers.FindSearchSynonyms(ctx, c)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindSearchSynonyms")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	rows, pagination, err := q.searchService.FindSearchSynonyms(ctx, request)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindSearchSynonyms")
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

// @Summary		Add a synonym
// @Description	Makes `keyword` search as `synonym`. Usually made from a search miss.
// @Tags			Seller: Search
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			body	body		models.SearchSynonym	true	"the request"
// @Success		201		{object}	helper.Response{data=models.SearchSynonym}
// @Failure		401		{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
// @Failure		422		{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
// @Router			/v1/seller/search_synonyms [post]
func (q *searchController) V1SellerSynonymCreate(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "SearchController-V1SellerSynonymCreate"
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	request, statusCode, err := sanitizers.ValidateSearchSynonym(ctx, c)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrValidateSearchSynonym")
		return helper.NewResponse(statusCode).
			SetMessage(err.Error()).
			JSON(c)
	}
	now := models.NanoTime{Time: time.Now()}
	request.ID = uuid.Nil()
	request.CreatedBy = currentUser.ID
	request.CreatedAt = now
	request.UpdatedBy = currentUser.ID
	request.UpdatedAt = now
	return q.saveSynonym(c, request, fiber.StatusCreated, "search synonym created successfully")
}

// @Summary		Show a synonym
// @Description	One synonym.
// @Tags			Seller: Search
// @Produce		json
// @Security		BearerAuth
// @Param			id	path		string	true	"the record's id (uuid)"
// @Success		200	{object}	helper.Response{data=models.SearchSynonym}
// @Failure		401	{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
// @Router			/v1/seller/search_synonyms/{id} [get]
func (q *searchController) V1SellerSynonymShow(c fiber.Ctx) (err error) {
	searchSynonym, response := q.findSynonym(c)
	if searchSynonym == nil {
		return response
	}
	return helper.NewResponse(fiber.StatusOK).
		SetData(searchSynonym).
		JSON(c)
}

// @Summary		Edit a synonym
// @Description	Changes a synonym.
// @Tags			Seller: Search
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			id		path		string					true	"the record's id (uuid)"
// @Param			body	body		models.SearchSynonym	true	"the request"
// @Success		200		{object}	helper.Response{data=models.SearchSynonym}
// @Failure		401		{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
// @Failure		422		{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
// @Router			/v1/seller/search_synonyms/{id} [put]
func (q *searchController) V1SellerSynonymUpdate(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "SearchController-V1SellerSynonymUpdate"
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	searchSynonym, response := q.findSynonym(c)
	if searchSynonym == nil {
		return response
	}
	request, statusCode, err := sanitizers.ValidateSearchSynonym(ctx, c)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrValidateSearchSynonym")
		return helper.NewResponse(statusCode).
			SetMessage(err.Error()).
			JSON(c)
	}
	searchSynonym.Words = request.Words
	searchSynonym.UpdatedBy = currentUser.ID
	searchSynonym.UpdatedAt = models.NanoTime{Time: time.Now()}
	return q.saveSynonym(c, searchSynonym, fiber.StatusOK, "search synonym updated successfully")
}

// @Summary		Delete a synonym
// @Description	Deletes a synonym.
// @Tags			Seller: Search
// @Produce		json
// @Security		BearerAuth
// @Param			id	path		string	true	"the record's id (uuid)"
// @Success		200	{object}	helper.Response{data=models.SearchSynonym}
// @Failure		401	{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
// @Failure		404	{object}	helper.Response	"not found"
// @Failure		422	{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
// @Router			/v1/seller/search_synonyms/{id} [delete]
func (q *searchController) V1SellerSynonymDelete(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "SearchController-V1SellerSynonymDelete"
	searchSynonym, response := q.findSynonym(c)
	if searchSynonym == nil {
		return response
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
	if err = q.searchService.DeleteSearchSynonym(ctx, tx, searchSynonym.ID); errors.Is(err, models.ErrSearchSynonymNotFound) {
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(err.Error()).
			JSON(c)
	}
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrDeleteSearchSynonym")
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
		SetMessage("search synonym deleted successfully").
		SetData(searchSynonym).
		JSON(c)
}

// @Summary		Searches that found nothing
// @Description	Keywords buyers searched without results, most searched first. Misses not repeated for 90 days are cleaned up.
// @Tags			Seller: Search
// @Produce		json
// @Security		BearerAuth
// @Param			q		query		string	false	"search keyword"
// @Param			sort_by	query		string	false	"field:direction, e.g. id:desc (repeatable)"
// @Success		200		{object}	helper.Response{data=models.Pagination{rows=[]models.SearchMiss}}
// @Failure		401		{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
// @Failure		422		{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
// @Router			/v1/seller/search_misses [get]
func (q *searchController) V1SellerMissIndex(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "SearchController-V1SellerMissIndex"
	request, err := sanitizers.FindSearchMisses(ctx, c)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindSearchMisses")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	rows, pagination, err := q.searchService.FindSearchMisses(ctx, request)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindSearchMisses")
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

// @Summary		Dismiss a search miss
// @Description	Deletes a search miss.
// @Tags			Seller: Search
// @Produce		json
// @Security		BearerAuth
// @Param			id	path	string	true	"the record's id (uuid)"
// @Success		204	"No Content"
// @Failure		401	{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
// @Failure		404	{object}	helper.Response	"not found"
// @Failure		422	{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
// @Router			/v1/seller/search_misses/{id} [delete]
func (q *searchController) V1SellerMissDelete(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "SearchController-V1SellerMissDelete"
	searchMissID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrParse")
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(models.ErrSearchMissNotFound.Error()).
			JSON(c)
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
	if err = q.searchService.DeleteSearchMiss(ctx, tx, searchMissID); errors.Is(err, models.ErrSearchMissNotFound) {
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(err.Error()).
			JSON(c)
	}
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrDeleteSearchMiss")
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

// findSynonym finds the synonym group of the :id param, or answers 404
func (q *searchController) findSynonym(c fiber.Ctx) (*models.SearchSynonym, error) {
	ctx := c.Context()
	ctxt := "SearchController-findSynonym"
	searchSynonymID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrParse")
		return nil, helper.NewResponse(fiber.StatusNotFound).
			SetMessage(models.ErrSearchSynonymNotFound.Error()).
			JSON(c)
	}
	searchSynonym, err := q.searchService.FindSearchSynonym(
		ctx,
		models.NewSearchSynonymFilter().
			WithSearchSynonymIDs(searchSynonymID),
	)
	if errors.Is(err, models.ErrSearchSynonymNotFound) {
		return nil, helper.NewResponse(fiber.StatusNotFound).
			SetMessage(err.Error()).
			JSON(c)
	}
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindSearchSynonym")
		return nil, helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	return searchSynonym, nil
}

// saveSynonym saves request in a transaction; a word already in another group answers 422
func (q *searchController) saveSynonym(c fiber.Ctx, request *models.SearchSynonym, statusCode int, message string) (err error) {
	ctx := c.Context()
	ctxt := "SearchController-saveSynonym"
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
	saved, err := q.searchService.SaveSearchSynonym(ctx, tx, request)
	if errors.Is(err, models.ErrSearchSynonymNotFound) {
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(err.Error()).
			JSON(c)
	}
	if err != nil {
		if !strings.HasPrefix(err.Error(), "words: ") {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrSaveSearchSynonym")
		}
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
		SetData(saved).
		JSON(c)
}
