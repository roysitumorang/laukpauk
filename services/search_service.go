package services

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/roysitumorang/laukpauk/helper"
	"github.com/roysitumorang/laukpauk/models"
	"github.com/roysitumorang/laukpauk/repositories"
)

// SearchService keeps the product search's synonym groups and the searches that found nothing
type SearchService interface {
	// RecordSearchHistory counts a signed-in buyer's search in their history
	RecordSearchHistory(
		ctx context.Context,
		userID uuid.UUID,
		keyword string,
	) error
	// FindSearchHistories answers a buyer's last models.SearchHistoryLimit searches, last first
	FindSearchHistories(
		ctx context.Context,
		userID uuid.UUID,
	) ([]*models.SearchHistory, error)
	DeleteSearchHistory(
		ctx context.Context,
		userID,
		searchHistoryID uuid.UUID,
	) error
	ClearSearchHistories(
		ctx context.Context,
		userID uuid.UUID,
	) error
	CleanUpSearchHistories(ctx context.Context) (int64, error)
	// CleanUpSearchMisses deletes the misses not searched again for models.SearchMissRetentionDays (daily)
	CleanUpSearchMisses(ctx context.Context) (int64, error)
	FindSearchSynonyms(
		ctx context.Context,
		request *models.SearchSynonymFilter,
	) ([]*models.SearchSynonym, *models.Pagination, error)
	FindSearchSynonym(
		ctx context.Context,
		request *models.SearchSynonymFilter,
	) (*models.SearchSynonym, error)
	// SaveSearchSynonym creates or updates a group, refused when one of its words is in another group, and removes
	// the search misses of its words: those searches now find the group's products
	SaveSearchSynonym(
		ctx context.Context,
		tx pgx.Tx,
		request *models.SearchSynonym,
	) (*models.SearchSynonym, error)
	DeleteSearchSynonym(
		ctx context.Context,
		tx pgx.Tx,
		searchSynonymID uuid.UUID,
	) error
	FindSearchMisses(
		ctx context.Context,
		request *models.SearchMissFilter,
	) ([]*models.SearchMiss, *models.Pagination, error)
	RecordSearchMiss(
		ctx context.Context,
		keyword string,
	) error
	DeleteSearchMiss(
		ctx context.Context,
		tx pgx.Tx,
		searchMissID uuid.UUID,
	) error
}

type searchService struct {
	searchSynonymRepository repositories.SearchSynonymRepository
	searchMissRepository    repositories.SearchMissRepository
	searchHistoryRepository repositories.SearchHistoryRepository
}

func NewSearchService(
	searchSynonymRepository repositories.SearchSynonymRepository,
	searchMissRepository repositories.SearchMissRepository,
	searchHistoryRepository repositories.SearchHistoryRepository,
) SearchService {
	return &searchService{
		searchSynonymRepository: searchSynonymRepository,
		searchMissRepository:    searchMissRepository,
		searchHistoryRepository: searchHistoryRepository,
	}
}

func (q *searchService) RecordSearchHistory(
	ctx context.Context,
	userID uuid.UUID,
	keyword string,
) error {
	ctxt := "SearchService-RecordSearchHistory"
	keyword = models.NormalizeProductKeyword(keyword)
	if keyword == "" {
		return nil
	}
	err := q.searchHistoryRepository.RecordSearch(ctx, userID, keyword, models.NanoTime{Time: time.Now()})
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrRecordSearch")
	}
	return err
}

func (q *searchService) FindSearchHistories(
	ctx context.Context,
	userID uuid.UUID,
) ([]*models.SearchHistory, error) {
	ctxt := "SearchService-FindSearchHistories"
	response, err := q.searchHistoryRepository.FindSearchHistories(ctx, userID, models.SearchHistoryLimit)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindSearchHistories")
	}
	return response, err
}

func (q *searchService) DeleteSearchHistory(
	ctx context.Context,
	userID,
	searchHistoryID uuid.UUID,
) error {
	ctxt := "SearchService-DeleteSearchHistory"
	err := q.searchHistoryRepository.DeleteSearchHistory(ctx, userID, searchHistoryID)
	if err != nil && !errors.Is(err, models.ErrSearchHistoryNotFound) {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrDeleteSearchHistory")
	}
	return err
}

func (q *searchService) ClearSearchHistories(
	ctx context.Context,
	userID uuid.UUID,
) error {
	ctxt := "SearchService-ClearSearchHistories"
	if _, err := q.searchHistoryRepository.DeleteUserSearchHistories(ctx, nil, userID); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrDeleteUserSearchHistories")
		return err
	}
	return nil
}

// CleanUpSearchHistories deletes the searches not repeated for models.SearchHistoryRetentionMonths (daily)
func (q *searchService) CleanUpSearchHistories(ctx context.Context) (int64, error) {
	ctxt := "SearchService-CleanUpSearchHistories"
	count, err := q.searchHistoryRepository.DeleteSearchHistoriesBefore(
		ctx,
		models.NanoTime{Time: time.Now().AddDate(0, -models.SearchHistoryRetentionMonths, 0)},
	)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrDeleteSearchHistoriesBefore")
	}
	return count, err
}

