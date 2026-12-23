package models

import (
	"errors"
	"net/url"
	"strings"
	"uuid"

	"github.com/roysitumorang/laukpauk/helper"
)

var ErrRecipeItemNotFound = errors.New("recipe item not found")
var ErrUniqueRecipeItemProductIdViolation = errors.New("product_id: already exists")
var MapRecipeItemSortings = map[string]struct{}{
	SortingFieldID: {},
}

type RecipeItem struct {
	RowNo int64 `db:"-" json:"-"`
	// id (uuid v7: sorts by creation time)
	ID uuid.UUID `json:"id" example:"01a28efa-0d98-7e84-b68f-9db74be11c82"`
	// 0 active, 1 deleted (soft deletion: deleted rows leave every list)
	RecordStatus RecordStatus `json:"record_status"`
	// the recipe
	RecipeID uuid.UUID `json:"recipe_id" example:"01a28ee8-8cd6-72bc-8d03-c41e10f77564"`
	// the product
	ProductID uuid.UUID `json:"product_id" example:"01a28efa-e842-722b-b2f9-ddc3edab080d"`
	// the product's name, copied
	ProductName string `json:"product_name" example:"Ayam Potong Segar"`
	// the product's photo file name, copied (product_photo_url is its URL)
	ProductPhoto string `json:"product_photo" example:"01a28efa-e856-7a4a-a63f-c09049acf039.webp"`
	// whether the product can be ordered now
	ProductReadyStock bool `json:"product_ready_stock" example:"true"`
	// the variant
	ProductVariantID uuid.UUID `json:"product_variant_id" example:"01a28efa-0d98-7e84-b68f-9db74be11c82"`
	// the variant's unit
	ProductVariantStockUnit string `json:"product_variant_stock_unit" example:"1 kg"`
	// units
	Quantity int64  `json:"quantity" example:"2"`
	Note     string `json:"note" example:"Potong dadu"`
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

func (q *RecipeItem) Validate() error {
	if q.RecipeID.Compare(uuid.Nil()) == 0 {
		return errors.New("recipe_id: is required")
	}
	if q.ProductVariantID.Compare(uuid.Nil()) == 0 {
		return errors.New("product_variant_id: is required")
	}
	if q.Quantity < 1 {
		return errors.New("quantity: is required")
	}
	q.Note = strings.TrimSpace(q.Note)
	return nil
}

func (q *RecipeItem) New() bool {
	return q.ID.Compare(uuid.Nil()) == 0
}

func (q *RecipeItem) ProductPhotoPath(baseURLs ...string) string {
	return helper.PhotoPath(q.ProductPhoto, baseURLs...)
}

type RecipeItemFilter struct {
	RecipeIDs,
	ProductIDs,
	ProductVariantIDs,
	RecipeItemIDs,
	ExcludedRecipeItemIDs []uuid.UUID
	ProductReadyStock *bool
	RecordStatuses    []RecordStatus
	PaginationURL     string
	Sortings          []Sorting
	MapSortings       Map
	Limit,
	Page int64
	UrlValues url.Values
}

func NewRecipeItemFilter() *RecipeItemFilter {
	return &RecipeItemFilter{
		MapSortings: NewMap(),
		UrlValues:   url.Values{},
	}
}

func (q *RecipeItemFilter) WithRecipeIDs(recipeIDs ...uuid.UUID) *RecipeItemFilter {
	q.RecipeIDs = recipeIDs
	return q
}

func (q *RecipeItemFilter) WithProductIDs(productIDs ...uuid.UUID) *RecipeItemFilter {
	q.ProductIDs = productIDs
	return q
}

func (q *RecipeItemFilter) WithProductVariantIDs(productVariantIDs ...uuid.UUID) *RecipeItemFilter {
	q.ProductVariantIDs = productVariantIDs
	return q
}

func (q *RecipeItemFilter) WithRecipeItemIDs(recipeGuideIDs ...uuid.UUID) *RecipeItemFilter {
	q.RecipeItemIDs = recipeGuideIDs
	return q
}

func (q *RecipeItemFilter) WithExcludedRecipeItemIDs(excludedRecipeItemIDs ...uuid.UUID) *RecipeItemFilter {
	q.ExcludedRecipeItemIDs = excludedRecipeItemIDs
	return q
}

func (q *RecipeItemFilter) WithProductReadyStock(productReadyStock *bool) *RecipeItemFilter {
	q.ProductReadyStock = productReadyStock
	return q
}

func (q *RecipeItemFilter) WithRecordStatuses(recordStatuses ...RecordStatus) *RecipeItemFilter {
	q.RecordStatuses = recordStatuses
	return q
}

func (q *RecipeItemFilter) WithPaginationURL(paginationURL string) *RecipeItemFilter {
	q.PaginationURL = paginationURL
	return q
}

func (q *RecipeItemFilter) WithSortings(sortings ...Sorting) *RecipeItemFilter {
	q.Sortings = sortings
	q.MapSortings.Clear()
	for _, sorting := range sortings {
		q.MapSortings.Push(strings.ToLower(helper.Sprintf("%s:%s", sorting.Field, sorting.Direction)), struct{}{})
	}
	return q
}

func (q *RecipeItemFilter) WithLimit(limit int64) *RecipeItemFilter {
	q.Limit = limit
	return q
}

func (q *RecipeItemFilter) WithPage(page int64) *RecipeItemFilter {
	q.Page = page
	return q
}

func (q *RecipeItemFilter) WithUrlValues(urlValues url.Values) *RecipeItemFilter {
	q.UrlValues = urlValues
	return q
}
