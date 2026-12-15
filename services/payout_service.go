package services

import (
	"context"
	"errors"
	"log/slog"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/roysitumorang/laukpauk/helper"
	"github.com/roysitumorang/laukpauk/models"
	"github.com/roysitumorang/laukpauk/repositories"
)

type PayoutService interface {
	FindPayouts(
		ctx context.Context,
		request *models.PayoutFilter,
	) ([]*models.Payout, *models.Pagination, error)
	FindPayoutsBeforeID(
		ctx context.Context,
		request *models.PayoutFilter,
	) (*models.CursorPage, error)
	FindPayout(
		ctx context.Context,
		request *models.PayoutFilter,
	) (*models.Payout, error)
	RequestPayout(
		ctx context.Context,
		buyer *models.User,
		request *models.PayoutRequest,
	) (*models.Payout, error)
	ApprovePayout(
		ctx context.Context,
		payout *models.Payout,
		sellerID uuid.UUID,
		request *models.PayoutApproval,
	) (*models.Payout, error)
	RejectPayout(
		ctx context.Context,
		payout *models.Payout,
		sellerID uuid.UUID,
		request *models.PayoutRejection,
	) (*models.Payout, error)
}

type payoutService struct {
	payoutRepository  repositories.PayoutRepository
	walletRepository  repositories.WalletRepository
	userRepository    repositories.UserRepository
	settingRepository repositories.SettingRepository
}

func NewPayoutService(
	payoutRepository repositories.PayoutRepository,
	walletRepository repositories.WalletRepository,
	userRepository repositories.UserRepository,
	settingRepository repositories.SettingRepository,
) PayoutService {
	return &payoutService{
		payoutRepository:  payoutRepository,
		walletRepository:  walletRepository,
		userRepository:    userRepository,
		settingRepository: settingRepository,
	}
}

// FindPayouts lists payouts with their buyer's name and mobile phone.
func (q *payoutService) FindPayouts(
	ctx context.Context,
	request *models.PayoutFilter,
) ([]*models.Payout, *models.Pagination, error) {
	ctxt := "PayoutService-FindPayouts"
	payouts, total, pages, err := q.payoutRepository.FindPayouts(ctx, request)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindPayouts")
		return nil, nil, err
	}
	rows, err := q.withBuyerNames(ctx, payouts)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrWithBuyerNames")
		return nil, nil, err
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

// FindPayout finds the latest matching payout, with its buyer's name and mobile phone.

// FindPayoutsBeforeID returns a page of payouts, newest first, whose links.next continues after its last row (before_id).
func (q *payoutService) FindPayoutsBeforeID(
	ctx context.Context,
	request *models.PayoutFilter,
) (*models.CursorPage, error) {
	ctxt := "PayoutService-FindPayoutsBeforeID"
	payouts, nextBeforeID, err := q.payoutRepository.FindPayoutsBeforeID(ctx, request)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindPayoutsBeforeID")
		return nil, err
	}
	rows, err := q.withBuyerNames(ctx, payouts)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrWithBuyerNames")
		return nil, err
	}
	page, err := models.NewCursorPage(request.Limit, nextBeforeID, request.PaginationURL, request.UrlValues, len(rows))
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrNewCursorPage")
		return nil, err
	}
	for i := range rows {
		page.Rows[i] = rows[i]
	}
	return page, nil
}

