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

func FindNotifications(ctx context.Context, c fiber.Ctx) (*models.NotificationFilter, error) {
	ctxt := "NotificationSanitizer-FindNotifications"
	response := models.NewNotificationFilter()
	originalURL, err := url.ParseRequestURI(c.OriginalURL())
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrParseRequestURI")
		return response, err
	}
	urlValues := originalURL.Query()
	response.WithPaginationURL(helper.Sprintf("%s%s", c.BaseURL(), originalURL.Path))
	// notification_type (repeatable) narrows the list; unread=true leaves the read ones out
	if notificationTypes := urlValues["notification_type"]; len(notificationTypes) > 0 {
		var filter []models.NotificationType
		for _, value := range notificationTypes {
			notificationType := models.NotificationType(strings.TrimSpace(value))
			if _, ok := models.MapNotificationTypes[notificationType]; !ok {
				helper.Log(ctx, slog.LevelError, "notification_type: not found", ctxt, "ErrNotificationType")
				return response, errors.New("notification_type: not found")
			}
			filter = append(filter, notificationType)
		}
		response.WithNotificationTypes(filter...)
	}
	if c.Query("unread") == "true" {
		response.WithReadAtBlank(new(true))
	}
	if keyword := strings.TrimSpace(c.Query("q")); keyword != "" {
		urlValues.Set("q", keyword)
		response.WithKeyword(keyword)
	}
	if sortBy := urlValues["sort_by"]; len(sortBy) > 0 {
		urlValues.Set("sort_by", c.Query("sort_by"))
		var sortings []models.Sorting
		for _, sorting := range sortBy {
			if !strings.Contains(sorting, ":") {
				if _, ok := models.MapNotificationSortings[sorting]; ok {
					sortings = append(sortings, models.Sorting{
						Field:     sorting,
						Direction: models.SortingDirectionAsc,
					})
				}
			} else if items := strings.Split(sorting, ":"); len(items) == 2 {
				field, order := items[0], items[1]
				if _, ok := models.MapNotificationSortings[field]; ok &&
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

func ValidateNotification(
	ctx context.Context,
	c fiber.Ctx,
) (*models.Notification, int, error) {
	ctxt := "NotificationSanitizer-ValidateNotification"
	var response models.Notification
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
