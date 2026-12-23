package models

import (
	"errors"
	"fmt"
	"net/url"
	"slices"
	"strings"
	"uuid"

	"github.com/roysitumorang/laukpauk/helper"
)

var ErrSearchSynonymNotFound = errors.New("search synonym not found")
var ErrSearchMissNotFound = errors.New("search miss not found")
var MapSearchSynonymSortings = map[string]struct{}{
	SortingFieldID: {},
}

// sort_by values of search misses: searches (most searched first when desc) and last_searched_at
var MapSearchMissSortings = map[string]struct{}{
	SortingFieldID:     {},
	"searches":         {},
	"last_searched_at": {},
}

var DefaultSearchMissSortBy = Sorting{
	Field:     "searches",
	Direction: SortingDirectionDesc,
}

const (
	// MinSearchSynonymWords and MaxSearchSynonymWords bound the words of a group
	MinSearchSynonymWords = 2
	MaxSearchSynonymWords = 10
	// MaxSearchSynonymWordWords caps the words of one entry ("daging sapi" is 2)
	MaxSearchSynonymWordWords = 3
	// MaxProductKeywordVariants caps the other keywords a search also matches through synonyms
	MaxProductKeywordVariants = 10
)

// SearchSynonym is a group of words a buyer may search for the same thing: a product search with one of them also
// matches the others
type SearchSynonym struct {
	RowNo int64 `db:"-" json:"-"`
	// id (uuid v7: sorts by creation time)
	ID uuid.UUID `json:"id" example:"01a28efa-0d98-7e84-b68f-9db74be11c82"`
	// words searched as each other
	Words []string `json:"words" example:"kol,kubis"`
	// the seller who created it
	CreatedBy uuid.UUID `json:"created_by" example:"01a28efa-e842-722b-b2f9-ddc3edab080d"`
	// when it was created
	CreatedAt NanoTime `json:"created_at" example:"2026-12-19T03:15:00Z"`
	// the seller who last changed it
	UpdatedBy uuid.UUID `json:"updated_by" example:"01a28efa-e842-722b-b2f9-ddc3edab080d"`
	// when it last changed
	UpdatedAt NanoTime `json:"updated_at" example:"2026-12-19T03:15:00Z"`
}

// Validate normalizes the words like a search keyword and drops duplicates
func (q *SearchSynonym) Validate() error {
	var words []string
	for _, word := range q.Words {
		word = NormalizeProductKeyword(word)
		if word == "" || slices.Contains(words, word) {
			continue
		}
		if len(strings.Fields(word)) > MaxSearchSynonymWordWords {
			return fmt.Errorf("words: %q has more than %d words", word, MaxSearchSynonymWordWords)
		}
		words = append(words, word)
	}
	if len(words) < MinSearchSynonymWords {
		return fmt.Errorf("words: requires at least %d different words", MinSearchSynonymWords)
	}
	if len(words) > MaxSearchSynonymWords {
		return fmt.Errorf("words: at most %d words", MaxSearchSynonymWords)
	}
	q.Words = words
	return nil
}

func (q *SearchSynonym) New() bool {
	return q.ID.Compare(uuid.Nil()) == 0
}

// SearchMiss is a buyer product search that found nothing
type SearchMiss struct {
	RowNo int64 `db:"-" json:"-"`
	// id (uuid v7: sorts by creation time)
	ID uuid.UUID `json:"id" example:"01a28efa-0d98-7e84-b68f-9db74be11c82"`
	// the search, normalized
	Keyword string `json:"keyword" example:"bayam"`
	// how many times
	Searches int64 `json:"searches" example:"3"`
	// first time
	FirstSearchedAt NanoTime `json:"first_searched_at" example:"2026-12-19T03:15:00Z"`
	// last time
	LastSearchedAt NanoTime `json:"last_searched_at" example:"2026-12-19T03:15:00Z"`
}

type SearchSynonymFilter struct {
	SearchSynonymIDs,
	ExcludedSearchSynonymIDs []uuid.UUID
	// Words matches the groups holding any of them
	Words []string
	Keyword,
	PaginationURL string
	Sortings    []Sorting
	MapSortings Map
	Limit,
	Page int64
	UrlValues url.Values
}

func NewSearchSynonymFilter() *SearchSynonymFilter {
	return &SearchSynonymFilter{
		MapSortings: NewMap(),
		UrlValues:   url.Values{},
	}
}

func (q *SearchSynonymFilter) WithSearchSynonymIDs(searchSynonymIDs ...uuid.UUID) *SearchSynonymFilter {
	q.SearchSynonymIDs = searchSynonymIDs
	return q
}

func (q *SearchSynonymFilter) WithExcludedSearchSynonymIDs(excludedSearchSynonymIDs ...uuid.UUID) *SearchSynonymFilter {
	q.ExcludedSearchSynonymIDs = excludedSearchSynonymIDs
	return q
}

func (q *SearchSynonymFilter) WithWords(words ...string) *SearchSynonymFilter {
	q.Words = words
	return q
}

func (q *SearchSynonymFilter) WithKeyword(keyword string) *SearchSynonymFilter {
	q.Keyword = keyword
	return q
}

func (q *SearchSynonymFilter) WithPaginationURL(paginationURL string) *SearchSynonymFilter {
	q.PaginationURL = paginationURL
	return q
}

