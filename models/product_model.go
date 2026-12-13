package models

import (
	"errors"
	"net/url"
	"strings"
	"uuid"

	"github.com/roysitumorang/laukpauk/helper"
)

var ErrProductNotFound = errors.New("product not found")
var ErrUniqueProductNameViolation = errors.New("name: already exists")
var MapProductSortings = map[string]struct{}{
	SortingFieldID:                 {},
	SortingFieldName:               {},
	SortingFieldRelevance:          {},
	SortingFieldLowestSellingPrice: {},
	SortingFieldHits:               {},
	SortingFieldOrders30Days:       {},
}

// sort_by values of products besides id and name: relevance (best match of q first, whatever the direction; without q,
// the default order), lowest_selling_price (cheapest first when asc) and hits (most viewed first when desc)
const (
	SortingFieldRelevance          = "relevance"
	SortingFieldLowestSellingPrice = "lowest_selling_price"
	SortingFieldHits               = "hits"
	// orders_30_days: most bought lately first when desc ("Terlaris")
	SortingFieldOrders30Days = "orders_30_days"
)

// PopularityWindowDays is the window of Product.Orders30Days
const PopularityWindowDays = 30

// MaxProductKeywordLength caps a search keyword, in characters
const MaxProductKeywordLength = 100

// NormalizeProductKeyword lowercases a search keyword, collapses its whitespace and caps its length
func NormalizeProductKeyword(keyword string) string {
	keyword = strings.Join(strings.Fields(strings.ToLower(keyword)), " ")
	if runes := []rune(keyword); len(runes) > MaxProductKeywordLength {
		keyword = strings.TrimSpace(string(runes[:MaxProductKeywordLength]))
	}
	return keyword
}

var RelevanceSortBy = Sorting{
	Field:     SortingFieldRelevance,
	Direction: SortingDirectionDesc,
}

type Product struct {
	RowNo               int64        `json:"-"`
	ID                  uuid.UUID    `json:"id"`
	RecordStatus        RecordStatus `json:"record_status"`
	ProductCategoryID   uuid.UUID    `json:"category_id"`
	ProductCategoryName string       `json:"category_name"`
	Name                string       `json:"name"`
	Photo               string       `json:"photo"`
	Description         string       `json:"description"`
	ReadyStock          bool         `json:"ready_stock"`
	Pinned              bool         `json:"pinned"`
	Hits                int64        `json:"hits"`
	LowestSellingPrice  int64        `json:"lowest_selling_price"`
	// popularity: the completed orders of the last 30 days holding the product (refreshed daily, see
	// ProductService.RefreshPopularity)
	Orders30Days   int64             `json:"orders_30_days"`
	CreatedBy      uuid.UUID         `json:"created_by"`
	CreatedAt      NanoTime          `json:"created_at"`
	UpdatedBy      uuid.UUID         `json:"updated_by"`
	UpdatedAt      NanoTime          `json:"updated_at"`
	DeletedBy      *uuid.UUID        `json:"deleted_by"`
	DeletedAt      *NanoTime         `json:"deleted_at"`
	DeletionReason *string           `json:"deletion_reason"`
	Variants       []*ProductVariant `json:"variants"`
	// buyer product detail only ("Produk Serupa"): up to 10 active, ready-stock products most similar to this one
	// (product_similarities), then of its category when fewer
	OtherProducts []*Product `json:"other_products,omitempty"`
	// buyer product detail only ("Sering dibeli bersamaan"): up to 10 active, ready-stock products most often in the
	// same completed orders (product_pairs)
	BoughtTogether []*Product `json:"bought_together,omitempty"`
	// the hash of the text to embed (products.embedding_text_hash), for ProductEmbeddingService only
	EmbeddingTextHash string `json:"-"`
}

func (q *Product) Validate() error {
	if q.ProductCategoryID.Compare(uuid.Nil()) == 0 {
		return errors.New("product_category_id: is required")
	}
	if q.Name = strings.TrimSpace(q.Name); q.Name == "" {
		return errors.New("name: is required")
	}
	q.Description = strings.TrimSpace(q.Description)
	if q.Photo = strings.TrimSpace(q.Photo); q.Photo == "" {
		return errors.New("photo: is required")
	}
	return nil
}

func (q *Product) New() bool {
	return q.ID.Compare(uuid.Nil()) == 0
}

