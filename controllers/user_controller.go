package controllers

import (
	"bytes"
	"context"
	_ "embed"
	"errors"
	"html/template"
	"log/slog"
	"slices"
	"strings"
	"time"
	"uuid"

	"github.com/gofiber/fiber/v3"
	"github.com/jackc/pgx/v5"
	"github.com/roysitumorang/laukpauk/helper"
	"github.com/roysitumorang/laukpauk/middlewares"
	"github.com/roysitumorang/laukpauk/models"
	"github.com/roysitumorang/laukpauk/repositories"
	"github.com/roysitumorang/laukpauk/sanitizers"
	"github.com/roysitumorang/laukpauk/services"
)

type userController struct {
	userService            services.UserService
	transactionService     services.TransactionService
	accountDeletionService services.AccountDeletionService
	jsonWebTokenService    services.JsonWebTokenService
	messageService         services.MessageService
	notificationService    services.NotificationService
	publisher              services.Publisher
	settingService         services.SettingService
	photoService           services.PhotoService
}

func NewUserController(
	userService services.UserService,
	accountDeletionService services.AccountDeletionService,
	transactionService services.TransactionService,
	jsonWebTokenService services.JsonWebTokenService,
	messageService services.MessageService,
	notificationService services.NotificationService,
	publisher services.Publisher,
	settingService services.SettingService,
	photoService services.PhotoService,
) *userController {
	return &userController{
		accountDeletionService: accountDeletionService,
		transactionService:     transactionService,
		settingService:         settingService,
		photoService:           photoService,
		userService:            userService,
		jsonWebTokenService:    jsonWebTokenService,
		messageService:         messageService,
		notificationService:    notificationService,
		publisher:              publisher,
	}
}

func (q *userController) Mount(r fiber.Router) {
	sellerKeyAuth := middlewares.KeyAuthMiddleware(models.RoleSeller, q.userService, q.jsonWebTokenService)
	sellerOwnerKeyAuth := middlewares.KeyAuthMiddleware(models.RoleSeller, q.userService, q.jsonWebTokenService, models.UserLevelSellerOwner)
	r.Group("/v1/seller").
		Post("/sign_in", q.V1SellerSignIn).
		Post("/sign_in/whatsapp", q.V1SellerSignInWhatsapp).
		Post("/unlock/request", q.V1SellerRequestUnlock).
		Post("/unlock", q.V1SellerUnlock).
		Post("/password_reset", q.V1SellerRequestPasswordReset).
		Post("/password_reset/confirm", q.V1SellerResetPassword).
		Get("/me", sellerKeyAuth, q.V1SellerMe).
		Put("/me", sellerKeyAuth, q.V1SellerUpdateMe).
		Put("/password", sellerKeyAuth, q.V1SellerChangePassword).
		Post("/mobile_phone/confirmation", sellerKeyAuth, q.V1SellerRequestMobilePhoneConfirmation).
		Post("/mobile_phone/confirm", sellerKeyAuth, q.V1SellerConfirmMobilePhone).
		Post("/mobile_phone/change", sellerKeyAuth, q.V1SellerChangeMobilePhone).
		Post("/mobile_phone/change/confirm", sellerKeyAuth, q.V1SellerConfirmMobilePhoneChange).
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
		Post("/sign_in/whatsapp", q.V1BuyerSignInWhatsapp).
		Post("/unlock/request", q.V1BuyerRequestUnlock).
		Post("/unlock", q.V1BuyerUnlock).
		Post("/password_reset", q.V1BuyerRequestPasswordReset).
		Post("/password_reset/confirm", q.V1BuyerResetPassword).
		Get("/me", buyerKeyAuth, q.V1BuyerMe).
		Put("/me", buyerKeyAuth, q.V1BuyerUpdateMe).
		Delete("/me", buyerKeyAuth, q.V1BuyerDelete).
		Put("/password", buyerKeyAuth, q.V1BuyerChangePassword).
		Post("/mobile_phone/change", buyerKeyAuth, q.V1BuyerChangeMobilePhone).
		Post("/mobile_phone/change/confirm", buyerKeyAuth, q.V1BuyerConfirmMobilePhoneChange).
		Delete("/sign_out", buyerKeyAuth, q.V1BuyerSignOut).
		Post("/mobile_phone/confirmation", buyerKeyAuth, q.V1BuyerRequestMobilePhoneConfirmation).
		Post("/mobile_phone/confirm", buyerKeyAuth, q.V1BuyerConfirmMobilePhone).
		Post("/deletion/request", q.V1BuyerRequestDeletion).
		Post("/deletion", q.V1BuyerDeleteWithWhatsapp)
	// the account deletion web page (Google Play's deletion link), at /hapus-akun
	r.Get("/hapus-akun", q.AccountDeletionPage)

}

// @Summary		Sign in (seller)
// @Description	Signs a seller in with `login` (username or mobile phone) and a base64 `password`, answering the JWT
// @Description	(`id_token`) to send as `Authorization: Bearer`. When the shop requires a second step (setting
// @Description	`otp_required_for_login`), a right password answers **202** with a code instead: the user sends it from their
// @Description	WhatsApp, and `POST .../sign_in/whatsapp` gives the JWT. Wrong passwords count: the last attempt before
// @Description	locking says so, and a locked account (message `user is locked`) is opened with `unlock/request`. The account
// @Description	owner gets a WhatsApp warning when it locks.
// @Tags			Auth
// @Accept			json
// @Produce		json
// @Param			body	body		models.SignInRequest	true	"the request"
// @Success		201		{object}	helper.Response{data=models.SignInResponse}
// @Success		202		{object}	helper.Response{data=models.WhatsappCode}	"second step: models.WhatsappCode in data"
// @Failure		400		{object}	helper.Response								"wrong login or password, or the account is locked"
// @Failure		422		{object}	helper.Response								"breaks a rule, or couldn't be done (message says why)"
// @Router			/v1/seller/users/sign_in [post]
func (q *userController) V1SellerSignIn(c fiber.Ctx) error {
	return q.signIn(c, models.RoleSeller, "UserController-V1SellerSignIn")
}

