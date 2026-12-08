package controllers

import (
	"context"
	"errors"
	"log/slog"
	"time"
	"uuid"

	"github.com/gofiber/fiber/v3"
	"github.com/jackc/pgx/v5"
	"github.com/roysitumorang/laukpauk/externals"
	"github.com/roysitumorang/laukpauk/helper"
	"github.com/roysitumorang/laukpauk/middlewares"
	"github.com/roysitumorang/laukpauk/models"
	"github.com/roysitumorang/laukpauk/repositories"
	"github.com/roysitumorang/laukpauk/sanitizers"
	"github.com/roysitumorang/laukpauk/services"
)

type userController struct {
	userService         services.UserService
	jsonWebTokenService services.JsonWebTokenService
	textMessageService  services.TextMessageService
	notificationService services.NotificationService
	kafkaClient         *externals.KafkaClient
	settingService      services.SettingService
	photoService        services.PhotoService
}

func NewUserController(
	userService services.UserService,
	jsonWebTokenService services.JsonWebTokenService,
	textMessageService services.TextMessageService,
	notificationService services.NotificationService,
	kafkaClient *externals.KafkaClient,
	settingService services.SettingService,
	photoService services.PhotoService,
) *userController {
	return &userController{
		settingService:      settingService,
		photoService:        photoService,
		userService:         userService,
		jsonWebTokenService: jsonWebTokenService,
		textMessageService:  textMessageService,
		notificationService: notificationService,
		kafkaClient:         kafkaClient,
	}
}

func (q *userController) Mount(r fiber.Router) {
	sellerKeyAuth := middlewares.KeyAuthMiddleware(models.RoleSeller, q.userService, q.jsonWebTokenService)
	sellerOwnerKeyAuth := middlewares.KeyAuthMiddleware(models.RoleSeller, q.userService, q.jsonWebTokenService, models.UserLevelSellerOwner)
	r.Group("/v1/seller").
		Post("/sign_in", q.V1SellerSignIn).
		Get("/me", sellerKeyAuth, q.V1SellerMe).
		Put("/password", sellerKeyAuth, q.V1SellerChangePassword).
		Delete("/sign_out", sellerKeyAuth, q.V1SellerSignOut).
		Get("", sellerKeyAuth, q.V1SellerIndex).
		Post("", sellerOwnerKeyAuth, q.V1SellerCreate).
		Get("/:id", sellerKeyAuth, q.V1SellerShow).
		Put("/:id", sellerOwnerKeyAuth, q.V1SellerUpdate).
		Put("/:id/password", sellerOwnerKeyAuth, q.V1SellerUpdatePassword).
		Put("/:id/deactivate", sellerKeyAuth, q.V1SellerDeactivate).
		Put("/:id/activate", sellerKeyAuth, q.V1SellerActivate)
	buyerKeyAuth := middlewares.KeyAuthMiddleware(models.RoleBuyer, q.userService, q.jsonWebTokenService)
	r.Group("/v1/buyer").
		Post("", q.V1BuyerSignUp).
		Post("/sign_in", q.V1BuyerSignIn).
		Get("/me", buyerKeyAuth, q.V1BuyerMe).
		Put("/password", buyerKeyAuth, q.V1BuyerChangePassword).
		Delete("/sign_out", buyerKeyAuth, q.V1BuyerSignOut).
		Post("/mobile_phone/confirm", buyerKeyAuth, q.V1BuyerConfirmMobilePhone)

}

