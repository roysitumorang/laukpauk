package repositories

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/govalues/decimal"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/roysitumorang/laukpauk/helper"
	"github.com/roysitumorang/laukpauk/models"
	"github.com/roysitumorang/laukpauk/pools"
)

type JsonWebTokenRepository interface {
	FindJsonWebTokens(
		ctx context.Context,
		request *models.JsonWebTokenFilter,
	) ([]*models.JsonWebToken, int64, int64, error)
	FindJsonWebToken(
		ctx context.Context,
		request *models.JsonWebTokenFilter,
	) (*models.JsonWebToken, error)
	CreateJsonWebToken(
		ctx context.Context,
		tx pgx.Tx,
		request *models.JsonWebToken,
	) (*models.JsonWebToken, error)
	DeleteJsonWebToken(
		ctx context.Context,
		tx pgx.Tx,
		request *models.JsonWebTokenFilter,
	) (int64, error)
}

type jsonWebTokenRepository struct {
	dbRead,
	dbWrite *pgxpool.Pool
}

func NewJsonWebTokenRepository(
	dbRead,
	dbWrite *pgxpool.Pool,
) JsonWebTokenRepository {
	return &jsonWebTokenRepository{
		dbRead:  dbRead,
		dbWrite: dbWrite,
	}
}

func (q *jsonWebTokenRepository) FindJsonWebTokens(
	ctx context.Context,
	request *models.JsonWebTokenFilter,
) ([]*models.JsonWebToken, int64, int64, error) {
	ctxt := "JsonWebTokenRepository-FindJsonWebTokens"
	sb := pools.BuilderPool.Get()
	defer func() {
		sb.Reset()
		pools.BuilderPool.Put(sb)
	}()
	sb.Reset()
	condition, params := q.buildCondition(request, sb)
	sb.Reset()
	_, _ = fmt.Fprintf(sb, "SELECT COUNT(1) FROM json_web_tokens %s", condition)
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
			, user_agent
			, created_at
			, expired_at
		FROM json_web_tokens
		JOIN (%s) USING (id) %s`,
		query,
		orderBy,
	)
	rows, err = q.dbRead.Query(ctx, sb.String(), params...)
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrQuery")
		return nil, 0, 0, helper.Unexpected(err)
	}
	response, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[models.JsonWebToken])
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrCollectRows")
		return nil, 0, 0, helper.Unexpected(err)
	}
	for _, jsonWebToken := range response {
		offset++
		jsonWebToken.RowNo = offset
	}
	return response, total, pages, nil
}

func (q *jsonWebTokenRepository) FindJsonWebToken(
	ctx context.Context,
	request *models.JsonWebTokenFilter,
) (*models.JsonWebToken, error) {
	ctxt := "JsonWebTokenRepository-FindJsonWebToken"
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
			, user_agent
			, created_at
			, expired_at
		FROM json_web_tokens %s`,
		condition,
	)
	query := sb.String()
	var response models.JsonWebToken
	rows, err := q.dbRead.Query(ctx, query, params...)
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrQuery")
		return &response, helper.Unexpected(err)
	}
	response, err = pgx.CollectOneRow(rows, pgx.RowToStructByName[models.JsonWebToken])
	if errors.Is(err, pgx.ErrNoRows) {
		return &response, models.ErrJsonWebTokenNotFound
	}
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrCollectOneRow")
		return &response, helper.Unexpected(err)
	}
	return &response, nil
}

func (q *jsonWebTokenRepository) CreateJsonWebToken(
	ctx context.Context,
	tx pgx.Tx,
	request *models.JsonWebToken,
) (*models.JsonWebToken, error) {
	ctxt := "JsonWebTokenRepository-CreateJsonWebToken"
	var response models.JsonWebToken
	rows, err := tx.Query(
		ctx,
		`INSERT INTO json_web_tokens (
			user_id
			, user_agent
			, created_at
			, expired_at
		) VALUES ($1, $2, $3, $4)
		RETURNING id
			, user_id
			, user_agent
			, created_at
			, expired_at`,
		request.UserID,
		request.UserAgent,
		request.CreatedAt,
		request.ExpiredAt,
	)
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrQuery")
		return nil, helper.Unexpected(err)
	}
	response, err = pgx.CollectOneRow(rows, pgx.RowToStructByName[models.JsonWebToken])
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrCollectOneRow")
		return nil, helper.Unexpected(err)
	}
	return &response, nil
}

func (q *jsonWebTokenRepository) DeleteJsonWebToken(
	ctx context.Context,
	tx pgx.Tx,
	request *models.JsonWebTokenFilter,
) (int64, error) {
	ctxt := "JsonWebTokenRepository-DeleteJsonWebToken"
	sb := pools.BuilderPool.Get()
	defer func() {
		sb.Reset()
		pools.BuilderPool.Put(sb)
	}()
	sb.Reset()
	condition, params := q.buildCondition(request, sb)
	if len(params) == 0 {
		return 0, nil
	}
	sb.Reset()
	_, _ = fmt.Fprintf(sb, "DELETE FROM json_web_tokens %s", condition)
	result, err := tx.Exec(ctx, sb.String(), params...)
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
		return 0, helper.Unexpected(err)
	}
	return result.RowsAffected(), nil
}

func (q *jsonWebTokenRepository) buildCondition(request *models.JsonWebTokenFilter, sb *strings.Builder) (condition string, params []any) {
	var conds []string
	if len(request.JsonWebTokenIDs) > 0 {
		sb.Reset()
		params = append(params, request.JsonWebTokenIDs)
		_, _ = fmt.Fprintf(sb, "id = ANY($%d)", len(params))
		conds = append(conds, sb.String())
	}
	if len(request.UserIDs) > 0 {
		sb.Reset()
		params = append(params, request.UserIDs)
		_, _ = fmt.Fprintf(sb, "user_id = ANY($%d)", len(params))
		conds = append(conds, sb.String())
	}
	if request.Expired != nil {
		params = append(params, models.NanoTime{Time: time.Now()})
		sb.Reset()
		_, _ = sb.WriteString("expired_at ")
		if *request.Expired {
			_, _ = sb.WriteString("<=")
		} else {
			_, _ = sb.WriteString(">")
		}
		_, _ = fmt.Fprintf(sb, "$%d", len(params))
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
