package services

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"strings"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/roysitumorang/laukpauk/helper"
	"github.com/roysitumorang/laukpauk/models"
	"github.com/roysitumorang/laukpauk/repositories"
)

// How long a deleted account's records are kept (counted from the deletion): financial records (orders, wallet,
// points, payouts: PP 80/2019 art. 25 and UU KUP art. 28(11), at least 10 years) and the rest (notifications,
// WhatsApp messages: PP 80/2019, at least 5 years).
const (
	FinancialRecordRetentionYears = 10
	OtherRecordRetentionYears     = 5
)

// AccountDeletionReason is the deletion_reason of a deleted account and of its kept delivery addresses.
const AccountDeletionReason = "account deleted"

type (
	// AccountDeletionService deletes buyer accounts at their owner's request (Google Play's account deletion).
	AccountDeletionService interface {
		// DeleteBuyer deletes a buyer account, refused (models.ErrAccountDeletion*) while an order is open, a payout
		// pending or the wallet not empty. The account is anonymized rather than removed, because its orders, wallet
		// and points history and payouts are records; its sessions (and with them its devices' notification
		// targets), saved addresses no order was sent to, and photos go. The mobile phone is kept only as a hash,
		// blocking it for the setting's deleted_mobile_phone_block_in_days.
		DeleteBuyer(ctx context.Context, userID uuid.UUID) error
		// CleanUpDeletedAccounts ends what deleted accounts keep, once it may go (daily, and the CLI's
		// "account cleanup"): the number's hash after the setting's deleted_mobile_phone_block_in_days; the
		// notifications and WhatsApp messages after OtherRecordRetentionYears (PP 80/2019: at least 5 years for
		// e-commerce data not about money); what identifies the buyer on their orders (recipient, note, delivery
		// address and point, complaint, cancellation reason), and their kept addresses, after
		// FinancialRecordRetentionYears (PP 80/2019 and UU KUP: at least 10 years for financial records). Amounts,
		// items and dates stay.
		CleanUpDeletedAccounts(ctx context.Context) (*AccountCleanup, error)
		// MobilePhoneBlocked answers whether a (normalized, E.164) mobile phone belongs to an account deleted within
		// the setting's deleted_mobile_phone_block_in_days.
		MobilePhoneBlocked(ctx context.Context, mobilePhone string) (bool, error)
	}

	// AccountCleanup counts what a cleanup changed.
	AccountCleanup struct {
		MobilePhoneHashes int64
		Notifications     int64
		Messages          int64
		Transactions      int64
	}

	accountDeletionService struct {
		userRepository            repositories.UserRepository
		transactionRepository     repositories.TransactionRepository
		payoutRepository          repositories.PayoutRepository
		deliveryAddressRepository repositories.DeliveryAddressRepository
		jsonWebTokenRepository    repositories.JsonWebTokenRepository
		photoRepository           repositories.PhotoRepository
		settingRepository         repositories.SettingRepository
		notificationRepository    repositories.NotificationRepository
		messageRepository         repositories.MessageRepository
		productHistoryRepository  repositories.ProductHistoryRepository
		searchHistoryRepository   repositories.SearchHistoryRepository
		telegramChatRepository    repositories.TelegramChatRepository
	}
)

func NewAccountDeletionService(
	userRepository repositories.UserRepository,
	transactionRepository repositories.TransactionRepository,
	payoutRepository repositories.PayoutRepository,
	deliveryAddressRepository repositories.DeliveryAddressRepository,
	jsonWebTokenRepository repositories.JsonWebTokenRepository,
	photoRepository repositories.PhotoRepository,
	settingRepository repositories.SettingRepository,
	notificationRepository repositories.NotificationRepository,
	messageRepository repositories.MessageRepository,
	productHistoryRepository repositories.ProductHistoryRepository,
	searchHistoryRepository repositories.SearchHistoryRepository,
	telegramChatRepository repositories.TelegramChatRepository,
) AccountDeletionService {
	return &accountDeletionService{
		userRepository:            userRepository,
		transactionRepository:     transactionRepository,
		payoutRepository:          payoutRepository,
		deliveryAddressRepository: deliveryAddressRepository,
		jsonWebTokenRepository:    jsonWebTokenRepository,
		photoRepository:           photoRepository,
		settingRepository:         settingRepository,
		notificationRepository:    notificationRepository,
		messageRepository:         messageRepository,
		productHistoryRepository:  productHistoryRepository,
		searchHistoryRepository:   searchHistoryRepository,
		telegramChatRepository:    telegramChatRepository,
	}
}

// mobilePhoneHash is the number's HMAC-SHA256 with the server secret: it can be matched, not read back.
func mobilePhoneHash(mobilePhone string) string {
	return helper.ComputeHMAC("deleted_mobile_phone:" + strings.TrimSpace(mobilePhone))
}