func (q *userController) V1SellerSignIn(c fiber.Ctx) error {
	ctx := c.Context()
	ctxt := "UserController-V1SellerSignIn"
	request, statusCode, err := sanitizers.ValidateSignIn(ctx, c)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrValidateSignIn")
		return helper.NewResponse(statusCode).
			SetMessage(err.Error()).
			JSON(c)
	}
	user, err := q.userService.FindUser(
		ctx,
		models.NewUserFilter().
			WithRoles(models.RoleSeller).
			WithLogin(request.Login).
			WithStatuses(models.UserStatusActive),
	)
	if errors.Is(err, models.ErrUserNotFound) {
		return helper.NewResponse(fiber.StatusBadRequest).
			SetMessage(models.ErrLoginFailed.Error()).
			JSON(c)
	}
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindUser")
		return helper.NewResponse(fiber.StatusBadRequest).
			SetMessage(err.Error()).
			JSON(c)
	}
	tx, err := repositories.BeginTx(ctx)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrBeginTx")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	defer func(ctx context.Context) {
		if err = tx.Rollback(ctx); errors.Is(err, pgx.ErrTxClosed) {
			err = nil
		}
		if err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrRollback")
		}
	}(ctx)
	if user, err = q.userService.LockUser(ctx, tx, user.ID); err != nil {
		if errors.Is(err, models.ErrUserNotFound) {
			return helper.NewResponse(fiber.StatusBadRequest).
				SetMessage(models.ErrLoginFailed.Error()).
				JSON(c)
		}
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrLockUser")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	if user.Role != models.RoleSeller || user.Status != models.UserStatusActive || user.EncryptedPassword == nil {
		return helper.NewResponse(fiber.StatusBadRequest).
			SetMessage(models.ErrLoginFailed.Error()).
			JSON(c)
	}
	loginLockoutDuration := helper.GetLoginLockoutDuration()
	now := time.Now().In(time.Local)
	if user.LockedAt != nil && user.LockedAt.Add(loginLockoutDuration).After(now) {
		return helper.NewResponse(fiber.StatusBadRequest).
			SetMessage(models.ErrUserLocked.Error()).
			JSON(c)
	}
	matched, err := helper.VerifyPassword(request.Password, *user.EncryptedPassword)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrVerifyPassword")
		return helper.NewResponse(fiber.StatusBadRequest).
			SetMessage(err.Error()).
			JSON(c)
	}
	loginMaxFailedAttempts := helper.GetLoginMaxFailedAttempts()
	var unlockToken string
	if !matched {
		if user, err = q.userService.AddFailedAttempts(
			ctx,
			tx,
			user.ID,
			models.NanoTime{Time: now.Add(-loginLockoutDuration)},
		); err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrAddFailedAttempts")
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(err.Error()).
				JSON(c)
		}
		if user.FailedAttempts >= loginMaxFailedAttempts && user.UnlockToken == nil {
			unlockToken = helper.RandomNumber(6)
			user.UnlockToken = new(helper.ComputeHMAC(unlockToken))
			user.LockedAt = new(models.NanoTime{Time: now})
		}
	} else {
		user.SignInCount++
		if user.CurrentSignInAt != nil {
			user.LastSignInAt = new(*user.CurrentSignInAt)
		}
		if user.CurrentSignInIP != nil {
			user.LastSignInIP = new(*user.CurrentSignInIP)
		}
		user.CurrentSignInAt = new(models.NanoTime{Time: now})
		user.CurrentSignInIP = new(c.IP())
		user.FailedAttempts = 0
		user.UnlockToken = nil
		user.LockedAt = nil
	}
	response, err := q.userService.UpdateUser(
		ctx,
		tx,
		user,
	)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrUpdateUser")
		return helper.NewResponse(fiber.StatusBadRequest).
			SetMessage(err.Error()).
			JSON(c)
	}
	if !matched {
		var textMessage *models.TextMessage
		if unlockToken != "" {
			if textMessage, err = q.textMessageService.CreateTextMessage(
				ctx,
				tx,
				&models.TextMessage{
					UserID:      response.ID,
					MobilePhone: response.MobilePhone,
					MessageType: models.TextMessageTypeOtp,
					Body:        helper.Sprintf("Use %s to unlock your account. If you did not sign up, ignore this message.", unlockToken),
					CreatedBy:   &response.ID,
					CreatedAt:   models.NanoTime{Time: now},
					UpdatedAt:   models.NanoTime{Time: now},
				},
			); err != nil {
				helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCreateTextMessage")
				return helper.NewResponse(fiber.StatusUnprocessableEntity).
					SetMessage(err.Error()).
					JSON(c)
			}
		}
		if err = tx.Commit(ctx); err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCommit")
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(err.Error()).
				JSON(c)
		}
		if textMessage != nil {
			go func() {
				if err := q.kafkaClient.Publish(
					ctx,
					models.TopicMessage{
						Topic: models.TopicTextMessage,
						Event: models.TopicTextMessageEventSend,
						ID:    textMessage.ID,
					},
				); err != nil {
					helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrPublish")
				}
			}()
		}
		err = models.ErrLoginFailed
		if response.LockedAt != nil {
			err = models.ErrUserLocked
		} else if response.FailedAttempts == loginMaxFailedAttempts-1 {
			err = models.ErrUserSignInLastAttempt
		}
		return helper.NewResponse(fiber.StatusBadRequest).
			SetMessage(err.Error()).
			JSON(c)
	}
	expiredAt := now.Add(helper.GetAccessTokenAge()).Add(time.Nanosecond)
	jsonWebTokenRequest := &models.JsonWebToken{
		UserID:    user.ID,
		UserAgent: c.UserAgent(),
		CreatedAt: models.NanoTime{Time: now},
		ExpiredAt: models.NanoTime{Time: expiredAt},
	}
	jsonWebToken, err := q.jsonWebTokenService.CreateJsonWebToken(ctx, tx, jsonWebTokenRequest)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCreateJsonWebToken")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	tokenString, err := helper.GenerateAccessToken(user.ID.String(), jsonWebToken.ID.String(), user.MobilePhone, jsonWebToken.CreatedAt.Time, jsonWebToken.ExpiredAt.Time)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrGenerateAccessToken")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	if err = tx.Commit(ctx); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCommit")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	return helper.NewResponse(fiber.StatusCreated).
		SetData(models.SignInResponse{
			IDToken:   tokenString,
			ExpiredAt: jsonWebToken.ExpiredAt,
			User:      response,
		}).
		JSON(c)
}

func (q *userController) V1SellerMe(c fiber.Ctx) error {
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	return helper.NewResponse(fiber.StatusOK).
		SetData(currentUser).
		JSON(c)
}

func (q *userController) V1SellerChangePassword(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "UserController-V1SellerChangePassword"
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	request, statusCode, err := sanitizers.ValidatePasswordChange(ctx, c, currentUser.EncryptedPassword != nil)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrValidatePasswordChange")
		return helper.NewResponse(statusCode).
			SetMessage(err.Error()).
			JSON(c)
	}
	if currentUser.EncryptedPassword != nil {
		matched, err := helper.VerifyPassword(request.CurrentPassword, *currentUser.EncryptedPassword)
		if err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrVerifyPassword")
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(err.Error()).
				JSON(c)
		}
		if !matched {
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage("current_password: invalid").
				JSON(c)
		}
		if matched, err = helper.VerifyPassword(request.NewPassword, *currentUser.EncryptedPassword); err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrVerifyPassword")
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(err.Error()).
				JSON(c)
		}
		if matched {
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage("new_password: current password reuse prohibited").
				JSON(c)
		}
	}
	encryptedPassword, err := helper.HashPassword(request.NewPassword)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrHashPassword")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	now := time.Now()
	nowNano := models.NanoTime{Time: now}
	currentUser.EncryptedPassword = &encryptedPassword
	currentUser.PasswordChangedAt = &nowNano
	tx, err := repositories.BeginTx(ctx)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrBeginTx")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	defer func(ctx context.Context) {
		if err = tx.Rollback(ctx); errors.Is(err, pgx.ErrTxClosed) {
			err = nil
		}
		if err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrRollback")
		}
	}(ctx)
	if _, err = q.userService.UpdateUser(ctx, tx, currentUser); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrUpdateUser")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	if _, err = q.jsonWebTokenService.DeleteJsonWebToken(
		ctx,
		tx,
		models.NewJsonWebTokenFilter().
			WithUserIDs(currentUser.ID),
	); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrDeleteJsonWebToken")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	if err = tx.Commit(ctx); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCommit")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	return helper.NewResponse(fiber.StatusNoContent).
		SendStatus(c)
}

