package repositories

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"uuid"

	"github.com/govalues/decimal"
	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/roysitumorang/laukpauk/helper"
	"github.com/roysitumorang/laukpauk/models"
	"github.com/roysitumorang/laukpauk/pools"
)

type PayoutRepository interface {
	FindPayouts(
		ctx context.Context,
		request *models.PayoutFilter,
	) ([]*models.Payout, int64, int64, error)
	FindPayoutsBeforeID(
		ctx context.Context,
		request *models.PayoutFilter,
	) ([]*models.Payout, *uuid.UUID, error)
	FindPayout(
		ctx context.Context,
		request *models.PayoutFilter,
	) (*models.Payout, error)
	CreatePayout(
		ctx context.Context,
		tx pgx.Tx,
		request *models.Payout,
	) (*models.Payout, error)
	UpdatePayout(
		ctx context.Context,
		tx pgx.Tx,
		request *models.Payout,
	) (*models.Payout, error)
}

type payoutRepository struct {
	dbRead,
	dbWrite *pgxpool.Pool
}

func NewPayoutRepository(
	dbRead,
	dbWrite *pgxpool.Pool,
) PayoutRepository {
	return &payoutRepository{
		dbRead:  dbRead,
		dbWrite: dbWrite,
	}
}

func (q *payoutRepository) FindPayouts(
	ctx context.Context,
	request *models.PayoutFilter,
) ([]*models.Payout, int64, int64, error) {
	ctxt := "PayoutRepository-FindPayouts"
	sb := pools.BuilderPool.Get()
	defer func() {
		sb.Reset()
		pools.BuilderPool.Put(sb)
	}()
	sb.Reset()
	condition, params := q.buildCondition(request, sb)
	sb.Reset()
	_, _ = fmt.Fprintf(sb, "SELECT COUNT(1) FROM payouts %s", condition)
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
			, status
			, amount
			, bank_name
			, bank_account_number
			, bank_account_holder
			, note
			, reviewed_by
			, reviewed_at
			, transfer_reference
			, rejection_reason
			, created_at
			, updated_at
		FROM payouts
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
	var response []*models.Payout
	for rows.Next() {
		var payout models.Payout
		if err = rows.Scan(
			&payout.ID,
			&payout.UserID,
			&payout.Status,
			&payout.Amount,
			&payout.BankName,
			&payout.BankAccountNumber,
			&payout.BankAccountHolder,
			&payout.Note,
			&payout.ReviewedBy,
			&payout.ReviewedAt,
			&payout.TransferReference,
			&payout.RejectionReason,
			&payout.CreatedAt,
			&payout.UpdatedAt,
		); err != nil {
			helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
			return nil, 0, 0, helper.Unexpected(err)
		}
		offset++
		payout.RowNo = offset
		response = append(response, &payout)
	}
	if err = rows.Err(); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrErr")
		return nil, 0, 0, helper.Unexpected(err)
	}
	return response, total, pages, nil
}

