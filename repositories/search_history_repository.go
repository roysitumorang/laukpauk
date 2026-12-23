package repositories

import (
	"context"
	"log/slog"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/roysitumorang/laukpauk/helper"
	"github.com/roysitumorang/laukpauk/models"
)

// SearchHistoryRepository keeps signed-in buyers' searches (search_histories)
type SearchHistoryRepository interface {
	// RecordSearch counts a search of keyword by userID, in its own statement
	RecordSearch(
		ctx context.Context,
		userID uuid.UUID,
		keyword string,
		searchedAt models.NanoTime,
	) error
	// FindSearchHistories answers the last searches of userID, last first
	FindSearchHistories(
		ctx context.Context,
		userID uuid.UUID,
		limit int64,
	) ([]*models.SearchHistory, error)
	// DeleteSearchHistory deletes one search of userID
	DeleteSearchHistory(
		ctx context.Context,
		userID,
		searchHistoryID uuid.UUID,
	) error
	// DeleteUserSearchHistories deletes every search of userID; tx may be nil (its own statement)
	DeleteUserSearchHistories(
		ctx context.Context,
		tx pgx.Tx,
		userID uuid.UUID,
	) (int64, error)
	// DeleteSearchHistoriesBefore deletes the searches last searched before lastSearchedAt
	DeleteSearchHistoriesBefore(
		ctx context.Context,
		lastSearchedAt models.NanoTime,
	) (int64, error)
}

type searchHistoryRepository struct {
	dbRead,
	dbWrite *pgxpool.Pool
}

func NewSearchHistoryRepository(
	dbRead,
	dbWrite *pgxpool.Pool,
) SearchHistoryRepository {
	return &searchHistoryRepository{
		dbRead:  dbRead,
		dbWrite: dbWrite,
	}
}

func (q *searchHistoryRepository) RecordSearch(
	ctx context.Context,
	userID uuid.UUID,
	keyword string,
	searchedAt models.NanoTime,
) error {
	ctxt := "SearchHistoryRepository-RecordSearch"
	if _, err := q.dbWrite.Exec(
		ctx,
		`INSERT INTO search_histories (
			user_id
			, keyword
			, searches
			, last_searched_at
		) VALUES ($1, $2, 1, $3)
		ON CONFLICT (user_id, keyword) DO UPDATE SET
			searches = search_histories.searches + 1
			, last_searched_at = EXCLUDED.last_searched_at`,
		userID,
		keyword,
		searchedAt,
	); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
		return helper.Unexpected(err)
	}
	return nil
}

func (q *searchHistoryRepository) FindSearchHistories(
	ctx context.Context,
	userID uuid.UUID,
	limit int64,
) ([]*models.SearchHistory, error) {
	ctxt := "SearchHistoryRepository-FindSearchHistories"
	rows, err := q.dbRead.Query(
		ctx,
		`SELECT
			id
			, keyword
			, searches
			, last_searched_at
		FROM search_histories
		WHERE user_id = $1
		ORDER BY last_searched_at DESC
		LIMIT $2`,
		userID,
		limit,
	)
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrQuery")
		return nil, helper.Unexpected(err)
	}
	defer rows.Close()
	var response []*models.SearchHistory
	for rows.Next() {
		var searchHistory models.SearchHistory
		if err = rows.Scan(
			&searchHistory.ID,
			&searchHistory.Keyword,
			&searchHistory.Searches,
			&searchHistory.LastSearchedAt,
		); err != nil {
			helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
			return nil, helper.Unexpected(err)
		}
		response = append(response, &searchHistory)
	}
	if err = rows.Err(); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrErr")
		return nil, helper.Unexpected(err)
	}
	return response, nil
}

func (q *searchHistoryRepository) DeleteSearchHistory(
	ctx context.Context,
	userID,
	searchHistoryID uuid.UUID,
) error {
	ctxt := "SearchHistoryRepository-DeleteSearchHistory"
	tag, err := q.dbWrite.Exec(ctx, "DELETE FROM search_histories WHERE id = $1 AND user_id = $2", searchHistoryID, userID)
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
		return helper.Unexpected(err)
	}
	if tag.RowsAffected() == 0 {
		return models.ErrSearchHistoryNotFound
	}
	return nil
}

func (q *searchHistoryRepository) DeleteUserSearchHistories(
	ctx context.Context,
	tx pgx.Tx,
	userID uuid.UUID,
) (int64, error) {
	ctxt := "SearchHistoryRepository-DeleteUserSearchHistories"
	query := "DELETE FROM search_histories WHERE user_id = $1"
	var err error
	var rowsAffected int64
	if tx != nil {
		tag, errExec := tx.Exec(ctx, query, userID)
		err, rowsAffected = errExec, tag.RowsAffected()
	} else {
		tag, errExec := q.dbWrite.Exec(ctx, query, userID)
		err, rowsAffected = errExec, tag.RowsAffected()
	}
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
		return 0, helper.Unexpected(err)
	}
	return rowsAffected, nil
}

func (q *searchHistoryRepository) DeleteSearchHistoriesBefore(
	ctx context.Context,
	lastSearchedAt models.NanoTime,
) (int64, error) {
	ctxt := "SearchHistoryRepository-DeleteSearchHistoriesBefore"
	tag, err := q.dbWrite.Exec(ctx, "DELETE FROM search_histories WHERE last_searched_at < $1", lastSearchedAt)
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
		return 0, helper.Unexpected(err)
	}
	return tag.RowsAffected(), nil
}
