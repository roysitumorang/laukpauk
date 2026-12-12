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
		// MobilePhoneBlocked answers whether a (normalized, E.164) mobile phone belongs to an account deleted within
		// the setting's deleted_mobile_phone_block_in_days.
		MobilePhoneBlocked(ctx context.Context, mobilePhone string) (bool, error)
	}

	accountDeletionService struct {
		userRepository               repositories.UserRepository
		transactionRepository        repositories.TransactionRepository
		payoutRepository             repositories.PayoutRepository
		deliveryAddressRepository    repositories.DeliveryAddressRepository
		jsonWebTokenRepository       repositories.JsonWebTokenRepository
		photoRepository              repositories.PhotoRepository
		settingRepository            repositories.SettingRepository
		deletedMobilePhoneRepository repositories.DeletedMobilePhoneRepository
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
	deletedMobilePhoneRepository repositories.DeletedMobilePhoneRepository,
) AccountDeletionService {
	return &accountDeletionService{
		userRepository:               userRepository,
		transactionRepository:        transactionRepository,
		payoutRepository:             payoutRepository,
		deliveryAddressRepository:    deliveryAddressRepository,
		jsonWebTokenRepository:       jsonWebTokenRepository,
		photoRepository:              photoRepository,
		settingRepository:            settingRepository,
		deletedMobilePhoneRepository: deletedMobilePhoneRepository,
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
	if setting.DeletedMobilePhoneBlockInDays <= 0 {
		return false, nil
	}
	since := time.Now().AddDate(0, 0, -int(setting.DeletedMobilePhoneBlockInDays))
	blocked, err := q.deletedMobilePhoneRepository.DeletedMobilePhoneExists(ctx, mobilePhoneHash(mobilePhone), models.NanoTime{Time: since})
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
	if err = q.deletedMobilePhoneRepository.CreateDeletedMobilePhone(ctx, tx, mobilePhoneHash(user.MobilePhone), now); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCreateDeletedMobilePhone")
		return err
	}
	keptAddressIDs, err := q.transactionRepository.FindDeliveryAddressIDs(ctx, tx, userID)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindDeliveryAddressIDs")
		return err
	}
	if err = q.deliveryAddressRepository.DeleteUserDeliveryAddresses(ctx, tx, userID, keptAddressIDs, AccountDeletionReason, now); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrDeleteUserDeliveryAddresses")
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
	if err = q.userRepository.AnonymizeUser(ctx, tx, userID, setting.BuyerDefaultPhoto, now); err != nil {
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
