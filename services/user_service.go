package services

import (
	"context"
	"errors"
	"log/slog"
	"net/url"
	"strings"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/roysitumorang/laukpauk/externals"
	"github.com/roysitumorang/laukpauk/helper"
	"github.com/roysitumorang/laukpauk/models"
	"github.com/roysitumorang/laukpauk/repositories"
)

type UserService interface {
	FindUsers(
		ctx context.Context,
		request *models.UserFilter,
	) ([]*models.User, *models.Pagination, error)
	FindUser(
		ctx context.Context,
		request *models.UserFilter,
	) (*models.User, error)
	CreateUser(
		ctx context.Context,
		tx pgx.Tx,
		request *models.User,
	) (*models.User, error)
	UpdateUser(
		ctx context.Context,
		tx pgx.Tx,
		request *models.User,
	) (*models.User, error)
	ReplacePhoto(
		ctx context.Context,
		tx pgx.Tx,
		role,
		oldPhoto,
		newPhoto string,
	) error
	AddFailedAttempts(
		ctx context.Context,
		tx pgx.Tx,
		userID uuid.UUID,
		lockedAt models.NanoTime,
	) (*models.User, error)
	LockUser(
		ctx context.Context,
		tx pgx.Tx,
		userID uuid.UUID,
	) (*models.User, error)
	SaveSignIn(
		ctx context.Context,
		tx pgx.Tx,
		userID uuid.UUID,
		signedInAt models.NanoTime,
		ip string,
	) (*models.User, error)
	StartOtp(
		user *models.User,
		purpose models.OtpPurpose,
		whatsappPhoneNumber string,
		now time.Time,
	) *models.WhatsappCode
	CheckOtp(
		user *models.User,
		purpose models.OtpPurpose,
		challenge string,
		now time.Time,
	) models.OtpState
	ClearOtp(
		user *models.User,
	)
	ConfirmOtp(
		ctx context.Context,
		tx pgx.Tx,
		mobilePhone,
		code string,
		now time.Time,
	) ([]string, error)
	// PublishCodeConfirmed tells the code event streams the codes ConfirmOtp confirmed, once its transaction committed
	PublishCodeConfirmed(
		ctx context.Context,
		otpChallenges []string,
	)
}

type userService struct {
	userRepository   repositories.UserRepository
	messagingChannel string
	telegramClient   *externals.TelegramClient
	eventService     EventService
}

// NewUserService: messagingChannel (env MESSAGING_CHANNEL) says where users send their codes; telegramClient makes
// the bot's links in Telegram mode
func NewUserService(
	userRepository repositories.UserRepository,
	messagingChannel string,
	telegramClient *externals.TelegramClient,
	eventService EventService,
) UserService {
	return &userService{
		userRepository:   userRepository,
		messagingChannel: messagingChannel,
		telegramClient:   telegramClient,
		eventService:     eventService,
	}
}

func (q *userService) FindUsers(
	ctx context.Context,
	request *models.UserFilter,
) ([]*models.User, *models.Pagination, error) {
	ctxt := "UserService-FindUsers"
	users, total, pages, err := q.userRepository.FindUsers(ctx, request)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindUsers")
		return nil, nil, err
	}
	n := len(users)
	rows := make([]*models.User, n)
	if n > 0 {
		copy(rows, users)
	}
	pagination, err := models.NewPagination(
		total,
		pages,
		request.Limit,
		request.Page,
		request.PaginationURL,
		request.UrlValues,
	)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrNewPagination")
		return nil, nil, err
	}
	return rows, pagination, nil
}

func (q *userService) FindUser(
	ctx context.Context,
	request *models.UserFilter,
) (*models.User, error) {
	ctxt := "UserService-FindUser"
	response, err := q.userRepository.FindUser(ctx, request)
	if err != nil && !errors.Is(err, models.ErrUserNotFound) {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindUser")
	}
	return response, err
}

func (q *userService) CreateUser(
	ctx context.Context,
	tx pgx.Tx,
	request *models.User,
) (*models.User, error) {
	ctxt := "UserService-CreateUser"
	response, err := q.userRepository.CreateUser(ctx, tx, request)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCreateUser")
	}
	return response, err
}

func (q *userService) UpdateUser(
	ctx context.Context,
	tx pgx.Tx,
	request *models.User,
) (*models.User, error) {
	ctxt := "UserService-UpdateUser"
	response, err := q.userRepository.UpdateUser(ctx, tx, request)
	if err != nil && !errors.Is(err, models.ErrUserNotFound) {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrUpdateUser")
	}
	return response, err
}

func (q *userService) ReplacePhoto(
	ctx context.Context,
	tx pgx.Tx,
	role,
	oldPhoto,
	newPhoto string,
) error {
	ctxt := "UserService-ReplacePhoto"
	err := q.userRepository.ReplacePhoto(ctx, tx, role, oldPhoto, newPhoto)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrReplacePhoto")
	}
	return err
}

func (q *userService) AddFailedAttempts(
	ctx context.Context,
	tx pgx.Tx,
	userID uuid.UUID,
	lockedAt models.NanoTime,
) (*models.User, error) {
	ctxt := "UserService-AddFailedAttempts"
	response, err := q.userRepository.AddFailedAttempts(ctx, tx, userID, lockedAt)
	if err != nil && !errors.Is(err, models.ErrUserNotFound) {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrAddFailedAttempts")
	}
	return response, err
}

