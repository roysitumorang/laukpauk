package sanitizers

import (
	"context"
	"errors"
	"log/slog"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/utils/v2"
	"github.com/roysitumorang/laukpauk/helper"
	"github.com/roysitumorang/laukpauk/models"
)

func FindTransactions(ctx context.Context, c fiber.Ctx) (*models.TransactionFilter, error) {
	ctxt := "TransactionSanitizer-FindTransactions"
	response := models.NewTransactionFilter()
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
	if rawStatus := strings.TrimSpace(c.Query("status")); rawStatus != "" {
		urlValues.Set("status", rawStatus)
		status, _ := strconv.ParseUint(rawStatus, 10, 8)
		response.WithTransactionStatuses(models.TransactionStatus(status))
	}
	if rawCreatedAtStart := strings.TrimSpace(c.Query("created_at_start")); rawCreatedAtStart != "" {
		createdAtStart, err := time.Parse(time.RFC3339, rawCreatedAtStart)
		if err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrParse")
			return nil, err
		}
		urlValues.Set("created_at_start", createdAtStart.Format(time.RFC3339))
		response.WithCreatedAtStart(createdAtStart)
	}
	if rawCreatedAtEnd := strings.TrimSpace(c.Query("created_at_end")); rawCreatedAtEnd != "" {
		createdAtEnd, err := time.Parse(time.RFC3339, rawCreatedAtEnd)
		if err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrParse")
			return nil, err
		}
		urlValues.Set("created_at_end", createdAtEnd.Format(time.RFC3339))
		response.WithCreatedAtEnd(createdAtEnd)
	}
	if sortBy := urlValues["sort_by"]; len(sortBy) > 0 {
		urlValues.Set("sort_by", c.Query("sort_by"))
		var sortings []models.Sorting
		for _, sorting := range sortBy {
			if !strings.Contains(sorting, ":") {
				if _, ok := models.MapTransactionSortings[sorting]; ok {
					sortings = append(sortings, models.Sorting{
						Field:     sorting,
						Direction: models.SortingDirectionAsc,
					})
				}
			} else if items := strings.Split(sorting, ":"); len(items) == 2 {
				field, order := items[0], items[1]
				if _, ok := models.MapTransactionSortings[field]; ok &&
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
	limit, _ := utils.ParseInt(c.Query("limit"))
	if _, ok := models.MapLimits[limit]; !ok {
		limit = models.Limits[0]
	}
	urlValues.Set("limit", strconv.FormatInt(limit, 10))
	response.WithLimit(limit)
	page, _ := utils.ParseInt(c.Query("page"))
	page = max(page, 0)
	response.WithPage(page).
		WithUrlValues(urlValues)
	return response, nil
}

func ValidateTransaction(ctx context.Context, c fiber.Ctx) (*models.Transaction, int, error) {
	ctxt := "TransactionSanitizer-ValidateTransaction"
	var response models.Transaction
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

func ValidateTransactionPayment(ctx context.Context, c fiber.Ctx) (*models.TransactionPaymentWebhookNotification, int, error) {
	ctxt := "TransactionSanitizer-ValidateTransactionPayment"
	var response models.TransactionPaymentWebhookNotification
	err := c.Bind().Body(&response)
	if fiberErr, ok := errors.AsType[*fiber.Error](err); ok {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrBody")
		return &response, fiberErr.Code, err
	}
	return &response, fiber.StatusOK, nil
}

func ValidateTransactionCancellation(ctx context.Context, c fiber.Ctx) (*models.TransactionCancellation, int, error) {
	ctxt := "TransactionSanitizer-ValidateTransactionCancellation"
	var response models.TransactionCancellation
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

func ValidateTransactionReceipt(ctx context.Context, c fiber.Ctx) (*models.TransactionReceipt, int, error) {
	ctxt := "TransactionSanitizer-ValidateTransactionReceipt"
	var response models.TransactionReceipt
	if len(c.Body()) > 0 {
		err := c.Bind().Body(&response)
		if fiberErr, ok := errors.AsType[*fiber.Error](err); ok {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrBody")
			return &response, fiberErr.Code, err
		}
	}
	if err := (&response).Validate(); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrValidate")
		return &response, fiber.StatusBadRequest, err
	}
	return &response, fiber.StatusOK, nil
}

func ValidateTransactionRevision(ctx context.Context, c fiber.Ctx) (*models.TransactionRevision, int, error) {
	ctxt := "TransactionSanitizer-ValidateTransactionRevision"
	var response models.TransactionRevision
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

func ValidateTransactionShipment(ctx context.Context, c fiber.Ctx) (*models.TransactionShipment, int, error) {
	ctxt := "TransactionSanitizer-ValidateTransactionShipment"
	var response models.TransactionShipment
	err := c.Bind().Body(&response)
	if fiberErr, ok := errors.AsType[*fiber.Error](err); ok {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrBody")
		return &response, fiberErr.Code, err
	}
	return &response, fiber.StatusOK, nil
}
