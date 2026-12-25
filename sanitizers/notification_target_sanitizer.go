package sanitizers

import (
	"context"
	"errors"

	"github.com/gofiber/fiber/v3"
	"github.com/roysitumorang/laukpauk/models"
)

func ValidateNotificationTarget(ctx context.Context, c fiber.Ctx) (*models.NotificationTarget, int, error) {
	var response models.NotificationTarget
	err := c.Bind().Body(&response)
	if fiberErr, ok := errors.AsType[*fiber.Error](err); ok {
		return &response, fiberErr.Code, err
	}
	if err = (&response).Validate(); err != nil {
		return &response, fiber.StatusBadRequest, err
	}
	return &response, fiber.StatusOK, nil
}