// FindPayoutsBeforeID returns a page of payouts, newest first, older than request.BeforeID when set, and the id to pass as
// BeforeID for the next page (nil on the last page). ids are uuidv7, so they are in creation order; one row more than
// the page is read only to tell whether a next page exists.
func (q *payoutRepository) FindPayoutsBeforeID(
	ctx context.Context,
	request *models.PayoutFilter,
) ([]*models.Payout, *uuid.UUID, error) {
	ctxt := "PayoutRepository-FindPayoutsBeforeID"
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
			, status
			, amount
			, bank_name
			, bank_account_number
			, bank_account_holder
			, note
			, reviewed_by
			, reviewed_at
			, transfer_reference
			, rejection_reason
			, created_at
			, updated_at
		FROM payouts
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
	var response []*models.Payout
	for rows.Next() {
		var payout models.Payout
		if err = rows.Scan(
			&payout.ID,
			&payout.UserID,
			&payout.Status,
			&payout.Amount,
			&payout.BankName,
			&payout.BankAccountNumber,
			&payout.BankAccountHolder,
			&payout.Note,
			&payout.ReviewedBy,
			&payout.ReviewedAt,
			&payout.TransferReference,
			&payout.RejectionReason,
			&payout.CreatedAt,
			&payout.UpdatedAt,
		); err != nil {
			helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
			return nil, nil, helper.Unexpected(err)
		}
		response = append(response, &payout)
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

func (q *payoutRepository) FindPayout(
	ctx context.Context,
	request *models.PayoutFilter,
) (*models.Payout, error) {
	ctxt := "PayoutRepository-FindPayout"
	sb := pools.BuilderPool.Get()
	defer func() {
		sb.Reset()
		pools.BuilderPool.Put(sb)
	}()
	sb.Reset()
	condition, params := q.buildCondition(request, sb)
	sb.Reset()
	_, _ = fmt.Fprintf(
		sb,
		`SELECT
			id
			, user_id
			, status
			, amount
			, bank_name
			, bank_account_number
			, bank_account_holder
			, note
			, reviewed_by
			, reviewed_at
			, transfer_reference
			, rejection_reason
			, created_at
			, updated_at
		FROM payouts %s
		ORDER BY id DESC
		LIMIT 1`,
		condition,
	)
	var response models.Payout
	err := q.dbRead.QueryRow(ctx, sb.String(), params...).Scan(
		&response.ID,
		&response.UserID,
		&response.Status,
		&response.Amount,
		&response.BankName,
		&response.BankAccountNumber,
		&response.BankAccountHolder,
		&response.Note,
		&response.ReviewedBy,
		&response.ReviewedAt,
		&response.TransferReference,
		&response.RejectionReason,
		&response.CreatedAt,
		&response.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return &response, models.ErrPayoutNotFound
	}
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
		return &response, helper.Unexpected(err)
	}
	return &response, nil
}

// CreatePayout saves a buyer's request; ErrPayoutPending when the buyer already has a pending one.
func (q *payoutRepository) CreatePayout(
	ctx context.Context,
	tx pgx.Tx,
	request *models.Payout,
) (*models.Payout, error) {
	ctxt := "PayoutRepository-CreatePayout"
	var response models.Payout
	err := tx.QueryRow(
		ctx,
		`INSERT INTO payouts (
			user_id
			, status
			, amount
			, bank_name
			, bank_account_number
			, bank_account_holder
			, note
			, created_at
			, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING id
			, user_id
			, status
			, amount
			, bank_name
			, bank_account_number
			, bank_account_holder
			, note
			, reviewed_by
			, reviewed_at
			, transfer_reference
			, rejection_reason
			, created_at
			, updated_at`,
		request.UserID,
		request.Status,
		request.Amount,
		request.BankName,
		request.BankAccountNumber,
		request.BankAccountHolder,
		request.Note,
		request.CreatedAt,
		request.UpdatedAt,
	).Scan(
		&response.ID,
		&response.UserID,
		&response.Status,
		&response.Amount,
		&response.BankName,
		&response.BankAccountNumber,
		&response.BankAccountHolder,
		&response.Note,
		&response.ReviewedBy,
		&response.ReviewedAt,
		&response.TransferReference,
		&response.RejectionReason,
		&response.CreatedAt,
		&response.UpdatedAt,
	)
	if pgxErr, ok := errors.AsType[*pgconn.PgError](err); ok &&
		pgxErr.Code == pgerrcode.UniqueViolation &&
		pgxErr.ConstraintName == "payouts_unique_pending_user_id_idx" {
		return nil, models.ErrPayoutPending
	}
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
		return nil, helper.Unexpected(err)
	}
	return &response, nil
}