// withBuyerNames adds each payout's buyer name and mobile phone.
func (q *payoutService) withBuyerNames(ctx context.Context, payouts []*models.Payout) ([]*models.Payout, error) {
	ctxt := "PayoutService-withBuyerNames"
	var userIDs []uuid.UUID
	mapUserIDs := map[uuid.UUID]struct{}{}
	for _, payout := range payouts {
		if _, ok := mapUserIDs[payout.UserID]; !ok {
			userIDs = append(userIDs, payout.UserID)
			mapUserIDs[payout.UserID] = struct{}{}
		}
	}
	if len(userIDs) > 0 {
		buyers, _, _, err := q.userRepository.FindUsers(ctx, models.NewUserFilter().WithUserIDs(userIDs...))
		if err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindUsers")
			return nil, err
		}
		mapBuyers := make(map[uuid.UUID]*models.User, len(buyers))
		for _, buyer := range buyers {
			mapBuyers[buyer.ID] = buyer
		}
		for _, payout := range payouts {
			if buyer, ok := mapBuyers[payout.UserID]; ok {
				payout.BuyerName = buyer.Name
				payout.BuyerMobilePhone = buyer.MobilePhone
			}
		}
	}
	return payouts, nil
}

func (q *payoutService) FindPayout(
	ctx context.Context,
	request *models.PayoutFilter,
) (*models.Payout, error) {
	ctxt := "PayoutService-FindPayout"
	payout, err := q.payoutRepository.FindPayout(ctx, request)
	if err != nil {
		if !errors.Is(err, models.ErrPayoutNotFound) {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindPayout")
		}
		return nil, err
	}
	buyer, err := q.userRepository.FindUser(ctx, models.NewUserFilter().WithUserIDs(payout.UserID))
	if err != nil && !errors.Is(err, models.ErrUserNotFound) {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindUser")
		return nil, err
	}
	if buyer != nil {
		payout.BuyerName = buyer.Name
		payout.BuyerMobilePhone = buyer.MobilePhone
	}
	return payout, nil
}

// RequestPayout takes the amount from the buyer's wallet now and records it (wallet type payout), so the same money
// can't be asked for twice while the seller reviews it. The amount must be at least the setting's
// minimum_payout_amount and at most the wallet; a buyer has one pending payout at a time.
func (q *payoutService) RequestPayout(
	ctx context.Context,
	buyer *models.User,
	request *models.PayoutRequest,
) (*models.Payout, error) {
	ctxt := "PayoutService-RequestPayout"
	setting, err := q.settingRepository.FindSetting(ctx)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindSetting")
		return nil, err
	}
	if request.Amount < setting.MinimumPayoutAmount {
		return nil, errors.New(helper.Sprintf("amount: is less than the minimum of %d", setting.MinimumPayoutAmount))
	}
	tx, err := repositories.BeginTx(ctx)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrBeginTx")
		return nil, err
	}
	defer func(ctx context.Context) {
		if err = tx.Rollback(ctx); errors.Is(err, pgx.ErrTxClosed) {
			err = nil
		}
		if err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrRollback")
		}
	}(ctx)
	now := time.Now()
	var note *string
	if request.Note != "" {
		note = &request.Note
	}
	response, err := q.payoutRepository.CreatePayout(ctx, tx, &models.Payout{
		UserID:            buyer.ID,
		Status:            models.PayoutStatusPending,
		Amount:            request.Amount,
		BankName:          request.BankName,
		BankAccountNumber: request.BankAccountNumber,
		BankAccountHolder: request.BankAccountHolder,
		Note:              note,
		CreatedAt:         models.NanoTime{Time: now},
		UpdatedAt:         models.NanoTime{Time: now},
	})
	if err != nil {
		if !errors.Is(err, models.ErrPayoutPending) {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCreatePayout")
		}
		return nil, err
	}
	balances, err := q.userRepository.AddUserBalances(ctx, tx, buyer.ID, 0, -request.Amount, now)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrAddUserBalances")
		return nil, err
	}
	if balances.Wallet == nil || *balances.Wallet < 0 {
		return nil, models.ErrPayoutExceedsWallet
	}
	if _, err = q.walletRepository.CreateWallet(ctx, tx, &models.Wallet{
		UserID:             buyer.ID,
		WalletTransferType: models.WalletTransferTypePayout,
		PayoutID:           &response.ID,
		Amount:             -request.Amount,
		Description:        helper.Sprintf("Penarikan ke %s %s a.n. %s", request.BankName, request.BankAccountNumber, request.BankAccountHolder),
		CreatedAt:          models.NanoTime{Time: now},
	}); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCreateWallet")
		return nil, err
	}
	if err = tx.Commit(ctx); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCommit")
		return nil, err
	}
	response.BuyerName = buyer.Name
	response.BuyerMobilePhone = buyer.MobilePhone
	return response, nil
}

