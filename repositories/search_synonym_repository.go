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

type SearchSynonymRepository interface {
	FindSearchSynonyms(
		ctx context.Context,
		request *models.SearchSynonymFilter,
	) ([]*models.SearchSynonym, int64, int64, error)
	FindSearchSynonym(
		ctx context.Context,
		request *models.SearchSynonymFilter,
	) (*models.SearchSynonym, error)
	CreateSearchSynonym(
		ctx context.Context,
		tx pgx.Tx,
		request *models.SearchSynonym,
	) (*models.SearchSynonym, error)
	UpdateSearchSynonym(
		ctx context.Context,
		tx pgx.Tx,
		request *models.SearchSynonym,
	) (*models.SearchSynonym, error)
	DeleteSearchSynonym(
		ctx context.Context,
		tx pgx.Tx,
		searchSynonymID uuid.UUID,
	) error
}

type searchSynonymRepository struct {
	dbRead,
	dbWrite *pgxpool.Pool
}

func NewSearchSynonymRepository(
	dbRead,
	dbWrite *pgxpool.Pool,
) SearchSynonymRepository {
	return &searchSynonymRepository{
		dbRead:  dbRead,
		dbWrite: dbWrite,
	}
}

func (q *searchSynonymRepository) FindSearchSynonyms(
	ctx context.Context,
	request *models.SearchSynonymFilter,
) ([]*models.SearchSynonym, int64, int64, error) {
	ctxt := "SearchSynonymRepository-FindSearchSynonyms"
	sb := pools.BuilderPool.Get()
	defer func() {
		sb.Reset()
		pools.BuilderPool.Put(sb)
	}()
	sb.Reset()
	condition, params := q.buildCondition(request, sb)
	sb.Reset()
	_, _ = fmt.Fprintf(sb, "SELECT COUNT(1) FROM search_synonyms %s", condition)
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
	// a deferred join: the page is taken over ids only, then only the page's rows are read
	_, _ = fmt.Fprintf(
		sb,
		`SELECT
			id
			, words
			, created_by
			, created_at
			, updated_by
			, updated_at
		FROM search_synonyms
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
	var response []*models.SearchSynonym
	for rows.Next() {
		var searchSynonym models.SearchSynonym
		if err = rows.Scan(
			&searchSynonym.ID,
			&searchSynonym.Words,
			&searchSynonym.CreatedBy,
			&searchSynonym.CreatedAt,
			&searchSynonym.UpdatedBy,
			&searchSynonym.UpdatedAt,
		); err != nil {
			helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
			return nil, 0, 0, err
		}
		offset++
		searchSynonym.RowNo = offset
		response = append(response, &searchSynonym)
	}
	if err = rows.Err(); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrErr")
		return nil, 0, 0, err
	}
	return response, total, pages, nil
}

func (q *searchSynonymRepository) FindSearchSynonym(
	ctx context.Context,
	request *models.SearchSynonymFilter,
) (*models.SearchSynonym, error) {
	ctxt := "SearchSynonymRepository-FindSearchSynonym"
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
			, words
			, created_by
			, created_at
			, updated_by
			, updated_at
		FROM search_synonyms
		%s
		LIMIT 1`,
		condition,
	)
	var response models.SearchSynonym
	err := q.dbRead.QueryRow(ctx, sb.String(), params...).Scan(
		&response.ID,
		&response.Words,
		&response.CreatedBy,
		&response.CreatedAt,
		&response.UpdatedBy,
		&response.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, models.ErrSearchSynonymNotFound
	}
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
		return nil, err
	}
	return &response, nil
}

