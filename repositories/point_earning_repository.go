package repositories

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"github.com/govalues/decimal"
	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/roysitumorang/laukpauk/helper"
	"github.com/roysitumorang/laukpauk/models"
	"github.com/roysitumorang/laukpauk/pools"
)

type PointEarningRepository interface {
	FindPointEarnings(
		ctx context.Context,
		request *models.PointEarningFilter,
	) ([]*models.PointEarning, int64, int64, error)
	FindPointEarning(
		ctx context.Context,
		request *models.PointEarningFilter,
	) (*models.PointEarning, error)
	CreatePointEarning(
		ctx context.Context,
		tx pgx.Tx,
		request *models.PointEarning,
	) (*models.PointEarning, error)
	UpdatePointEarning(
		ctx context.Context,
		tx pgx.Tx,
		request *models.PointEarning,
	) (*models.PointEarning, error)
}

type pointEarningRepository struct {
	dbRead,
	dbWrite *pgxpool.Pool
}

func NewPointEarningRepository(
	dbRead,
	dbWrite *pgxpool.Pool,
) PointEarningRepository {
	return &pointEarningRepository{
		dbRead:  dbRead,
		dbWrite: dbWrite,
	}
}

func (q *pointEarningRepository) FindPointEarnings(
	ctx context.Context,
	request *models.PointEarningFilter,
) ([]*models.PointEarning, int64, int64, error) {
	ctxt := "PointEarningRepository-FindPointEarnings"
	sb := pools.BuilderPool.Get()
	defer func() {
		sb.Reset()
		pools.BuilderPool.Put(sb)
	}()
	sb.Reset()
	condition, params := q.buildCondition(request, sb)
	sb.Reset()
	_, _ = fmt.Fprintf(sb, "SELECT COUNT(1) FROM point_earnings %s", condition)
	query := sb.String()
	rows, err := q.dbRead.Query(ctx, query, params...)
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
			, start_date
			, end_date
			, amount
			, created_at
			, updated_at
		FROM point_earnings
		JOIN (%s) USING (id) %s`,
		query,
		orderBy,
	)
	rows, err = q.dbRead.Query(ctx, sb.String(), params...)
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrQuery")
		return nil, 0, 0, helper.Unexpected(err)
	}
	response, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[models.PointEarning])
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrCollectRows")
		return nil, 0, 0, helper.Unexpected(err)
	}
	for _, pointEarning := range response {
		offset++
		pointEarning.RowNo = offset
	}
	return response, total, pages, nil
}

func (q *pointEarningRepository) FindPointEarning(
	ctx context.Context,
	request *models.PointEarningFilter,
) (*models.PointEarning, error) {
	ctxt := "PointEarningRepository-FindPointEarning"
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
			, start_date
			, end_date
			, amount
			, created_at
			, updated_at
		FROM point_earnings %s`,
		condition,
	)
	query := sb.String()
	var response models.PointEarning
	rows, err := q.dbRead.Query(ctx, query, params...)
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrQuery")
		return &response, helper.Unexpected(err)
	}
	response, err = pgx.CollectOneRow(rows, pgx.RowToStructByName[models.PointEarning])
	if errors.Is(err, pgx.ErrNoRows) {
		return &response, models.ErrPointEarningNotFound
	}
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrCollectOneRow")
		return &response, helper.Unexpected(err)
	}
	return &response, nil
}

