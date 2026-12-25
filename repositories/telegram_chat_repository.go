package repositories

import (
	"context"
	"errors"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/roysitumorang/laukpauk/helper"
	"github.com/roysitumorang/laukpauk/models"
)

// ErrTelegramChatNotFound: no chat proved that number, or the chat proved none
var ErrTelegramChatNotFound = errors.New("telegram chat not found")

// TelegramChatRepository keeps telegram_chats: the chats with the store's bot and the mobile phone each proved
type TelegramChatRepository interface {
	// FindMobilePhone answers the mobile phone the chat proved, or ErrTelegramChatNotFound
	FindMobilePhone(ctx context.Context, chatID int64) (string, error)
	// FindChatID answers the chat that last proved the mobile phone, or ErrTelegramChatNotFound
	FindChatID(ctx context.Context, mobilePhone string) (int64, error)
	// SaveTelegramChat records that the chat proved the mobile phone (a chat proves one number: the last it shared)
	SaveTelegramChat(ctx context.Context, chatID int64, mobilePhone string, now models.NanoTime) error
	// DeleteTelegramChats deletes the chats of the mobile phone (its account was deleted)
	DeleteTelegramChats(ctx context.Context, tx pgx.Tx, mobilePhone string) (int64, error)
}

type telegramChatRepository struct {
	dbRead,
	dbWrite *pgxpool.Pool
}

func NewTelegramChatRepository(
	dbRead,
	dbWrite *pgxpool.Pool,
) TelegramChatRepository {
	return &telegramChatRepository{
		dbRead:  dbRead,
		dbWrite: dbWrite,
	}
}

func (q *telegramChatRepository) FindMobilePhone(ctx context.Context, chatID int64) (string, error) {
	ctxt := "TelegramChatRepository-FindMobilePhone"
	rows, err := q.dbWrite.Query(ctx, "SELECT mobile_phone FROM telegram_chats WHERE chat_id = $1", chatID)
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrQuery")
		return "", helper.Unexpected(err)
	}
	mobilePhone, err := pgx.CollectOneRow(rows, pgx.RowTo[string])
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrTelegramChatNotFound
	}
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrCollectOneRow")
		return "", helper.Unexpected(err)
	}
	return mobilePhone, nil
}

func (q *telegramChatRepository) FindChatID(ctx context.Context, mobilePhone string) (int64, error) {
	ctxt := "TelegramChatRepository-FindChatID"
	rows, err := q.dbRead.Query(
		ctx,
		"SELECT chat_id FROM telegram_chats WHERE mobile_phone = $1 ORDER BY updated_at DESC LIMIT 1",
		mobilePhone,
	)
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrQuery")
		return 0, helper.Unexpected(err)
	}
	chatID, err := pgx.CollectOneRow(rows, pgx.RowTo[int64])
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, ErrTelegramChatNotFound
	}
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrCollectOneRow")
		return 0, helper.Unexpected(err)
	}
	return chatID, nil
}

func (q *telegramChatRepository) SaveTelegramChat(ctx context.Context, chatID int64, mobilePhone string, now models.NanoTime) error {
	ctxt := "TelegramChatRepository-SaveTelegramChat"
	if _, err := q.dbWrite.Exec(
		ctx,
		`INSERT INTO telegram_chats (chat_id, mobile_phone, created_at, updated_at)
		VALUES ($1, $2, $3, $3)
		ON CONFLICT (chat_id) DO UPDATE SET
			mobile_phone = EXCLUDED.mobile_phone
			, updated_at = EXCLUDED.updated_at`,
		chatID,
		mobilePhone,
		now,
	); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
		return helper.Unexpected(err)
	}
	return nil
}

func (q *telegramChatRepository) DeleteTelegramChats(ctx context.Context, tx pgx.Tx, mobilePhone string) (int64, error) {
	ctxt := "TelegramChatRepository-DeleteTelegramChats"
	result, err := tx.Exec(ctx, "DELETE FROM telegram_chats WHERE mobile_phone = $1", mobilePhone)
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
		return 0, helper.Unexpected(err)
	}
	return result.RowsAffected(), nil
}