func (q *Product) SetPhoto(photo string) *Product {
	q.Photo = photo
	return q
}

func (q *Product) PhotoPath(baseURLs ...string) string {
	return helper.PhotoPath(q.Photo, baseURLs...)
}

func (q *Product) StockStatus() string {
	if !q.ReadyStock {
		return "tidak tersedia"
	}
	return "tersedia"
}

func (q *Product) Populate() *Product {
	return q
}

type ProductFilter struct {
	NextRowNo *int64
	ProductCategoryIDs,
	ProductIDs,
	ExcludedProductIDs []uuid.UUID
	RecordStatuses []RecordStatus
	Names          []string
	ReadyStock     *bool
	Keyword,
	PaginationURL string
	// KeywordVariants are other keywords the search also matches (its synonyms, see ProductKeywordVariants)
	KeywordVariants []string
	// a signed-in buyer's history, lifting its products in the default and relevance orders (see
	// PurchasedProductBoost): products bought, products viewed, categories of either
	PurchasedProductIDs,
	ViewedProductIDs,
	FamiliarCategoryIDs []uuid.UUID
	Sortings    []Sorting
	MapSortings Map
	Limit,
	Page int64
	UrlValues url.Values
}

func NewProductFilter() *ProductFilter {
	return &ProductFilter{
		MapSortings: NewMap(),
		UrlValues:   url.Values{},
	}
}

func (q *ProductFilter) WithNextRowNo(nextRowNo *int64) *ProductFilter {
	q.NextRowNo = nextRowNo
	return q
}

func (q *ProductFilter) WithProductCategoryIDs(productCategoryIDs ...uuid.UUID) *ProductFilter {
	q.ProductCategoryIDs = productCategoryIDs
	return q
}

func (q *ProductFilter) WithProductIDs(productIDs ...uuid.UUID) *ProductFilter {
	q.ProductIDs = productIDs
	return q
}

func (q *ProductFilter) WithExcludedProductIDs(excludedProductIDs ...uuid.UUID) *ProductFilter {
	q.ExcludedProductIDs = excludedProductIDs
	return q
}

func (q *ProductFilter) WithRecordStatuses(recordStatuses ...RecordStatus) *ProductFilter {
	q.RecordStatuses = recordStatuses
	return q
}

func (q *ProductFilter) WithNames(names ...string) *ProductFilter {
	q.Names = names
	return q
}

func (q *ProductFilter) WithReadyStock(readyStock *bool) *ProductFilter {
	q.ReadyStock = readyStock
	return q
}

func (q *ProductFilter) WithKeyword(keyword string) *ProductFilter {
	q.Keyword = keyword
	return q
}

func (q *ProductFilter) WithPersonalization(purchasedProductIDs, viewedProductIDs, familiarCategoryIDs []uuid.UUID) *ProductFilter {
	q.PurchasedProductIDs = purchasedProductIDs
	q.ViewedProductIDs = viewedProductIDs
	q.FamiliarCategoryIDs = familiarCategoryIDs
	return q
}

func (q *ProductFilter) WithKeywordVariants(keywordVariants ...string) *ProductFilter {
	q.KeywordVariants = keywordVariants
	return q
}

func (q *ProductFilter) WithPaginationURL(paginationURL string) *ProductFilter {
	q.PaginationURL = paginationURL
	return q
}

func (q *ProductFilter) WithSortings(sortings ...Sorting) *ProductFilter {
	q.Sortings = sortings
	q.MapSortings.Clear()
	for _, sorting := range sortings {
		q.MapSortings.Push(strings.ToLower(helper.Sprintf("%s:%s", sorting.Field, sorting.Direction)), struct{}{})
	}
	return q
}

func (q *ProductFilter) WithLimit(limit int64) *ProductFilter {
	q.Limit = limit
	return q
}

func (q *ProductFilter) WithPage(page int64) *ProductFilter {
	q.Page = page
	return q
}

func (q *ProductFilter) WithUrlValues(urlValues url.Values) *ProductFilter {
	q.UrlValues = urlValues
	return q
}

// HideBasePrices clears the variants' base (cost) prices, which only sellers see.
func (q *Product) HideBasePrices() *Product {
	for _, variant := range q.Variants {
		if variant != nil {
			variant.BasePrice = 0
		}
	}
	return q
}
