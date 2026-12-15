package sanitizers

import (
	"context"
	"errors"
	"log/slog"
	"net/url"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/utils/v2"
	"github.com/roysitumorang/laukpauk/helper"
	"github.com/roysitumorang/laukpauk/models"
)

// FindContents reads the list query: screen (0 home, 1 search), q (title), limit and page.
func FindContents(ctx context.Context, c fiber.Ctx) (*models.ContentFilter, error) {
	ctxt := "ContentSanitizer-FindContents"
	response := models.NewContentFilter()
	originalURL, err := url.ParseRequestURI(c.OriginalURL())
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrParseRequestURI")
		return nil, err
	}
	urlValues := originalURL.Query()
	response.WithPaginationURL(helper.Sprintf("%s%s", c.BaseURL(), originalURL.Path))
	if value := strings.TrimSpace(c.Query("screen")); value != "" {
		screen, err := strconv.ParseUint(value, 10, 8)
		if _, ok := models.MapContentScreens[models.ContentScreen(screen)]; err != nil || !ok {
			return nil, errors.New("screen: not found")
		}
		response.WithScreens(models.ContentScreen(screen))
	}
	if keyword := strings.TrimSpace(c.Query("q")); keyword != "" {
		response.WithKeyword(keyword)
	}
	limit, err := models.ParseLimit(c.Query("limit"))
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrParseLimit")
		return nil, err
	}
	urlValues.Set("limit", strconv.FormatInt(limit, 10))
	pageNo, _ := utils.ParseInt(c.Query("page"))
	response.WithLimit(limit).
		WithPage(max(pageNo, 0)).
		WithUrlValues(urlValues)
	return response, nil
}

// ValidateContent reads a section: screen, content_type, title, position, link (banners) and visible.
func ValidateContent(ctx context.Context, c fiber.Ctx) (*models.Content, int, error) {
	ctxt := "ContentSanitizer-ValidateContent"
	var response models.Content
	if err := c.Bind().Body(&response); err != nil {
		if fiberErr, ok := errors.AsType[*fiber.Error](err); ok {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrBody")
			return nil, fiberErr.Code, err
		}
		return nil, fiber.StatusBadRequest, err
	}
	if err := response.Validate(); err != nil {
		return nil, fiber.StatusUnprocessableEntity, err
	}
	return &response, fiber.StatusOK, nil
}

// ValidateContentItem reads an item of a section of contentType: product_id, or photo and link_id; and caption.
func ValidateContentItem(ctx context.Context, c fiber.Ctx, contentType models.ContentType) (*models.ContentItem, int, error) {
	ctxt := "ContentSanitizer-ValidateContentItem"
	var body models.ContentItem
	if err := c.Bind().Body(&body); err != nil {
		if fiberErr, ok := errors.AsType[*fiber.Error](err); ok {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrBody")
			return nil, fiberErr.Code, err
		}
		return nil, fiber.StatusBadRequest, err
	}
	response := models.ContentItem{
		ProductID: body.ProductID,
		Photo:     body.Photo,
		LinkID:    body.LinkID,
		Caption:   body.Caption,
	}
	if err := response.Validate(contentType); err != nil {
		return nil, fiber.StatusUnprocessableEntity, err
	}
	return &response, fiber.StatusOK, nil
}
