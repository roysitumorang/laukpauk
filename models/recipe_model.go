package models

import (
	"errors"
	"net/url"
	"strings"
	"uuid"

	"github.com/roysitumorang/laukpauk/helper"
)

var ErrRecipeNotFound = errors.New("recipe message not found")
var ErrUniqueRecipeNameViolation = errors.New("name: already exists")
var MapRecipeSortings = map[string]struct{}{
	SortingFieldID:   {},
	SortingFieldName: {},
}

type Recipe struct {
	RowNo int64 `db:"-" json:"-"`
	// id (uuid v7: sorts by creation time)
	ID uuid.UUID `json:"id" example:"01a28efa-0d98-7e84-b68f-9db74be11c82"`
	// 0 active, 1 deleted (soft deletion: deleted rows leave every list)
	RecordStatus RecordStatus `json:"record_status"`
	// photo file name; photo_url is its full URL
	Photo string  `json:"photo" example:"01a28efa-e856-7a4a-a63f-c09049acf039.webp"`
	Name  *string `json:"name" example:"Sop Ayam Kampung"`
	// its name before deletion (the name is freed)
	DeletedName *string `json:"deleted_name"`
	// free text shown to buyers
	Description   string `json:"description" example:"Ayam broiler dipotong 8, dikemas di hari pengiriman."`
	InstagramLink string `json:"instagram_link" example:"https://www.instagram.com/p/xyz"`
	FacebookLink  string `json:"facebook_link" example:""`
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
	// its steps (detail)
	Guides []*RecipeGuide `db:"-" json:"guides,omitempty"`
	// its ingredients (detail)
	Items []*RecipeItem `db:"-" json:"items,omitempty"`
}

func (q *Recipe) Validate() error {
	if q.Name != nil {
		if *q.Name = strings.TrimSpace(*q.Name); *q.Name == "" {
			q.Name = nil
		}
	}
	if q.Name == nil {
		return errors.New("name: is required")
	}
	if q.InstagramLink = strings.TrimSpace(q.InstagramLink); q.InstagramLink == "" {
		return errors.New("instagram_link: is required")
	}
	_, err := url.ParseRequestURI(q.InstagramLink)
	if err != nil {
		return errors.New("instagram_link: is invalid")
	}
	if q.FacebookLink = strings.TrimSpace(q.FacebookLink); q.FacebookLink == "" {
		return errors.New("facebook_link: is required")
	}
	if _, err = url.ParseRequestURI(q.FacebookLink); err != nil {
		return errors.New("facebook_link: is invalid")
	}
	q.Description = strings.TrimSpace(q.Description)
	if q.Photo = strings.TrimSpace(q.Photo); q.Photo == "" {
		return errors.New("photo: is required")
	}
	return nil
}

func (q *Recipe) New() bool {
	return q.ID.Compare(uuid.Nil()) == 0
}

func (q *Recipe) SetPhoto(photo string) *Recipe {
	q.Photo = photo
	return q
}

func (q *Recipe) PhotoPath(baseURLs ...string) string {
	return helper.PhotoPath(q.Photo, baseURLs...)
}

type RecipeFilter struct {
	RecipeIDs,
	ExcludedRecipeIDs []uuid.UUID
	RecordStatuses []RecordStatus
	Names          []string
	Keyword,
	PaginationURL string
	Sortings    []Sorting
	MapSortings Map
	Limit,
	Page int64
	UrlValues url.Values
}

func NewRecipeFilter() *RecipeFilter {
	return &RecipeFilter{
		MapSortings: NewMap(),
		UrlValues:   url.Values{},
	}
}

func (q *RecipeFilter) WithRecipeIDs(recipeIDs ...uuid.UUID) *RecipeFilter {
	q.RecipeIDs = recipeIDs
	return q
}

func (q *RecipeFilter) WithExcludedRecipeIDs(excludedRecipeIDs ...uuid.UUID) *RecipeFilter {
	q.ExcludedRecipeIDs = excludedRecipeIDs
	return q
}

func (q *RecipeFilter) WithRecordStatuses(recordStatuses ...RecordStatus) *RecipeFilter {
	q.RecordStatuses = recordStatuses
	return q
}

func (q *RecipeFilter) WithNames(names ...string) *RecipeFilter {
	q.Names = names
	return q
}

func (q *RecipeFilter) WithKeyword(keyword string) *RecipeFilter {
	q.Keyword = keyword
	return q
}

func (q *RecipeFilter) WithPaginationURL(paginationURL string) *RecipeFilter {
	q.PaginationURL = paginationURL
	return q
}

func (q *RecipeFilter) WithSortings(sortings ...Sorting) *RecipeFilter {
	q.Sortings = sortings
	q.MapSortings.Clear()
	for _, sorting := range sortings {
		q.MapSortings.Push(strings.ToLower(helper.Sprintf("%s:%s", sorting.Field, sorting.Direction)), struct{}{})
	}
	return q
}

func (q *RecipeFilter) WithLimit(limit int64) *RecipeFilter {
	q.Limit = limit
	return q
}

func (q *RecipeFilter) WithPage(page int64) *RecipeFilter {
	q.Page = page
	return q
}

func (q *RecipeFilter) WithUrlValues(urlValues url.Values) *RecipeFilter {
	q.UrlValues = urlValues
	return q
}