func (q *userController) V1SellerSignOut(c fiber.Ctx) error {
	ctx := c.Context()
	ctxt := "UserController-V1SellerSignOut"
	currentJsonWebToken, _ := c.Locals(models.CurrentJsonWebToken).(*models.JsonWebToken)
	tx, err := repositories.BeginTx(ctx)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrBeginTx")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	defer func(ctx context.Context) {
		if err = tx.Rollback(ctx); errors.Is(err, pgx.ErrTxClosed) {
			err = nil
		}
		if err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrRollback")
		}
	}(ctx)
	if _, err = q.jsonWebTokenService.DeleteJsonWebToken(
		ctx,
		tx,
		models.NewJsonWebTokenFilter().
			WithJsonWebTokenIDs(currentJsonWebToken.ID),
	); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrDeleteJsonWebToken")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	if err = tx.Commit(ctx); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCommit")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	return helper.NewResponse(fiber.StatusNoContent).
		SendStatus(c)
}

func (q *userController) V1BuyerSignUp(c fiber.Ctx) error {
	ctx := c.Context()
	ctxt := "UserController-V1BuyerSignUp"
	request, statusCode, err := sanitizers.ValidateSignUp(ctx, c)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrValidateSignUp")
		return helper.NewResponse(statusCode).
			SetMessage(err.Error()).
			JSON(c)
	}
	user, err := q.userService.FindUser(
		ctx,
		models.NewUserFilter().
			WithMobilePhone(request.MobilePhone),
	)
	if err != nil && !errors.Is(err, models.ErrUserNotFound) {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindUser")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	if user != nil {
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(models.ErrUniqueUserMobilePhoneViolation.Error()).
			JSON(c)
	}
	if user, err = q.userService.FindUser(
		ctx,
		models.NewUserFilter().
			WithUsername(request.Username),
	); err != nil && !errors.Is(err, models.ErrUserNotFound) {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindUser")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	if user != nil {
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(models.ErrUniqueUserUsernameViolation.Error()).
			JSON(c)
	}
	now := time.Now().In(time.Local)
	encryptedPasword, err := helper.HashPassword(request.Password)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrHashPassword")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	mobilePhoneConfirmationToken := helper.RandomNumber(6)
	encryptedMobilePhoneConfirmationToken := helper.ComputeHMAC(mobilePhoneConfirmationToken)
	setting, err := q.settingService.FindSetting(ctx)
	if errors.Is(err, models.ErrSettingNotFound) {
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindSetting")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	user = &models.User{
		Role:                          models.RoleBuyer,
		Status:                        models.UserStatusActive,
		Name:                          request.Name,
		Username:                      &request.Username,
		MobilePhoneConfirmationSentAt: new(models.NanoTime{Time: now}),
		MobilePhoneConfirmationToken:  &encryptedMobilePhoneConfirmationToken,
		MobilePhone:                   request.MobilePhone,
		EncryptedPassword:             &encryptedPasword,
		Photo:                         setting.BuyerDefaultPhoto,
		CreatedAt:                     models.NanoTime{Time: now},
		UpdatedAt:                     models.NanoTime{Time: now},
	}
	if request.ReferralCode != "" {
		referrer, err := q.userService.FindUser(
			ctx,
			models.NewUserFilter().
				WithRoles(models.RoleBuyer).
				WithReferralCodes(request.ReferralCode),
		)
		if err != nil && !errors.Is(err, models.ErrUserNotFound) {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindUser")
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(err.Error()).
				JSON(c)
		}
		if referrer != nil {
			user.ReferrerID = &referrer.ID
		}
	}
	if err = user.Validate(); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrValidate")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	tx, err := repositories.BeginTx(ctx)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrBeginTx")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	defer func(ctx context.Context) {
		if err = tx.Rollback(ctx); errors.Is(err, pgx.ErrTxClosed) {
			err = nil
		}
		if err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrRollback")
		}
	}(ctx)
	response, err := q.userService.CreateUser(ctx, tx, user)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCreateUser")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	textMessage, err := q.textMessageService.CreateTextMessage(
		ctx,
		tx,
		&models.TextMessage{
			UserID:      response.ID,
			MobilePhone: response.MobilePhone,
			MessageType: models.TextMessageTypeOtp,
			Body:        helper.Sprintf("Use %s to confirm your mobile number. If you did not sign up, ignore this message.", mobilePhoneConfirmationToken),
			CreatedBy:   &response.ID,
			CreatedAt:   models.NanoTime{Time: now},
			UpdatedAt:   models.NanoTime{Time: now},
		},
	)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCreateTextMessage")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	if err = tx.Commit(ctx); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCommit")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	go func() {
		if err = q.kafkaClient.Publish(
			ctx,
			models.TopicMessage{
				Topic: models.TopicTextMessage,
				Event: models.TopicTextMessageEventSend,
				ID:    textMessage.ID,
			},
		); err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrPublish")
		}
	}()
	return helper.NewResponse(fiber.StatusCreated).
		SetData(response).
		JSON(c)
}

