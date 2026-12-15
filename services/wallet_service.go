package services

import (
	"context"
	"log/slog"
	"uuid"

	"github.com/roysitumorang/laukpauk/helper"
	"github.com/roysitumorang/laukpauk/models"
	"github.com/roysitumorang/laukpauk/repositories"
)

type WalletService interface {
	FindWallets(
		ctx context.Context,
		request *models.WalletFilter,
	) ([]*models.Wallet, *models.Pagination, error)
	FindWalletsBeforeID(
		ctx context.Context,
		request *models.WalletFilter,
	) (*models.CursorPage, error)
}

type walletService struct {
	walletRepository      repositories.WalletRepository
	transactionRepository repositories.TransactionRepository
}

func NewWalletService(
	walletRepository repositories.WalletRepository,
	transactionRepository repositories.TransactionRepository,
) WalletService {
	return &walletService{
		walletRepository:      walletRepository,
		transactionRepository: transactionRepository,
	}
}

// FindWallets lists wallet rows with their transaction's reference number.
func (q *walletService) FindWallets(
	ctx context.Context,
	request *models.WalletFilter,
) ([]*models.Wallet, *models.Pagination, error) {
	ctxt := "WalletService-FindWallets"
	wallets, total, pages, err := q.walletRepository.FindWallets(ctx, request)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindWallets")
		return nil, nil, err
	}
	rows, err := q.withTransactionReferenceNumbers(ctx, wallets)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrWithTransactionReferenceNumbers")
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

// FindWalletsBeforeID returns a page of wallets, newest first, whose links.next continues after its last row (before_id).
func (q *walletService) FindWalletsBeforeID(
	ctx context.Context,
	request *models.WalletFilter,
) (*models.CursorPage, error) {
	ctxt := "WalletService-FindWalletsBeforeID"
	wallets, nextBeforeID, err := q.walletRepository.FindWalletsBeforeID(ctx, request)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindWalletsBeforeID")
		return nil, err
	}
	rows, err := q.withTransactionReferenceNumbers(ctx, wallets)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrWithTransactionReferenceNumbers")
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

// withTransactionReferenceNumbers adds each wallet row's transaction reference number.
func (q *walletService) withTransactionReferenceNumbers(ctx context.Context, wallets []*models.Wallet) ([]*models.Wallet, error) {
	ctxt := "WalletService-withTransactionReferenceNumbers"
	var transactionIDs []uuid.UUID
	mapTransactionIDs := map[uuid.UUID]struct{}{}
	for _, wallet := range wallets {
		if wallet.TransactionID != nil {
			if _, ok := mapTransactionIDs[*wallet.TransactionID]; !ok {
				transactionIDs = append(transactionIDs, *wallet.TransactionID)
				mapTransactionIDs[*wallet.TransactionID] = struct{}{}
			}
		}
	}
	if len(transactionIDs) > 0 {
		transactions, _, _, err := q.transactionRepository.FindTransactions(
			ctx,
			models.NewTransactionFilter().
				WithTransactionIDs(transactionIDs...),
		)
		if err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindTransactions")
			return nil, err
		}
		mapReferenceNumbers := make(map[uuid.UUID]string, len(transactions))
		for _, transaction := range transactions {
			mapReferenceNumbers[transaction.ID] = transaction.ReferenceNumber
		}
		for _, wallet := range wallets {
			if wallet.TransactionID != nil {
				if referenceNumber, ok := mapReferenceNumbers[*wallet.TransactionID]; ok {
					wallet.TransactionReferenceNumber = &referenceNumber
				}
			}
		}
	}
	return wallets, nil
}
