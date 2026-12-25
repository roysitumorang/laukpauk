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

// GiftRepository keeps the gifts table
type GiftRepository interface {
	FindGifts(
		ctx context.Context,
		request *models.GiftFilter,
	) ([]*models.Gift, int64, int64, error)
	FindGift(
		ctx context.Context,
		request *models.GiftFilter,
	) (*models.Gift, error)
	// FindCartGift answers the oldest active gift valid at now that shoppingCost reaches (the legacy cart check), or
	// models.ErrGiftNotFound
	FindCartGift(
		ctx context.Context,
		shoppingCost int64,
		now models.NanoTime,
	) (*models.Gift, error)
	CreateGift(
		ctx context.Context,
		tx pgx.Tx,
		request *models.Gift,
	) (*models.Gift, error)
	UpdateGift(
		ctx context.Context,
		tx pgx.Tx,
		request *models.Gift,
	) (*models.Gift, error)
}

type giftRepository struct {
	dbRead,
	dbWrite *pgxpool.Pool
}

func NewGiftRepository(
	dbRead,
	dbWrite *pgxpool.Pool,
) GiftRepository {
	return &giftRepository{
		dbRead:  dbRead,
		dbWrite: dbWrite,
	}
}

const giftColumns = `id
	, record_status
	, name
	, photo
	, description
	, minimum_purchase
	, valid_from
	, valid_until
	, quota
	, created_by
	, created_at
	, updated_by
	, updated_at
	, deleted_by
	, deleted_at`

func (q *giftRepository) FindGifts(
	ctx context.Context,
	request *models.GiftFilter,
) ([]*models.Gift, int64, int64, error) {
	ctxt := "GiftRepository-FindGifts"
	sb := pools.BuilderPool.Get()
	defer func() {
		sb.Reset()
		pools.BuilderPool.Put(sb)
	}()
	condition, params := q.buildCondition(request)
	rows, err := q.dbRead.Query(ctx, "SELECT COUNT(1) FROM gifts "+condition, params...)
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrQuery")
		return nil, 0, 0, helper.Unexpected(err)
	}
	total, err := pgx.CollectOneRow(rows, pgx.RowTo[int64])
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrCollectOneRow")
		return nil, 0, 0, helper.Unexpected(err)
	}
	if total == 0 {
		return nil, 0, 0, nil
	}
	sortings := request.Sortings
	if len(sortings) == 0 {
		sortings = []models.Sorting{models.DefaultSortBy}
	}
	sb.Reset()
	_, _ = sb.WriteString("ORDER BY")
	for i, sorting := range sortings {
		if i > 0 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " %s %s", sorting.Field, sorting.Direction)
	}
	// a stable order across pages when the sortings tie
	_, _ = fmt.Fprintf(sb, ", id %s", models.DefaultSortBy.Direction)
	orderBy := sb.String()
	pages := int64(1)
	var limit string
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
		limit = fmt.Sprintf(" LIMIT %d OFFSET %d", request.Limit, request.Page*request.Limit)
	}
	rows, err = q.dbRead.Query(
		ctx,
		fmt.Sprintf("SELECT %s FROM gifts %s %s%s", giftColumns, condition, orderBy, limit),
		params...,
	)
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrQuery")
		return nil, 0, 0, helper.Unexpected(err)
	}
	response, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[models.Gift])
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrCollectRows")
		return nil, 0, 0, helper.Unexpected(err)
	}
	return response, total, pages, nil
}

func (q *giftRepository) FindGift(
	ctx context.Context,
	request *models.GiftFilter,
) (*models.Gift, error) {
	ctxt := "GiftRepository-FindGift"
	condition, params := q.buildCondition(request)
	var response models.Gift
	rows, err := q.dbRead.Query(ctx, fmt.Sprintf("SELECT %s FROM gifts %s LIMIT 1", giftColumns, condition), params...)
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrQuery")
		return &response, helper.Unexpected(err)
	}
	response, err = pgx.CollectOneRow(rows, pgx.RowToStructByName[models.Gift])
	if errors.Is(err, pgx.ErrNoRows) {
		return &response, models.ErrGiftNotFound
	}
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrCollectOneRow")
		return &response, helper.Unexpected(err)
	}
	return &response, nil
}