func (q *userController) V1BuyerSignIn(c fiber.Ctx) error {
	ctx := c.Context()
	ctxt := "UserController-V1BuyerSignIn"
	request, statusCode, err := sanitizers.ValidateSignIn(ctx, c)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrValidateSignIn")
		return helper.NewResponse(statusCode).
			SetMessage(err.Error()).
			JSON(c)
	}
	user, err := q.userService.FindUser(
		ctx,
		models.NewUserFilter().
			WithRoles(models.RoleBuyer).
			WithLogin(request.Login).
			WithStatuses(models.UserStatusActive),
	)
	if errors.Is(err, models.ErrUserNotFound) {
		return helper.NewResponse(fiber.StatusBadRequest).
			SetMessage(models.ErrLoginFailed.Error()).
			JSON(c)
	}
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindUser")
		return helper.NewResponse(fiber.StatusBadRequest).
			SetMessage(err.Error()).
			JSON(c)
	}
	tx, err := repositories.BeginTx(ctx)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrBeginTx")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	defer func(ctx context.Context) {
		if err = tx.Rollback(ctx); errors.Is(err, pgx.ErrTxClosed) {
			err = nil
		}
		if err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrRollback")
		}
	}(ctx)
	if user, err = q.userService.LockUser(ctx, tx, user.ID); err != nil {
		if errors.Is(err, models.ErrUserNotFound) {
			return helper.NewResponse(fiber.StatusBadRequest).
				SetMessage(models.ErrLoginFailed.Error()).
				JSON(c)
		}
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrLockUser")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	if user.Role != models.RoleBuyer || user.Status != models.UserStatusActive || user.EncryptedPassword == nil {
		return helper.NewResponse(fiber.StatusBadRequest).
			SetMessage(models.ErrLoginFailed.Error()).
			JSON(c)
	}
	loginLockoutDuration := helper.GetLoginLockoutDuration()
	now := time.Now().In(time.Local)
	if user.LockedAt != nil && user.LockedAt.Add(loginLockoutDuration).After(now) {
		return helper.NewResponse(fiber.StatusBadRequest).
			SetMessage(models.ErrUserLocked.Error()).
			JSON(c)
	}
	matched, err := helper.VerifyPassword(request.Password, *user.EncryptedPassword)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrVerifyPassword")
		return helper.NewResponse(fiber.StatusBadRequest).
			SetMessage(err.Error()).
			JSON(c)
	}
	loginMaxFailedAttempts := helper.GetLoginMaxFailedAttempts()
	var unlockToken string
	if !matched {
		if user, err = q.userService.AddFailedAttempts(
			ctx,
			tx,
			user.ID,
			models.NanoTime{Time: now.Add(-loginLockoutDuration)},
		); err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrAddFailedAttempts")
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(err.Error()).
				JSON(c)
		}
		if user.FailedAttempts >= loginMaxFailedAttempts && user.UnlockToken == nil {
			unlockToken = helper.RandomNumber(6)
			user.UnlockToken = new(helper.ComputeHMAC(unlockToken))
			user.LockedAt = new(models.NanoTime{Time: now})
		}
	} else {
		user.SignInCount++
		if user.CurrentSignInAt != nil {
			user.LastSignInAt = new(*user.CurrentSignInAt)
		}
		if user.CurrentSignInIP != nil {
			user.LastSignInIP = new(*user.CurrentSignInIP)
		}
		user.CurrentSignInAt = new(models.NanoTime{Time: now})
		user.CurrentSignInIP = new(c.IP())
		user.FailedAttempts = 0
		user.UnlockToken = nil
		user.LockedAt = nil
	}
	response, err := q.userService.UpdateUser(
		ctx,
		tx,
		user,
	)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrUpdateUser")
		return helper.NewResponse(fiber.StatusBadRequest).
			SetMessage(err.Error()).
			JSON(c)
	}
	if !matched {
		var textMessage *models.TextMessage
		if unlockToken != "" {
			if textMessage, err = q.textMessageService.CreateTextMessage(
				ctx,
				tx,
				&models.TextMessage{
					UserID:      response.ID,
					MobilePhone: response.MobilePhone,
					MessageType: models.TextMessageTypeOtp,
					Body:        helper.Sprintf("Use %s to unlock your account. If you did not sign up, ignore this message.", unlockToken),
					CreatedBy:   &response.ID,
					CreatedAt:   models.NanoTime{Time: now},
					UpdatedAt:   models.NanoTime{Time: now},
				},
			); err != nil {
				helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCreateTextMessage")
				return helper.NewResponse(fiber.StatusUnprocessableEntity).
					SetMessage(err.Error()).
					JSON(c)
			}
		}
		if err = tx.Commit(ctx); err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCommit")
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(err.Error()).
				JSON(c)
		}
		if textMessage != nil {
			go func() {
				if err := q.kafkaClient.Publish(
					ctx,
					models.TopicMessage{
						Topic: models.TopicTextMessage,
						Event: models.TopicTextMessageEventSend,
						ID:    textMessage.ID,
					},
				); err != nil {
					helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrPublish")
				}
			}()
		}
		err = models.ErrLoginFailed
		if response.LockedAt != nil {
			err = models.ErrUserLocked
		} else if response.FailedAttempts == loginMaxFailedAttempts-1 {
			err = models.ErrUserSignInLastAttempt
		}
		return helper.NewResponse(fiber.StatusBadRequest).
			SetMessage(err.Error()).
			JSON(c)
	}
	expiredAt := now.Add(helper.GetAccessTokenAge()).Add(time.Nanosecond)
	jsonWebTokenRequest := &models.JsonWebToken{
		UserID:    user.ID,
		UserAgent: c.UserAgent(),
		CreatedAt: models.NanoTime{Time: now},
		ExpiredAt: models.NanoTime{Time: expiredAt},
	}
	jsonWebToken, err := q.jsonWebTokenService.CreateJsonWebToken(ctx, tx, jsonWebTokenRequest)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCreateJsonWebToken")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	tokenString, err := helper.GenerateAccessToken(user.ID.String(), jsonWebToken.ID.String(), user.MobilePhone, jsonWebToken.CreatedAt.Time, jsonWebToken.ExpiredAt.Time)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrGenerateAccessToken")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	if err = tx.Commit(ctx); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCommit")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	return helper.NewResponse(fiber.StatusCreated).
		SetData(models.SignInResponse{
			IDToken:   tokenString,
			ExpiredAt: jsonWebToken.ExpiredAt,
			User:      response,
		}).
		JSON(c)
}

