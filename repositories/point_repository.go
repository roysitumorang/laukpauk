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

type PointRepository interface {
	FindPoints(
		ctx context.Context,
		request *models.PointFilter,
	) ([]*models.Point, int64, int64, error)
	FindPointsBeforeID(
		ctx context.Context,
		request *models.PointFilter,
	) ([]*models.Point, *uuid.UUID, error)
	FindPoint(
		ctx context.Context,
		request *models.PointFilter,
	) (*models.Point, error)
	CreatePoint(
		ctx context.Context,
		tx pgx.Tx,
		request *models.Point,
	) (*models.Point, error)
	// SumPointAmounts sums the amounts of the matching rows and counts them, inside the database transaction (so
	// rows it wrote count, and a refund isn't given twice).
	SumPointAmounts(
		ctx context.Context,
		tx pgx.Tx,
		request *models.PointFilter,
	) (int64, int64, error)
	UpdatePoint(
		ctx context.Context,
		tx pgx.Tx,
		request *models.Point,
	) (*models.Point, error)
}

type pointRepository struct {
	dbRead,
	dbWrite *pgxpool.Pool
}

func NewPointRepository(
	dbRead,
	dbWrite *pgxpool.Pool,
) PointRepository {
	return &pointRepository{
		dbRead:  dbRead,
		dbWrite: dbWrite,
	}
}

func (q *pointRepository) FindPoints(
	ctx context.Context,
	request *models.PointFilter,
) ([]*models.Point, int64, int64, error) {
	ctxt := "PointRepository-FindPoints"
	sb := pools.BuilderPool.Get()
	defer func() {
		sb.Reset()
		pools.BuilderPool.Put(sb)
	}()
	sb.Reset()
	condition, params := q.buildCondition(request, sb)
	sb.Reset()
	_, _ = fmt.Fprintf(sb, "SELECT COUNT(1) FROM points %s", condition)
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
			, record_status
			, point_type
			, user_id
			, amount
			, transaction_id
			, description
			, created_by
			, created_at
			, updated_by
			, updated_at
			, deleted_by
			, deleted_at
			, deletion_reason
		FROM points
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
	var response []*models.Point
	for rows.Next() {
		var point models.Point
		if err = rows.Scan(
			&point.ID,
			&point.RecordStatus,
			&point.PointType,
			&point.UserID,
			&point.Amount,
			&point.TransactionID,
			&point.Description,
			&point.CreatedBy,
			&point.CreatedAt,
			&point.UpdatedBy,
			&point.UpdatedAt,
			&point.DeletedBy,
			&point.DeletedAt,
			&point.DeletionReason,
		); err != nil {
			helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
			return nil, 0, 0, helper.Unexpected(err)
		}
		offset++
		point.RowNo = offset
		response = append(response, &point)
	}
	if err = rows.Err(); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrErr")
		return nil, 0, 0, helper.Unexpected(err)
	}
	return response, total, pages, nil
}