func (q *accountDeletionService) MobilePhoneBlocked(ctx context.Context, mobilePhone string) (bool, error) {
	ctxt := "AccountDeletionService-MobilePhoneBlocked"
	setting, err := q.settingRepository.FindSetting(ctx)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindSetting")
		return false, err
	}
	// without a period, only the numbers of banned accounts stay blocked
	since := time.Now().Add(time.Hour)
	if setting.DeletedMobilePhoneBlockInDays > 0 {
		since = time.Now().AddDate(0, 0, -int(setting.DeletedMobilePhoneBlockInDays))
	}
	blocked, err := q.userRepository.DeletedMobilePhoneExists(ctx, mobilePhoneHash(mobilePhone), models.NanoTime{Time: since})
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrDeletedMobilePhoneExists")
	}
	return blocked, err
}

func (q *accountDeletionService) DeleteBuyer(ctx context.Context, userID uuid.UUID) (err error) {
	ctxt := "AccountDeletionService-DeleteBuyer"
	setting, err := q.settingRepository.FindSetting(ctx)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindSetting")
		return err
	}
	tx, err := repositories.BeginTx(ctx)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrBeginTx")
		return err
	}
	defer func(ctx context.Context) {
		if errRollback := tx.Rollback(ctx); errRollback != nil && !errors.Is(errRollback, pgx.ErrTxClosed) {
			helper.Log(ctx, slog.LevelError, errRollback.Error(), ctxt, "ErrRollback")
		}
	}(ctx)
	// locked first: checkout, payouts and refunds change the wallet under the same lock
	user, err := q.userRepository.LockUser(ctx, tx, userID)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrLockUser")
		return err
	}
	if user.Role != models.RoleBuyer || user.Status == models.UserStatusDeleted {
		return models.ErrUserNotFound
	}
	if user.Wallet != nil && *user.Wallet > 0 {
		if user.Status == models.UserStatusDeactivated {
			return models.ErrAccountDeletionWalletNotEmptyDeactivated
		}
		return models.ErrAccountDeletionWalletNotEmpty
	}
	if _, err = q.transactionRepository.FindTransaction(
		ctx,
		models.NewTransactionFilter().
			WithUserIDs(userID).
			WithExcludedTransactionStatuses(models.TransactionStatusCompleted, models.TransactionStatusCancelled),
	); err == nil {
		return models.ErrAccountDeletionOpenTransactions
	} else if !errors.Is(err, models.ErrTransactionNotFound) {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindTransaction")
		return err
	}
	if _, err = q.payoutRepository.FindPayout(
		ctx,
		models.NewPayoutFilter().
			WithUserIDs(userID).
			WithPayoutStatuses(models.PayoutStatusPending),
	); err == nil {
		return models.ErrAccountDeletionPendingPayout
	} else if !errors.Is(err, models.ErrPayoutNotFound) {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindPayout")
		return err
	}
	now := models.NanoTime{Time: time.Now()}
	keptAddressIDs, err := q.transactionRepository.FindDeliveryAddressIDs(ctx, tx, userID)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindDeliveryAddressIDs")
		return err
	}
	if err = q.deliveryAddressRepository.DeleteUserDeliveryAddresses(ctx, tx, userID, keptAddressIDs, AccountDeletionReason, now); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrDeleteUserDeliveryAddresses")
		return err
	}
	// what the buyer viewed, bought and searched for (the orders themselves are kept, anonymized later)
	if _, err = q.productHistoryRepository.DeleteUserProductViews(ctx, tx, userID); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrDeleteUserProductViews")
		return err
	}
	if _, err = q.productHistoryRepository.DeleteUserProductPurchases(ctx, tx, userID); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrDeleteUserProductPurchases")
		return err
	}
	if _, err = q.searchHistoryRepository.DeleteUserSearchHistories(ctx, tx, userID); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrDeleteUserSearchHistories")
		return err
	}
	// the sessions, and with them (ON DELETE CASCADE) the devices' notification targets
	if _, err = q.jsonWebTokenRepository.DeleteJsonWebToken(ctx, tx, models.NewJsonWebTokenFilter().WithUserIDs(userID)); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrDeleteJsonWebToken")
		return err
	}
	photos, _, _, err := q.photoRepository.FindPhotos(
		ctx,
		models.NewPhotoFilter().
			WithRecordStatuses(models.RecordStatusActive).
			WithTableNames("users").
			WithTableIDs(userID),
	)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindPhotos")
		return err
	}
	var removedFiles []string
	for _, photo := range photos {
		if photo.Filename == setting.BuyerDefaultPhoto {
			continue
		}
		photo.RecordStatus = models.RecordStatusDeleted
		photo.UpdatedBy = userID
		photo.UpdatedAt = now
		photo.DeletedBy = &userID
		photo.DeletedAt = &now
		photo.DeletionReason = new(AccountDeletionReason)
		if _, err = q.photoRepository.UpdatePhoto(ctx, tx, photo); err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrUpdatePhoto")
			return err
		}
		removedFiles = append(removedFiles, photo.Filename)
	}
	// a buyer the seller deactivated (banned) may delete the account, but its number never signs up again
	blockedPermanently := user.Status == models.UserStatusDeactivated
	// the Telegram chats that proved the number go with it
	if _, err = q.telegramChatRepository.DeleteTelegramChats(ctx, tx, user.MobilePhone); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrDeleteTelegramChats")
		return err
	}
	if err = q.userRepository.AnonymizeUser(ctx, tx, userID, mobilePhoneHash(user.MobilePhone), setting.BuyerDefaultPhoto, blockedPermanently, now); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrAnonymizeUser")
		return err
	}
	if err = tx.Commit(ctx); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCommit")
		return err
	}
	// the photo files go once the deletion is saved; a file that can't be removed is only logged
	for _, filename := range removedFiles {
		if errRemove := os.Remove(helper.PhotoLocation(filename)); errRemove != nil && !os.IsNotExist(errRemove) {
			helper.Log(ctx, slog.LevelError, errRemove.Error(), ctxt, "ErrRemove")
		}
	}
	return nil
}

