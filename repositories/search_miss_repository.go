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

type SearchMissRepository interface {
	FindSearchMisses(
		ctx context.Context,
		request *models.SearchMissFilter,
	) ([]*models.SearchMiss, int64, int64, error)
	RecordSearchMiss(
		ctx context.Context,
		keyword string,
		searchedAt models.NanoTime,
	) error
	DeleteSearchMiss(
		ctx context.Context,
		tx pgx.Tx,
		searchMissID uuid.UUID,
	) error
	// DeleteSearchMissesBefore deletes the misses last searched before lastSearchedAt
	DeleteSearchMissesBefore(
		ctx context.Context,
		lastSearchedAt models.NanoTime,
	) (int64, error)
	DeleteSearchMissesByKeywords(
		ctx context.Context,
		tx pgx.Tx,
		keywords []string,
	) error
}

type searchMissRepository struct {
	dbRead,
	dbWrite *pgxpool.Pool
}

func NewSearchMissRepository(
	dbRead,
	dbWrite *pgxpool.Pool,
) SearchMissRepository {
	return &searchMissRepository{
		dbRead:  dbRead,
		dbWrite: dbWrite,
	}
}

func (q *searchMissRepository) FindSearchMisses(
	ctx context.Context,
	request *models.SearchMissFilter,
) ([]*models.SearchMiss, int64, int64, error) {
	ctxt := "SearchMissRepository-FindSearchMisses"
	sb := pools.BuilderPool.Get()
	defer func() {
		sb.Reset()
		pools.BuilderPool.Put(sb)
	}()
	sb.Reset()
	condition, params := q.buildCondition(request, sb)
	sb.Reset()
	_, _ = fmt.Fprintf(sb, "SELECT COUNT(1) FROM search_misses %s", condition)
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
		sortBy = append(sortBy, models.DefaultSearchMissSortBy)
	}
	_, _ = sb.WriteString("ORDER BY")
	for i, item := range sortBy {
		if i > 0 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " %s %s", item.Field, item.Direction)
	}
	// a stable order across pages when the sortings tie
	_, _ = fmt.Fprintf(sb, ", id %s", models.DefaultSortBy.Direction)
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
	// a deferred join: the page is taken over ids only, then only the page's rows are read
	_, _ = fmt.Fprintf(
		sb,
		`SELECT
			id
			, keyword
			, searches
			, first_searched_at
			, last_searched_at
		FROM search_misses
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
	var response []*models.SearchMiss
	for rows.Next() {
		var searchMiss models.SearchMiss
		if err = rows.Scan(
			&searchMiss.ID,
			&searchMiss.Keyword,
			&searchMiss.Searches,
			&searchMiss.FirstSearchedAt,
			&searchMiss.LastSearchedAt,
		); err != nil {
			helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
			return nil, 0, 0, helper.Unexpected(err)
		}
		offset++
		searchMiss.RowNo = offset
		response = append(response, &searchMiss)
	}
	if err = rows.Err(); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrErr")
		return nil, 0, 0, helper.Unexpected(err)
	}
	return response, total, pages, nil
}

// RecordSearchMiss counts a search of keyword that found nothing, in its own statement (no transaction to join)
func (q *searchMissRepository) RecordSearchMiss(
	ctx context.Context,
	keyword string,
	searchedAt models.NanoTime,
) error {
	ctxt := "SearchMissRepository-RecordSearchMiss"
	if _, err := q.dbWrite.Exec(
		ctx,
		`INSERT INTO search_misses (
			keyword
			, searches
			, first_searched_at
			, last_searched_at
		) VALUES ($1, 1, $2, $2)
		ON CONFLICT (keyword) DO UPDATE SET
			searches = search_misses.searches + 1
			, last_searched_at = EXCLUDED.last_searched_at`,
		keyword,
		searchedAt,
	); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
		return helper.Unexpected(err)
	}
	return nil
}

func (q *searchMissRepository) DeleteSearchMiss(
	ctx context.Context,
	tx pgx.Tx,
	searchMissID uuid.UUID,
) error {
	ctxt := "SearchMissRepository-DeleteSearchMiss"
	tag, err := tx.Exec(ctx, "DELETE FROM search_misses WHERE id = $1", searchMissID)
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
		return helper.Unexpected(err)
	}
	if tag.RowsAffected() == 0 {
		return models.ErrSearchMissNotFound
	}
	return nil
}

func (q *searchMissRepository) DeleteSearchMissesBefore(
	ctx context.Context,
	lastSearchedAt models.NanoTime,
) (int64, error) {
	ctxt := "SearchMissRepository-DeleteSearchMissesBefore"
	tag, err := q.dbWrite.Exec(ctx, "DELETE FROM search_misses WHERE last_searched_at < $1", lastSearchedAt)
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
		return 0, helper.Unexpected(err)
	}
	return tag.RowsAffected(), nil
}

func (q *searchMissRepository) DeleteSearchMissesByKeywords(
	ctx context.Context,
	tx pgx.Tx,
	keywords []string,
) error {
	ctxt := "SearchMissRepository-DeleteSearchMissesByKeywords"
	if len(keywords) == 0 {
		return nil
	}
	if _, err := tx.Exec(ctx, "DELETE FROM search_misses WHERE keyword = ANY ($1::text[])", keywords); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
		return helper.Unexpected(err)
	}
	return nil
}

func (q *searchMissRepository) buildCondition(request *models.SearchMissFilter, sb *strings.Builder) (condition string, params []any) {
	var conds []string
	if len(request.SearchMissIDs) > 0 {
		sb.Reset()
		params = append(params, request.SearchMissIDs)
		_, _ = fmt.Fprintf(sb, "id = ANY($%d)", len(params))
		conds = append(conds, sb.String())
	}
	if len(request.Keywords) > 0 {
		params = append(params, request.Keywords)
		sb.Reset()
		_, _ = fmt.Fprintf(sb, "keyword = ANY ($%d::text[])", len(params))
		conds = append(conds, sb.String())
	}
	if keyword := models.NormalizeProductKeyword(request.Keyword); keyword != "" {
		params = append(params, "%"+likeEscaper.Replace(keyword)+"%")
		sb.Reset()
		_, _ = fmt.Fprintf(sb, "keyword LIKE $%d", len(params))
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
