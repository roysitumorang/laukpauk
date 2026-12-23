package models

import (
	"errors"
	"net/url"
	"strings"
	"uuid"

	"github.com/roysitumorang/laukpauk/helper"
)

var ErrProductCategoryNotFound = errors.New("product category not found")
var ErrUniqueProductCategoryNameViolation = errors.New("name: already exists")
var MapProductCategorySortings = map[string]struct{}{
	SortingFieldID:   {},
	SortingFieldName: {},
}

const SortProductCategoriesByID = "id"
const SortProductCategoriesByName = "name"

type ProductCategory struct {
	RowNo int64 `db:"-" json:"-"`
	// id (uuid v7: sorts by creation time)
	ID uuid.UUID `json:"id" example:"01a28efa-0d98-7e84-b68f-9db74be11c82"`
	// 0 active, 1 deleted (soft deletion: deleted rows leave every list)
	RecordStatus RecordStatus `json:"record_status"`
	// name
	Name string `json:"name" example:"Ayam Potong Segar"`
	// free text shown to buyers
	Description string `json:"description" example:"Ayam broiler dipotong 8, dikemas di hari pengiriman."`
	// photo file name; photo_url is its full URL
	Photo string `json:"photo" example:"01a28efa-e856-7a4a-a63f-c09049acf039.webp"`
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

func (q *ProductCategory) Validate() error {
	if q.Name = strings.TrimSpace(q.Name); q.Name == "" {
		return errors.New("name: is required")
	}
	if q.Photo = strings.TrimSpace(q.Photo); q.Photo == "" {
		return errors.New("photo: is required")
	}
	return nil
}

func (q *ProductCategory) New() bool {
	return q.ID.Compare(uuid.Nil()) == 0
}

func (q *ProductCategory) SetPhoto(photo string) *ProductCategory {
	q.Photo = photo
	return q
}

func (q *ProductCategory) PhotoPath(baseURLs ...string) string {
	return helper.PhotoPath(q.Photo, baseURLs...)
}

type ProductCategoryFilter struct {
	ProductCategoryIDs,
	ExcludedProductCategoryIDs []uuid.UUID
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

func NewProductCategoryFilter() *ProductCategoryFilter {
	return &ProductCategoryFilter{
		MapSortings: NewMap(),
		UrlValues:   url.Values{},
	}
}

func (q *ProductCategoryFilter) WithProductCategoryIDs(productCategoryIDs ...uuid.UUID) *ProductCategoryFilter {
	q.ProductCategoryIDs = productCategoryIDs
	return q
}

func (q *ProductCategoryFilter) WithExcludedProductCategoryIDs(excludedProductCategoryIDs ...uuid.UUID) *ProductCategoryFilter {
	q.ExcludedProductCategoryIDs = excludedProductCategoryIDs
	return q
}

func (q *ProductCategoryFilter) WithRecordStatuses(recordStatuses ...RecordStatus) *ProductCategoryFilter {
	q.RecordStatuses = recordStatuses
	return q
}

func (q *ProductCategoryFilter) WithNames(names ...string) *ProductCategoryFilter {
	q.Names = names
	return q
}

func (q *ProductCategoryFilter) WithKeyword(keyword string) *ProductCategoryFilter {
	q.Keyword = keyword
	return q
}

func (q *ProductCategoryFilter) WithPaginationURL(paginationURL string) *ProductCategoryFilter {
	q.PaginationURL = paginationURL
	return q
}

func (q *ProductCategoryFilter) WithSortings(sortings ...Sorting) *ProductCategoryFilter {
	q.Sortings = sortings
	q.MapSortings.Clear()
	for _, sorting := range sortings {
		q.MapSortings.Push(strings.ToLower(helper.Sprintf("%s:%s", sorting.Field, sorting.Direction)), struct{}{})
	}
	return q
}

func (q *ProductCategoryFilter) WithLimit(limit int64) *ProductCategoryFilter {
	q.Limit = limit
	return q
}

func (q *ProductCategoryFilter) WithPage(page int64) *ProductCategoryFilter {
	q.Page = page
	return q
}

func (q *ProductCategoryFilter) WithUrlValues(urlValues url.Values) *ProductCategoryFilter {
	q.UrlValues = urlValues
	return q
}