func (q *SearchSynonymFilter) WithSortings(sortings ...Sorting) *SearchSynonymFilter {
	q.Sortings = sortings
	q.MapSortings.Clear()
	for _, sorting := range sortings {
		q.MapSortings.Push(strings.ToLower(helper.Sprintf("%s:%s", sorting.Field, sorting.Direction)), struct{}{})
	}
	return q
}

func (q *SearchSynonymFilter) WithLimit(limit int64) *SearchSynonymFilter {
	q.Limit = limit
	return q
}

func (q *SearchSynonymFilter) WithPage(page int64) *SearchSynonymFilter {
	q.Page = page
	return q
}

func (q *SearchSynonymFilter) WithUrlValues(urlValues url.Values) *SearchSynonymFilter {
	q.UrlValues = urlValues
	return q
}

type SearchMissFilter struct {
	SearchMissIDs []uuid.UUID
	Keywords      []string
	Keyword,
	PaginationURL string
	Sortings    []Sorting
	MapSortings Map
	Limit,
	Page int64
	UrlValues url.Values
}

func NewSearchMissFilter() *SearchMissFilter {
	return &SearchMissFilter{
		MapSortings: NewMap(),
		UrlValues:   url.Values{},
	}
}

func (q *SearchMissFilter) WithSearchMissIDs(searchMissIDs ...uuid.UUID) *SearchMissFilter {
	q.SearchMissIDs = searchMissIDs
	return q
}

func (q *SearchMissFilter) WithKeywords(keywords ...string) *SearchMissFilter {
	q.Keywords = keywords
	return q
}

func (q *SearchMissFilter) WithKeyword(keyword string) *SearchMissFilter {
	q.Keyword = keyword
	return q
}

func (q *SearchMissFilter) WithPaginationURL(paginationURL string) *SearchMissFilter {
	q.PaginationURL = paginationURL
	return q
}

func (q *SearchMissFilter) WithSortings(sortings ...Sorting) *SearchMissFilter {
	q.Sortings = sortings
	q.MapSortings.Clear()
	for _, sorting := range sortings {
		q.MapSortings.Push(strings.ToLower(helper.Sprintf("%s:%s", sorting.Field, sorting.Direction)), struct{}{})
	}
	return q
}

func (q *SearchMissFilter) WithLimit(limit int64) *SearchMissFilter {
	q.Limit = limit
	return q
}

func (q *SearchMissFilter) WithPage(page int64) *SearchMissFilter {
	q.Page = page
	return q
}

func (q *SearchMissFilter) WithUrlValues(urlValues url.Values) *SearchMissFilter {
	q.UrlValues = urlValues
	return q
}

// ProductKeywordVariants returns the other keywords a search for keyword also matches: keyword with one of its phrases
// (up to MaxSearchSynonymWordWords words) replaced by another word of that phrase's group, at most
// MaxProductKeywordVariants. groups are the synonym groups holding any phrase of keyword (see ProductKeywordPhrases).
func ProductKeywordVariants(keyword string, groups []*SearchSynonym) []string {
	words := strings.Fields(keyword)
	var variants []string
	for size := min(MaxSearchSynonymWordWords, len(words)); size > 0; size-- {
		for start := 0; start+size <= len(words); start++ {
			phrase := strings.Join(words[start:start+size], " ")
			for _, group := range groups {
				if !slices.Contains(group.Words, phrase) {
					continue
				}
				for _, word := range group.Words {
					if word == phrase {
						continue
					}
					parts := append(append(slices.Clone(words[:start]), word), words[start+size:]...)
					variant := strings.Join(parts, " ")
					if variant == keyword || slices.Contains(variants, variant) {
						continue
					}
					if variants = append(variants, variant); len(variants) == MaxProductKeywordVariants {
						return variants
					}
				}
			}
		}
	}
	return variants
}

// ProductKeywordPhrases returns the phrases of keyword a synonym group may hold: every run of up to
// MaxSearchSynonymWordWords consecutive words
func ProductKeywordPhrases(keyword string) []string {
	words := strings.Fields(keyword)
	var phrases []string
	for size := min(MaxSearchSynonymWordWords, len(words)); size > 0; size-- {
		for start := 0; start+size <= len(words); start++ {
			if phrase := strings.Join(words[start:start+size], " "); !slices.Contains(phrases, phrase) {
				phrases = append(phrases, phrase)
			}
		}
	}
	return phrases
}

const (
	// SearchHistoryRetentionMonths is how long a buyer's search is kept after its last search
	SearchHistoryRetentionMonths = 12
	// SearchMissRetentionDays is how long a search that found nothing stays in the seller's report after it was last
	// searched: older ones were typos or one-offs nobody repeats
	SearchMissRetentionDays = 90
	// SearchHistoryLimit is how many of a buyer's last searches the app gets
	SearchHistoryLimit = 20
)

var ErrSearchHistoryNotFound = errors.New("search history not found")

// SearchHistory is a signed-in buyer's product search, by its normalized keyword
type SearchHistory struct {
	// id (uuid v7: sorts by creation time)
	ID uuid.UUID `json:"id" example:"01a28efa-0d98-7e84-b68f-9db74be11c82"`
	// the search, normalized
	Keyword string `json:"keyword" example:"bayam"`
	// how many times
	Searches int64 `json:"searches" example:"3"`
	// last time
	LastSearchedAt NanoTime `json:"last_searched_at" example:"2026-12-19T03:15:00Z"`
}