func (q *giftRepository) FindCartGift(
	ctx context.Context,
	shoppingCost int64,
	now models.NanoTime,
) (*models.Gift, error) {
	ctxt := "GiftRepository-FindCartGift"
	var response models.Gift
	rows, err := q.dbRead.Query(
		ctx,
		fmt.Sprintf(
			`SELECT %s
			FROM gifts
			WHERE record_status = $1
				AND valid_from <= $2
				AND valid_until >= $2
				AND minimum_purchase <= $3
			ORDER BY created_at, id
			LIMIT 1`,
			giftColumns,
		),
		models.RecordStatusActive,
		now,
		shoppingCost,
	)
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrQuery")
		return &response, helper.Unexpected(err)
	}
	response, err = pgx.CollectOneRow(rows, pgx.RowToStructByName[models.Gift])
	if errors.Is(err, pgx.ErrNoRows) {
		return &response, models.ErrGiftNotFound
	}
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrCollectOneRow")
		return &response, helper.Unexpected(err)
	}
	return &response, nil
}

func (q *giftRepository) CreateGift(
	ctx context.Context,
	tx pgx.Tx,
	request *models.Gift,
) (*models.Gift, error) {
	ctxt := "GiftRepository-CreateGift"
	var response models.Gift
	rows, err := tx.Query(
		ctx,
		fmt.Sprintf(
			`INSERT INTO gifts (
				record_status
				, name
				, photo
				, description
				, minimum_purchase
				, valid_from
				, valid_until
				, quota
				, created_by
				, created_at
				, updated_by
				, updated_at
			) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
			RETURNING %s`,
			giftColumns,
		),
		request.RecordStatus,
		request.Name,
		request.Photo,
		request.Description,
		request.MinimumPurchase,
		request.ValidFrom,
		request.ValidUntil,
		request.Quota,
		request.CreatedBy,
		request.CreatedAt,
		request.UpdatedBy,
		request.UpdatedAt,
	)
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrQuery")
		return nil, helper.Unexpected(err)
	}
	response, err = pgx.CollectOneRow(rows, pgx.RowToStructByName[models.Gift])
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrCollectOneRow")
		return nil, helper.Unexpected(err)
	}
	return &response, nil
}

func (q *giftRepository) UpdateGift(
	ctx context.Context,
	tx pgx.Tx,
	request *models.Gift,
) (*models.Gift, error) {
	ctxt := "GiftRepository-UpdateGift"
	var response models.Gift
	rows, err := tx.Query(
		ctx,
		fmt.Sprintf(
			`UPDATE gifts SET
				record_status = $1
				, name = $2
				, photo = $3
				, description = $4
				, minimum_purchase = $5
				, valid_from = $6
				, valid_until = $7
				, quota = $8
				, updated_by = $9
				, updated_at = $10
				, deleted_by = $11
				, deleted_at = $12
			WHERE id = $13
			RETURNING %s`,
			giftColumns,
		),
		request.RecordStatus,
		request.Name,
		request.Photo,
		request.Description,
		request.MinimumPurchase,
		request.ValidFrom,
		request.ValidUntil,
		request.Quota,
		request.UpdatedBy,
		request.UpdatedAt,
		request.DeletedBy,
		request.DeletedAt,
		request.ID,
	)
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrQuery")
		return &response, helper.Unexpected(err)
	}
	response, err = pgx.CollectOneRow(rows, pgx.RowToStructByName[models.Gift])
	if errors.Is(err, pgx.ErrNoRows) {
		return &response, models.ErrGiftNotFound
	}
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrCollectOneRow")
		return &response, helper.Unexpected(err)
	}
	return &response, nil
}

func (q *giftRepository) buildCondition(request *models.GiftFilter) (string, []any) {
	var (
		conds  []string
		params []any
	)
	if len(request.GiftIDs) > 0 {
		params = append(params, request.GiftIDs)
		conds = append(conds, fmt.Sprintf("id = ANY($%d)", len(params)))
	}
	if len(request.RecordStatuses) > 0 {
		recordStatuses := make([]int16, len(request.RecordStatuses))
		for i, recordStatus := range request.RecordStatuses {
			recordStatuses[i] = int16(recordStatus)
		}
		params = append(params, recordStatuses)
		conds = append(conds, fmt.Sprintf("record_status = ANY($%d)", len(params)))
	}
	if !request.ValidAt.IsZero() {
		params = append(params, request.ValidAt)
		n := len(params)
		conds = append(conds, fmt.Sprintf("valid_from <= $%d AND valid_until >= $%d", n, n))
	}
	if request.ReachedBy != nil {
		params = append(params, *request.ReachedBy)
		conds = append(conds, fmt.Sprintf("minimum_purchase <= $%d", len(params)))
	}
	if request.Keyword != "" {
		params = append(params, "%"+request.Keyword+"%")
		conds = append(conds, fmt.Sprintf("name LIKE $%d", len(params)))
	}
	if len(conds) == 0 {
		return "", params
	}
	return "WHERE " + strings.Join(conds, " AND "), params
}