func (q *userController) V1BuyerMe(c fiber.Ctx) error {
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	return helper.NewResponse(fiber.StatusOK).
		SetData(currentUser).
		JSON(c)
}

func (q *userController) V1BuyerChangePassword(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "UserController-V1BuyerChangePassword"
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	request, statusCode, err := sanitizers.ValidatePasswordChange(ctx, c, currentUser.EncryptedPassword != nil)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrValidatePasswordChange")
		return helper.NewResponse(statusCode).
			SetMessage(err.Error()).
			JSON(c)
	}
	if currentUser.EncryptedPassword != nil {
		matched, err := helper.VerifyPassword(request.CurrentPassword, *currentUser.EncryptedPassword)
		if err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrVerifyPassword")
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(err.Error()).
				JSON(c)
		}
		if !matched {
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage("current_password: invalid").
				JSON(c)
		}
		if matched, err = helper.VerifyPassword(request.NewPassword, *currentUser.EncryptedPassword); err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrVerifyPassword")
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(err.Error()).
				JSON(c)
		}
		if matched {
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage("new_password: current password reuse prohibited").
				JSON(c)
		}
	}
	encryptedPassword, err := helper.HashPassword(request.NewPassword)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrHashPassword")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	now := time.Now()
	nowNano := models.NanoTime{Time: now}
	currentUser.EncryptedPassword = &encryptedPassword
	currentUser.PasswordChangedAt = &nowNano
	tx, err := repositories.BeginTx(ctx)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrBeginTx")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	defer func(ctx context.Context) {
		if err = tx.Rollback(ctx); errors.Is(err, pgx.ErrTxClosed) {
			err = nil
		}
		if err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrRollback")
		}
	}(ctx)
	if _, err = q.userService.UpdateUser(ctx, tx, currentUser); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrUpdateUser")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	if _, err = q.jsonWebTokenService.DeleteJsonWebToken(
		ctx,
		tx,
		models.NewJsonWebTokenFilter().
			WithUserIDs(currentUser.ID),
	); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrDeleteJsonWebToken")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	if err = tx.Commit(ctx); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCommit")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	return helper.NewResponse(fiber.StatusNoContent).
		SendStatus(c)
}

func (q *userController) V1BuyerSignOut(c fiber.Ctx) error {
	ctx := c.Context()
	ctxt := "UserController-V1BuyerSignOut"
	currentJsonWebToken, _ := c.Locals(models.CurrentJsonWebToken).(*models.JsonWebToken)
	tx, err := repositories.BeginTx(ctx)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrBeginTx")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	defer func(ctx context.Context) {
		if err = tx.Rollback(ctx); errors.Is(err, pgx.ErrTxClosed) {
			err = nil
		}
		if err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrRollback")
		}
	}(ctx)
	if _, err = q.jsonWebTokenService.DeleteJsonWebToken(
		ctx,
		tx,
		models.NewJsonWebTokenFilter().
			WithJsonWebTokenIDs(currentJsonWebToken.ID),
	); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrDeleteJsonWebToken")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	if err = tx.Commit(ctx); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCommit")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	return helper.NewResponse(fiber.StatusNoContent).
		SendStatus(c)
}

func (q *userController) V1BuyerConfirmMobilePhone(c fiber.Ctx) error {
	ctx := c.Context()
	ctxt := "UserController-V1BuyerConfirmMobilePhone"
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	request, statusCode, err := sanitizers.ConfirmMobilePhone(ctx, c)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrConfirmMobilePhone")
		return helper.NewResponse(statusCode).
			SetMessage(err.Error()).
			JSON(c)
	}
	if currentUser.MobilePhoneConfirmationToken == nil {
		return helper.NewResponse(fiber.StatusOK).
			SetMessage("mobile phone already confirmed").
			JSON(c)
	}
	if !helper.VerifyHMAC(request.Token, *currentUser.MobilePhoneConfirmationToken) {
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage("mobile phone confirmation failed").
			JSON(c)
	}
	currentUser.MobilePhoneConfirmationToken = nil
	currentUser.MobilePhoneConfirmedAt = new(models.NanoTime{Time: time.Now()})
	tx, err := repositories.BeginTx(ctx)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrBeginTx")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	defer func(ctx context.Context) {
		if err = tx.Rollback(ctx); errors.Is(err, pgx.ErrTxClosed) {
			err = nil
		}
		if err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrRollback")
		}
	}(ctx)
	response, err := q.userService.UpdateUser(
		ctx,
		tx,
		currentUser,
	)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrUpdateUser")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	if err = tx.Commit(ctx); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCommit")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	return helper.NewResponse(fiber.StatusOK).
		SetData(response).
		JSON(c)
}