func (q *searchSynonymRepository) CreateSearchSynonym(
	ctx context.Context,
	tx pgx.Tx,
	request *models.SearchSynonym,
) (*models.SearchSynonym, error) {
	ctxt := "SearchSynonymRepository-CreateSearchSynonym"
	var response models.SearchSynonym
	if err := tx.QueryRow(
		ctx,
		`INSERT INTO search_synonyms (
			words
			, created_by
			, created_at
			, updated_by
			, updated_at
		) VALUES ($1, $2, $3, $4, $5)
		RETURNING id
			, words
			, created_by
			, created_at
			, updated_by
			, updated_at`,
		request.Words,
		request.CreatedBy,
		request.CreatedAt,
		request.UpdatedBy,
		request.UpdatedAt,
	).Scan(
		&response.ID,
		&response.Words,
		&response.CreatedBy,
		&response.CreatedAt,
		&response.UpdatedBy,
		&response.UpdatedAt,
	); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
		return nil, err
	}
	return &response, nil
}

func (q *searchSynonymRepository) UpdateSearchSynonym(
	ctx context.Context,
	tx pgx.Tx,
	request *models.SearchSynonym,
) (*models.SearchSynonym, error) {
	ctxt := "SearchSynonymRepository-UpdateSearchSynonym"
	var response models.SearchSynonym
	err := tx.QueryRow(
		ctx,
		`UPDATE search_synonyms SET
			words = $1
			, updated_by = $2
			, updated_at = $3
		WHERE id = $4
		RETURNING id
			, words
			, created_by
			, created_at
			, updated_by
			, updated_at`,
		request.Words,
		request.UpdatedBy,
		request.UpdatedAt,
		request.ID,
	).Scan(
		&response.ID,
		&response.Words,
		&response.CreatedBy,
		&response.CreatedAt,
		&response.UpdatedBy,
		&response.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, models.ErrSearchSynonymNotFound
	}
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
		return nil, err
	}
	return &response, nil
}

func (q *searchSynonymRepository) DeleteSearchSynonym(
	ctx context.Context,
	tx pgx.Tx,
	searchSynonymID uuid.UUID,
) error {
	ctxt := "SearchSynonymRepository-DeleteSearchSynonym"
	tag, err := tx.Exec(ctx, "DELETE FROM search_synonyms WHERE id = $1", searchSynonymID)
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
		return err
	}
	if tag.RowsAffected() == 0 {
		return models.ErrSearchSynonymNotFound
	}
	return nil
}

func (q *searchSynonymRepository) buildCondition(request *models.SearchSynonymFilter, sb *strings.Builder) (condition string, params []any) {
	var conds []string
	if len(request.SearchSynonymIDs) > 0 {
		sb.Reset()
		_, _ = sb.WriteString("id IN (")
		for i, searchSynonymID := range request.SearchSynonymIDs {
			params = append(params, searchSynonymID)
			if i > 0 {
				_, _ = sb.WriteString(",")
			}
			_, _ = fmt.Fprintf(sb, "$%d", len(params))
		}
		_, _ = sb.WriteString(")")
		conds = append(conds, sb.String())
	}
	if len(request.ExcludedSearchSynonymIDs) > 0 {
		sb.Reset()
		_, _ = sb.WriteString("id NOT IN (")
		for i, excludedSearchSynonymID := range request.ExcludedSearchSynonymIDs {
			params = append(params, excludedSearchSynonymID)
			if i > 0 {
				_, _ = sb.WriteString(",")
			}
			_, _ = fmt.Fprintf(sb, "$%d", len(params))
		}
		_, _ = sb.WriteString(")")
		conds = append(conds, sb.String())
	}
	if len(request.Words) > 0 {
		params = append(params, request.Words)
		sb.Reset()
		// the groups holding any of the words (search_synonyms_words_idx)
		_, _ = fmt.Fprintf(sb, "words && $%d::text[]", len(params))
		conds = append(conds, sb.String())
	}
	if keyword := models.NormalizeProductKeyword(request.Keyword); keyword != "" {
		params = append(params, "%"+likeEscaper.Replace(keyword)+"%")
		sb.Reset()
		_, _ = fmt.Fprintf(sb, "array_to_string(words, ' ') LIKE $%d", len(params))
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
