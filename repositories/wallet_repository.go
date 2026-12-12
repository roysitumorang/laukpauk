package repositories

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"github.com/govalues/decimal"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/roysitumorang/laukpauk/helper"
	"github.com/roysitumorang/laukpauk/models"
	"github.com/roysitumorang/laukpauk/pools"
)

// WalletRepository keeps the history of the buyers' wallets: rows are only ever added, in the same database
// transaction as the change to users.wallet they record.
type WalletRepository interface {
	FindWallets(
		ctx context.Context,
		request *models.WalletFilter,
	) ([]*models.Wallet, int64, int64, error)
	CreateWallet(
		ctx context.Context,
		tx pgx.Tx,
		request *models.Wallet,
	) (*models.Wallet, error)
	// SumWalletAmounts sums the amounts of the matching rows and counts them, inside the database transaction (so
	// rows it wrote count, and a refund isn't given twice).
	SumWalletAmounts(
		ctx context.Context,
		tx pgx.Tx,
		request *models.WalletFilter,
	) (int64, int64, error)
}

type walletRepository struct {
	dbRead,
	dbWrite *pgxpool.Pool
}

func NewWalletRepository(
	dbRead,
	dbWrite *pgxpool.Pool,
) WalletRepository {
	return &walletRepository{
		dbRead:  dbRead,
		dbWrite: dbWrite,
	}
}

func (q *walletRepository) FindWallets(
	ctx context.Context,
	request *models.WalletFilter,
) ([]*models.Wallet, int64, int64, error) {
	ctxt := "WalletRepository-FindWallets"
	sb := pools.BuilderPool.Get()
	defer func() {
		sb.Reset()
		pools.BuilderPool.Put(sb)
	}()
	sb.Reset()
	condition, params := q.buildCondition(request, sb)
	sb.Reset()
	_, _ = fmt.Fprintf(sb, "SELECT COUNT(1) FROM wallets %s", condition)
	query := sb.String()
	var total int64
	err := q.dbRead.QueryRow(ctx, query, params...).Scan(&total)
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
		return nil, 0, 0, err
	}
	if total == 0 {
		return nil, 0, 0, nil
	}
	query = strings.ReplaceAll(
		query,
		"COUNT(1)",
		"id",
	)
	sb.Reset()
	sortBy := request.Sortings
	if len(sortBy) == 0 {
		sortBy = append(sortBy, models.DefaultSortBy)
	}
	_, _ = sb.WriteString("ORDER BY")
	for i, item := range sortBy {
		if i > 0 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " %s %s", item.Field, item.Direction)
	}
	orderBy := sb.String()
	sb.Reset()
	_, _ = fmt.Fprintf(sb, "%s %s", query, orderBy)
	pages := int64(1)
	var offset int64
	if request.Limit > 0 {
		totalDecimal, err := decimal.New(total, 0)
		if err != nil {
			helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrNew")
			return nil, 0, 0, err
		}
		perPageDecimal, err := decimal.New(request.Limit, 0)
		if err != nil {
			helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrNew")
			return nil, 0, 0, err
		}
		pagesDecimal, err := totalDecimal.Quo(perPageDecimal)
		if err != nil {
			helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrQuo")
			return nil, 0, 0, err
		}
		pages, _, _ = pagesDecimal.Ceil(0).Int64(0)
		offset = request.Page * request.Limit
		_, _ = fmt.Fprintf(sb, " LIMIT %d OFFSET %d", request.Limit, offset)
	}
	query = sb.String()
	sb.Reset()
	_, _ = fmt.Fprintf(
		sb,
		`SELECT
			id
			, user_id
			, wallet_transfer_type
			, transaction_id
			, payout_id
			, amount
			, description
			, created_at
		FROM wallets
		JOIN (%s) USING (id) %s`,
		query,
		orderBy,
	)
	rows, err := q.dbRead.Query(ctx, sb.String(), params...)
	if errors.Is(err, pgx.ErrNoRows) {
		err = nil
	}
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrQuery")
		return nil, 0, 0, err
	}
	defer rows.Close()
	var response []*models.Wallet
	for rows.Next() {
		var wallet models.Wallet
		if err = rows.Scan(
			&wallet.ID,
			&wallet.UserID,
			&wallet.WalletTransferType,
			&wallet.TransactionID,
			&wallet.PayoutID,
			&wallet.Amount,
			&wallet.Description,
			&wallet.CreatedAt,
		); err != nil {
			helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
			return nil, 0, 0, err
		}
		offset++
		wallet.RowNo = offset
		response = append(response, &wallet)
	}
	if err = rows.Err(); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrErr")
		return nil, 0, 0, err
	}
	return response, total, pages, nil
}