func (q *userService) LockUser(
	ctx context.Context,
	tx pgx.Tx,
	userID uuid.UUID,
) (*models.User, error) {
	ctxt := "UserService-LockUser"
	response, err := q.userRepository.LockUser(ctx, tx, userID)
	if err != nil && !errors.Is(err, models.ErrUserNotFound) {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrLockUser")
	}
	return response, err
}

func (q *userService) SaveSignIn(
	ctx context.Context,
	tx pgx.Tx,
	userID uuid.UUID,
	signedInAt models.NanoTime,
	ip string,
) (*models.User, error) {
	ctxt := "UserService-SaveSignIn"
	response, err := q.userRepository.SaveSignIn(ctx, tx, userID, signedInAt, ip)
	if err != nil && !errors.Is(err, models.ErrUserNotFound) {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrSaveSignIn")
	}
	return response, err
}

// StartOtp gives user a new 6-digit code to send from the account's WhatsApp for purpose, replacing any waiting
// one, and answers what the app needs: the code, a wa.me link to whatsappPhoneNumber with a message holding it,
// and a challenge to poll with. Only the HMACs are kept, and the caller saves user. With user nil (an unknown
// login) it answers a lookalike that never confirms, so the answer doesn't tell which logins exist.
func (q *userService) StartOtp(
	user *models.User,
	purpose models.OtpPurpose,
	whatsappPhoneNumber string,
	now time.Time,
) *models.WhatsappCode {
	code := helper.RandomNumber(6)
	challenge := helper.RandomString(43)
	expiredAt := models.NanoTime{Time: now.Add(helper.GetWhatsappCodeAge())}
	if user != nil {
		user.OtpPurpose = &purpose
		user.OtpSecret = new(helper.ComputeHMAC(code))
		user.OtpChallenge = new(helper.ComputeHMAC(challenge))
		user.OtpExpiredAt = &expiredAt
		user.OtpConfirmedAt = nil
	}
	// the code goes to the store's WhatsApp number, or to its Telegram bot
	channel := models.MessagingChannelWhatsapp
	link := "https://wa.me/" + strings.TrimPrefix(whatsappPhoneNumber, "+") +
		"?text=" + url.QueryEscape("Halo Laukpauk, ini kode saya: "+code)
	if q.messagingChannel == models.MessagingChannelTelegram && q.telegramClient != nil {
		channel = models.MessagingChannelTelegram
		link = q.telegramClient.CodeLink(code)
	}
	return &models.WhatsappCode{
		Code:      code,
		Challenge: challenge,
		Channel:   channel,
		Link:      link,
		Whatsapp:  link,
		ExpiredAt: expiredAt,
	}
}

// CheckOtp answers where user's code for purpose stands, for a poll with challenge.
func (q *userService) CheckOtp(
	user *models.User,
	purpose models.OtpPurpose,
	challenge string,
	now time.Time,
) models.OtpState {
	if user.OtpPurpose == nil ||
		*user.OtpPurpose != purpose ||
		user.OtpChallenge == nil ||
		!helper.VerifyHMAC(challenge, *user.OtpChallenge) {
		return models.OtpStateMismatch
	}
	if user.OtpConfirmedAt != nil {
		return models.OtpStateConfirmed
	}
	if user.OtpExpiredAt == nil || !user.OtpExpiredAt.After(now) {
		return models.OtpStateExpired
	}
	return models.OtpStateWaiting
}

// ClearOtp forgets user's code; the caller saves user.
func (q *userService) ClearOtp(
	user *models.User,
) {
	user.OtpPurpose = nil
	user.OtpSecret = nil
	user.OtpChallenge = nil
	user.OtpExpiredAt = nil
	user.OtpConfirmedAt = nil
	user.UnconfirmedMobilePhone = nil
}

// ConfirmOtp marks the waiting, unexpired code of the account with mobilePhone confirmed when code matches it: the
// webhook got code in a message from that WhatsApp number. It answers the challenge HMACs of the codes it confirmed
// (none when code matched no waiting code), for PublishCodeConfirmed after the commit.
func (q *userService) ConfirmOtp(
	ctx context.Context,
	tx pgx.Tx,
	mobilePhone,
	code string,
	now time.Time,
) ([]string, error) {
	ctxt := "UserService-ConfirmOtp"
	response, err := q.userRepository.ConfirmOtp(
		ctx,
		tx,
		mobilePhone,
		helper.ComputeHMAC(code),
		models.NanoTime{Time: now},
	)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrConfirmOtp")
	}
	return response, err
}

func (q *userService) PublishCodeConfirmed(
	ctx context.Context,
	otpChallenges []string,
) {
	ctxt := "UserService-PublishCodeConfirmed"
	if q.eventService == nil {
		return
	}
	event, err := models.NewEvent(models.EventNameCode, models.CodeEventData{State: models.OtpStateConfirmed.String()})
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrNewEvent")
		return
	}
	// a lost event only delays the app until its next check: the code is confirmed already
	for _, otpChallenge := range otpChallenges {
		if otpChallenge != "" {
			_ = q.eventService.Publish(ctx, models.CodeEventChannel(otpChallenge), event)
		}
	}
}
