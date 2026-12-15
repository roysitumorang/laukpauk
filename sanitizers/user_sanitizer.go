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

func ValidateSignUp(ctx context.Context, c fiber.Ctx) (*models.SignUp, int, error) {
	ctxt := "UserSanitizer-ValidateSignUp"
	var response models.SignUp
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

func ValidateSignIn(ctx context.Context, c fiber.Ctx) (*models.SignInRequest, int, error) {
	ctxt := "UserSanitizer-ValidateSignIn"
	var response models.SignInRequest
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

func ValidateWhatsappCodePoll(ctx context.Context, c fiber.Ctx) (*models.WhatsappCodePoll, int, error) {
	ctxt := "UserSanitizer-ValidateWhatsappCodePoll"
	var response models.WhatsappCodePoll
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

func ValidateWhatsappCodeRequest(ctx context.Context, c fiber.Ctx) (*models.WhatsappCodeRequest, int, error) {
	ctxt := "UserSanitizer-ValidateWhatsappCodeRequest"
	var response models.WhatsappCodeRequest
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

func ValidatePasswordReset(ctx context.Context, c fiber.Ctx) (*models.PasswordReset, int, error) {
	ctxt := "UserSanitizer-ValidatePasswordReset"
	var response models.PasswordReset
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

func ValidateMobilePhoneChange(ctx context.Context, c fiber.Ctx) (*models.MobilePhoneChange, int, error) {
	ctxt := "UserSanitizer-ValidateMobilePhoneChange"
	var response models.MobilePhoneChange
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

func ConfirmMobilePhone(ctx context.Context, c fiber.Ctx) (*models.MobilePhoneConfirmation, int, error) {
	ctxt := "UserSanitizer-ConfirmMobilePhone"
	var response models.MobilePhoneConfirmation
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

// FindUsers reads a seller's user list query: q, role (seller or buyer), status (active, deactivated or locked), sort_by, limit and page.
func FindUsers(ctx context.Context, c fiber.Ctx) (*models.UserFilter, error) {
	ctxt := "UserSanitizer-FindUsers"
	response := models.NewUserFilter()
	originalURL, err := url.ParseRequestURI(c.OriginalURL())
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrParseRequestURI")
		return response, err
	}
	urlValues := originalURL.Query()
	response.WithPaginationURL(helper.Sprintf("%s%s", c.BaseURL(), originalURL.Path))
	if keyword := strings.TrimSpace(c.Query("q")); keyword != "" {
		urlValues.Set("q", keyword)
		response.WithKeyword(keyword)
	}
	if role := c.Query("role"); role != "" {
		if _, ok := models.MapRoles[role]; !ok {
			return response, errors.New("role: not found")
		}
		urlValues.Set("role", role)
		response.WithRoles(role)
	}
	if status := c.Query("status"); status != "" {
		switch status {
		case models.UserStatusActive, models.UserStatusDeactivated, models.UserStatusDeleted:
			response.WithStatuses(status)
		case "locked":
			response.WithStatuses(models.UserStatusActive).WithLocked()
		default:
			return response, errors.New("status: not found")
		}
		urlValues.Set("status", status)
	}
	var sortings []models.Sorting
	for _, sorting := range urlValues["sort_by"] {
		field, order, found := strings.Cut(sorting, ":")
		if !found {
			order = string(models.SortingDirectionAsc)
		}
		if _, ok := models.MapUserSortings[field]; ok &&
			(models.SortingDirectionAsc.Equal(order) || models.SortingDirectionDesc.Equal(order)) {
			sortings = append(sortings, models.Sorting{Field: field, Direction: models.SortingDirection(order)})
		}
	}
	if len(sortings) > 0 {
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

func ValidateSellerAccount(ctx context.Context, c fiber.Ctx, creating bool) (*models.SellerAccount, int, error) {
	ctxt := "UserSanitizer-ValidateSellerAccount"
	var response models.SellerAccount
	if err := c.Bind().JSON(&response); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrJSON")
		return nil, fiber.StatusBadRequest, err
	}
	if err := (&response).Validate(creating); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrValidate")
		return nil, fiber.StatusBadRequest, err
	}
	return &response, fiber.StatusOK, nil
}

func ValidateUserProfile(ctx context.Context, c fiber.Ctx) (*models.UserProfile, int, error) {
	ctxt := "UserSanitizer-ValidateUserProfile"
	var response models.UserProfile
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

func ValidatePasswordChange(ctx context.Context, c fiber.Ctx, includeCurrentPassword bool) (*models.PasswordChange, int, error) {
	ctxt := "UserSanitizer-ValidatePasswordChange"
	var response models.PasswordChange
	if err := c.Bind().JSON(&response); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrJSON")
		return nil, fiber.StatusBadRequest, err
	}
	if err := (&response).Validate(includeCurrentPassword); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrValidate")
		return nil, fiber.StatusBadRequest, err
	}
	return &response, fiber.StatusOK, nil
}

func ValidateAccountDeletion(ctx context.Context, c fiber.Ctx) (*models.AccountDeletion, int, error) {
	ctxt := "UserSanitizer-ValidateAccountDeletion"
	var response models.AccountDeletion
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

func ValidateDeactivation(ctx context.Context, c fiber.Ctx) (*models.Deactivation, int, error) {
	ctxt := "UserSanitizer-ValidateDeactivation"
	var response models.Deactivation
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
