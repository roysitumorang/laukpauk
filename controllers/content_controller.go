package controllers

import (
	"context"
	"errors"
	"log/slog"
	"strconv"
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

// contentController serves the home and search screens' sections (legacy Konten): the seller manages them and their
// items, buyers read the visible ones.
type contentController struct {
	contentService      services.ContentService
	photoService        services.PhotoService
	userService         services.UserService
	jsonWebTokenService services.JsonWebTokenService
}

func NewContentController(
	contentService services.ContentService,
	photoService services.PhotoService,
	userService services.UserService,
	jsonWebTokenService services.JsonWebTokenService,
) *contentController {
	return &contentController{
		contentService:      contentService,
		photoService:        photoService,
		userService:         userService,
		jsonWebTokenService: jsonWebTokenService,
	}
}

func (q *contentController) Mount(r fiber.Router) {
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
	// public, as the home screen (shown before signing in)
	r.Group("/v1/buyer").
		Get("", q.V1BuyerIndex).
		Get("/:id", q.V1BuyerShow)
}

func contentFail(c fiber.Ctx, statusCode int, err error) error {
	return helper.NewResponse(statusCode).
		SetMessage(err.Error()).
		JSON(c)
}

// contentTx runs fn in a database transaction and commits it.
func contentTx(ctx context.Context, ctxt string, fn func(tx pgx.Tx) error) error {
	tx, err := repositories.BeginTx(ctx)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrBeginTx")
		return err
	}
	defer func() {
		if err := tx.Rollback(ctx); err != nil && !errors.Is(err, pgx.ErrTxClosed) {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrRollback")
		}
	}()
	if err = fn(tx); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// contentPhotoURLs makes the items' banner photos and products' photos full URLs.
func contentPhotoURLs(baseURL string, contents ...*models.Content) {
	for _, content := range contents {
		for _, item := range content.Items {
			if item.Photo != nil {
				item.Photo = new(item.PhotoPath(baseURL))
			}
			if item.Product != nil {
				item.Product.Photo = item.Product.PhotoPath(baseURL)
				item.Product.HideBasePrices()
			}
		}
	}
}

// V1SellerIndex lists the sections, by screen then position; screen (0 home, 1 search) and q (title) filter them.
func (q *contentController) V1SellerIndex(c fiber.Ctx) (err error) {
	ctx := c.Context()
	request, err := sanitizers.FindContents(ctx, c)
	if err != nil {
		return contentFail(c, fiber.StatusBadRequest, err)
	}
	rows, pagination, err := q.contentService.FindContents(ctx, request.WithRecordStatuses(models.RecordStatusActive))
	if err != nil {
		return contentFail(c, fiber.StatusUnprocessableEntity, err)
	}
	pagination.Rows = make([]any, len(rows))
	for i := range rows {
		pagination.Rows[i] = rows[i]
	}
	return helper.NewResponse(fiber.StatusOK).
		SetData(pagination).
		JSON(c)
}

func (q *contentController) V1SellerCreate(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "ContentController-V1SellerCreate"
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	request, statusCode, err := sanitizers.ValidateContent(ctx, c)
	if err != nil {
		return contentFail(c, statusCode, err)
	}
	now := models.NanoTime{Time: time.Now()}
	request.RecordStatus = models.RecordStatusActive
	request.CreatedBy = currentUser.ID
	request.CreatedAt = now
	request.UpdatedBy = currentUser.ID
	request.UpdatedAt = now
	var response *models.Content
	if err = contentTx(ctx, ctxt, func(tx pgx.Tx) (err error) {
		response, err = q.contentService.CreateContent(ctx, tx, request)
		return
	}); err != nil {
		return contentFail(c, fiber.StatusUnprocessableEntity, err)
	}
	return helper.NewResponse(fiber.StatusCreated).
		SetMessage("content created successfully").
		SetData(response).
		JSON(c)
}

// findContent reads an active content of the path's :id; nil and the error response when there is none.
func (q *contentController) findContent(c fiber.Ctx, visibleOnly bool) (*models.Content, error) {
	contentID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return nil, contentFail(c, fiber.StatusNotFound, models.ErrContentNotFound)
	}
	filter := models.NewContentFilter().
		WithContentIDs(contentID).
		WithRecordStatuses(models.RecordStatusActive)
	if visibleOnly {
		filter.WithVisible(new(true))
	}
	content, err := q.contentService.FindContent(c.Context(), filter)
	if errors.Is(err, models.ErrContentNotFound) {
		return nil, contentFail(c, fiber.StatusNotFound, err)
	}
	if err != nil {
		return nil, contentFail(c, fiber.StatusUnprocessableEntity, err)
	}
	return content, nil
}

// V1SellerShow shows a section with all its items (products as they are, even out of stock).
func (q *contentController) V1SellerShow(c fiber.Ctx) (err error) {
	content, err := q.findContent(c, false)
	if content == nil {
		return err
	}
	if err = q.contentService.WithItems(c.Context(), false, 0, content); err != nil {
		return contentFail(c, fiber.StatusUnprocessableEntity, err)
	}
	contentPhotoURLs(c.BaseURL(), content)
	return helper.NewResponse(fiber.StatusOK).
		SetData(content).
		JSON(c)
}