func (q *walletRepository) CreateWallet(
	ctx context.Context,
	tx pgx.Tx,
	request *models.Wallet,
) (*models.Wallet, error) {
	ctxt := "WalletRepository-CreateWallet"
	var response models.Wallet
	err := tx.QueryRow(
		ctx,
		`INSERT INTO wallets (
			user_id
			, wallet_transfer_type
			, transaction_id
			, payout_id
			, amount
			, description
			, created_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id
			, user_id
			, wallet_transfer_type
			, transaction_id
			, payout_id
			, amount
			, description
			, created_at`,
		request.UserID,
		request.WalletTransferType,
		request.TransactionID,
		request.PayoutID,
		request.Amount,
		request.Description,
		request.CreatedAt,
	).Scan(
		&response.ID,
		&response.UserID,
		&response.WalletTransferType,
		&response.TransactionID,
		&response.PayoutID,
		&response.Amount,
		&response.Description,
		&response.CreatedAt,
	)
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
		return nil, err
	}
	return &response, nil
}

func (q *walletRepository) SumWalletAmounts(
	ctx context.Context,
	tx pgx.Tx,
	request *models.WalletFilter,
) (int64, int64, error) {
	ctxt := "WalletRepository-SumWalletAmounts"
	sb := pools.BuilderPool.Get()
	defer func() {
		sb.Reset()
		pools.BuilderPool.Put(sb)
	}()
	sb.Reset()
	condition, params := q.buildCondition(request, sb)
	sb.Reset()
	_, _ = fmt.Fprintf(sb, "SELECT COALESCE(SUM(amount), 0), COUNT(1) FROM wallets %s", condition)
	var sum, count int64
	if err := tx.QueryRow(ctx, sb.String(), params...).Scan(&sum, &count); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
		return 0, 0, err
	}
	return sum, count, nil
}

func (q *walletRepository) buildCondition(request *models.WalletFilter, sb *strings.Builder) (condition string, params []any) {
	var conds []string
	if len(request.WalletIDs) > 0 {
		sb.Reset()
		_, _ = sb.WriteString("id IN (")
		for i, walletID := range request.WalletIDs {
			params = append(params, walletID)
			if i > 0 {
				_, _ = sb.WriteString(",")
			}
			_, _ = fmt.Fprintf(sb, "$%d", len(params))
		}
		_, _ = sb.WriteString(")")
		conds = append(conds, sb.String())
	}
	if len(request.UserIDs) > 0 {
		sb.Reset()
		_, _ = sb.WriteString("user_id IN (")
		for i, userID := range request.UserIDs {
			params = append(params, userID)
			if i > 0 {
				_, _ = sb.WriteString(",")
			}
			_, _ = fmt.Fprintf(sb, "$%d", len(params))
		}
		_, _ = sb.WriteString(")")
		conds = append(conds, sb.String())
	}
	if len(request.TransactionIDs) > 0 {
		sb.Reset()
		_, _ = sb.WriteString("transaction_id IN (")
		for i, transactionID := range request.TransactionIDs {
			params = append(params, transactionID)
			if i > 0 {
				_, _ = sb.WriteString(",")
			}
			_, _ = fmt.Fprintf(sb, "$%d", len(params))
		}
		_, _ = sb.WriteString(")")
		conds = append(conds, sb.String())
	}
	if len(request.WalletTransferTypes) > 0 {
		sb.Reset()
		_, _ = sb.WriteString("wallet_transfer_type IN (")
		for i, walletTransferType := range request.WalletTransferTypes {
			params = append(params, walletTransferType)
			if i > 0 {
				_, _ = sb.WriteString(",")
			}
			_, _ = fmt.Fprintf(sb, "$%d", len(params))
		}
		_, _ = sb.WriteString(")")
		conds = append(conds, sb.String())
	}
	if len(conds) > 0 {
		sb.Reset()
		_, _ = sb.WriteString("WHERE")
		for i, cond := range conds {
			if i > 0 {
				_, _ = sb.WriteString(" AND")
			}
			_, _ = fmt.Fprintf(sb, " %s", cond)
		}
		condition = sb.String()
	}
	return
}
