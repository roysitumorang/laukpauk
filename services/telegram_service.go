package services

import (
	"context"
	"errors"
	"log/slog"
	"strconv"
	"time"

	"github.com/coregx/coregex"
	"github.com/gofiber/fiber/v3"
	"github.com/jackc/pgx/v5"
	"github.com/roysitumorang/laukpauk/externals"
	"github.com/roysitumorang/laukpauk/helper"
	"github.com/roysitumorang/laukpauk/models"
	"github.com/roysitumorang/laukpauk/repositories"
)

// telegramCodePattern finds a 6-digit code in what a user sends the bot ("/start 123456", or the code typed)
var telegramCodePattern = coregex.MustCompile(`(?:^|\D)(\d{6})(?:\D|$)`)

// telegramPendingCodePrefix keys, in the storage, the code a chat sent before it shared its contact
const telegramPendingCodePrefix = "telegram:pending_code:"

type (
	// TelegramService handles the updates of the store's Telegram bot (env MESSAGING_CHANNEL telegram): codes users
	// send, counted for the number their chat proved by sharing their own contact.
	TelegramService interface {
		HandleUpdate(ctx context.Context, update *externals.TelegramUpdate) error
	}

	telegramService struct {
		telegramClient         *externals.TelegramClient
		telegramChatRepository repositories.TelegramChatRepository
		userService            UserService
		storage                fiber.Storage
	}
)

func NewTelegramService(
	telegramClient *externals.TelegramClient,
	telegramChatRepository repositories.TelegramChatRepository,
	userService UserService,
	storage fiber.Storage,
) TelegramService {
	return &telegramService{
		telegramClient:         telegramClient,
		telegramChatRepository: telegramChatRepository,
		userService:            userService,
		storage:                storage,
	}
}

// HandleUpdate: a code from a chat that proved a number counts for that number at once; from another chat it waits
// (the code's age) while the bot asks for the user's own contact, which proves the number and then counts it. A
// contact that isn't the sender's own proves nothing. Messages' contents aren't logged: they're the customer's.
func (q *telegramService) HandleUpdate(ctx context.Context, update *externals.TelegramUpdate) error {
	ctxt := "TelegramService-HandleUpdate"
	message := update.Message
	if message == nil || message.From == nil || message.Chat.ID != message.From.ID {
		// not a private chat with a user
		return nil
	}
	chatID := message.Chat.ID
	helper.Log(ctx, slog.LevelInfo, helper.Sprintf("telegram: update %d from chat %d", update.UpdateID, chatID), ctxt, "")
	if message.Contact != nil {
		return q.handleContact(ctx, chatID, message.From.ID, message.Contact)
	}
	codes := telegramCodePattern.FindAllStringSubmatch(message.Text, -1)
	if len(codes) != 1 {
		q.reply(ctx, chatID, models.TelegramReplyHello)
		return nil
	}
	code := codes[0][1]
	mobilePhone, err := q.telegramChatRepository.FindMobilePhone(ctx, chatID)
	if errors.Is(err, repositories.ErrTelegramChatNotFound) {
		if err = q.storage.SetWithContext(ctx, q.pendingKey(chatID), []byte(code), helper.GetWhatsappCodeAge()); err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrSet")
			return err
		}
		if err = q.telegramClient.AskContact(ctx, chatID, models.TelegramReplyShareContact, models.TelegramShareContactButton); err != nil {
			helper.Log(ctx, slog.LevelWarn, err.Error(), ctxt, "ErrAskContact")
		}
		return nil
	}
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindMobilePhone")
		return err
	}
	return q.confirm(ctx, chatID, mobilePhone, code)
}

func (q *telegramService) handleContact(ctx context.Context, chatID, fromID int64, contact *externals.TelegramContact) error {
	ctxt := "TelegramService-handleContact"
	mobilePhone := models.NormalizeTelegramContactPhone(contact.PhoneNumber)
	if contact.UserID != fromID || mobilePhone == "" {
		if err := q.telegramClient.AskContact(ctx, chatID, models.TelegramReplyShareOwnNumber, models.TelegramShareContactButton); err != nil {
			helper.Log(ctx, slog.LevelWarn, err.Error(), ctxt, "ErrAskContact")
		}
		return nil
	}
	if err := q.telegramChatRepository.SaveTelegramChat(ctx, chatID, mobilePhone, models.NanoTime{Time: time.Now()}); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrSaveTelegramChat")
		return err
	}
	code, err := q.storage.GetWithContext(ctx, q.pendingKey(chatID))
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrGet")
		return err
	}
	if len(code) == 0 {
		q.reply(ctx, chatID, models.TelegramReplyNumberSaved)
		return nil
	}
	if err = q.storage.DeleteWithContext(ctx, q.pendingKey(chatID)); err != nil {
		helper.Log(ctx, slog.LevelWarn, err.Error(), ctxt, "ErrDelete")
	}
	return q.confirm(ctx, chatID, mobilePhone, string(code))
}

// confirm counts the code for the number (as the WhatsApp webhook does for the sender's number) and tells the user
func (q *telegramService) confirm(ctx context.Context, chatID int64, mobilePhone, code string) error {
	ctxt := "TelegramService-confirm"
	tx, err := repositories.BeginTx(ctx)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrBeginTx")
		return err
	}
	defer func(ctx context.Context) {
		if err := tx.Rollback(ctx); err != nil && !errors.Is(err, pgx.ErrTxClosed) {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrRollback")
		}
	}(ctx)
	confirmed, err := q.userService.ConfirmOtp(ctx, tx, mobilePhone, code, time.Now().In(time.Local))
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrConfirmOtp")
		return err
	}
	if err = tx.Commit(ctx); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCommit")
		return err
	}
	q.userService.PublishCodeConfirmed(ctx, confirmed)
	if len(confirmed) > 0 {
		q.reply(ctx, chatID, models.TelegramReplyCodeAccepted)
	} else {
		q.reply(ctx, chatID, models.TelegramReplyCodeUnknown)
	}
	return nil
}

// reply answers the chat; a failed reply is only logged, the code counts anyway
func (q *telegramService) reply(ctx context.Context, chatID int64, text string) {
	if _, err := q.telegramClient.SendText(ctx, chatID, text); err != nil {
		helper.Log(ctx, slog.LevelWarn, err.Error(), "TelegramService-reply", "ErrSendText")
	}
}

func (q *telegramService) pendingKey(chatID int64) string {
	return telegramPendingCodePrefix + strconv.FormatInt(chatID, 10)
}