// V1SellerIndex lists sellers and buyers: q, role, status, sort_by, limit and page.
func (q *userController) V1SellerIndex(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "UserController-V1SellerIndex"
	request, err := sanitizers.FindUsers(ctx, c)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindUsers")
		return helper.NewResponse(fiber.StatusBadRequest).
			SetMessage(err.Error()).
			JSON(c)
	}
	rows, pagination, err := q.userService.FindUsers(ctx, request)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindUsers")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	pagination.Rows = make([]any, len(rows))
	for i := range rows {
		pagination.Rows[i] = rows[i]
	}
	return helper.NewResponse(fiber.StatusOK).
		SetData(pagination).
		JSON(c)
}

func (q *userController) V1SellerShow(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "UserController-V1SellerShow"
	userID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrParse")
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(models.ErrUserNotFound.Error()).
			JSON(c)
	}
	user, err := q.userService.FindUser(ctx, models.NewUserFilter().WithUserIDs(userID))
	if errors.Is(err, models.ErrUserNotFound) {
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(err.Error()).
			JSON(c)
	}
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindUser")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	return helper.NewResponse(fiber.StatusOK).
		SetData(user).
		JSON(c)
}

// V1SellerCreate adds a seller account (owners only); buyers sign up themselves.
func (q *userController) V1SellerCreate(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "UserController-V1SellerCreate"
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	request, statusCode, err := sanitizers.ValidateSellerAccount(ctx, c, true)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrValidateSellerAccount")
		return helper.NewResponse(statusCode).
			SetMessage(err.Error()).
			JSON(c)
	}
	setting, err := q.settingService.FindSetting(ctx)
	if errors.Is(err, models.ErrSettingNotFound) {
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindSetting")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	var filenames []string
	if request.Photo != setting.SellerDefaultPhoto {
		filenames = append(filenames, request.Photo)
	}
	var photos []*models.Photo
	if len(filenames) > 0 {
		if photos, _, err = q.photoService.FindPhotos(
			ctx,
			models.NewPhotoFilter().
				WithRecordStatuses(models.RecordStatusActive).
				WithTableNames("users").
				WithTableIDs().
				WithFilenames(filenames...),
		); err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindPhotos")
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(err.Error()).
				JSON(c)
		}
		if request.Photo != setting.SellerDefaultPhoto {
			var found bool
			for _, photo := range photos {
				if found = photo.Filename == request.Photo; found {
					break
				}
			}
			if !found {
				return helper.NewResponse(fiber.StatusUnprocessableEntity).
					SetMessage("photo: not found").
					JSON(c)
			}
		}
	}
	uniqueChecks := []struct {
		field  string
		filter *models.UserFilter
	}{
		{"username", models.NewUserFilter().WithUsername(request.Username)},
		{"mobile_phone", models.NewUserFilter().WithMobilePhone(request.MobilePhone)},
	}
	if request.Email != nil {
		uniqueChecks = append(uniqueChecks, struct {
			field  string
			filter *models.UserFilter
		}{"email", models.NewUserFilter().WithEmail(*request.Email)})
	}
	for _, check := range uniqueChecks {
		if _, err = q.userService.FindUser(ctx, check.filter); err == nil {
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(helper.Sprintf("%s: already exists", check.field)).
				JSON(c)
		}
		if errors.Is(err, models.ErrUserNotFound) {
			err = nil
		}
		if err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindUser")
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(err.Error()).
				JSON(c)
		}
	}
	encryptedPassword, err := helper.HashPassword(request.Password)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrHashPassword")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	now := models.NanoTime{Time: time.Now()}
	user := &models.User{
		Role:              models.RoleSeller,
		Status:            models.UserStatusActive,
		Name:              request.Name,
		MobilePhone:       request.MobilePhone,
		Username:          &request.Username,
		Email:             request.Email,
		EncryptedPassword: &encryptedPassword,
		PasswordChangedAt: &now,
		Photo:             request.Photo,
		UserLevel:         request.UserLevel,
		CreatedBy:         &currentUser.ID,
		CreatedAt:         now,
		UpdatedBy:         &currentUser.ID,
		UpdatedAt:         now,
	}
	if err = user.Validate(); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrValidate")
		return helper.NewResponse(fiber.StatusBadRequest).
			SetMessage(err.Error()).
			JSON(c)
	}
	tx, err := repositories.BeginTx(ctx)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrBeginTx")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	defer func(ctx context.Context) {
		if err = tx.Rollback(ctx); errors.Is(err, pgx.ErrTxClosed) {
			err = nil
		}
		if err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrRollback")
		}
	}(ctx)
	response, err := q.userService.CreateUser(ctx, tx, user)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCreateUser")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	nowNano := models.NanoTime{Time: time.Now()}
	for _, photo := range photos {
		if photo.Filename != response.Photo {
			photo.RecordStatus = models.RecordStatusDeleted
			photo.DeletedBy = &currentUser.ID
			photo.DeletedAt = &nowNano
		} else if photo.TableID == nil {
			photo.TableID = &response.ID
			photo.UpdatedBy = currentUser.ID
			photo.UpdatedAt = nowNano
		}
		if _, err = q.photoService.UpdatePhoto(ctx, tx, photo); err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrUpdatePhoto")
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(err.Error()).
				JSON(c)
		}
	}
	if err = tx.Commit(ctx); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCommit")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	return helper.NewResponse(fiber.StatusCreated).
		SetMessage("seller created successfully").
		SetData(response).
		JSON(c)
}