func (q *userController) signIn(c fiber.Ctx, role, ctxt string) error {
	ctx := c.Context()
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
			WithRoles(role).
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
	if user.Status != models.UserStatusActive || user.EncryptedPassword == nil {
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
	// with otp_required_for_login on, a right password answers 202 with a code for the user to send from the
	// account's WhatsApp; the app then polls sign_in/whatsapp, which gives the JWT once the webhook got it
	var otp *models.WhatsappCode
	if matched {
		setting, err := q.settingService.FindSetting(ctx)
		if err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindSetting")
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(err.Error()).
				JSON(c)
		}
		if setting.OtpRequiredForLogin {
			otp = q.userService.StartOtp(user, models.OtpPurposeLogin, setting.WhatsappPhoneNumber, now)
		}
	}
	loginMaxFailedAttempts := helper.GetLoginMaxFailedAttempts()
	var locked bool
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
		if user.FailedAttempts >= loginMaxFailedAttempts && user.LockedAt == nil {
			locked = true
			user.LockedAt = new(models.NanoTime{Time: now})
			// a waiting sign-in code is void once locked; an unlock or password reset code stays the way out
			if user.OtpPurpose != nil && *user.OtpPurpose == models.OtpPurposeLogin {
				q.userService.ClearOtp(user)
			}
		}
	}
	var response *models.User
	if matched && otp == nil {
		if response, err = q.userService.SaveSignIn(ctx, tx, user.ID, models.NanoTime{Time: now}, c.IP()); err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrSaveSignIn")
			return helper.NewResponse(fiber.StatusBadRequest).
				SetMessage(err.Error()).
				JSON(c)
		}
	} else if response, err = q.userService.UpdateUser(ctx, tx, user); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrUpdateUser")
		return helper.NewResponse(fiber.StatusBadRequest).
			SetMessage(err.Error()).
			JSON(c)
	}
	if !matched || otp != nil {
		var message *models.Message
		if locked {
			// warn the owner that the account locked: someone else may be signing in. It is unlocked with a code
			// the user sends from the account's WhatsApp (unlock/request)
			if message, err = q.messageService.CreateMessage(
				ctx,
				tx,
				&models.Message{
					UserID:      response.ID,
					MobilePhone: response.MobilePhone,
					MessageType: models.MessageTypeAccountLocked,
					Body:        models.ErrUserLocked.Error(),
					CreatedBy:   &response.ID,
					CreatedAt:   models.NanoTime{Time: now},
					UpdatedAt:   models.NanoTime{Time: now},
				},
			); err != nil {
				helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCreateMessage")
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
		if message != nil {
			go func() {
				if err := q.publisher.Publish(
					ctx,
					models.TopicPayload{
						Topic: models.TopicMessage,
						Event: models.TopicMessageEventSend,
						ID:    message.ID,
					},
				); err != nil {
					helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrPublish")
				}
			}()
		}
		if otp != nil {
			return helper.NewResponse(fiber.StatusAccepted).
				SetMessage(models.MessageLoginOtpRequired).
				SetData(otp).
				JSON(c)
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

// @Summary		Update the profile (seller)
// @Description	Changes `name`, `username` and `photo` (a filename uploaded first with `POST /v1/seller/photos/users`).
// @Tags			Account
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			body	body		models.UserProfile	true	"the request"
// @Success		200		{object}	helper.Response{data=models.User}
// @Failure		401		{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
// @Failure		409		{object}	helper.Response	"the username is taken"
// @Failure		422		{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
// @Router			/v1/seller/users/me [put]
func (q *userController) V1SellerUpdateMe(c fiber.Ctx) error {
	return q.updateMe(c, models.RoleSeller, "UserController-V1SellerUpdateMe")
}

// @Summary		Update the profile (buyer)
// @Description	Changes `name`, `username` and `photo` (a filename uploaded first with `POST /v1/buyer/photos/users`).
// @Tags			Account
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			body	body		models.UserProfile	true	"the request"
// @Success		200		{object}	helper.Response{data=models.User}
// @Failure		401		{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
// @Failure		409		{object}	helper.Response	"the username is taken"
// @Failure		422		{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
// @Router			/v1/buyer/users/me [put]
func (q *userController) V1BuyerUpdateMe(c fiber.Ctx) error {
	return q.updateMe(c, models.RoleBuyer, "UserController-V1BuyerUpdateMe")
}

// updateMe saves the signed-in user's name, username and photo. Like the seller app, a new photo is first uploaded
// (POST /v1/{role}/photos/users) and its filename sent here; the previous photo is then deleted, and the role's
// default photo is never deleted. An empty photo keeps the current one.
func (q *userController) updateMe(c fiber.Ctx, role, ctxt string) (err error) {
	ctx := c.Context()
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	request, statusCode, err := sanitizers.ValidateUserProfile(ctx, c)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrValidateUserProfile")
		return helper.NewResponse(statusCode).
			SetMessage(err.Error()).
			JSON(c)
	}
	if request.Photo == "" {
		request.Photo = currentUser.Photo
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
	defaultPhoto := setting.SellerDefaultPhoto
	if role == models.RoleBuyer {
		defaultPhoto = setting.BuyerDefaultPhoto
	}
	var filenames []string
	if currentUser.Photo != defaultPhoto {
		filenames = append(filenames, currentUser.Photo)
	}
	if request.Photo != defaultPhoto &&
		request.Photo != currentUser.Photo {
		filenames = append(filenames, request.Photo)
	}
	var photos []*models.Photo
	if len(filenames) > 0 {
		if photos, _, err = q.photoService.FindPhotos(
			ctx,
			models.NewPhotoFilter().
				WithRecordStatuses(models.RecordStatusActive).
				WithTableNames("users").
				WithTableIDs(currentUser.ID).
				WithFilenames(filenames...),
		); err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindPhotos")
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(err.Error()).
				JSON(c)
		}
		if request.Photo != defaultPhoto && request.Photo != currentUser.Photo {
			// a new photo is one this user uploaded, or one already theirs
			var found bool
			for _, photo := range photos {
				if found = photo.Filename == request.Photo &&
					(photo.CreatedBy == currentUser.ID || (photo.TableID != nil && *photo.TableID == currentUser.ID)); found {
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
	_, err = q.userService.FindUser(
		ctx,
		models.NewUserFilter().
			WithUsername(request.Username).
			WithExcludedUserIDs(currentUser.ID),
	)
	if err == nil {
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage("username: already exists").
			JSON(c)
	}
	if !errors.Is(err, models.ErrUserNotFound) {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindUser")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	currentPhoto := currentUser.Photo
	now := models.NanoTime{Time: time.Now()}
	currentUser.Name = request.Name
	currentUser.Username = request.Username
	currentUser.Photo = request.Photo
	currentUser.UpdatedBy = &currentUser.ID
	currentUser.UpdatedAt = now
	if err = currentUser.Validate(); err != nil {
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
	response, err := q.userService.UpdateUser(ctx, tx, currentUser)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrUpdateUser")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	if response.Photo != currentPhoto {
		for _, photo := range photos {
			if photo.Filename != response.Photo {
				photo.RecordStatus = models.RecordStatusDeleted
				photo.DeletedBy = &currentUser.ID
				photo.DeletedAt = &now
			} else if photo.TableID == nil {
				photo.TableID = &response.ID
				photo.UpdatedBy = currentUser.ID
				photo.UpdatedAt = now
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
		SetMessage("profile updated successfully").
		SetData(response).
		JSON(c)
}

// @Summary		The signed-in seller
// @Description	The seller's own account. For buyers it carries `points`, `wallet`, `unread_notifications` (the badge) and the
// @Description	referral code; the seller app reads it at start and after changes.
// @Tags			Account
// @Produce		json
// @Security		BearerAuth
// @Success		200	{object}	helper.Response{data=models.User}
// @Failure		401	{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
// @Router			/v1/seller/users/me [get]
func (q *userController) V1SellerMe(c fiber.Ctx) error {
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	return helper.NewResponse(fiber.StatusOK).
		SetData(currentUser).
		JSON(c)
}

// @Summary		Change the password (seller)
// @Description	Changes the password with the base64 `current_password` and `new_password`. Every session is signed out,
// @Description	this one too: sign in again with the new password.
// @Tags			Account
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			body	body	models.PasswordChange	true	"the request"
// @Success		204		"No Content"
// @Failure		401		{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
// @Failure		422		{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
// @Router			/v1/seller/users/password [put]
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

// @Summary		Sign out (seller)
// @Description	Ends this session: its token stops working at once. Remove the device's push target first (`DELETE
// @Description	/v1/seller/notification_targets/{id}`).
// @Tags			Account
// @Produce		json
// @Security		BearerAuth
// @Success		204	"No Content"
// @Failure		401	{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
// @Failure		422	{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
// @Router			/v1/seller/users/sign_out [delete]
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

// The account deletion web page (/hapus-akun): Google Play's link to delete an account without the app. The buyer
// gives their number or username, sends the code from the account's WhatsApp (or Telegram), and the page polls until the account
// is deleted (POST /v1/buyer/users/deletion/request, then /v1/buyer/users/deletion).

//go:embed templates/account_deletion.html
var accountDeletionHTML string

var accountDeletionTemplate = template.Must(template.New("account_deletion").Parse(accountDeletionHTML))

// @Summary		Account deletion web page
// @Description	The HTML page Google Play links to for deleting an account without the app. Served at `/hapus-akun`.
// @Tags			Account
// @Produce		html
// @Success		200	{string}	string	"an HTML page"
// @Router			/hapus-akun [get]
func (q *userController) AccountDeletionPage(c fiber.Ctx) error {
	ctx := c.Context()
	ctxt := "UserController-AccountDeletionPage"
	page := struct {
		BlockDays        int16
		PrivacyPolicyURL string
		// the app the code is sent from: WhatsApp, or Telegram with env MESSAGING_CHANNEL telegram
		MessagingApp string
	}{MessagingApp: "WhatsApp"}
	if setting, err := q.settingService.FindSetting(ctx); err == nil {
		page.BlockDays = setting.DeletedMobilePhoneBlockInDays
		page.PrivacyPolicyURL = setting.PrivacyPolicyURL
		if setting.MessagingChannel == models.MessagingChannelTelegram {
			page.MessagingApp = "Telegram"
		}
	} else {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindSetting")
	}
	var buffer bytes.Buffer
	if err := accountDeletionTemplate.Execute(&buffer, page); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrExecute")
		return c.Status(fiber.StatusInternalServerError).SendString("Halaman tidak dapat dibuka.")
	}
	c.Set(fiber.HeaderContentType, fiber.MIMETextHTMLCharsetUTF8)
	c.Set(fiber.HeaderCacheControl, "no-store")
	return c.Send(buffer.Bytes())
}

// V1BuyerRequestDeletion starts the web page's deletion: {login} answers a code to send from the account's
// WhatsApp, the same for an unknown login (the page doesn't tell which accounts exist).
//
//	@Summary		Ask for a code to delete an account (web page)
//	@Description	Used by the `/hapus-akun` web page (Google Play's account deletion link): `login` answers a code to send from
//	@Description	the account's WhatsApp. The answer's `code` is what the user sends; `link` opens WhatsApp (wa.me) or the
//	@Description	Telegram bot with it; poll with `challenge` until `expired_at`, or listen on `GET
//	@Description	/v1/events/codes/{challenge}`. An unknown login answers the same way.
//	@Tags			Account
//	@Accept			json
//	@Produce		json
//	@Param			body	body		models.WhatsappCodeRequest	true	"the request"
//	@Success		200		{object}	helper.Response{data=models.WhatsappCode}
//	@Failure		422		{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
//	@Router			/v1/buyer/users/deletion/request [post]
func (q *userController) V1BuyerRequestDeletion(c fiber.Ctx) error {
	return q.requestWhatsappCode(c, models.RoleBuyer, models.OtpPurposeAccountDeletion, "UserController-V1BuyerRequestDeletion")
}

// V1BuyerDeleteWithWhatsapp is polled by the web page with {login, challenge}: 202 while the code hasn't come from
// the account's WhatsApp (or for an unknown login), 410 once it expired; then the account is deleted, 204, or 422
// while an order is open, a payout pending or the wallet not empty (AccountDeletionService.DeleteBuyer).
//
//	@Summary		Delete an account with a code (web page)
//	@Description	Polled by the web page with `login` and `challenge`: **202** while the code hasn't arrived (or for an unknown
//	@Description	login), **410** once it expired, **204** once the account is deleted; 422 while an order is open, a payout is
//	@Description	pending or the wallet isn't empty.
//	@Tags			Account
//	@Accept			json
//	@Produce		json
//	@Param			body	body	models.WhatsappCodePoll	true	"the request"
//	@Success		204		"No Content"
//	@Success		202		{object}	helper.Response	"still waiting for the code"
//	@Failure		410		{object}	helper.Response	"the code expired"
//	@Failure		422		{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
//	@Router			/v1/buyer/users/deletion [post]
func (q *userController) V1BuyerDeleteWithWhatsapp(c fiber.Ctx) error {
	ctx := c.Context()
	ctxt := "UserController-V1BuyerDeleteWithWhatsapp"
	request, statusCode, err := sanitizers.ValidateWhatsappCodePoll(ctx, c)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrValidateWhatsappCodePoll")
		return helper.NewResponse(statusCode).
			SetMessage(err.Error()).
			JSON(c)
	}
	user, err := q.userService.FindUser(
		ctx,
		models.NewUserFilter().
			WithRoles(models.RoleBuyer).
			WithLogin(request.Login).
			// a banned buyer may delete the account too (its number then blocked for good)
			WithStatuses(models.UserStatusActive, models.UserStatusDeactivated),
	)
	if errors.Is(err, models.ErrUserNotFound) {
		return helper.NewResponse(fiber.StatusAccepted).
			SetMessage(models.MessageOtpWaiting).
			JSON(c)
	}
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindUser")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	switch q.userService.CheckOtp(user, models.OtpPurposeAccountDeletion, request.Challenge, time.Now()) {
	case models.OtpStateConfirmed:
	case models.OtpStateExpired:
		return helper.NewResponse(fiber.StatusGone).
			SetMessage(models.ErrOtpExpired.Error()).
			JSON(c)
	default:
		return helper.NewResponse(fiber.StatusAccepted).
			SetMessage(models.MessageOtpWaiting).
			JSON(c)
	}
	if err = q.accountDeletionService.DeleteBuyer(ctx, user.ID); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrDeleteBuyer")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	return helper.NewResponse(fiber.StatusNoContent).
		SendStatus(c)
}

// mobilePhoneBlockedResponse answers a mobile phone of an account deleted within the setting's period (422), or the
// error checking it.
func mobilePhoneBlockedResponse(c fiber.Ctx, err error) error {
	if err != nil {
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	return helper.NewResponse(fiber.StatusUnprocessableEntity).
		SetMessage(models.ErrMobilePhoneBlockedAfterDeletion.Error()).
		JSON(c)
}

// V1BuyerDelete deletes the signed-in buyer's account, confirmed with their password: 204, or 422 while an order is
// open, a payout pending or the wallet not empty (see AccountDeletionService.DeleteBuyer). An account without a
// password is deleted through the web page (/hapus-akun) instead.
//
//	@Summary		Delete my account (buyer)
//	@Description	Deletes the signed-in buyer's account, confirmed with the base64 `password`. Refused (422) while an order is
//	@Description	open, a payout is pending or the wallet isn't empty. An account without a password is deleted on the web page
//	@Description	`/hapus-akun` instead.
//	@Tags			Account
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			body	body	models.AccountDeletion	true	"the request"
//	@Success		204		"No Content"
//	@Failure		401		{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
//	@Failure		422		{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
//	@Router			/v1/buyer/users/me [delete]
func (q *userController) V1BuyerDelete(c fiber.Ctx) error {
	ctx := c.Context()
	ctxt := "UserController-V1BuyerDelete"
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	request, statusCode, err := sanitizers.ValidateAccountDeletion(ctx, c)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrValidateAccountDeletion")
		return helper.NewResponse(statusCode).
			SetMessage(err.Error()).
			JSON(c)
	}
	if currentUser.EncryptedPassword == nil {
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage("password: not set").
			JSON(c)
	}
	matched, err := helper.VerifyPassword(request.Password, *currentUser.EncryptedPassword)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrVerifyPassword")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	if !matched {
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage("password: invalid").
			JSON(c)
	}
	if err = q.accountDeletionService.DeleteBuyer(ctx, currentUser.ID); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrDeleteBuyer")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	return helper.NewResponse(fiber.StatusNoContent).
		SendStatus(c)
}

// @Summary		Sign up (buyer)
// @Description	Creates a buyer account: `name`, `username`, `mobile_phone` (any Indonesian format, stored as +62…), a base64
// @Description	`password` and an optional `referral_code` of the buyer who invited them (both get points when this buyer
// @Description	completes their first order). Answers the new account; sign in next. The number must be confirmed before the
// @Description	first checkout. A number deleted recently, or deleted while banned, can't sign up.
// @Tags			Auth
// @Accept			json
// @Produce		json
// @Param			body	body		models.SignUp	true	"the request"
// @Success		201		{object}	helper.Response{data=models.User}
// @Failure		422		{object}	helper.Response	"username or mobile phone taken, unknown referral code, or a blocked number"
// @Router			/v1/buyer/users [post]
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
	if err == nil {
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(models.ErrUniqueUserMobilePhoneViolation.Error()).
			JSON(c)
	}
	if blocked, err := q.accountDeletionService.MobilePhoneBlocked(ctx, request.MobilePhone); err != nil || blocked {
		return mobilePhoneBlockedResponse(c, err)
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
	if err == nil {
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
		Role:              models.RoleBuyer,
		Status:            models.UserStatusActive,
		Name:              request.Name,
		Username:          request.Username,
		MobilePhone:       request.MobilePhone,
		EncryptedPassword: &encryptedPasword,
		Photo:             setting.BuyerDefaultPhoto,
		CreatedAt:         models.NanoTime{Time: now},
		UpdatedAt:         models.NanoTime{Time: now},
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
		if err == nil {
			user.ReferrerID = &referrer.ID
		}
	}
	// the buyer's own referral code to share: 6 random characters no other account has
	for {
		referralCode := strings.ToUpper(helper.RandomString(6))
		_, err = q.userService.FindUser(ctx, models.NewUserFilter().WithReferralCodes(referralCode))
		if errors.Is(err, models.ErrUserNotFound) {
			user.ReferralCode = referralCode
			break
		}
		if err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindUser")
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(err.Error()).
				JSON(c)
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
	if err = tx.Commit(ctx); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCommit")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	// the mobile phone is confirmed with a code the buyer sends from it (mobile_phone/confirmation), once signed in
	return helper.NewResponse(fiber.StatusCreated).
		SetData(response).
		JSON(c)
}

// @Summary		Sign in (buyer)
// @Description	Signs a buyer in with `login` (username or mobile phone) and a base64 `password`, answering the JWT
// @Description	(`id_token`) to send as `Authorization: Bearer`. When the shop requires a second step (setting
// @Description	`otp_required_for_login`), a right password answers **202** with a code instead: the user sends it from their
// @Description	WhatsApp, and `POST .../sign_in/whatsapp` gives the JWT. Wrong passwords count: the last attempt before
// @Description	locking says so, and a locked account (message `user is locked`) is opened with `unlock/request`. The account
// @Description	owner gets a WhatsApp warning when it locks.
// @Tags			Auth
// @Accept			json
// @Produce		json
// @Param			body	body		models.SignInRequest	true	"the request"
// @Success		201		{object}	helper.Response{data=models.SignInResponse}
// @Success		202		{object}	helper.Response{data=models.WhatsappCode}	"second step: models.WhatsappCode in data"
// @Failure		400		{object}	helper.Response								"wrong login or password, or the account is locked"
// @Failure		422		{object}	helper.Response								"breaks a rule, or couldn't be done (message says why)"
// @Router			/v1/buyer/users/sign_in [post]
func (q *userController) V1BuyerSignIn(c fiber.Ctx) error {
	return q.signIn(c, models.RoleBuyer, "UserController-V1BuyerSignIn")
}

// @Summary		Finish signing in with a code (seller)
// @Description	The second sign-in step: poll with `login` and the `challenge` from sign_in until the code arrived from the
// @Description	account's WhatsApp. **202** while waiting, **201** with the JWT once it arrived, **410** once the code expired
// @Description	(sign in again).
// @Tags			Auth
// @Accept			json
// @Produce		json
// @Param			body	body		models.WhatsappCodePoll	true	"the request"
// @Success		201		{object}	helper.Response{data=models.SignInResponse}
// @Success		202		{object}	helper.Response	"still waiting for the code"
// @Failure		410		{object}	helper.Response	"the code expired"
// @Failure		422		{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
// @Router			/v1/seller/users/sign_in/whatsapp [post]
func (q *userController) V1SellerSignInWhatsapp(c fiber.Ctx) error {
	return q.signInWhatsapp(c, models.RoleSeller, "UserController-V1SellerSignInWhatsapp")
}

// @Summary		Finish signing in with a code (buyer)
// @Description	The second sign-in step: poll with `login` and the `challenge` from sign_in until the code arrived from the
// @Description	account's WhatsApp. **202** while waiting, **201** with the JWT once it arrived, **410** once the code expired
// @Description	(sign in again).
// @Tags			Auth
// @Accept			json
// @Produce		json
// @Param			body	body		models.WhatsappCodePoll	true	"the request"
// @Success		201		{object}	helper.Response{data=models.SignInResponse}
// @Success		202		{object}	helper.Response	"still waiting for the code"
// @Failure		410		{object}	helper.Response	"the code expired"
// @Failure		422		{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
// @Router			/v1/buyer/users/sign_in/whatsapp [post]
func (q *userController) V1BuyerSignInWhatsapp(c fiber.Ctx) error {
	return q.signInWhatsapp(c, models.RoleBuyer, "UserController-V1BuyerSignInWhatsapp")
}

// signInWhatsapp is polled after sign-in answered 202 with a code: 202 while the code hasn't come from the
// account's WhatsApp, 201 with the JWT once it has (an unconfirmed buyer's mobile phone becomes confirmed too),
// 410 once it expired, and 422 for a challenge that isn't the account's current one.
func (q *userController) signInWhatsapp(c fiber.Ctx, role, ctxt string) error {
	ctx := c.Context()
	request, statusCode, err := sanitizers.ValidateWhatsappCodePoll(ctx, c)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrValidateWhatsappCodePoll")
		return helper.NewResponse(statusCode).
			SetMessage(err.Error()).
			JSON(c)
	}
	user, err := q.userService.FindUser(
		ctx,
		models.NewUserFilter().
			WithRoles(role).
			WithLogin(request.Login).
			WithStatuses(models.UserStatusActive),
	)
	if errors.Is(err, models.ErrUserNotFound) {
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(models.ErrLoginOtpFailed.Error()).
			JSON(c)
	}
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindUser")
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
	if user, err = q.userService.LockUser(ctx, tx, user.ID); err != nil {
		if errors.Is(err, models.ErrUserNotFound) {
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(models.ErrLoginOtpFailed.Error()).
				JSON(c)
		}
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrLockUser")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	now := time.Now().In(time.Local)
	if user.Status != models.UserStatusActive {
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(models.ErrLoginOtpFailed.Error()).
			JSON(c)
	}
	if user.LockedAt != nil && user.LockedAt.Add(helper.GetLoginLockoutDuration()).After(now) {
		return helper.NewResponse(fiber.StatusBadRequest).
			SetMessage(models.ErrUserLocked.Error()).
			JSON(c)
	}
	switch q.userService.CheckOtp(user, models.OtpPurposeLogin, request.Challenge, now) {
	case models.OtpStateMismatch:
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(models.ErrLoginOtpFailed.Error()).
			JSON(c)
	case models.OtpStateExpired:
		return helper.NewResponse(fiber.StatusGone).
			SetMessage(models.ErrOtpExpired.Error()).
			JSON(c)
	case models.OtpStateWaiting:
		return helper.NewResponse(fiber.StatusAccepted).
			SetMessage(models.MessageOtpWaiting).
			JSON(c)
	}
	q.userService.ClearOtp(user)
	// the code came from the account's WhatsApp, which confirms the mobile phone
	if user.MobilePhoneConfirmedAt == nil {
		user.MobilePhoneConfirmedAt = new(models.NanoTime{Time: now})
	}
	if _, err = q.userService.UpdateUser(ctx, tx, user); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrUpdateUser")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	response, err := q.userService.SaveSignIn(ctx, tx, user.ID, models.NanoTime{Time: now}, c.IP())
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrSaveSignIn")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	jsonWebToken, err := q.jsonWebTokenService.CreateJsonWebToken(
		ctx,
		tx,
		&models.JsonWebToken{
			UserID:    user.ID,
			UserAgent: c.UserAgent(),
			CreatedAt: models.NanoTime{Time: now},
			ExpiredAt: models.NanoTime{Time: now.Add(helper.GetAccessTokenAge()).Add(time.Nanosecond)},
		},
	)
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

// @Summary		Ask for a code to unlock an account (seller)
// @Description	Starts unlocking a locked account: `login` answers a code to send from the account's WhatsApp. The answer's
// @Description	`code` is what the user sends; `link` opens WhatsApp (wa.me) or the Telegram bot with it; poll with
// @Description	`challenge` until `expired_at`, or listen on `GET /v1/events/codes/{challenge}`. An unknown login answers the
// @Description	same way, so the API doesn't reveal which accounts exist.
// @Tags			Auth
// @Accept			json
// @Produce		json
// @Param			body	body		models.WhatsappCodeRequest	true	"the request"
// @Success		200		{object}	helper.Response{data=models.WhatsappCode}
// @Failure		422		{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
// @Router			/v1/seller/users/unlock/request [post]
func (q *userController) V1SellerRequestUnlock(c fiber.Ctx) error {
	return q.requestWhatsappCode(c, models.RoleSeller, models.OtpPurposeUnlock, "UserController-V1SellerRequestUnlock")
}

// @Summary		Ask for a code to unlock an account (buyer)
// @Description	Starts unlocking a locked account: `login` answers a code to send from the account's WhatsApp. The answer's
// @Description	`code` is what the user sends; `link` opens WhatsApp (wa.me) or the Telegram bot with it; poll with
// @Description	`challenge` until `expired_at`, or listen on `GET /v1/events/codes/{challenge}`. An unknown login answers the
// @Description	same way, so the API doesn't reveal which accounts exist.
// @Tags			Auth
// @Accept			json
// @Produce		json
// @Param			body	body		models.WhatsappCodeRequest	true	"the request"
// @Success		200		{object}	helper.Response{data=models.WhatsappCode}
// @Failure		422		{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
// @Router			/v1/buyer/users/unlock/request [post]
func (q *userController) V1BuyerRequestUnlock(c fiber.Ctx) error {
	return q.requestWhatsappCode(c, models.RoleBuyer, models.OtpPurposeUnlock, "UserController-V1BuyerRequestUnlock")
}

// @Summary		Ask for a code to reset the password (seller)
// @Description	Starts a password reset for `login`: answers a code to send from the account's WhatsApp. The answer's `code`
// @Description	is what the user sends; `link` opens WhatsApp (wa.me) or the Telegram bot with it; poll with `challenge` until
// @Description	`expired_at`, or listen on `GET /v1/events/codes/{challenge}`. An unknown login answers the same way.
// @Tags			Auth
// @Accept			json
// @Produce		json
// @Param			body	body		models.WhatsappCodeRequest	true	"the request"
// @Success		200		{object}	helper.Response{data=models.WhatsappCode}
// @Failure		422		{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
// @Router			/v1/seller/users/password_reset [post]
func (q *userController) V1SellerRequestPasswordReset(c fiber.Ctx) error {
	return q.requestWhatsappCode(c, models.RoleSeller, models.OtpPurposePasswordReset, "UserController-V1SellerRequestPasswordReset")
}

// @Summary		Ask for a code to reset the password (buyer)
// @Description	Starts a password reset for `login`: answers a code to send from the account's WhatsApp. The answer's `code`
// @Description	is what the user sends; `link` opens WhatsApp (wa.me) or the Telegram bot with it; poll with `challenge` until
// @Description	`expired_at`, or listen on `GET /v1/events/codes/{challenge}`. An unknown login answers the same way.
// @Tags			Auth
// @Accept			json
// @Produce		json
// @Param			body	body		models.WhatsappCodeRequest	true	"the request"
// @Success		200		{object}	helper.Response{data=models.WhatsappCode}
// @Failure		422		{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
// @Router			/v1/buyer/users/password_reset [post]
func (q *userController) V1BuyerRequestPasswordReset(c fiber.Ctx) error {
	return q.requestWhatsappCode(c, models.RoleBuyer, models.OtpPurposePasswordReset, "UserController-V1BuyerRequestPasswordReset")
}

// requestWhatsappCode answers a code for the user to send from the account's WhatsApp, to unlock the account
// (purpose unlock, only while it's locked) or reset its password (purpose password_reset), with the wa.me link and
// the challenge to poll with. An unknown login, or an account that isn't locked for unlock, gets a lookalike that
// never confirms, so the answer doesn't tell which logins exist or which are locked.
func (q *userController) requestWhatsappCode(c fiber.Ctx, role string, purpose models.OtpPurpose, ctxt string) error {
	ctx := c.Context()
	request, statusCode, err := sanitizers.ValidateWhatsappCodeRequest(ctx, c)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrValidateWhatsappCodeRequest")
		return helper.NewResponse(statusCode).
			SetMessage(err.Error()).
			JSON(c)
	}
	setting, err := q.settingService.FindSetting(ctx)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindSetting")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	now := time.Now().In(time.Local)
	// a buyer the seller deactivated (banned) may still delete the account
	statuses := []string{models.UserStatusActive}
	if purpose == models.OtpPurposeAccountDeletion {
		statuses = append(statuses, models.UserStatusDeactivated)
	}
	user, err := q.userService.FindUser(
		ctx,
		models.NewUserFilter().
			WithRoles(role).
			WithLogin(request.Login).
			WithStatuses(statuses...),
	)
	if errors.Is(err, models.ErrUserNotFound) {
		return helper.NewResponse(fiber.StatusOK).
			SetMessage(models.MessageOtpStarted).
			SetData(q.userService.StartOtp(nil, purpose, setting.WhatsappPhoneNumber, now)).
			JSON(c)
	}
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindUser")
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
	if user, err = q.userService.LockUser(ctx, tx, user.ID); err != nil && !errors.Is(err, models.ErrUserNotFound) {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrLockUser")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	if errors.Is(err, models.ErrUserNotFound) ||
		!slices.Contains(statuses, user.Status) ||
		(purpose == models.OtpPurposeUnlock &&
			(user.LockedAt == nil || !user.LockedAt.Add(helper.GetLoginLockoutDuration()).After(now))) {
		return helper.NewResponse(fiber.StatusOK).
			SetMessage(models.MessageOtpStarted).
			SetData(q.userService.StartOtp(nil, purpose, setting.WhatsappPhoneNumber, now)).
			JSON(c)
	}
	otp := q.userService.StartOtp(user, purpose, setting.WhatsappPhoneNumber, now)
	if _, err = q.userService.UpdateUser(ctx, tx, user); err != nil {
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
		SetMessage(models.MessageOtpStarted).
		SetData(otp).
		JSON(c)
}

// @Summary		Unlock with a code (seller)
// @Description	Polled with `login` and `challenge`: **202** while the code hasn't arrived, **410** once it expired, **200**
// @Description	when the account is unlocked (sign in again).
// @Tags			Auth
// @Accept			json
// @Produce		json
// @Param			body	body		models.WhatsappCodePoll	true	"the request"
// @Success		200		{object}	helper.Response
// @Success		202		{object}	helper.Response	"still waiting for the code"
// @Failure		410		{object}	helper.Response	"the code expired"
// @Failure		422		{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
// @Router			/v1/seller/users/unlock [post]
func (q *userController) V1SellerUnlock(c fiber.Ctx) error {
	return q.unlock(c, models.RoleSeller, "UserController-V1SellerUnlock")
}

// @Summary		Unlock with a code (buyer)
// @Description	Polled with `login` and `challenge`: **202** while the code hasn't arrived, **410** once it expired, **200**
// @Description	when the account is unlocked (sign in again).
// @Tags			Auth
// @Accept			json
// @Produce		json
// @Param			body	body		models.WhatsappCodePoll	true	"the request"
// @Success		200		{object}	helper.Response
// @Success		202		{object}	helper.Response	"still waiting for the code"
// @Failure		410		{object}	helper.Response	"the code expired"
// @Failure		422		{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
// @Router			/v1/buyer/users/unlock [post]
func (q *userController) V1BuyerUnlock(c fiber.Ctx) error {
	return q.unlock(c, models.RoleBuyer, "UserController-V1BuyerUnlock")
}

// unlock is polled after unlock/request: 202 while the code hasn't come from the account's WhatsApp, 200 once it
// has and the account is unlocked, and 410 once it expired. A challenge that isn't the account's current one, and
// an unknown login, also answer 202, so polling doesn't tell which logins exist; the app stops at expired_at.
func (q *userController) unlock(c fiber.Ctx, role, ctxt string) error {
	ctx := c.Context()
	request, statusCode, err := sanitizers.ValidateWhatsappCodePoll(ctx, c)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrValidateWhatsappCodePoll")
		return helper.NewResponse(statusCode).
			SetMessage(err.Error()).
			JSON(c)
	}
	user, err := q.userService.FindUser(
		ctx,
		models.NewUserFilter().
			WithRoles(role).
			WithLogin(request.Login).
			WithStatuses(models.UserStatusActive),
	)
	if errors.Is(err, models.ErrUserNotFound) {
		return helper.NewResponse(fiber.StatusAccepted).
			SetMessage(models.MessageOtpWaiting).
			JSON(c)
	}
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindUser")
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
	if user, err = q.userService.LockUser(ctx, tx, user.ID); err != nil {
		if errors.Is(err, models.ErrUserNotFound) {
			return helper.NewResponse(fiber.StatusAccepted).
				SetMessage(models.MessageOtpWaiting).
				JSON(c)
		}
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrLockUser")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	now := time.Now().In(time.Local)
	state := q.userService.CheckOtp(user, models.OtpPurposeUnlock, request.Challenge, now)
	if state == models.OtpStateExpired {
		return helper.NewResponse(fiber.StatusGone).
			SetMessage(models.ErrOtpExpired.Error()).
			JSON(c)
	}
	if state != models.OtpStateConfirmed || user.Status != models.UserStatusActive {
		return helper.NewResponse(fiber.StatusAccepted).
			SetMessage(models.MessageOtpWaiting).
			JSON(c)
	}
	user.FailedAttempts = 0
	user.LockedAt = nil
	q.userService.ClearOtp(user)
	if _, err = q.userService.UpdateUser(ctx, tx, user); err != nil {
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
		SetMessage("account unlocked successfully").
		JSON(c)
}

// @Summary		Set a new password with a code (seller)
// @Description	Polled with `login`, `challenge` and the new base64 `password` (at least 8 characters): **202** while the code
// @Description	hasn't arrived, **410** once it expired, **200** when the password is set. Every session of the account is
// @Description	signed out, and a locked account is unlocked.
// @Tags			Auth
// @Accept			json
// @Produce		json
// @Param			body	body		models.PasswordReset	true	"the request"
// @Success		200		{object}	helper.Response
// @Success		202		{object}	helper.Response	"still waiting for the code"
// @Failure		410		{object}	helper.Response	"the code expired"
// @Failure		422		{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
// @Router			/v1/seller/users/password_reset/confirm [post]
func (q *userController) V1SellerResetPassword(c fiber.Ctx) error {
	return q.resetPassword(c, models.RoleSeller, "UserController-V1SellerResetPassword")
}

// @Summary		Set a new password with a code (buyer)
// @Description	Polled with `login`, `challenge` and the new base64 `password` (at least 8 characters): **202** while the code
// @Description	hasn't arrived, **410** once it expired, **200** when the password is set. Every session of the account is
// @Description	signed out, and a locked account is unlocked.
// @Tags			Auth
// @Accept			json
// @Produce		json
// @Param			body	body		models.PasswordReset	true	"the request"
// @Success		200		{object}	helper.Response
// @Success		202		{object}	helper.Response	"still waiting for the code"
// @Failure		410		{object}	helper.Response	"the code expired"
// @Failure		422		{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
// @Router			/v1/buyer/users/password_reset/confirm [post]
func (q *userController) V1BuyerResetPassword(c fiber.Ctx) error {
	return q.resetPassword(c, models.RoleBuyer, "UserController-V1BuyerResetPassword")
}

// resetPassword is polled after password_reset with the new password: 202 while the code hasn't come from the
// account's WhatsApp, 200 once it has and the password is set (the account is also unlocked and signed out
// everywhere), and 410 once it expired. A challenge that isn't the account's current one, and an unknown login,
// also answer 202, so polling doesn't tell which logins exist; the app stops at expired_at.
func (q *userController) resetPassword(c fiber.Ctx, role, ctxt string) error {
	ctx := c.Context()
	request, statusCode, err := sanitizers.ValidatePasswordReset(ctx, c)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrValidatePasswordReset")
		return helper.NewResponse(statusCode).
			SetMessage(err.Error()).
			JSON(c)
	}
	user, err := q.userService.FindUser(
		ctx,
		models.NewUserFilter().
			WithRoles(role).
			WithLogin(request.Login).
			WithStatuses(models.UserStatusActive),
	)
	if errors.Is(err, models.ErrUserNotFound) {
		return helper.NewResponse(fiber.StatusAccepted).
			SetMessage(models.MessageOtpWaiting).
			JSON(c)
	}
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindUser")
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
	if user, err = q.userService.LockUser(ctx, tx, user.ID); err != nil {
		if errors.Is(err, models.ErrUserNotFound) {
			return helper.NewResponse(fiber.StatusAccepted).
				SetMessage(models.MessageOtpWaiting).
				JSON(c)
		}
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrLockUser")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	now := time.Now().In(time.Local)
	state := q.userService.CheckOtp(user, models.OtpPurposePasswordReset, request.Challenge, now)
	if state == models.OtpStateExpired {
		return helper.NewResponse(fiber.StatusGone).
			SetMessage(models.ErrOtpExpired.Error()).
			JSON(c)
	}
	if state != models.OtpStateConfirmed || user.Status != models.UserStatusActive {
		return helper.NewResponse(fiber.StatusAccepted).
			SetMessage(models.MessageOtpWaiting).
			JSON(c)
	}
	encryptedPassword, err := helper.HashPassword(request.Password)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrHashPassword")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	user.EncryptedPassword = &encryptedPassword
	user.PasswordChangedAt = new(models.NanoTime{Time: now})
	user.FailedAttempts = 0
	user.LockedAt = nil
	q.userService.ClearOtp(user)
	if _, err = q.userService.UpdateUser(ctx, tx, user); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrUpdateUser")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	if _, err = q.jsonWebTokenService.DeleteJsonWebToken(
		ctx,
		tx,
		models.NewJsonWebTokenFilter().
			WithUserIDs(user.ID),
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
	return helper.NewResponse(fiber.StatusOK).
		SetMessage("password reset successfully").
		JSON(c)
}

// @Summary		The signed-in buyer
// @Description	The buyer's own account. For buyers it carries `points`, `wallet`, `unread_notifications` (the badge) and the
// @Description	referral code; the Android app reads it at start and after changes.
// @Tags			Account
// @Produce		json
// @Security		BearerAuth
// @Success		200	{object}	helper.Response{data=models.User}
// @Failure		401	{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
// @Router			/v1/buyer/users/me [get]
func (q *userController) V1BuyerMe(c fiber.Ctx) error {
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	return helper.NewResponse(fiber.StatusOK).
		SetData(currentUser).
		JSON(c)
}

// @Summary		Change the password (buyer)
// @Description	Changes the password with the base64 `current_password` and `new_password`. Every session is signed out,
// @Description	this one too: sign in again with the new password.
// @Tags			Account
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			body	body	models.PasswordChange	true	"the request"
// @Success		204		"No Content"
// @Failure		401		{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
// @Failure		422		{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
// @Router			/v1/buyer/users/password [put]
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

// @Summary		Sign out (buyer)
// @Description	Ends this session: its token stops working at once. Remove the device's push target first (`DELETE
// @Description	/v1/buyer/notification_targets/{id}`).
// @Tags			Account
// @Produce		json
// @Security		BearerAuth
// @Success		204	"No Content"
// @Failure		401	{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
// @Failure		422	{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
// @Router			/v1/buyer/users/sign_out [delete]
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

// @Summary		Ask for a code to confirm the mobile phone (seller)
// @Description	Starts confirming the account's own number: answers a code to send from it. The answer's `code` is what the
// @Description	user sends; `link` opens WhatsApp (wa.me) or the Telegram bot with it; poll with `challenge` until
// @Description	`expired_at`, or listen on `GET /v1/events/codes/{challenge}`. A buyer must confirm the number before the
// @Description	first checkout.
// @Tags			Account
// @Produce		json
// @Security		BearerAuth
// @Success		200	{object}	helper.Response{data=models.WhatsappCode}
// @Failure		401	{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
// @Router			/v1/seller/users/mobile_phone/confirmation [post]
func (q *userController) V1SellerRequestMobilePhoneConfirmation(c fiber.Ctx) error {
	return q.requestMobilePhoneConfirmation(c, "UserController-V1SellerRequestMobilePhoneConfirmation")
}

// @Summary		Ask for a code to confirm the mobile phone (buyer)
// @Description	Starts confirming the account's own number: answers a code to send from it. The answer's `code` is what the
// @Description	user sends; `link` opens WhatsApp (wa.me) or the Telegram bot with it; poll with `challenge` until
// @Description	`expired_at`, or listen on `GET /v1/events/codes/{challenge}`. A buyer must confirm the number before the
// @Description	first checkout.
// @Tags			Account
// @Produce		json
// @Security		BearerAuth
// @Success		200	{object}	helper.Response{data=models.WhatsappCode}
// @Failure		401	{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
// @Router			/v1/buyer/users/mobile_phone/confirmation [post]
func (q *userController) V1BuyerRequestMobilePhoneConfirmation(c fiber.Ctx) error {
	return q.requestMobilePhoneConfirmation(c, "UserController-V1BuyerRequestMobilePhoneConfirmation")
}

// requestMobilePhoneConfirmation answers a code for the signed-in user to send from their WhatsApp to confirm the
// mobile phone, with the wa.me link and the challenge to poll mobile_phone/confirm with.
func (q *userController) requestMobilePhoneConfirmation(c fiber.Ctx, ctxt string) error {
	ctx := c.Context()
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	if currentUser.MobilePhoneConfirmedAt != nil {
		return helper.NewResponse(fiber.StatusOK).
			SetMessage("mobile phone already confirmed").
			JSON(c)
	}
	setting, err := q.settingService.FindSetting(ctx)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindSetting")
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
	user, err := q.userService.LockUser(ctx, tx, currentUser.ID)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrLockUser")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	otp := q.userService.StartOtp(user, models.OtpPurposeMobilePhoneConfirmation, setting.WhatsappPhoneNumber, time.Now().In(time.Local))
	if _, err = q.userService.UpdateUser(ctx, tx, user); err != nil {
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
		SetMessage(models.MessageOtpStarted).
		SetData(otp).
		JSON(c)
}

// @Summary		Confirm the mobile phone with a code (seller)
// @Description	Polled with `challenge`: **202** while the code hasn't arrived, **410** once it expired, **200** with the
// @Description	account once confirmed.
// @Tags			Account
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			body	body		models.MobilePhoneConfirmation	true	"the request"
// @Success		200		{object}	helper.Response{data=models.User}
// @Success		202		{object}	helper.Response	"still waiting for the code"
// @Failure		401		{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
// @Failure		410		{object}	helper.Response	"the code expired"
// @Failure		422		{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
// @Router			/v1/seller/users/mobile_phone/confirm [post]
func (q *userController) V1SellerConfirmMobilePhone(c fiber.Ctx) error {
	return q.confirmMobilePhone(c, "UserController-V1SellerConfirmMobilePhone")
}

// @Summary		Confirm the mobile phone with a code (buyer)
// @Description	Polled with `challenge`: **202** while the code hasn't arrived, **410** once it expired, **200** with the
// @Description	account once confirmed.
// @Tags			Account
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			body	body		models.MobilePhoneConfirmation	true	"the request"
// @Success		200		{object}	helper.Response{data=models.User}
// @Success		202		{object}	helper.Response	"still waiting for the code"
// @Failure		401		{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
// @Failure		410		{object}	helper.Response	"the code expired"
// @Failure		422		{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
// @Router			/v1/buyer/users/mobile_phone/confirm [post]
func (q *userController) V1BuyerConfirmMobilePhone(c fiber.Ctx) error {
	return q.confirmMobilePhone(c, "UserController-V1BuyerConfirmMobilePhone")
}

// confirmMobilePhone is polled after mobile_phone/confirmation: 202 while the code hasn't come from the user's
// WhatsApp, 200 with the updated user once it has and the mobile phone is confirmed (200 without data when it
// already was), 410 once it expired, and 422 for a challenge that isn't the user's current one.
func (q *userController) confirmMobilePhone(c fiber.Ctx, ctxt string) error {
	ctx := c.Context()
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	request, statusCode, err := sanitizers.ConfirmMobilePhone(ctx, c)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrConfirmMobilePhone")
		return helper.NewResponse(statusCode).
			SetMessage(err.Error()).
			JSON(c)
	}
	if currentUser.MobilePhoneConfirmedAt != nil {
		return helper.NewResponse(fiber.StatusOK).
			SetMessage("mobile phone already confirmed").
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
	user, err := q.userService.LockUser(ctx, tx, currentUser.ID)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrLockUser")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	now := time.Now().In(time.Local)
	switch q.userService.CheckOtp(user, models.OtpPurposeMobilePhoneConfirmation, request.Challenge, now) {
	case models.OtpStateMismatch:
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage("mobile phone confirmation failed").
			JSON(c)
	case models.OtpStateExpired:
		return helper.NewResponse(fiber.StatusGone).
			SetMessage(models.ErrOtpExpired.Error()).
			JSON(c)
	case models.OtpStateWaiting:
		return helper.NewResponse(fiber.StatusAccepted).
			SetMessage(models.MessageOtpWaiting).
			JSON(c)
	}
	user.MobilePhoneConfirmedAt = new(models.NanoTime{Time: now})
	q.userService.ClearOtp(user)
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
		SetData(response).
		JSON(c)
}

// @Summary		Ask to change the mobile phone (seller)
// @Description	Asks to move the account to `mobile_phone`, with the base64 `current_password`. The code must come **from the
// @Description	new number**, which proves the user owns it. The answer's `code` is what the user sends; `link` opens WhatsApp
// @Description	(wa.me) or the Telegram bot with it; poll with `challenge` until `expired_at`, or listen on `GET
// @Description	/v1/events/codes/{challenge}`.
// @Tags			Account
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			body	body		models.MobilePhoneChange	true	"the request"
// @Success		200		{object}	helper.Response{data=models.WhatsappCode}
// @Failure		401		{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
// @Failure		409		{object}	helper.Response	"the number belongs to another account"
// @Failure		422		{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
// @Router			/v1/seller/users/mobile_phone/change [post]
func (q *userController) V1SellerChangeMobilePhone(c fiber.Ctx) error {
	return q.changeMobilePhone(c, "UserController-V1SellerChangeMobilePhone")
}

// @Summary		Ask to change the mobile phone (buyer)
// @Description	Asks to move the account to `mobile_phone`, with the base64 `current_password`. The code must come **from the
// @Description	new number**, which proves the user owns it. The answer's `code` is what the user sends; `link` opens WhatsApp
// @Description	(wa.me) or the Telegram bot with it; poll with `challenge` until `expired_at`, or listen on `GET
// @Description	/v1/events/codes/{challenge}`.
// @Tags			Account
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			body	body		models.MobilePhoneChange	true	"the request"
// @Success		200		{object}	helper.Response{data=models.WhatsappCode}
// @Failure		401		{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
// @Failure		409		{object}	helper.Response	"the number belongs to another account"
// @Failure		422		{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
// @Router			/v1/buyer/users/mobile_phone/change [post]
func (q *userController) V1BuyerChangeMobilePhone(c fiber.Ctx) error {
	return q.changeMobilePhone(c, "UserController-V1BuyerChangeMobilePhone")
}

// changeMobilePhone starts changing the signed-in user's mobile phone, with their current password: it answers a
// code to send from the new number's WhatsApp, which proves it's theirs, with the wa.me link and the challenge to
// poll mobile_phone/change/confirm with. A number that's already an account's is refused.
func (q *userController) changeMobilePhone(c fiber.Ctx, ctxt string) error {
	ctx := c.Context()
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	request, statusCode, err := sanitizers.ValidateMobilePhoneChange(ctx, c)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrValidateMobilePhoneChange")
		return helper.NewResponse(statusCode).
			SetMessage(err.Error()).
			JSON(c)
	}
	if currentUser.EncryptedPassword == nil {
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage("current_password: invalid").
			JSON(c)
	}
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
	if request.MobilePhone == currentUser.MobilePhone {
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage("mobile_phone: is the current one").
			JSON(c)
	}
	_, err = q.userService.FindUser(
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
	if err == nil {
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(models.ErrUniqueUserMobilePhoneViolation.Error()).
			JSON(c)
	}
	if currentUser.Role == models.RoleBuyer {
		if blocked, err := q.accountDeletionService.MobilePhoneBlocked(ctx, request.MobilePhone); err != nil || blocked {
			return mobilePhoneBlockedResponse(c, err)
		}
	}
	setting, err := q.settingService.FindSetting(ctx)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindSetting")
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
	user, err := q.userService.LockUser(ctx, tx, currentUser.ID)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrLockUser")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	otp := q.userService.StartOtp(user, models.OtpPurposeMobilePhoneChange, setting.WhatsappPhoneNumber, time.Now().In(time.Local))
	user.UnconfirmedMobilePhone = &request.MobilePhone
	if _, err = q.userService.UpdateUser(ctx, tx, user); err != nil {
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
		SetMessage(models.MessageOtpStarted).
		SetData(otp).
		JSON(c)
}

// @Summary		Confirm the new mobile phone with a code (seller)
// @Description	Polled with `challenge`: **202** while the code hasn't arrived from the new number, **410** once it expired,
// @Description	**200** with the account once the number changed.
// @Tags			Account
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			body	body		models.MobilePhoneConfirmation	true	"the request"
// @Success		200		{object}	helper.Response{data=models.User}
// @Success		202		{object}	helper.Response	"still waiting for the code"
// @Failure		401		{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
// @Failure		410		{object}	helper.Response	"the code expired"
// @Failure		422		{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
// @Router			/v1/seller/users/mobile_phone/change/confirm [post]
func (q *userController) V1SellerConfirmMobilePhoneChange(c fiber.Ctx) error {
	return q.confirmMobilePhoneChange(c, "UserController-V1SellerConfirmMobilePhoneChange")
}

// @Summary		Confirm the new mobile phone with a code (buyer)
// @Description	Polled with `challenge`: **202** while the code hasn't arrived from the new number, **410** once it expired,
// @Description	**200** with the account once the number changed.
// @Tags			Account
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			body	body		models.MobilePhoneConfirmation	true	"the request"
// @Success		200		{object}	helper.Response{data=models.User}
// @Success		202		{object}	helper.Response	"still waiting for the code"
// @Failure		401		{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
// @Failure		410		{object}	helper.Response	"the code expired"
// @Failure		422		{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
// @Router			/v1/buyer/users/mobile_phone/change/confirm [post]
func (q *userController) V1BuyerConfirmMobilePhoneChange(c fiber.Ctx) error {
	return q.confirmMobilePhoneChange(c, "UserController-V1BuyerConfirmMobilePhoneChange")
}

// confirmMobilePhoneChange is polled after mobile_phone/change: 202 while the code hasn't come from the new number's
// WhatsApp, 200 with the updated user once it has and the number is changed (and confirmed), 410 once it expired,
// 422 for a challenge that isn't the user's current one or a number another account took meanwhile.
func (q *userController) confirmMobilePhoneChange(c fiber.Ctx, ctxt string) error {
	ctx := c.Context()
	currentUser, _ := c.Locals(models.CurrentUser).(*models.User)
	request, statusCode, err := sanitizers.ConfirmMobilePhone(ctx, c)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrConfirmMobilePhone")
		return helper.NewResponse(statusCode).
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
	user, err := q.userService.LockUser(ctx, tx, currentUser.ID)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrLockUser")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	now := time.Now().In(time.Local)
	switch q.userService.CheckOtp(user, models.OtpPurposeMobilePhoneChange, request.Challenge, now) {
	case models.OtpStateMismatch:
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage("mobile phone change failed").
			JSON(c)
	case models.OtpStateExpired:
		return helper.NewResponse(fiber.StatusGone).
			SetMessage(models.ErrOtpExpired.Error()).
			JSON(c)
	case models.OtpStateWaiting:
		return helper.NewResponse(fiber.StatusAccepted).
			SetMessage(models.MessageOtpWaiting).
			JSON(c)
	}
	if user.UnconfirmedMobilePhone == nil {
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage("mobile phone change failed").
			JSON(c)
	}
	user.MobilePhone = *user.UnconfirmedMobilePhone
	user.MobilePhoneConfirmedAt = new(models.NanoTime{Time: now})
	user.UpdatedBy = &user.ID
	q.userService.ClearOtp(user)
	response, err := q.userService.UpdateUser(ctx, tx, user)
	if errors.Is(err, models.ErrUniqueUserMobilePhoneViolation) {
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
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
//
//	@Summary		List users
//	@Description	Buyers and sellers, newest first. `role` (buyer or seller) and `status` (active, deactivated or locked) narrow
//	@Description	it; `q` matches any part of the name, username or mobile phone.
//	@Tags			Seller: Users
//	@Produce		json
//	@Security		BearerAuth
//	@Param			limit	query		integer	false	"rows per page, 1–100 (default 10)"
//	@Param			page	query		integer	false	"page number, from 1 (default 1)"
//	@Param			q		query		string	false	"search keyword"
//	@Param			role	query		string	false	"buyer or seller"
//	@Param			status	query		string	false	"only this status"
//	@Success		200		{object}	helper.Response{data=models.Pagination{rows=[]models.User}}
//	@Failure		400		{object}	helper.Response	"the request can't be read: a missing or invalid field or parameter (message says which)"
//	@Failure		401		{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
//	@Failure		422		{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
//	@Router			/v1/seller/users [get]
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
	users, pagination, err := q.userService.FindUsers(ctx, request)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindUsers")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	pagination.Rows = make([]any, len(users))
	for i, user := range users {
		pagination.Rows[i] = user
	}
	return helper.NewResponse(fiber.StatusOK).
		SetData(pagination).
		JSON(c)
}

// @Summary		Show a user
// @Description	One buyer or seller account.
// @Tags			Seller: Users
// @Produce		json
// @Security		BearerAuth
// @Param			id	path		string	true	"the record's id (uuid)"
// @Success		200	{object}	helper.Response{data=models.User}
// @Failure		401	{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
// @Failure		404	{object}	helper.Response	"not found"
// @Failure		422	{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
// @Router			/v1/seller/users/{id} [get]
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
	response, err := q.userService.FindUser(ctx, models.NewUserFilter().WithUserIDs(userID))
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
		SetData(response).
		JSON(c)
}

// V1SellerCreate adds a seller account (owners only); buyers sign up themselves.
//
//	@Summary		Add a seller (owners only)
//	@Description	Creates a seller account (staff, or another owner). Buyers sign up themselves.
//	@Tags			Seller: Users
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			body	body		models.SellerAccount	true	"the request"
//	@Success		201		{object}	helper.Response{data=models.User}
//	@Failure		400		{object}	helper.Response	"the request can't be read: a missing or invalid field or parameter (message says which)"
//	@Failure		401		{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
//	@Failure		403		{object}	helper.Response	"a staff seller (owners only)"
//	@Failure		422		{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
//	@Router			/v1/seller/users [post]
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
		Username:          request.Username,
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
//
//	@Summary		Edit a seller (owners only)
//	@Description	Edits a seller account. An owner can't make themselves staff, so the shop always has an owner.
//	@Tags			Seller: Users
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id		path		string					true	"the record's id (uuid)"
//	@Param			body	body		models.SellerAccount	true	"the request"
//	@Success		200		{object}	helper.Response{data=models.User}
//	@Failure		400		{object}	helper.Response	"the request can't be read: a missing or invalid field or parameter (message says which)"
//	@Failure		401		{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
//	@Failure		403		{object}	helper.Response	"a staff seller (owners only)"
//	@Failure		404		{object}	helper.Response	"not found"
//	@Failure		422		{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
//	@Router			/v1/seller/users/{id} [put]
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
	user.Username = request.Username
	if user.MobilePhone != request.MobilePhone {
		user.MobilePhone = request.MobilePhone
		user.MobilePhoneConfirmedAt = nil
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
//
//	@Summary		Set a seller's password (owners only)
//	@Description	Sets another seller's password (base64 `new_password`); their sessions are signed out.
//	@Tags			Seller: Users
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id		path		string					true	"the record's id (uuid)"
//	@Param			body	body		models.PasswordChange	true	"the request"
//	@Success		200		{object}	helper.Response{data=models.User}
//	@Failure		401		{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
//	@Failure		403		{object}	helper.Response	"a staff seller (owners only)"
//	@Failure		404		{object}	helper.Response	"not found"
//	@Failure		422		{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
//	@Router			/v1/seller/users/{id}/password [put]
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
//
//	@Summary		Deactivate (ban) a user
//	@Description	Deactivates a buyer, or (owners only) a seller, with a `reason`: their tokens stop working at once. A buyer's
//	@Description	unpaid orders are cancelled. **409** with the buyer's paid but unshipped orders (`data`: id, reference_number,
//	@Description	status) until they are shipped or cancelled.
//	@Tags			Seller: Users
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id		path		string				true	"the record's id (uuid)"
//	@Param			body	body		models.Deactivation	true	"the request"
//	@Success		200		{object}	helper.Response{data=models.User}
//	@Failure		401		{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
//	@Failure		403		{object}	helper.Response	"a staff seller deactivating a seller"
//	@Failure		404		{object}	helper.Response	"not found"
//	@Failure		409		{object}	helper.Response	"the buyer has paid, unshipped orders (listed in data)"
//	@Failure		422		{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
//	@Router			/v1/seller/users/{id}/deactivate [put]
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
	if user.Status == models.UserStatusDeleted {
		return helper.NewResponse(fiber.StatusConflict).
			SetMessage("user: deleted").
			JSON(c)
	}
	request, statusCode, err := sanitizers.ValidateDeactivation(ctx, c)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrValidateDeactivation")
		return helper.NewResponse(statusCode).
			SetMessage(err.Error()).
			JSON(c)
	}
	// a buyer's paid orders not shipped yet are the seller's to settle first (cancel with a refund, or ship): a
	// refund to a deactivated buyer's wallet couldn't be paid out
	if user.Role == models.RoleBuyer {
		unshipped, err := q.transactionService.FindUnshippedPaidTransactions(ctx, user.ID)
		if err != nil {
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(err.Error()).
				JSON(c)
		}
		if len(unshipped) > 0 {
			orders := make([]fiber.Map, len(unshipped))
			for i, transaction := range unshipped {
				orders[i] = fiber.Map{"id": transaction.ID, "reference_number": transaction.ReferenceNumber, "status": transaction.Status}
			}
			return helper.NewResponse(fiber.StatusConflict).
				SetMessage("transactions: paid orders not shipped yet").
				SetData(orders).
				JSON(c)
		}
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
	// a buyer's unpaid orders are cancelled (their payments voided where the gateway can) before the account is
	// locked below: payments lock an order before its buyer
	var notificationIDs []uuid.UUID
	if user.Role == models.RoleBuyer {
		if notificationIDs, err = q.transactionService.CancelUnpaidTransactions(ctx, tx, user.ID, currentUser.ID); err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCancelUnpaidTransactions")
			return helper.NewResponse(fiber.StatusUnprocessableEntity).
				SetMessage(err.Error()).
				JSON(c)
		}
	}
	response, err := q.userService.UpdateUser(ctx, tx, user)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrUpdateUser")
		return helper.NewResponse(fiber.StatusUnprocessableEntity).
			SetMessage(err.Error()).
			JSON(c)
	}
	// its sessions end, and with them its devices' notification targets: reactivating doesn't revive them
	if _, err = q.jsonWebTokenService.DeleteJsonWebToken(ctx, tx, models.NewJsonWebTokenFilter().WithUserIDs(user.ID)); err != nil {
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
	q.transactionService.PublishNotifications(ctx, notificationIDs...)
	return helper.NewResponse(fiber.StatusOK).
		SetMessage("user deactivated successfully").
		SetData(response).
		JSON(c)
}

// V1SellerActivate reactivates a deactivated or locked buyer, or (owners only) seller.
//
//	@Summary		Reactivate or unlock a user
//	@Description	Reactivates a deactivated account, or unlocks a locked one (buyers; sellers by owners only).
//	@Tags			Seller: Users
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id	path		string	true	"the record's id (uuid)"
//	@Success		200	{object}	helper.Response{data=models.User}
//	@Failure		401	{object}	helper.Response	"not signed in: no token, an expired or signed-out one, or one of the other role"
//	@Failure		403	{object}	helper.Response	"a staff seller reactivating a seller"
//	@Failure		404	{object}	helper.Response	"not found"
//	@Failure		409	{object}	helper.Response	"conflicts with existing data (message says which)"
//	@Failure		422	{object}	helper.Response	"breaks a rule, or couldn't be done (message says why)"
//	@Router			/v1/seller/users/{id}/activate [put]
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
	if user.Status == models.UserStatusActive && user.LockedAt == nil {
		return helper.NewResponse(fiber.StatusConflict).
			SetMessage("user: already active").
			JSON(c)
	}
	if user.Status == models.UserStatusDeleted {
		return helper.NewResponse(fiber.StatusConflict).
			SetMessage("user: deleted").
			JSON(c)
	}
	user.Status = models.UserStatusActive
	user.FailedAttempts = 0
	user.LockedAt = nil
	q.userService.ClearOtp(user)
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
