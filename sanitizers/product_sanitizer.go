package sanitizers

import (
	"context"
	"errors"
	"log/slog"
	"net/url"
	"strconv"
	"strings"
	"uuid"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/utils/v2"
	"github.com/roysitumorang/laukpauk/helper"
	"github.com/roysitumorang/laukpauk/models"
)

func FindProducts(ctx context.Context, c fiber.Ctx) (*models.ProductFilter, error) {
	ctxt := "ProductSanitizer-FindProducts"
	response := models.NewProductFilter()
	originalURL, err := url.ParseRequestURI(c.OriginalURL())
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrParseRequestURI")
		return nil, err
	}
	urlValues := originalURL.Query()
	response.WithPaginationURL(helper.Sprintf("%s%s", c.BaseURL(), originalURL.Path))
	if fromRowNo, err := strconv.ParseInt(c.Query("next_row_no"), 10, 64); err == nil && fromRowNo > 0 {
		urlValues.Set("next_row_no", strconv.FormatInt(fromRowNo, 10))
		response.WithFromRowNo(&fromRowNo)
	}
	if keyword := models.NormalizeProductKeyword(c.Query("q")); keyword != "" {
		urlValues.Set("q", keyword)
		response.WithKeyword(keyword)
	}
	if productCategoryID := strings.TrimSpace(c.Query("product_category_id")); productCategoryID != "" {
		id, err := uuid.Parse(productCategoryID)
		if err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrParse")
			return nil, errors.New("product_category_id: is invalid")
		}
		urlValues.Set("product_category_id", id.String())
		response.WithProductCategoryIDs(id)
	}
	if sortBy := urlValues["sort_by"]; len(sortBy) > 0 {
		urlValues.Set("sort_by", c.Query("sort_by"))
		var sortings []models.Sorting
		for _, sorting := range sortBy {
			if !strings.Contains(sorting, ":") {
				if _, ok := models.MapProductSortings[sorting]; ok {
					sortings = append(sortings, models.Sorting{
						Field:     sorting,
						Direction: models.SortingDirectionAsc,
					})
				}
			} else if items := strings.Split(sorting, ":"); len(items) == 2 {
				field, order := items[0], items[1]
				if _, ok := models.MapProductSortings[field]; ok &&
					(models.SortingDirectionAsc.Equal(order) ||
						models.SortingDirectionDesc.Equal(order)) {
					sortings = append(sortings, models.Sorting{
						Field:     field,
						Direction: models.SortingDirection(order),
					})
				}
			}
		}
		response.WithSortings(sortings...)
	} else {
		// a search lists the best matches first, and a signed-in buyer's familiar products come first in both;
		// without a keyword or a buyer, relevance falls back to the default order (see ProductRepository)
		response.WithSortings(models.RelevanceSortBy)
	}
	limit, err := models.ParseLimit(c.Query("limit"))
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrParseLimit")
		return nil, err
	}
	urlValues.Set("limit", strconv.FormatInt(limit, 10))
	response.WithLimit(limit)
	page, _ := utils.ParseInt(c.Query("page"))
	page = max(page, 0)
	response.WithPage(page).
		WithUrlValues(urlValues)
	return response, nil
}

func ValidateProduct(
	ctx context.Context,
	c fiber.Ctx,
) (
	*models.Product,
	int,
	error,
) {
	ctxt := "ProductSanitizer-ValidateProduct"
	var response models.Product
	if err := c.Bind().JSON(&response); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrJSON")
		return nil, fiber.StatusBadRequest, err
	}
	if err := (&response).Validate(); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrValidate")
		return nil, fiber.StatusBadRequest, err
	}
	return &response, fiber.StatusOK, nil
}