func (q *accountDeletionService) CleanUpDeletedAccounts(ctx context.Context) (*AccountCleanup, error) {
	ctxt := "AccountDeletionService-CleanUpDeletedAccounts"
	setting, err := q.settingRepository.FindSetting(ctx)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindSetting")
		return nil, err
	}
	now := time.Now()
	var response AccountCleanup
	if response.MobilePhoneHashes, err = q.userRepository.ClearDeletedMobilePhoneHashes(
		ctx,
		models.NanoTime{Time: now.AddDate(0, 0, -int(max(setting.DeletedMobilePhoneBlockInDays, 0)))},
	); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrClearDeletedMobilePhoneHashes")
		return nil, err
	}
	userIDs, err := q.userRepository.FindDeletedUserIDs(ctx, models.NanoTime{Time: now.AddDate(-OtherRecordRetentionYears, 0, 0)})
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindDeletedUserIDs")
		return nil, err
	}
	if response.Notifications, err = q.notificationRepository.DeleteUserNotifications(ctx, userIDs...); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrDeleteUserNotifications")
		return nil, err
	}
	if response.Messages, err = q.messageRepository.DeleteUserMessages(ctx, userIDs...); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrDeleteUserMessages")
		return nil, err
	}
	if userIDs, err = q.userRepository.FindDeletedUserIDs(ctx, models.NanoTime{Time: now.AddDate(-FinancialRecordRetentionYears, 0, 0)}); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindDeletedUserIDs")
		return nil, err
	}
	for _, userID := range userIDs {
		n, err := q.anonymizeOrders(ctx, userID)
		if err != nil {
			return nil, err
		}
		response.Transactions += n
	}
	return &response, nil
}

// anonymizeOrders clears a deleted buyer's orders of what identifies them, all pointing to one address, which is
// cleared too; their other addresses go (the unique user + destination leaves room for one cleared address only).
func (q *accountDeletionService) anonymizeOrders(ctx context.Context, userID uuid.UUID) (int64, error) {
	ctxt := "AccountDeletionService-anonymizeOrders"
	tx, err := repositories.BeginTx(ctx)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrBeginTx")
		return 0, err
	}
	defer func(ctx context.Context) {
		if errRollback := tx.Rollback(ctx); errRollback != nil && !errors.Is(errRollback, pgx.ErrTxClosed) {
			helper.Log(ctx, slog.LevelError, errRollback.Error(), ctxt, "ErrRollback")
		}
	}(ctx)
	addressIDs, err := q.transactionRepository.FindDeliveryAddressIDs(ctx, tx, userID)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindDeliveryAddressIDs")
		return 0, err
	}
	if len(addressIDs) == 0 {
		return 0, nil
	}
	n, err := q.transactionRepository.AnonymizeUserTransactions(ctx, tx, userID, addressIDs[0])
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrAnonymizeUserTransactions")
		return 0, err
	}
	if err = q.deliveryAddressRepository.AnonymizeUserDeliveryAddresses(ctx, tx, userID, addressIDs[0]); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrAnonymizeUserDeliveryAddresses")
		return 0, err
	}
	if err = tx.Commit(ctx); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCommit")
		return 0, err
	}
	return n, nil
}
