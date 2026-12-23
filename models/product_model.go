package models

import (
	"errors"
	"net/url"
	"regexp"
	"slices"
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
	RowNo int64 `db:"-" json:"-"`
	// id (uuid v7: sorts by creation time)
	ID uuid.UUID `json:"id" example:"01a28efa-0d98-7e84-b68f-9db74be11c82"`
	// 0 active, 1 deleted (soft deletion: deleted rows leave every list)
	RecordStatus RecordStatus `json:"record_status"`
	// the category
	ProductCategoryID   uuid.UUID `json:"category_id" example:"01a28ee8-8cd6-72bc-8d03-c41e10f77564"`
	ProductCategoryName string    `json:"category_name" example:"Daging"`
	// name
	Name string `json:"name" example:"Ayam Potong Segar"`
	// photo file name; photo_url is its full URL
	Photo string `json:"photo" example:"01a28efa-e856-7a4a-a63f-c09049acf039.webp"`
	// free text shown to buyers
	Description string `json:"description" example:"Ayam broiler dipotong 8, dikemas di hari pengiriman."`
	// can be ordered now; out-of-stock products are hidden from buyers
	ReadyStock bool `json:"ready_stock" example:"true"`
	// shown first in lists
	Pinned bool `json:"pinned" example:"false"`
	// detail views
	Hits int64 `json:"hits" example:"120"`
	// the cheapest variant's price ("Mulai")
	LowestSellingPrice int64 `json:"lowest_selling_price" example:"19000"`
	// popularity: the completed orders of the last 30 days holding the product (refreshed daily, see
	// ProductService.RefreshPopularity)
	Orders30Days int64 `json:"orders_30_days" example:"18"`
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
	// the units it is sold in
	Variants []*ProductVariant `db:"-" json:"variants"`
	// buyer product detail only ("Produk Serupa"): up to 10 active, ready-stock products most similar to this one
	// (product_similarities), then of its category when fewer
	OtherProducts []*Product `db:"-" json:"other_products,omitempty"`
	// buyer product detail only ("Sering dibeli bersamaan"): up to 10 active, ready-stock products most often in the
	// same completed orders (product_pairs)
	BoughtTogether []*Product `db:"-" json:"bought_together,omitempty"`
	// the hash of the text to embed (products.embedding_text_hash), for ProductEmbeddingService only
	EmbeddingTextHash string `db:"-" json:"-"`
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
	FromRowNo *int64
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

func (q *ProductFilter) WithFromRowNo(fromRowNo *int64) *ProductFilter {
	q.FromRowNo = fromRowNo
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

// HideCostPrices clears the variants' cost prices, which only sellers see.
func (q *Product) HideCostPrices() *Product {
	for _, variant := range q.Variants {
		if variant != nil {
			variant.CostPrice = 0
		}
	}
	return q
}

// productKeywordTypoMinLength is the shortest word of a keyword whose typos still match: a shorter one, one letter
// off, is another word
const productKeywordTypoMinLength = 4

// ProductKeywordWordStarts are regular expressions (PostgreSQL) of names having a word that starts with a keyword:
// "ayam" finds "Ayam Goreng" and "Paha Ayam", not "Bayam"
func ProductKeywordWordStarts(keywords []string) []string {
	response := make([]string, len(keywords))
	for i, keyword := range keywords {
		response[i] = `\m` + regexp.QuoteMeta(keyword)
	}
	return response
}

// ProductKeywordTypoPatterns are regular expressions (PostgreSQL), one per word of the keyword of at least
// productKeywordTypoMinLength letters, of names having a word one typo away from it: a letter changed, missing, added
// or swapped with the next, the first letter kept ("bayem" finds "Bayam"; "bayam" doesn't find "Ayam", nor "ayam"
// "Bayam")
func ProductKeywordTypoPatterns(keyword string) []string {
	var response []string
	seen := map[string]struct{}{}
	for _, word := range strings.Fields(keyword) {
		letters := []rune(word)
		if len(letters) < productKeywordTypoMinLength {
			continue
		}
		if _, ok := seen[word]; ok {
			continue
		}
		seen[word] = struct{}{}
		quote := func(rs []rune) string { return regexp.QuoteMeta(string(rs)) }
		variants := map[string]struct{}{}
		for i := 1; i <= len(letters); i++ {
			head, tail := letters[:i], letters[i:]
			// a letter added after the first i
			variants[quote(head)+"."+quote(tail)] = struct{}{}
			if i == len(letters) {
				break
			}
			// the letter at i changed, or missing
			variants[quote(head)+"."+quote(letters[i+1:])] = struct{}{}
			variants[quote(head)+quote(letters[i+1:])] = struct{}{}
			// the letters at i and i+1 swapped
			if i+1 < len(letters) {
				swapped := append(append(append([]rune{}, head...), letters[i+1], letters[i]), letters[i+2:]...)
				variants[quote(swapped)] = struct{}{}
			}
		}
		alternatives := make([]string, 0, len(variants))
		for variant := range variants {
			alternatives = append(alternatives, variant)
		}
		slices.Sort(alternatives)
		response = append(response, `\m(`+strings.Join(alternatives, "|")+`)\M`)
	}
	return response
}
