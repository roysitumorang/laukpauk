package sanitizers

import (
	"context"
	"log/slog"
	"net/url"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/utils/v2"
	"github.com/roysitumorang/laukpauk/helper"
	"github.com/roysitumorang/laukpauk/models"
)

func FindVouchers(ctx context.Context, c fiber.Ctx) (*models.VoucherFilter, error) {
	ctxt := "VoucherSanitizer-FindVouchers"
	response := models.NewVoucherFilter()
	originalURL, err := url.ParseRequestURI(c.OriginalURL())
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrParseRequestURI")
		return nil, err
	}
	urlValues := originalURL.Query()
	response.WithPaginationURL(helper.Sprintf("%s%s", c.BaseURL(), originalURL.Path))
	if keyword := strings.TrimSpace(c.Query("q")); keyword != "" {
		urlValues.Set("q", keyword)
		response.WithKeyword(keyword)
	}
	purchase, _ := strconv.ParseInt(c.Query("purchase"), 10, 64)
	if purchase > 0 {
		urlValues.Set("purchase", strconv.FormatInt(purchase, 10))
		response.WithPurchase(purchase)
	}
	if sortBy := urlValues["sort_by"]; len(sortBy) > 0 {
		urlValues.Set("sort_by", c.Query("sort_by"))
		var sortings []models.Sorting
		for _, sorting := range sortBy {
			if !strings.Contains(sorting, ":") {
				if _, ok := models.MapVoucherSortings[sorting]; ok {
					sortings = append(sortings, models.Sorting{
						Field:     sorting,
						Direction: models.SortingDirectionAsc,
					})
				}
			} else if items := strings.Split(sorting, ":"); len(items) == 2 {
				field, order := items[0], items[1]
				if _, ok := models.MapVoucherSortings[field]; ok &&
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

func ValidateVoucher(ctx context.Context, c fiber.Ctx) (*models.Voucher, int, error) {
	ctxt := "VoucherSanitizer-ValidateVoucher"
	var response models.Voucher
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