// FindPointsBeforeID returns a page of points, newest first, older than request.BeforeID when set, and the id to pass as
// BeforeID for the next page (nil on the last page). ids are uuidv7, so they are in creation order; one row more than
// the page is read only to tell whether a next page exists.
func (q *pointRepository) FindPointsBeforeID(
	ctx context.Context,
	request *models.PointFilter,
) ([]*models.Point, *uuid.UUID, error) {
	ctxt := "PointRepository-FindPointsBeforeID"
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
			, record_status
			, point_type
			, user_id
			, amount
			, transaction_id
			, description
			, created_by
			, created_at
			, updated_by
			, updated_at
			, deleted_by
			, deleted_at
			, deletion_reason
		FROM points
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
	var response []*models.Point
	for rows.Next() {
		var point models.Point
		if err = rows.Scan(
			&point.ID,
			&point.RecordStatus,
			&point.PointType,
			&point.UserID,
			&point.Amount,
			&point.TransactionID,
			&point.Description,
			&point.CreatedBy,
			&point.CreatedAt,
			&point.UpdatedBy,
			&point.UpdatedAt,
			&point.DeletedBy,
			&point.DeletedAt,
			&point.DeletionReason,
		); err != nil {
			helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
			return nil, nil, helper.Unexpected(err)
		}
		response = append(response, &point)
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

func (q *pointRepository) FindPoint(
	ctx context.Context,
	request *models.PointFilter,
) (*models.Point, error) {
	ctxt := "PointRepository-FindPoint"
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
			, record_status
			, point_type
			, user_id
			, amount
			, transaction_id
			, description
			, created_by
			, created_at
			, updated_by
			, updated_at
			, deleted_by
			, deleted_at
			, deletion_reason
		FROM points %s`,
		condition,
	)
	query := sb.String()
	var response models.Point
	err := q.dbRead.QueryRow(ctx, query, params...).Scan(
		&response.ID,
		&response.RecordStatus,
		&response.PointType,
		&response.UserID,
		&response.Amount,
		&response.TransactionID,
		&response.Description,
		&response.CreatedBy,
		&response.CreatedAt,
		&response.UpdatedBy,
		&response.UpdatedAt,
		&response.DeletedBy,
		&response.DeletedAt,
		&response.DeletionReason,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return &response, models.ErrPointNotFound
	}
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
		return &response, helper.Unexpected(err)
	}
	return &response, nil
}

func (q *pointRepository) CreatePoint(
	ctx context.Context,
	tx pgx.Tx,
	request *models.Point,
) (*models.Point, error) {
	ctxt := "PointRepository-CreatePoint"
	var response models.Point
	err := tx.QueryRow(
		ctx,
		`INSERT INTO points (
			record_status
			, point_type
			, user_id
			, amount
			, transaction_id
			, description
			, created_by
			, created_at
			, updated_by
			, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		RETURNING id
			, record_status
			, point_type
			, user_id
			, amount
			, transaction_id
			, description
			, created_by
			, created_at
			, updated_by
			, updated_at
			, deleted_by
			, deleted_at
			, deletion_reason`,
		request.RecordStatus,
		request.PointType,
		request.UserID,
		request.Amount,
		request.TransactionID,
		request.Description,
		request.CreatedBy,
		request.CreatedAt,
		request.UpdatedBy,
		request.UpdatedAt,
	).Scan(
		&response.ID,
		&response.RecordStatus,
		&response.PointType,
		&response.UserID,
		&response.Amount,
		&response.TransactionID,
		&response.Description,
		&response.CreatedBy,
		&response.CreatedAt,
		&response.UpdatedBy,
		&response.UpdatedAt,
		&response.DeletedBy,
		&response.DeletedAt,
		&response.DeletionReason,
	)
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
		return nil, helper.Unexpected(err)
	}
	return &response, nil
}

func (q *pointRepository) UpdatePoint(
	ctx context.Context,
	tx pgx.Tx,
	request *models.Point,
) (*models.Point, error) {
	ctxt := "PointRepository-UpdatePoint"
	var response models.Point
	err := tx.QueryRow(
		ctx,
		`SELECT
			id
			, record_status
			, point_type
			, user_id
			, amount
			, transaction_id
			, description
			, created_by
			, created_at
			, updated_by
			, updated_at
			, deleted_by
			, deleted_at
			, deletion_reason
		FROM points
		WHERE id = $1
		FOR NO KEY UPDATE`,
		request.ID,
	).Scan(
		&response.ID,
		&response.RecordStatus,
		&response.PointType,
		&response.UserID,
		&response.Amount,
		&response.TransactionID,
		&response.Description,
		&response.CreatedBy,
		&response.CreatedAt,
		&response.UpdatedBy,
		&response.UpdatedAt,
		&response.DeletedBy,
		&response.DeletedAt,
		&response.DeletionReason,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return &response, models.ErrPointNotFound
	}
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
		return &response, helper.Unexpected(err)
	}
	var params []any
	var n int
	sb := pools.BuilderPool.Get()
	defer func() {
		sb.Reset()
		pools.BuilderPool.Put(sb)
	}()
	sb.Reset()
	_, _ = sb.WriteString("UPDATE points SET")
	if response.RecordStatus != request.RecordStatus {
		params = append(params, request.RecordStatus)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " record_status = $%d", n)
	}
	if response.Amount != request.Amount {
		params = append(params, request.Amount)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " amount = $%d", n)
	}
	if response.Description != request.Description {
		params = append(params, request.Description)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " description = $%d", n)
	}
	if len(params) == 0 {
		return &response, nil
	}
	if (response.UpdatedBy == nil && request.UpdatedBy != nil) ||
		(response.UpdatedBy != nil && request.UpdatedBy == nil) ||
		(response.UpdatedBy != nil && request.UpdatedBy != nil &&
			response.UpdatedBy.Compare(*request.UpdatedBy) != 0) {
		params = append(params, request.DeletedBy)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " updated_by = $%d", n)
	}
	if !response.UpdatedAt.Equal(request.UpdatedAt.Time) {
		params = append(params, request.UpdatedAt)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " updated_at = $%d", n)
	}
	if (response.DeletedBy == nil && request.DeletedBy != nil) ||
		(response.DeletedBy != nil && request.DeletedBy == nil) ||
		(response.DeletedBy != nil && request.DeletedBy != nil &&
			response.DeletedBy.Compare(*request.DeletedBy) != 0) {
		params = append(params, request.DeletedBy)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " deleted_by = $%d", n)
	}
	if (response.DeletedAt == nil && request.DeletedAt != nil) ||
		(response.DeletedAt != nil && request.DeletedAt == nil) ||
		(response.DeletedAt != nil && request.DeletedAt != nil &&
			!response.DeletedAt.Equal(request.DeletedAt.Time)) {
		params = append(params, request.DeletedAt)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " deleted_at = $%d", n)
	}
	if (response.DeletionReason == nil && request.DeletionReason != nil) ||
		(response.DeletionReason != nil && request.DeletionReason == nil) ||
		(response.DeletionReason != nil && request.DeletionReason != nil &&
			*response.DeletionReason != *request.DeletionReason) {
		params = append(params, request.DeletionReason)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " deletion_reason = $%d", n)
	}
	params = append(params, request.ID)
	_, _ = fmt.Fprintf(
		sb,
		` WHERE id = $%d
		RETURNING id
			, record_status
			, point_type
			, user_id
			, amount
			, transaction_id
			, description
			, created_by
			, created_at
			, updated_by
			, updated_at
			, deleted_by
			, deleted_at
			, deletion_reason`,
		len(params),
	)
	if err = tx.QueryRow(ctx, sb.String(), params...).Scan(
		&response.ID,
		&response.RecordStatus,
		&response.PointType,
		&response.UserID,
		&response.Amount,
		&response.TransactionID,
		&response.Description,
		&response.CreatedBy,
		&response.CreatedAt,
		&response.UpdatedBy,
		&response.UpdatedAt,
		&response.DeletedBy,
		&response.DeletedAt,
		&response.DeletionReason,
	); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
		return &response, helper.Unexpected(err)
	}
	return &response, nil
}

func (q *pointRepository) SumPointAmounts(
	ctx context.Context,
	tx pgx.Tx,
	request *models.PointFilter,
) (int64, int64, error) {
	ctxt := "PointRepository-SumPointAmounts"
	sb := pools.BuilderPool.Get()
	defer func() {
		sb.Reset()
		pools.BuilderPool.Put(sb)
	}()
	sb.Reset()
	condition, params := q.buildCondition(request, sb)
	sb.Reset()
	_, _ = fmt.Fprintf(sb, "SELECT COALESCE(SUM(amount), 0), COUNT(1) FROM points %s", condition)
	var sum, count int64
	if err := tx.QueryRow(ctx, sb.String(), params...).Scan(&sum, &count); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
		return 0, 0, helper.Unexpected(err)
	}
	return sum, count, nil
}

func (q *pointRepository) buildCondition(request *models.PointFilter, sb *strings.Builder) (condition string, params []any) {
	var conds []string
	if request.BeforeID != nil {
		params = append(params, *request.BeforeID)
		sb.Reset()
		_, _ = fmt.Fprintf(sb, "id < $%d", len(params))
		conds = append(conds, sb.String())
	}
	if len(request.PointIDs) > 0 {
		sb.Reset()
		params = append(params, request.PointIDs)
		_, _ = fmt.Fprintf(sb, "id = ANY($%d)", len(params))
		conds = append(conds, sb.String())
	}
	if len(request.RecordStatuses) > 0 {
		sb.Reset()
		params = append(params, request.RecordStatuses)
		_, _ = fmt.Fprintf(sb, "record_status = ANY($%d)", len(params))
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
	if len(request.PointTypes) > 0 {
		sb.Reset()
		params = append(params, request.PointTypes)
		_, _ = fmt.Fprintf(sb, "point_type = ANY($%d)", len(params))
		conds = append(conds, sb.String())
	}
	if request.Keyword != "" {
		sb.Reset()
		_, _ = fmt.Fprintf(sb, "%%%s%%", request.Keyword)
		params = append(params, sb.String())
		n := len(params)
		sb.Reset()
		_, _ = fmt.Fprintf(
			sb,
			`(EXISTS(
				SELECT 1
				FROM users u
				WHERE u.id = points.user_id
					AND (
						u.name LIKE $%d
						OR u.username LIKE $%d
						OR u.mobile_phone LIKE $%d
					)
			) OR points.description LIKE $%d)`,
			n, n, n, n,
		)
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