// V1SellerUpdate edits a seller account (owners only). An owner can't make themselves staff, so a shop always has
// an owner.
func (q *userController) V1SellerUpdate(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "UserController-V1SellerUpdate"
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	userID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrParse")
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(models.ErrUserNotFound.Error()).
			JSON(c)
	}
	user, err := q.userService.FindUser(ctx, models.NewUserFilter().WithUserIDs(userID))
	if errors.Is(err, models.ErrUserNotFound) {
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(err.Error()).
			JSON(c)
	}
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindUser")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	if user.Role != models.RoleSeller {
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage("buyers edit their own accounts").
			JSON(c)
	}
	request, statusCode, err := sanitizers.ValidateSellerAccount(ctx, c, false)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrValidateSellerAccount")
		return helper.NewResponse(statusCode).
			SetMessage(err.Error()).
			JSON(c)
	}
	if user.ID == currentUser.ID && request.UserLevel != models.UserLevelSellerOwner {
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage("user_level: you can't remove your own owner level").
			JSON(c)
	}
	setting, err := q.settingService.FindSetting(ctx)
	if errors.Is(err, models.ErrSettingNotFound) {
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindSetting")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	var filenames []string
	if user.Photo != setting.SellerDefaultPhoto {
		filenames = append(filenames, user.Photo)
	}
	if request.Photo != setting.SellerDefaultPhoto &&
		request.Photo != user.Photo {
		filenames = append(filenames, request.Photo)
	}
	var photos []*models.Photo
	if len(filenames) > 0 {
		if photos, _, err = q.photoService.FindPhotos(
			ctx,
			models.NewPhotoFilter().
				WithRecordStatuses(models.RecordStatusActive).
				WithTableNames("users").
				WithTableIDs(user.ID).
				WithFilenames(filenames...),
		); err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindPhotos")
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(err.Error()).
				JSON(c)
		}
		if request.Photo != setting.SellerDefaultPhoto {
			var found bool
			for _, photo := range photos {
				if found = photo.Filename == request.Photo; found {
					break
				}
			}
			if !found {
				return helper.NewResponse(fiber.StatusUnprocessableEntity).
					SetMessage("photo: not found").
					JSON(c)
			}
		}
	}
	currentPhoto := user.Photo
	uniqueChecks := []struct {
		field  string
		filter *models.UserFilter
	}{
		{"username", models.NewUserFilter().WithUsername(request.Username)},
		{"mobile_phone", models.NewUserFilter().WithMobilePhone(request.MobilePhone)},
	}
	if request.Email != nil {
		uniqueChecks = append(uniqueChecks, struct {
			field  string
			filter *models.UserFilter
		}{"email", models.NewUserFilter().WithEmail(*request.Email)})
	}
	for _, check := range uniqueChecks {
		check.filter.WithExcludedUserIDs(user.ID)
		_, err = q.userService.FindUser(ctx, check.filter)
		if err == nil {
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(check.field + ": already exists").
				JSON(c)
		}
		if !errors.Is(err, models.ErrUserNotFound) {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindUser")
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(err.Error()).
				JSON(c)
		}
	}
	now := models.NanoTime{Time: time.Now()}
	user.Name = request.Name
	user.Username = &request.Username
	if user.MobilePhone != request.MobilePhone {
		user.MobilePhone = request.MobilePhone
		user.MobilePhoneConfirmedAt = nil
	}
	if (user.Email == nil) != (request.Email == nil) || (user.Email != nil && *user.Email != *request.Email) {
		user.Email = request.Email
		user.EmailConfirmedAt = nil
	}
	user.UserLevel = request.UserLevel
	user.Photo = request.Photo
	if request.Password != "" {
		encryptedPassword, err := helper.HashPassword(request.Password)
		if err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrHashPassword")
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(err.Error()).
				JSON(c)
		}
		user.EncryptedPassword = &encryptedPassword
		user.PasswordChangedAt = &now
	}
	user.UpdatedBy = &currentUser.ID
	user.UpdatedAt = now
	if err = user.Validate(); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrValidate")
		return helper.NewResponse(fiber.StatusBadRequest).
			SetMessage(err.Error()).
			JSON(c)
	}
	tx, err := repositories.BeginTx(ctx)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrBeginTx")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	defer func(ctx context.Context) {
		if err = tx.Rollback(ctx); errors.Is(err, pgx.ErrTxClosed) {
			err = nil
		}
		if err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrRollback")
		}
	}(ctx)
	response, err := q.userService.UpdateUser(ctx, tx, user)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrUpdateUser")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	if response.Photo != currentPhoto {
		nowNano := models.NanoTime{Time: time.Now()}
		for _, photo := range photos {
			if photo.Filename != response.Photo {
				photo.RecordStatus = models.RecordStatusDeleted
				photo.DeletedBy = &currentUser.ID
				photo.DeletedAt = &nowNano
			} else if photo.TableID == nil {
				photo.TableID = &response.ID
				photo.UpdatedBy = currentUser.ID
				photo.UpdatedAt = nowNano
			}
			if _, err = q.photoService.UpdatePhoto(ctx, tx, photo); err != nil {
				helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrUpdatePhoto")
				return helper.NewResponse(fiber.StatusUnprocessableEntity).
					SetMessage(err.Error()).
					JSON(c)
			}
		}
	}
	if err = tx.Commit(ctx); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCommit")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	return helper.NewResponse(fiber.StatusOK).
		SetMessage("seller updated successfully").
		SetData(response).
		JSON(c)
}

