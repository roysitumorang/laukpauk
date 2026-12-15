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

func FindSearchSynonyms(ctx context.Context, c fiber.Ctx) (*models.SearchSynonymFilter, error) {
	ctxt := "SearchSanitizer-FindSearchSynonyms"
	response := models.NewSearchSynonymFilter()
	originalURL, err := url.ParseRequestURI(c.OriginalURL())
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrParseRequestURI")
		return response, err
	}
	urlValues := originalURL.Query()
	response.WithPaginationURL(helper.Sprintf("%s%s", c.BaseURL(), originalURL.Path))
	if keyword := models.NormalizeProductKeyword(c.Query("q")); keyword != "" {
		urlValues.Set("q", keyword)
		response.WithKeyword(keyword)
	}
	sortings := searchSortings(urlValues, c.Query("sort_by"), models.MapSearchSynonymSortings)
	if len(sortings) == 0 {
		sortings = append(sortings, models.DefaultSortBy)
	}
	response.WithSortings(sortings...)
	limit, page, err := searchPage(c, urlValues)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrSearchPage")
		return nil, err
	}
	response.WithLimit(limit).
		WithPage(page).
		WithUrlValues(urlValues)
	return response, nil
}

func FindSearchMisses(ctx context.Context, c fiber.Ctx) (*models.SearchMissFilter, error) {
	ctxt := "SearchSanitizer-FindSearchMisses"
	response := models.NewSearchMissFilter()
	originalURL, err := url.ParseRequestURI(c.OriginalURL())
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrParseRequestURI")
		return response, err
	}
	urlValues := originalURL.Query()
	response.WithPaginationURL(helper.Sprintf("%s%s", c.BaseURL(), originalURL.Path))
	if keyword := models.NormalizeProductKeyword(c.Query("q")); keyword != "" {
		urlValues.Set("q", keyword)
		response.WithKeyword(keyword)
	}
	sortings := searchSortings(urlValues, c.Query("sort_by"), models.MapSearchMissSortings)
	if len(sortings) == 0 {
		sortings = append(sortings, models.DefaultSearchMissSortBy)
	}
	response.WithSortings(sortings...)
	limit, page, err := searchPage(c, urlValues)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrSearchPage")
		return nil, err
	}
	response.WithLimit(limit).
		WithPage(page).
		WithUrlValues(urlValues)
	return response, nil
}

func ValidateSearchSynonym(ctx context.Context, c fiber.Ctx) (*models.SearchSynonym, int, error) {
	ctxt := "SearchSanitizer-ValidateSearchSynonym"
	var response models.SearchSynonym
	err := c.Bind().Body(&response)
	if fiberErr, ok := errors.AsType[*fiber.Error](err); ok {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrBody")
		return &response, fiberErr.Code, err
	}
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrBody")
		return &response, fiber.StatusBadRequest, err
	}
	if err = (&response).Validate(); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrValidate")
		return &response, fiber.StatusBadRequest, err
	}
	return &response, fiber.StatusOK, nil
}

// searchSortings reads sort_by (field or field:direction, repeatable) against the fields allowed
func searchSortings(urlValues url.Values, sortBy string, allowed map[string]struct{}) []models.Sorting {
	values := urlValues["sort_by"]
	if len(values) == 0 {
		return nil
	}
	urlValues.Set("sort_by", sortBy)
	var sortings []models.Sorting
	for _, sorting := range values {
		field, order, found := strings.Cut(sorting, ":")
		if _, ok := allowed[field]; !ok {
			continue
		}
		if !found {
			sortings = append(sortings, models.Sorting{
				Field:     field,
				Direction: models.SortingDirectionAsc,
			})
		} else if models.SortingDirectionAsc.Equal(order) || models.SortingDirectionDesc.Equal(order) {
			sortings = append(sortings, models.Sorting{
				Field:     field,
				Direction: models.SortingDirection(order),
			})
		}
	}
	return sortings
}

// searchPage reads limit (see models.ParseLimit) and page (from 0)
func searchPage(c fiber.Ctx, urlValues url.Values) (limit, page int64, err error) {
	if limit, err = models.ParseLimit(c.Query("limit")); err != nil {
		return 0, 0, err
	}
	urlValues.Set("limit", strconv.FormatInt(limit, 10))
	page, _ = utils.ParseInt(c.Query("page"))
	return limit, max(page, 0), nil
}
