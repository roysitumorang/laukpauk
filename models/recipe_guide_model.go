package models

import (
	"errors"
	"net/url"
	"strings"
	"uuid"

	"github.com/roysitumorang/laukpauk/helper"
)

var ErrRecipeGuideNotFound = errors.New("recipe guide not found")
var MapRecipeGuideSortings = map[string]struct{}{
	SortingFieldID: {},
}

type RecipeGuide struct {
	RowNo int64 `db:"-" json:"-"`
	// id (uuid v7: sorts by creation time)
	ID uuid.UUID `json:"id" example:"01a28efa-0d98-7e84-b68f-9db74be11c82"`
	// 0 active, 1 deleted (soft deletion: deleted rows leave every list)
	RecordStatus RecordStatus `json:"record_status"`
	// the recipe
	RecipeID uuid.UUID `json:"recipe_id" example:"01a28ee8-8cd6-72bc-8d03-c41e10f77564"`
	// one step
	Instruction string `json:"instruction" example:"Rebus ayam hingga empuk."`
	// the seller who created it
	CreatedBy uuid.UUID `json:"created_by" example:"01a28efa-e842-722b-b2f9-ddc3edab080d"`
	// when it was created
	CreatedAt NanoTime `json:"created_at" example:"2026-12-19T03:15:00Z"`
	// the seller who last changed it
	UpdatedBy uuid.UUID `json:"updated_by" example:"01a28efa-e842-722b-b2f9-ddc3edab080d"`
	// when it last changed
	UpdatedAt NanoTime `json:"updated_at" example:"2026-12-19T03:15:00Z"`
	// the seller who deleted it
	DeletedBy *uuid.UUID `json:"deleted_by"`
	// when it was deleted; null while active
	DeletedAt *NanoTime `json:"deleted_at"`
	// why it was deleted
	DeletionReason *string `json:"deletion_reason"`
}

func (q *RecipeGuide) Validate() error {
	if q.RecipeID.Compare(uuid.Nil()) == 0 {
		return errors.New("recipe_id: is required")
	}
	if q.Instruction = strings.TrimSpace(q.Instruction); q.Instruction == "" {
		return errors.New("instruction: is required")
	}
	return nil
}

func (q *RecipeGuide) New() bool {
	return q.ID.Compare(uuid.Nil()) == 0
}

type RecipeGuideFilter struct {
	RecipeIDs,
	RecipeGuideIDs,
	ExcludedRecipeGuideIDs []uuid.UUID
	RecordStatuses []RecordStatus
	PaginationURL  string
	Sortings       []Sorting
	MapSortings    Map
	Limit,
	Page int64
	UrlValues url.Values
}

func NewRecipeGuideFilter() *RecipeGuideFilter {
	return &RecipeGuideFilter{
		MapSortings: NewMap(),
		UrlValues:   url.Values{},
	}
}

func (q *RecipeGuideFilter) WithRecipeIDs(recipeIDs ...uuid.UUID) *RecipeGuideFilter {
	q.RecipeIDs = recipeIDs
	return q
}

func (q *RecipeGuideFilter) WithRecipeGuideIDs(recipeGuideIDs ...uuid.UUID) *RecipeGuideFilter {
	q.RecipeGuideIDs = recipeGuideIDs
	return q
}

func (q *RecipeGuideFilter) WithExcludedRecipeGuideIDs(excludedRecipeGuideIDs ...uuid.UUID) *RecipeGuideFilter {
	q.ExcludedRecipeGuideIDs = excludedRecipeGuideIDs
	return q
}

func (q *RecipeGuideFilter) WithRecordStatuses(recordStatuses ...RecordStatus) *RecipeGuideFilter {
	q.RecordStatuses = recordStatuses
	return q
}

func (q *RecipeGuideFilter) WithPaginationURL(paginationURL string) *RecipeGuideFilter {
	q.PaginationURL = paginationURL
	return q
}

func (q *RecipeGuideFilter) WithSortings(sortings ...Sorting) *RecipeGuideFilter {
	q.Sortings = sortings
	q.MapSortings.Clear()
	for _, sorting := range sortings {
		q.MapSortings.Push(strings.ToLower(helper.Sprintf("%s:%s", sorting.Field, sorting.Direction)), struct{}{})
	}
	return q
}

func (q *RecipeGuideFilter) WithLimit(limit int64) *RecipeGuideFilter {
	q.Limit = limit
	return q
}

func (q *RecipeGuideFilter) WithPage(page int64) *RecipeGuideFilter {
	q.Page = page
	return q
}

func (q *RecipeGuideFilter) WithUrlValues(urlValues url.Values) *RecipeGuideFilter {
	q.UrlValues = urlValues
	return q
}