// V1SellerUpdatePassword sets a seller's password (owners only).
func (q *userController) V1SellerUpdatePassword(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "UserController-V1SellerUpdatePassword"
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	userID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrParse")
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(models.ErrUserNotFound.Error()).
			JSON(c)
	}
	user, err := q.userService.FindUser(ctx, models.NewUserFilter().WithUserIDs(userID))
	if errors.Is(err, models.ErrUserNotFound) {
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(err.Error()).
			JSON(c)
	}
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindUser")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	if user.Role != models.RoleSeller {
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage("buyers set their own passwords").
			JSON(c)
	}
	request, statusCode, err := sanitizers.ValidatePasswordChange(ctx, c, false)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrValidatePasswordChange")
		return helper.NewResponse(statusCode).
			SetMessage(err.Error()).
			JSON(c)
	}
	encryptedPassword, err := helper.HashPassword(request.NewPassword)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrHashPassword")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	now := models.NanoTime{Time: time.Now()}
	user.EncryptedPassword = &encryptedPassword
	user.PasswordChangedAt = &now
	user.UpdatedBy = &currentUser.ID
	user.UpdatedAt = now
	tx, err := repositories.BeginTx(ctx)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrBeginTx")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	defer func(ctx context.Context) {
		if err = tx.Rollback(ctx); errors.Is(err, pgx.ErrTxClosed) {
			err = nil
		}
		if err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrRollback")
		}
	}(ctx)
	response, err := q.userService.UpdateUser(ctx, tx, user)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrUpdateUser")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	if err = tx.Commit(ctx); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCommit")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	return helper.NewResponse(fiber.StatusOK).
		SetMessage("password updated successfully").
		SetData(response).
		JSON(c)
}

// V1SellerDeactivate deactivates a buyer, or (owners only) a seller; their tokens stop working at once.
func (q *userController) V1SellerDeactivate(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "UserController-V1SellerDeactivate"
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	userID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrParse")
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(models.ErrUserNotFound.Error()).
			JSON(c)
	}
	user, err := q.userService.FindUser(ctx, models.NewUserFilter().WithUserIDs(userID))
	if errors.Is(err, models.ErrUserNotFound) {
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(err.Error()).
			JSON(c)
	}
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindUser")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	if user.Role == models.RoleSeller && !currentUser.SellerOwner() {
		return helper.NewResponse(fiber.StatusForbidden).
			SetMessage(models.ErrAccessDenied.Error()).
			JSON(c)
	}
	if user.ID == currentUser.ID {
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage("you can't deactivate yourself").
			JSON(c)
	}
	if user.Status == models.UserStatusDeactivated {
		return helper.NewResponse(fiber.StatusConflict).
			SetMessage("user: already deactivated").
			JSON(c)
	}
	request, statusCode, err := sanitizers.ValidateDeactivation(ctx, c)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrValidateDeactivation")
		return helper.NewResponse(statusCode).
			SetMessage(err.Error()).
			JSON(c)
	}
	now := models.NanoTime{Time: time.Now()}
	user.Status = models.UserStatusDeactivated
	user.DeactivatedBy = &currentUser.ID
	user.DeactivatedAt = &now
	user.DeactivationReason = &request.Reason
	user.UpdatedBy = &currentUser.ID
	user.UpdatedAt = now
	tx, err := repositories.BeginTx(ctx)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrBeginTx")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	defer func(ctx context.Context) {
		if err = tx.Rollback(ctx); errors.Is(err, pgx.ErrTxClosed) {
			err = nil
		}
		if err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrRollback")
		}
	}(ctx)
	response, err := q.userService.UpdateUser(ctx, tx, user)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrUpdateUser")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	if err = tx.Commit(ctx); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCommit")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	return helper.NewResponse(fiber.StatusOK).
		SetMessage("user deactivated successfully").
		SetData(response).
		JSON(c)
}

// V1SellerActivate reactivates a deactivated or locked buyer, or (owners only) seller.
func (q *userController) V1SellerActivate(c fiber.Ctx) (err error) {
	ctx := c.Context()
	ctxt := "UserController-V1SellerActivate"
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	userID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrParse")
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(models.ErrUserNotFound.Error()).
			JSON(c)
	}
	user, err := q.userService.FindUser(ctx, models.NewUserFilter().WithUserIDs(userID))
	if errors.Is(err, models.ErrUserNotFound) {
		return helper.NewResponse(fiber.StatusNotFound).
			SetMessage(err.Error()).
			JSON(c)
	}
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindUser")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	if user.Role == models.RoleSeller && !currentUser.SellerOwner() {
		return helper.NewResponse(fiber.StatusForbidden).
			SetMessage(models.ErrAccessDenied.Error()).
			JSON(c)
	}
	if user.Status == models.UserStatusActive {
		return helper.NewResponse(fiber.StatusConflict).
			SetMessage("user: already active").
			JSON(c)
	}
	user.Status = models.UserStatusActive
	user.FailedAttempts = 0
	user.LockedAt = nil
	user.UnlockToken = nil
	user.DeactivatedBy = nil
	user.DeactivatedAt = nil
	user.DeactivationReason = nil
	user.UpdatedBy = &currentUser.ID
	user.UpdatedAt = models.NanoTime{Time: time.Now()}
	tx, err := repositories.BeginTx(ctx)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrBeginTx")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	defer func(ctx context.Context) {
		if err = tx.Rollback(ctx); errors.Is(err, pgx.ErrTxClosed) {
			err = nil
		}
		if err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrRollback")
		}
	}(ctx)
	response, err := q.userService.UpdateUser(ctx, tx, user)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrUpdateUser")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	if err = tx.Commit(ctx); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCommit")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	return helper.NewResponse(fiber.StatusOK).
		SetMessage("user activated successfully").
		SetData(response).
		JSON(c)
}