// UpdatePayout saves the seller's review of a pending payout (ErrPayoutNotFound otherwise): the status, who and
// when, and the transfer reference or the rejection reason.
func (q *payoutRepository) UpdatePayout(
	ctx context.Context,
	tx pgx.Tx,
	request *models.Payout,
) (*models.Payout, error) {
	ctxt := "PayoutRepository-UpdatePayout"
	var response models.Payout
	err := tx.QueryRow(
		ctx,
		`SELECT
			id
			, user_id
			, status
			, amount
			, bank_name
			, bank_account_number
			, bank_account_holder
			, note
			, reviewed_by
			, reviewed_at
			, transfer_reference
			, rejection_reason
			, created_at
			, updated_at
		FROM payouts
		WHERE id = $1
		FOR NO KEY UPDATE`,
		request.ID,
	).Scan(
		&response.ID,
		&response.UserID,
		&response.Status,
		&response.Amount,
		&response.BankName,
		&response.BankAccountNumber,
		&response.BankAccountHolder,
		&response.Note,
		&response.ReviewedBy,
		&response.ReviewedAt,
		&response.TransferReference,
		&response.RejectionReason,
		&response.CreatedAt,
		&response.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return &response, models.ErrPayoutNotFound
	}
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
		return &response, helper.Unexpected(err)
	}
	// only a pending payout is reviewed, once: a second approval or rejection finds none
	if response.Status != models.PayoutStatusPending {
		return &response, models.ErrPayoutNotFound
	}
	var params []any
	var n int
	sb := pools.BuilderPool.Get()
	defer func() {
		sb.Reset()
		pools.BuilderPool.Put(sb)
	}()
	sb.Reset()
	_, _ = sb.WriteString("UPDATE payouts SET")
	if response.Status != request.Status {
		params = append(params, request.Status)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " status = $%d", n)
	}
	if response.ReviewedBy == nil && request.ReviewedBy != nil {
		params = append(params, request.ReviewedBy)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " reviewed_by = $%d", n)
	}
	if response.ReviewedAt == nil && request.ReviewedAt != nil {
		params = append(params, request.ReviewedAt)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " reviewed_at = $%d", n)
	}
	if response.TransferReference == nil && request.TransferReference != nil {
		params = append(params, request.TransferReference)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " transfer_reference = $%d", n)
	}
	if response.RejectionReason == nil && request.RejectionReason != nil {
		params = append(params, request.RejectionReason)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " rejection_reason = $%d", n)
	}
	if len(params) == 0 {
		return &response, nil
	}
	params = append(params, request.UpdatedAt)
	if n = len(params); n > 1 {
		_, _ = sb.WriteString(",")
	}
	_, _ = fmt.Fprintf(sb, " updated_at = $%d", n)
	params = append(params, request.ID)
	_, _ = fmt.Fprintf(
		sb,
		` WHERE id = $%d
		RETURNING id
			, user_id
			, status
			, amount
			, bank_name
			, bank_account_number
			, bank_account_holder
			, note
			, reviewed_by
			, reviewed_at
			, transfer_reference
			, rejection_reason
			, created_at
			, updated_at`,
		len(params),
	)
	if err = tx.QueryRow(ctx, sb.String(), params...).Scan(
		&response.ID,
		&response.UserID,
		&response.Status,
		&response.Amount,
		&response.BankName,
		&response.BankAccountNumber,
		&response.BankAccountHolder,
		&response.Note,
		&response.ReviewedBy,
		&response.ReviewedAt,
		&response.TransferReference,
		&response.RejectionReason,
		&response.CreatedAt,
		&response.UpdatedAt,
	); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
		return &response, helper.Unexpected(err)
	}
	return &response, nil
}

func (q *payoutRepository) buildCondition(request *models.PayoutFilter, sb *strings.Builder) (condition string, params []any) {
	var conds []string
	if request.BeforeID != nil {
		params = append(params, *request.BeforeID)
		sb.Reset()
		_, _ = fmt.Fprintf(sb, "id < $%d", len(params))
		conds = append(conds, sb.String())
	}
	if len(request.PayoutIDs) > 0 {
		sb.Reset()
		params = append(params, request.PayoutIDs)
		_, _ = fmt.Fprintf(sb, "id = ANY($%d)", len(params))
		conds = append(conds, sb.String())
	}
	if len(request.UserIDs) > 0 {
		sb.Reset()
		params = append(params, request.UserIDs)
		_, _ = fmt.Fprintf(sb, "user_id = ANY($%d)", len(params))
		conds = append(conds, sb.String())
	}
	if len(request.PayoutStatuses) > 0 {
		sb.Reset()
		params = append(params, request.PayoutStatuses)
		_, _ = fmt.Fprintf(sb, "status = ANY($%d)", len(params))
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