// V1SellerUpdate changes a section's title, position, link and visibility; its screen and content_type stay.
func (q *contentController) V1SellerUpdate(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "ContentController-V1SellerUpdate"
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	content, err := q.findContent(c, false)
	if content == nil {
		return err
	}
	request, statusCode, err := sanitizers.ValidateContent(ctx, c)
	if err != nil {
		return contentFail(c, statusCode, err)
	}
	if request.Screen != content.Screen || request.ContentType != content.ContentType {
		return contentFail(c, fiber.StatusUnprocessableEntity, errors.New("screen, content_type: cannot change"))
	}
	content.Title = request.Title
	content.Position = request.Position
	content.Link = request.Link
	content.Visible = request.Visible
	content.UpdatedBy = currentUser.ID
	content.UpdatedAt = models.NanoTime{Time: time.Now()}
	var response *models.Content
	if err = contentTx(ctx, ctxt, func(tx pgx.Tx) (err error) {
		response, err = q.contentService.UpdateContent(ctx, tx, content)
		return
	}); err != nil {
		return contentFail(c, fiber.StatusUnprocessableEntity, err)
	}
	return helper.NewResponse(fiber.StatusOK).
		SetMessage("content updated successfully").
		SetData(response).
		JSON(c)
}

func (q *contentController) V1SellerDelete(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "ContentController-V1SellerDelete"
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	content, err := q.findContent(c, false)
	if content == nil {
		return err
	}
	now := models.NanoTime{Time: time.Now()}
	content.RecordStatus = models.RecordStatusDeleted
	content.UpdatedBy = currentUser.ID
	content.UpdatedAt = now
	content.DeletedBy = &currentUser.ID
	content.DeletedAt = &now
	if err = contentTx(ctx, ctxt, func(tx pgx.Tx) (err error) {
		_, err = q.contentService.UpdateContent(ctx, tx, content)
		return
	}); err != nil {
		return contentFail(c, fiber.StatusUnprocessableEntity, err)
	}
	return helper.NewResponse(fiber.StatusNoContent).
		SendStatus(c)
}

// findContentItem reads an active item of content from the path's :item_id; nil and the error response when none.
func (q *contentController) findContentItem(c fiber.Ctx, content *models.Content) (*models.ContentItem, error) {
	itemID, err := uuid.Parse(c.Params("item_id"))
	if err != nil {
		return nil, contentFail(c, fiber.StatusNotFound, models.ErrContentItemNotFound)
	}
	item, err := q.contentService.FindContentItem(
		c.Context(),
		models.NewContentItemFilter().
			WithContentIDs(content.ID).
			WithContentItemIDs(itemID).
			WithRecordStatuses(models.RecordStatusActive),
	)
	if errors.Is(err, models.ErrContentItemNotFound) {
		return nil, contentFail(c, fiber.StatusNotFound, err)
	}
	if err != nil {
		return nil, contentFail(c, fiber.StatusUnprocessableEntity, err)
	}
	return item, nil
}

// attachPhoto links a banner's uploaded photo (POST /v1/seller/photos/content_items) to the item, in tx; a photo
// that was not uploaded is refused.
func (q *contentController) attachPhoto(ctx context.Context, tx pgx.Tx, item *models.ContentItem, userID uuid.UUID) error {
	if item.Photo == nil {
		return nil
	}
	photos, _, err := q.photoService.FindPhotos(
		ctx,
		models.NewPhotoFilter().
			WithRecordStatuses(models.RecordStatusActive).
			WithTableNames("content_items").
			WithFilenames(*item.Photo),
	)
	if err != nil {
		return err
	}
	if len(photos) == 0 {
		return errors.New("photo: not found")
	}
	for _, photo := range photos {
		if photo.TableID == nil {
			photo.TableID = &item.ID
			photo.UpdatedBy = userID
			photo.UpdatedAt = models.NanoTime{Time: time.Now()}
			if _, err = q.photoService.UpdatePhoto(ctx, tx, photo); err != nil {
				return err
			}
		}
	}
	return nil
}

// saveItem saves an item and answers: 409 for a product already in the section, 422 otherwise.
func (q *contentController) saveItem(c fiber.Ctx, ctxt string, item *models.ContentItem, userID uuid.UUID, statusCode int, message string) error {
	ctx := c.Context()
	var response *models.ContentItem
	err := contentTx(ctx, ctxt, func(tx pgx.Tx) (err error) {
		if item.New() {
			response, err = q.contentService.CreateContentItem(ctx, tx, item)
		} else {
			response, err = q.contentService.UpdateContentItem(ctx, tx, item)
		}
		if err != nil {
			return err
		}
		return q.attachPhoto(ctx, tx, response, userID)
	})
	if errors.Is(err, models.ErrContentItemDuplicatedProduct) {
		return contentFail(c, fiber.StatusConflict, err)
	}
	if err != nil {
		return contentFail(c, fiber.StatusUnprocessableEntity, err)
	}
	if response.Photo != nil {
		response.Photo = new(response.PhotoPath(c.BaseURL()))
	}
	return helper.NewResponse(statusCode).
		SetMessage(message).
		SetData(response).
		JSON(c)
}

