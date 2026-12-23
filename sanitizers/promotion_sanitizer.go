package sanitizers

import (
	"context"
	"errors"
	"net/url"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/utils/v2"
	"github.com/roysitumorang/laukpauk/helper"
	"github.com/roysitumorang/laukpauk/models"
)

func FindPromotions(ctx context.Context, c fiber.Ctx) (*models.PromotionFilter, error) {
	response := models.NewPromotionFilter()
	originalURL, err := url.ParseRequestURI(c.OriginalURL())
	if err != nil {
		return nil, err
	}
	urlValues := originalURL.Query()
	response.WithPaginationURL(helper.Sprintf("%s%s", c.BaseURL(), originalURL.Path))
	if keyword := strings.TrimSpace(c.Query("q")); keyword != "" {
		urlValues.Set("q", keyword)
		response.WithKeyword(keyword)
	}
	// promotion_type (0 code, 1 product) narrows the list
	if value := strings.TrimSpace(c.Query("promotion_type")); value != "" {
		promotionType, err := strconv.ParseUint(value, 10, 8)
		if _, ok := models.MapPromotionTypes[models.PromotionType(promotionType)]; err != nil || !ok {
			return nil, errors.New("promotion_type: not found")
		}
		response.WithPromotionTypes(models.PromotionType(promotionType))
	}
	if sortBy := urlValues["sort_by"]; len(sortBy) > 0 {
		urlValues.Set("sort_by", c.Query("sort_by"))
		var sortings []models.Sorting
		for _, sorting := range sortBy {
			if !strings.Contains(sorting, ":") {
				if _, ok := models.MapPromotionSortings[sorting]; ok {
					sortings = append(sortings, models.Sorting{
						Field:     sorting,
						Direction: models.SortingDirectionAsc,
					})
				}
			} else if items := strings.Split(sorting, ":"); len(items) == 2 {
				field, order := items[0], items[1]
				if _, ok := models.MapPromotionSortings[field]; ok &&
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
		response.WithSortings(models.DefaultSortBy)
	}
	limit, err := models.ParseLimit(c.Query("limit"))
	if err != nil {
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

// ValidatePromotion reads a promotion; promotionType, when given (an update), is the promotion's own type, which
// does not change.
func ValidatePromotion(
	ctx context.Context,
	c fiber.Ctx,
	promotionType *models.PromotionType,
) (
	*models.Promotion,
	int,
	error,
) {
	var response models.Promotion
	err := c.Bind().Body(&response)
	if fiberErr, ok := errors.AsType[*fiber.Error](err); ok {
		return &response, fiberErr.Code, err
	}
	if promotionType != nil {
		response.PromotionType = *promotionType
	}
	if err = (&response).Validate(); err != nil {
		return &response, fiber.StatusUnprocessableEntity, err
	}
	return &response, fiber.StatusOK, nil
}

// ValidatePromotionItem reads what the seller sets on a promotion item: product_variant_id, promotion_discount,
// max_quantity_per_buyer, total_quantity and description.
func ValidatePromotionItem(
	ctx context.Context,
	c fiber.Ctx,
) (
	*models.PromotionItem,
	int,
	error,
) {
	var body models.PromotionItem
	err := c.Bind().Body(&body)
	if fiberErr, ok := errors.AsType[*fiber.Error](err); ok {
		return nil, fiberErr.Code, err
	}
	response := models.PromotionItem{
		ProductVariantID:    body.ProductVariantID,
		PromotionDiscount:   body.PromotionDiscount,
		MaxQuantityPerBuyer: body.MaxQuantityPerBuyer,
		TotalQuantity:       body.TotalQuantity,
		Description:         body.Description,
	}
	if err = response.Validate(); err != nil {
		return nil, fiber.StatusUnprocessableEntity, err
	}
	return &response, fiber.StatusOK, nil
}
