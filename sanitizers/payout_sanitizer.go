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

func FindPayouts(ctx context.Context, c fiber.Ctx) (*models.PayoutFilter, error) {
	ctxt := "PayoutSanitizer-FindPayouts"
	response := models.NewPayoutFilter()
	originalURL, err := url.ParseRequestURI(c.OriginalURL())
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrParseRequestURI")
		return response, err
	}
	urlValues := originalURL.Query()
	response.WithPaginationURL(helper.Sprintf("%s%s", c.BaseURL(), originalURL.Path))
	if statuses := urlValues["status"]; len(statuses) > 0 {
		var filter []models.PayoutStatus
		for _, value := range statuses {
			status, err := strconv.ParseUint(strings.TrimSpace(value), 10, 8)
			if _, ok := models.MapPayoutStatuses[models.PayoutStatus(status)]; err != nil || !ok {
				helper.Log(ctx, slog.LevelError, "status: not found", ctxt, "ErrParseUint")
				return response, errors.New("status: not found")
			}
			filter = append(filter, models.PayoutStatus(status))
		}
		response.WithPayoutStatuses(filter...)
	}
	if sortBy := urlValues["sort_by"]; len(sortBy) > 0 {
		urlValues.Set("sort_by", c.Query("sort_by"))
		var sortings []models.Sorting
		for _, sorting := range sortBy {
			if !strings.Contains(sorting, ":") {
				if _, ok := models.MapPayoutSortings[sorting]; ok {
					sortings = append(sortings, models.Sorting{
						Field:     sorting,
						Direction: models.SortingDirectionAsc,
					})
				}
			} else if items := strings.Split(sorting, ":"); len(items) == 2 {
				field, order := items[0], items[1]
				if _, ok := models.MapPayoutSortings[field]; ok &&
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
	if beforeID := strings.TrimSpace(c.Query("before_id")); beforeID != "" {
		id, err := uuid.Parse(beforeID)
		if err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrParse")
			return nil, errors.New("before_id: is invalid")
		}
		urlValues.Set("before_id", id.String())
		response.WithBeforeID(&id)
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

func ValidatePayoutRequest(ctx context.Context, c fiber.Ctx) (*models.PayoutRequest, int, error) {
	ctxt := "PayoutSanitizer-ValidatePayoutRequest"
	var response models.PayoutRequest
	err := c.Bind().Body(&response)
	if fiberErr, ok := errors.AsType[*fiber.Error](err); ok {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrBody")
		return &response, fiberErr.Code, err
	}
	if err = (&response).Validate(); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrValidate")
		return &response, fiber.StatusBadRequest, err
	}
	return &response, fiber.StatusOK, nil
}

func ValidatePayoutApproval(ctx context.Context, c fiber.Ctx) (*models.PayoutApproval, int, error) {
	ctxt := "PayoutSanitizer-ValidatePayoutApproval"
	var response models.PayoutApproval
	err := c.Bind().Body(&response)
	if fiberErr, ok := errors.AsType[*fiber.Error](err); ok {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrBody")
		return &response, fiberErr.Code, err
	}
	if err = (&response).Validate(); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrValidate")
		return &response, fiber.StatusBadRequest, err
	}
	return &response, fiber.StatusOK, nil
}

func ValidatePayoutRejection(ctx context.Context, c fiber.Ctx) (*models.PayoutRejection, int, error) {
	ctxt := "PayoutSanitizer-ValidatePayoutRejection"
	var response models.PayoutRejection
	err := c.Bind().Body(&response)
	if fiberErr, ok := errors.AsType[*fiber.Error](err); ok {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrBody")
		return &response, fiberErr.Code, err
	}
	if err = (&response).Validate(); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrValidate")
		return &response, fiber.StatusBadRequest, err
	}
	return &response, fiber.StatusOK, nil
}