// V1SellerCreateItem adds an item: product_id to a products section; photo (uploaded for content_items), link_id
// (what the section's link opens) and caption to a banners section.
func (q *contentController) V1SellerCreateItem(c fiber.Ctx) (err error) {
	ctxt := "ContentController-V1SellerCreateItem"
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	content, err := q.findContent(c, false)
	if content == nil {
		return err
	}
	request, statusCode, err := sanitizers.ValidateContentItem(c.Context(), c, content.ContentType)
	if err != nil {
		return contentFail(c, statusCode, err)
	}
	now := models.NanoTime{Time: time.Now()}
	request.RecordStatus = models.RecordStatusActive
	request.ContentID = content.ID
	request.CreatedBy = currentUser.ID
	request.CreatedAt = now
	request.UpdatedBy = currentUser.ID
	request.UpdatedAt = now
	return q.saveItem(c, ctxt, request, currentUser.ID, fiber.StatusCreated, "content item created successfully")
}

func (q *contentController) V1SellerUpdateItem(c fiber.Ctx) (err error) {
	ctxt := "ContentController-V1SellerUpdateItem"
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	content, err := q.findContent(c, false)
	if content == nil {
		return err
	}
	item, err := q.findContentItem(c, content)
	if item == nil {
		return err
	}
	request, statusCode, err := sanitizers.ValidateContentItem(c.Context(), c, content.ContentType)
	if err != nil {
		return contentFail(c, statusCode, err)
	}
	item.ProductID = request.ProductID
	item.Photo = request.Photo
	item.LinkID = request.LinkID
	item.Caption = request.Caption
	item.UpdatedBy = currentUser.ID
	item.UpdatedAt = models.NanoTime{Time: time.Now()}
	return q.saveItem(c, ctxt, item, currentUser.ID, fiber.StatusOK, "content item updated successfully")
}

func (q *contentController) V1SellerDeleteItem(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "ContentController-V1SellerDeleteItem"
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	content, err := q.findContent(c, false)
	if content == nil {
		return err
	}
	item, err := q.findContentItem(c, content)
	if item == nil {
		return err
	}
	now := models.NanoTime{Time: time.Now()}
	item.RecordStatus = models.RecordStatusDeleted
	item.UpdatedBy = currentUser.ID
	item.UpdatedAt = now
	item.DeletedBy = &currentUser.ID
	item.DeletedAt = &now
	if err = contentTx(ctx, ctxt, func(tx pgx.Tx) (err error) {
		_, err = q.contentService.UpdateContentItem(ctx, tx, item)
		return
	}); err != nil {
		return contentFail(c, fiber.StatusUnprocessableEntity, err)
	}
	return helper.NewResponse(fiber.StatusNoContent).
		SendStatus(c)
}

// V1BuyerIndex lists a screen's visible sections in position order (screen: 0 home, the default; 1 search), each with
// its newest limit items (default 8, at most 100), out-of-stock products left out. Replaces Konten/getKonten and
// Konten/getKontenItemFromThisKonten (one request instead of one per section).
func (q *contentController) V1BuyerIndex(c fiber.Ctx) (err error) {
	ctx := c.Context()
	screen, err := strconv.ParseUint(c.Query("screen", "0"), 10, 8)
	if _, ok := models.MapContentScreens[models.ContentScreen(screen)]; err != nil || !ok {
		return contentFail(c, fiber.StatusBadRequest, errors.New("screen: not found"))
	}
	limit, err := strconv.Atoi(c.Query("limit", "8"))
	if err != nil || limit < 1 {
		limit = 8
	}
	contents, _, err := q.contentService.FindContents(
		ctx,
		models.NewContentFilter().
			WithRecordStatuses(models.RecordStatusActive).
			WithScreens(models.ContentScreen(screen)).
			WithVisible(new(true)),
	)
	if err != nil {
		return contentFail(c, fiber.StatusUnprocessableEntity, err)
	}
	if err = q.contentService.WithItems(ctx, true, min(limit, 100), contents...); err != nil {
		return contentFail(c, fiber.StatusUnprocessableEntity, err)
	}
	contentPhotoURLs(c.BaseURL(), contents...)
	response := []*models.Content{}
	for _, content := range contents {
		if len(content.Items) > 0 {
			response = append(response, content)
		}
	}
	return helper.NewResponse(fiber.StatusOK).
		SetData(response).
		JSON(c)
}

// V1BuyerShow shows a visible section with all its items ("Lihat Semua").
func (q *contentController) V1BuyerShow(c fiber.Ctx) (err error) {
	content, err := q.findContent(c, true)
	if content == nil {
		return err
	}
	if err = q.contentService.WithItems(c.Context(), true, 0, content); err != nil {
		return contentFail(c, fiber.StatusUnprocessableEntity, err)
	}
	contentPhotoURLs(c.BaseURL(), content)
	return helper.NewResponse(fiber.StatusOK).
		SetData(content).
		JSON(c)
}