func (q *searchService) FindSearchSynonyms(
	ctx context.Context,
	request *models.SearchSynonymFilter,
) ([]*models.SearchSynonym, *models.Pagination, error) {
	ctxt := "SearchService-FindSearchSynonyms"
	rows, total, pages, err := q.searchSynonymRepository.FindSearchSynonyms(ctx, request)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindSearchSynonyms")
		return nil, nil, err
	}
	pagination, err := models.NewPagination(
		total,
		pages,
		request.Limit,
		request.Page,
		request.PaginationURL,
		request.UrlValues,
	)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrNewPagination")
		return nil, nil, err
	}
	return rows, pagination, nil
}

func (q *searchService) FindSearchSynonym(
	ctx context.Context,
	request *models.SearchSynonymFilter,
) (*models.SearchSynonym, error) {
	ctxt := "SearchService-FindSearchSynonym"
	response, err := q.searchSynonymRepository.FindSearchSynonym(ctx, request)
	if err != nil && !errors.Is(err, models.ErrSearchSynonymNotFound) {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindSearchSynonym")
	}
	return response, err
}

func (q *searchService) SaveSearchSynonym(
	ctx context.Context,
	tx pgx.Tx,
	request *models.SearchSynonym,
) (response *models.SearchSynonym, err error) {
	ctxt := "SearchService-SaveSearchSynonym"
	filter := models.NewSearchSynonymFilter().WithWords(request.Words...)
	if !request.New() {
		filter.WithExcludedSearchSynonymIDs(request.ID)
	}
	other, err := q.searchSynonymRepository.FindSearchSynonym(ctx, filter)
	if err != nil && !errors.Is(err, models.ErrSearchSynonymNotFound) {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindSearchSynonym")
		return nil, err
	}
	if other != nil {
		for _, word := range request.Words {
			if slices.Contains(other.Words, word) {
				return nil, fmt.Errorf("words: %q is already in another group", word)
			}
		}
	}
	if request.New() {
		if response, err = q.searchSynonymRepository.CreateSearchSynonym(ctx, tx, request); err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCreateSearchSynonym")
			return nil, err
		}
	} else if response, err = q.searchSynonymRepository.UpdateSearchSynonym(ctx, tx, request); err != nil {
		if !errors.Is(err, models.ErrSearchSynonymNotFound) {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrUpdateSearchSynonym")
		}
		return nil, err
	}
	if err = q.searchMissRepository.DeleteSearchMissesByKeywords(ctx, tx, response.Words); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrDeleteSearchMissesByKeywords")
		return nil, err
	}
	return response, nil
}

func (q *searchService) DeleteSearchSynonym(
	ctx context.Context,
	tx pgx.Tx,
	searchSynonymID uuid.UUID,
) error {
	ctxt := "SearchService-DeleteSearchSynonym"
	err := q.searchSynonymRepository.DeleteSearchSynonym(ctx, tx, searchSynonymID)
	if err != nil && !errors.Is(err, models.ErrSearchSynonymNotFound) {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrDeleteSearchSynonym")
	}
	return err
}

func (q *searchService) FindSearchMisses(
	ctx context.Context,
	request *models.SearchMissFilter,
) ([]*models.SearchMiss, *models.Pagination, error) {
	ctxt := "SearchService-FindSearchMisses"
	rows, total, pages, err := q.searchMissRepository.FindSearchMisses(ctx, request)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindSearchMisses")
		return nil, nil, err
	}
	pagination, err := models.NewPagination(
		total,
		pages,
		request.Limit,
		request.Page,
		request.PaginationURL,
		request.UrlValues,
	)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrNewPagination")
		return nil, nil, err
	}
	return rows, pagination, nil
}

func (q *searchService) RecordSearchMiss(
	ctx context.Context,
	keyword string,
) error {
	ctxt := "SearchService-RecordSearchMiss"
	keyword = models.NormalizeProductKeyword(keyword)
	if keyword == "" {
		return nil
	}
	err := q.searchMissRepository.RecordSearchMiss(ctx, keyword, models.NanoTime{Time: time.Now()})
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrRecordSearchMiss")
	}
	return err
}

func (q *searchService) DeleteSearchMiss(
	ctx context.Context,
	tx pgx.Tx,
	searchMissID uuid.UUID,
) error {
	ctxt := "SearchService-DeleteSearchMiss"
	err := q.searchMissRepository.DeleteSearchMiss(ctx, tx, searchMissID)
	if err != nil && !errors.Is(err, models.ErrSearchMissNotFound) {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrDeleteSearchMiss")
	}
	return err
}

func (q *searchService) CleanUpSearchMisses(ctx context.Context) (int64, error) {
	ctxt := "SearchService-CleanUpSearchMisses"
	count, err := q.searchMissRepository.DeleteSearchMissesBefore(
		ctx,
		models.NanoTime{Time: time.Now().AddDate(0, 0, -models.SearchMissRetentionDays)},
	)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrDeleteSearchMissesBefore")
	}
	return count, err
}