// ApprovePayout: the seller transferred a pending payout; its wallet row stays (the money left the wallet when it
// was asked for).
func (q *payoutService) ApprovePayout(
	ctx context.Context,
	payout *models.Payout,
	sellerID uuid.UUID,
	request *models.PayoutApproval,
) (*models.Payout, error) {
	ctxt := "PayoutService-ApprovePayout"
	tx, err := repositories.BeginTx(ctx)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrBeginTx")
		return nil, err
	}
	defer func(ctx context.Context) {
		if err = tx.Rollback(ctx); errors.Is(err, pgx.ErrTxClosed) {
			err = nil
		}
		if err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrRollback")
		}
	}(ctx)
	now := time.Now()
	payout.Status = models.PayoutStatusApproved
	payout.ReviewedBy = &sellerID
	payout.ReviewedAt = &models.NanoTime{Time: now}
	payout.TransferReference = &request.TransferReference
	payout.UpdatedAt = models.NanoTime{Time: now}
	response, err := q.payoutRepository.UpdatePayout(ctx, tx, payout)
	if err != nil {
		if !errors.Is(err, models.ErrPayoutNotFound) {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrUpdatePayout")
		}
		return nil, err
	}
	if err = tx.Commit(ctx); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCommit")
		return nil, err
	}
	response.BuyerName, response.BuyerMobilePhone = payout.BuyerName, payout.BuyerMobilePhone
	return response, nil
}

// RejectPayout: the seller rejects a pending payout; the amount goes back to the buyer's wallet (wallet type
// payout_rejected).
func (q *payoutService) RejectPayout(
	ctx context.Context,
	payout *models.Payout,
	sellerID uuid.UUID,
	request *models.PayoutRejection,
) (*models.Payout, error) {
	ctxt := "PayoutService-RejectPayout"
	tx, err := repositories.BeginTx(ctx)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrBeginTx")
		return nil, err
	}
	defer func(ctx context.Context) {
		if err = tx.Rollback(ctx); errors.Is(err, pgx.ErrTxClosed) {
			err = nil
		}
		if err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrRollback")
		}
	}(ctx)
	now := time.Now()
	payout.Status = models.PayoutStatusRejected
	payout.ReviewedBy = &sellerID
	payout.ReviewedAt = &models.NanoTime{Time: now}
	payout.RejectionReason = &request.RejectionReason
	payout.UpdatedAt = models.NanoTime{Time: now}
	response, err := q.payoutRepository.UpdatePayout(ctx, tx, payout)
	if err != nil {
		if !errors.Is(err, models.ErrPayoutNotFound) {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrUpdatePayout")
		}
		return nil, err
	}
	if _, err = q.userRepository.AddUserBalances(ctx, tx, response.UserID, 0, response.Amount, now); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrAddUserBalances")
		return nil, err
	}
	if _, err = q.walletRepository.CreateWallet(ctx, tx, &models.Wallet{
		UserID:             response.UserID,
		WalletTransferType: models.WalletTransferTypePayoutRejected,
		PayoutID:           &response.ID,
		Amount:             response.Amount,
		Description:        helper.Sprintf("Penarikan ditolak: %s", request.RejectionReason),
		CreatedAt:          models.NanoTime{Time: now},
	}); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCreateWallet")
		return nil, err
	}
	if err = tx.Commit(ctx); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCommit")
		return nil, err
	}
	response.BuyerName, response.BuyerMobilePhone = payout.BuyerName, payout.BuyerMobilePhone
	return response, nil
}