func (q *pointEarningRepository) CreatePointEarning(
	ctx context.Context,
	tx pgx.Tx,
	request *models.PointEarning,
) (*models.PointEarning, error) {
	ctxt := "PointEarningRepository-CreatePointEarning"
	var response models.PointEarning
	rows, err := tx.Query(
		ctx,
		`INSERT INTO point_earnings (
			user_id
			, start_date
			, end_date
			, amount
			, created_at
			, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id
			, user_id
			, start_date
			, end_date
			, amount
			, created_at
			, updated_at`,
		request.UserID,
		request.StartDate,
		request.EndDate,
		request.Amount,
		request.CreatedAt,
		request.UpdatedAt,
	)
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrQuery")
		return nil, helper.Unexpected(err)
	}
	response, err = pgx.CollectOneRow(rows, pgx.RowToStructByName[models.PointEarning])
	if err != nil {
		if pgxErr, ok := errors.AsType[*pgconn.PgError](err); ok &&
			pgxErr.Code == pgerrcode.UniqueViolation &&
			pgxErr.ConstraintName == "point_earnings_unique_user_id_start_date_end_date" {
			err = models.ErrPointEarningUniqueBuyerIdStartDateEndDate
		} else {
			helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrCollectOneRow")
			err = helper.Unexpected(err)
		}
		return nil, err
	}
	return &response, nil
}

func (q *pointEarningRepository) UpdatePointEarning(
	ctx context.Context,
	tx pgx.Tx,
	request *models.PointEarning,
) (*models.PointEarning, error) {
	ctxt := "PointEarningRepository-UpdatePointEarning"
	var response models.PointEarning
	rows, err := tx.Query(
		ctx,
		`SELECT
			id
			, user_id
			, start_date
			, end_date
			, amount
			, created_at
			, updated_at
		FROM point_earnings
		WHERE id = $1
		FOR UPDATE`,
		request.ID,
	)
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrQuery")
		return &response, helper.Unexpected(err)
	}
	response, err = pgx.CollectOneRow(rows, pgx.RowToStructByName[models.PointEarning])
	if errors.Is(err, pgx.ErrNoRows) {
		return &response, models.ErrPointEarningNotFound
	}
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrCollectOneRow")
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
	_, _ = sb.WriteString("UPDATE point_earnings SET")
	if response.Amount != request.Amount {
		params = append(params, request.Amount)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " amount = $%d", n)
	}
	if len(params) == 0 {
		return &response, nil
	}
	if !response.UpdatedAt.Equal(request.UpdatedAt.Time) {
		params = append(params, request.UpdatedAt)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " updated_at = $%d", n)
	}
	params = append(params, request.ID)
	_, _ = fmt.Fprintf(
		sb,
		` WHERE id = $%d
		RETURNING id
			, user_id
			, start_date
			, end_date
			, amount
			, created_at
			, updated_at`,
		len(params),
	)
	rows, err = tx.Query(ctx, sb.String(), params...)
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrQuery")
		return &response, helper.Unexpected(err)
	}
	response, err = pgx.CollectOneRow(rows, pgx.RowToStructByName[models.PointEarning])
	if err != nil {
		if pgxErr, ok := errors.AsType[*pgconn.PgError](err); ok &&
			pgxErr.Code == pgerrcode.UniqueViolation &&
			pgxErr.ConstraintName == "point_earnings_unique_user_id_start_date_end_date" {
			err = models.ErrPointEarningUniqueBuyerIdStartDateEndDate
		} else {
			helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrCollectOneRow")
			err = helper.Unexpected(err)
		}
		return &response, err
	}
	return &response, nil
}

func (q *pointEarningRepository) buildCondition(request *models.PointEarningFilter, sb *strings.Builder) (condition string, params []any) {
	var conds []string
	if len(request.PointEarningIDs) > 0 {
		sb.Reset()
		params = append(params, request.PointEarningIDs)
		_, _ = fmt.Fprintf(sb, "id = ANY($%d)", len(params))
		conds = append(conds, sb.String())
	}
	if len(request.UserIDs) > 0 {
		sb.Reset()
		params = append(params, request.UserIDs)
		_, _ = fmt.Fprintf(sb, "user_id = ANY($%d)", len(params))
		conds = append(conds, sb.String())
	}
	if !request.StartDate.IsZero() {
		params = append(params, request.StartDate)
		sb.Reset()
		_, _ = fmt.Fprintf(sb, "start_date = $%d", len(params))
		conds = append(conds, sb.String())
	}
	if !request.EndDate.IsZero() {
		params = append(params, request.EndDate)
		sb.Reset()
		_, _ = fmt.Fprintf(sb, "end_date = $%d", len(params))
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
