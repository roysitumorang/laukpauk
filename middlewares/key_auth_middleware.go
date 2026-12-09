package middlewares

import (
	"errors"
	"slices"
	"strings"
	"time"
	"uuid"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/keyauth"
	"github.com/golang-jwt/jwt/v5"
	"github.com/roysitumorang/laukpauk/helper"
	"github.com/roysitumorang/laukpauk/keys"
	"github.com/roysitumorang/laukpauk/models"
	"github.com/roysitumorang/laukpauk/services"
)

func KeyAuthMiddleware(
	role string,
	userService services.UserService,
	jsonWebTokenService services.JsonWebTokenService,
	userLevels ...string,
) fiber.Handler {
	return keyauth.New(keyauth.Config{
		SuccessHandler: func(c fiber.Ctx) error {
			return c.Next()
		},
		ErrorHandler: func(c fiber.Ctx, err error) error {
			if err == nil {
				err = keyauth.ErrMissingOrMalformedAPIKey
			}
			if errors.Is(err, models.ErrAccessDenied) || errors.Is(err, models.ErrMobilePhoneNotConfirmed) {
				return helper.NewResponse(fiber.StatusForbidden).SetMessage(err.Error()).JSON(c)
			}
			return helper.NewResponse(fiber.StatusUnauthorized).SetMessage(err.Error()).JSON(c)
		},
		Validator: func(c fiber.Ctx, token string) (bool, error) {
			claims, err := bearerVerify(token)
			if err != nil {
				return false, err
			}
			userID, err := uuid.Parse(claims.ID)
			if err != nil {
				return false, keyauth.ErrMissingOrMalformedAPIKey
			}
			ctx := c.Context()
			currentUser, err := userService.FindUser(
				ctx,
				models.NewUserFilter().
					WithRoles(role).
					// a deactivated user's tokens stop working at once
					WithStatuses(models.UserStatusActive).
					WithUserIDs(userID),
			)
			if err != nil || currentUser == nil {
				return false, keyauth.ErrMissingOrMalformedAPIKey
			}
			if len(userLevels) > 0 && !slices.Contains(userLevels, currentUser.UserLevel) {
				return false, models.ErrAccessDenied
			}
			// a seller confirms the mobile phone (a new account, or a number the owner changed) before anything
			// else: only reading themself, signing out, the password, the mobile phone and push registration are
			// left (paths are rewritten: /v1/seller/users/me is /users/v1/seller/me)
			if role == models.RoleSeller && currentUser.MobilePhoneConfirmedAt == nil {
				path := c.Path()
				if !slices.Contains([]string{"/users/v1/seller/me", "/users/v1/seller/sign_out", "/users/v1/seller/password"}, path) &&
					!strings.HasPrefix(path, "/users/v1/seller/mobile_phone/") &&
					!strings.HasPrefix(path, "/notification_targets/") {
					return false, models.ErrMobilePhoneNotConfirmed
				}
			}
			jsonWebTokenID, err := uuid.Parse(claims.Subject)
			if err != nil {
				return false, keyauth.ErrMissingOrMalformedAPIKey
			}
			currentJsonWebToken, err := jsonWebTokenService.FindJsonWebToken(
				ctx,
				models.NewJsonWebTokenFilter().
					WithJsonWebTokenIDs(jsonWebTokenID),
			)
			if err != nil || currentJsonWebToken == nil {
				return false, keyauth.ErrMissingOrMalformedAPIKey
			}
			c.Locals(models.CurrentUser, currentUser)
			c.Locals(models.CurrentJsonWebToken, currentJsonWebToken)
			return true, nil
		},
	})
}

func bearerVerify(tokenString string) (*jwt.RegisteredClaims, error) {
	var claimsStruct jwt.RegisteredClaims
	token, err := jwt.ParseWithClaims(
		tokenString,
		&claimsStruct,
		func(_ *jwt.Token) (any, error) {
			return keys.InitPublicKey()
		},
	)
	if err != nil {
		return nil, err
	}
	if !token.Valid {
		return nil, errors.New("invalid JWT")
	}
	claims, ok := token.Claims.(*jwt.RegisteredClaims)
	if !ok {
		return nil, errors.New("invalid JWT")
	}
	if claims.Issuer != helper.GetJwtIssuer() {
		return nil, errors.New("iss is invalid")
	}
	if claims.ExpiresAt.Before(time.Now()) {
		return nil, errors.New("JWT is expired")
	}
	return claims, nil
}
