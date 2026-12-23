package services

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"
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
	keyword = models.NormalizeProductKeyword(keyword)
	if keyword == "" {
		return nil
	}
	return q.searchHistoryRepository.RecordSearch(ctx, userID, keyword, models.NanoTime{Time: time.Now()})
}

func (q *searchService) FindSearchHistories(
	ctx context.Context,
	userID uuid.UUID,
) ([]*models.SearchHistory, error) {
	return q.searchHistoryRepository.FindSearchHistories(ctx, userID, models.SearchHistoryLimit)
}

func (q *searchService) DeleteSearchHistory(
	ctx context.Context,
	userID,
	searchHistoryID uuid.UUID,
) error {
	return q.searchHistoryRepository.DeleteSearchHistory(ctx, userID, searchHistoryID)
}

func (q *searchService) ClearSearchHistories(
	ctx context.Context,
	userID uuid.UUID,
) error {
	if _, err := q.searchHistoryRepository.DeleteUserSearchHistories(ctx, nil, userID); err != nil {
		return err
	}
	return nil
}

// CleanUpSearchHistories deletes the searches not repeated for models.SearchHistoryRetentionMonths (daily)
func (q *searchService) CleanUpSearchHistories(ctx context.Context) (int64, error) {
	return q.searchHistoryRepository.DeleteSearchHistoriesBefore(
		ctx,
		models.NanoTime{Time: time.Now().AddDate(0, -models.SearchHistoryRetentionMonths, 0)},
	)
}

func (q *searchService) FindSearchSynonyms(
	ctx context.Context,
	request *models.SearchSynonymFilter,
) ([]*models.SearchSynonym, *models.Pagination, error) {
	rows, total, pages, err := q.searchSynonymRepository.FindSearchSynonyms(ctx, request)
	if err != nil {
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
		return nil, nil, err
	}
	return rows, pagination, nil
}

func (q *searchService) FindSearchSynonym(
	ctx context.Context,
	request *models.SearchSynonymFilter,
) (*models.SearchSynonym, error) {
	return q.searchSynonymRepository.FindSearchSynonym(ctx, request)
}

func (q *searchService) SaveSearchSynonym(
	ctx context.Context,
	tx pgx.Tx,
	request *models.SearchSynonym,
) (response *models.SearchSynonym, err error) {
	filter := models.NewSearchSynonymFilter().WithWords(request.Words...)
	if !request.New() {
		filter.WithExcludedSearchSynonymIDs(request.ID)
	}
	other, err := q.searchSynonymRepository.FindSearchSynonym(ctx, filter)
	if err != nil && !errors.Is(err, models.ErrSearchSynonymNotFound) {
		return nil, err
	}
	if err == nil {
		for _, word := range request.Words {
			if slices.Contains(other.Words, word) {
				return nil, fmt.Errorf("words: %q is already in another group", word)
			}
		}
	}
	if request.New() {
		if response, err = q.searchSynonymRepository.CreateSearchSynonym(ctx, tx, request); err != nil {
			return nil, err
		}
	} else if response, err = q.searchSynonymRepository.UpdateSearchSynonym(ctx, tx, request); err != nil {
		return nil, err
	}
	if err = q.searchMissRepository.DeleteSearchMissesByKeywords(ctx, tx, response.Words); err != nil {
		return nil, err
	}
	return response, nil
}

func (q *searchService) DeleteSearchSynonym(
	ctx context.Context,
	tx pgx.Tx,
	searchSynonymID uuid.UUID,
) error {
	return q.searchSynonymRepository.DeleteSearchSynonym(ctx, tx, searchSynonymID)
}

func (q *searchService) FindSearchMisses(
	ctx context.Context,
	request *models.SearchMissFilter,
) ([]*models.SearchMiss, *models.Pagination, error) {
	rows, total, pages, err := q.searchMissRepository.FindSearchMisses(ctx, request)
	if err != nil {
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
		return nil, nil, err
	}
	return rows, pagination, nil
}

func (q *searchService) RecordSearchMiss(
	ctx context.Context,
	keyword string,
) error {
	keyword = models.NormalizeProductKeyword(keyword)
	if keyword == "" {
		return nil
	}
	return q.searchMissRepository.RecordSearchMiss(ctx, keyword, models.NanoTime{Time: time.Now()})
}

func (q *searchService) DeleteSearchMiss(
	ctx context.Context,
	tx pgx.Tx,
	searchMissID uuid.UUID,
) error {
	return q.searchMissRepository.DeleteSearchMiss(ctx, tx, searchMissID)
}

func (q *searchService) CleanUpSearchMisses(ctx context.Context) (int64, error) {
	return q.searchMissRepository.DeleteSearchMissesBefore(
		ctx,
		models.NanoTime{Time: time.Now().AddDate(0, 0, -models.SearchMissRetentionDays)},
	)
}
