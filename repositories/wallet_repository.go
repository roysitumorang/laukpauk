package repositories

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"uuid"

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
	FindWalletsBeforeID(
		ctx context.Context,
		request *models.WalletFilter,
	) ([]*models.Wallet, *uuid.UUID, error)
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
		return nil, 0, 0, helper.Unexpected(err)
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
			return nil, 0, 0, helper.Unexpected(err)
		}
		perPageDecimal, err := decimal.New(request.Limit, 0)
		if err != nil {
			helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrNew")
			return nil, 0, 0, helper.Unexpected(err)
		}
		pagesDecimal, err := totalDecimal.Quo(perPageDecimal)
		if err != nil {
			helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrQuo")
			return nil, 0, 0, helper.Unexpected(err)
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
		return nil, 0, 0, helper.Unexpected(err)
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
			return nil, 0, 0, helper.Unexpected(err)
		}
		offset++
		wallet.RowNo = offset
		response = append(response, &wallet)
	}
	if err = rows.Err(); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrErr")
		return nil, 0, 0, helper.Unexpected(err)
	}
	return response, total, pages, nil
}

// FindWalletsBeforeID returns a page of wallets, newest first, older than request.BeforeID when set, and the id to pass as
// BeforeID for the next page (nil on the last page). ids are uuidv7, so they are in creation order; one row more than
// the page is read only to tell whether a next page exists.
func (q *walletRepository) FindWalletsBeforeID(
	ctx context.Context,
	request *models.WalletFilter,
) ([]*models.Wallet, *uuid.UUID, error) {
	ctxt := "WalletRepository-FindWalletsBeforeID"
	sb := pools.BuilderPool.Get()
	defer func() {
		sb.Reset()
		pools.BuilderPool.Put(sb)
	}()
	sb.Reset()
	condition, params := q.buildCondition(request, sb)
	params = append(params, request.Limit+1)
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
		%s
		ORDER BY id DESC
		LIMIT $%d`,
		condition,
		len(params),
	)
	rows, err := q.dbRead.Query(ctx, sb.String(), params...)
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrQuery")
		return nil, nil, helper.Unexpected(err)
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
			return nil, nil, helper.Unexpected(err)
		}
		response = append(response, &wallet)
	}
	if err = rows.Err(); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrErr")
		return nil, nil, helper.Unexpected(err)
	}
	if int64(len(response)) <= request.Limit {
		return response, nil, nil
	}
	response = response[:request.Limit]
	nextBeforeID := response[request.Limit-1].ID
	return response, &nextBeforeID, nil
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
		return nil, helper.Unexpected(err)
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
		return 0, 0, helper.Unexpected(err)
	}
	return sum, count, nil
}

func (q *walletRepository) buildCondition(request *models.WalletFilter, sb *strings.Builder) (condition string, params []any) {
	var conds []string
	if request.BeforeID != nil {
		params = append(params, *request.BeforeID)
		sb.Reset()
		_, _ = fmt.Fprintf(sb, "id < $%d", len(params))
		conds = append(conds, sb.String())
	}
	if len(request.WalletIDs) > 0 {
		sb.Reset()
		params = append(params, request.WalletIDs)
		_, _ = fmt.Fprintf(sb, "id = ANY($%d)", len(params))
		conds = append(conds, sb.String())
	}
	if len(request.UserIDs) > 0 {
		sb.Reset()
		params = append(params, request.UserIDs)
		_, _ = fmt.Fprintf(sb, "user_id = ANY($%d)", len(params))
		conds = append(conds, sb.String())
	}
	if len(request.TransactionIDs) > 0 {
		sb.Reset()
		params = append(params, request.TransactionIDs)
		_, _ = fmt.Fprintf(sb, "transaction_id = ANY($%d)", len(params))
		conds = append(conds, sb.String())
	}
	if len(request.WalletTransferTypes) > 0 {
		sb.Reset()
		params = append(params, request.WalletTransferTypes)
		_, _ = fmt.Fprintf(sb, "wallet_transfer_type = ANY($%d)", len(params))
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
