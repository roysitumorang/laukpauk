package models

import (
	"errors"
	"net/url"
	"strings"
	"time"
	"uuid"

	"github.com/roysitumorang/laukpauk/helper"
)

var (
	ErrPromotionItemNotFound = errors.New("promotion item not found")
	// a variant is in one promotion at a time (promotion_items_no_overlap)
	ErrPromotionItemOverlap = errors.New("product_variant_id: already in another promotion for overlapping dates")
	// promotion_discount leaves the variant no promo price (promo_price > 0)
	ErrPromotionItemDiscountTooHigh = errors.New("promotion_discount: should be below the variant's sale price")
	ErrPromotionItemSoldOut         = errors.New("promotion item sold out")
	// the buyer already bought this promotion item in another order (promotion_item_buyers)
	ErrPromotionItemAlreadyBought = errors.New("promotion item already bought")
)

var MapPromotionItemSortings = map[string]struct{}{
	SortingFieldID: {},
}

// PromotionItem is a product variant in a product promotion, at promo_price: its sale_price less
// promotion_discount, for at most max_quantity_per_buyer units per buyer (in one order) and total_quantity units in
// all. The product, category and variant columns are copies, kept in step with the variant (SetProductVariant); the
// dates are the promotion's, kept in step with it.
type PromotionItem struct {
	RowNo                   int64        `json:"-"`
	ID                      uuid.UUID    `json:"id"`
	RecordStatus            RecordStatus `json:"record_status"`
	PromotionID             uuid.UUID    `json:"promotion_id"`
	ProductCategoryID       uuid.UUID    `json:"product_category_id"`
	ProductCategoryName     string       `json:"product_category_name"`
	ProductID               uuid.UUID    `json:"product_id"`
	ProductName             string       `json:"product_name"`
	ProductPhoto            string       `json:"product_photo"`
	ProductReadyStock       bool         `json:"product_ready_stock"`
	ProductVariantID        uuid.UUID    `json:"product_variant_id"`
	StockUnit               string       `json:"stock_unit"`
	WeightInGrams           int64        `json:"weight_in_grams"`
	BasePrice               int64        `json:"-"`
	SellingPrice            int64        `json:"selling_price"`
	DiscountType            DiscountType `json:"discount_type"`
	DiscountRate            int64        `json:"discount_rate"`
	DiscountMinimumQuantity int64        `json:"discount_minimum_quantity"`
	DiscountAmount          int64        `json:"discount_amount"`
	SalePrice               int64        `json:"sale_price"`
	PromotionDiscount       int64        `json:"promotion_discount"`
	PromoPrice              int64        `json:"promo_price"`
	Description             string       `json:"description"`
	MaxQuantityPerBuyer     int64        `json:"max_quantity_per_buyer"`
	TotalQuantity           int64        `json:"total_quantity"`
	SoldQuantity            int64        `json:"sold_quantity"`
	EffectiveStartDate      NanoTime     `json:"effective_start_date"`
	EffectiveEndDate        NanoTime     `json:"effective_end_date"`
	CreatedBy               uuid.UUID    `json:"created_by"`
	CreatedAt               NanoTime     `json:"created_at"`
	UpdatedBy               uuid.UUID    `json:"updated_by"`
	UpdatedAt               NanoTime     `json:"updated_at"`
	DeletedBy               *uuid.UUID   `json:"deleted_by"`
	DeletedAt               *NanoTime    `json:"deleted_at"`
	DeletionReason          *string      `json:"deletion_reason"`
	// buyer endpoints only: the buyer already bought it in an order, so it is not at the promo price for them again
	Bought *bool `json:"bought,omitempty"`
}

func (q *PromotionItem) New() bool {
	return q.ID.Compare(uuid.Nil()) == 0
}

// Validate checks what the seller sets: the variant, promotion_discount and the quantities.
func (q *PromotionItem) Validate() error {
	if q.ProductVariantID.Compare(uuid.Nil()) == 0 {
		return errors.New("product_variant_id: is required")
	}
	if q.PromotionDiscount < 1 {
		return errors.New("promotion_discount: requires a positive integer minimum 1")
	}
	if q.MaxQuantityPerBuyer < 1 {
		return errors.New("max_quantity_per_buyer: requires a positive integer minimum 1")
	}
	if q.TotalQuantity < 1 {
		return errors.New("total_quantity: requires a positive integer minimum 1")
	}
	if q.TotalQuantity < q.SoldQuantity {
		return errors.New("total_quantity: cannot be below sold_quantity")
	}
	q.Description = strings.TrimSpace(q.Description)
	return nil
}

// SetProductVariant copies the variant's product, category and price columns and works out promo_price.
func (q *PromotionItem) SetProductVariant(productVariant *ProductVariant) error {
	q.ProductVariantID = productVariant.ID
	q.ProductCategoryID = productVariant.ProductCategoryID
	q.ProductCategoryName = productVariant.ProductCategoryName
	q.ProductID = productVariant.ProductID
	q.ProductName = productVariant.ProductName
	q.ProductPhoto = productVariant.ProductPhoto
	q.ProductReadyStock = productVariant.ProductReadyStock
	q.StockUnit = productVariant.StockUnit
	q.WeightInGrams = productVariant.WeightInGrams
	q.BasePrice = productVariant.BasePrice
	q.SellingPrice = productVariant.SellingPrice
	q.DiscountType = productVariant.DiscountType
	q.DiscountRate = productVariant.DiscountRate
	q.DiscountMinimumQuantity = productVariant.DiscountMinimumQuantity
	q.DiscountAmount = productVariant.DiscountAmount
	q.SalePrice = productVariant.SalePrice
	q.PromoPrice = q.SalePrice - q.PromotionDiscount
	if q.PromoPrice < 1 {
		return ErrPromotionItemDiscountTooHigh
	}
	return nil
}

// SetPromotion copies the promotion's dates.
func (q *PromotionItem) SetPromotion(promotion *Promotion) {
	q.PromotionID = promotion.ID
	q.EffectiveStartDate = promotion.EffectiveStartDate
	q.EffectiveEndDate = promotion.EffectiveEndDate
}

// AvailableQuantity is how many units are left for all buyers.
func (q *PromotionItem) AvailableQuantity() int64 {
	return max(0, q.TotalQuantity-q.SoldQuantity)
}

// PhotoPath is the full URL of the product photo.
func (q *PromotionItem) PhotoPath(baseURLs ...string) string {
	return helper.PhotoPath(q.ProductPhoto, baseURLs...)
}

// PromotionItemBuyer records that a buyer bought a promotion item in a transaction (one per buyer and item).
type PromotionItemBuyer struct {
	ID              uuid.UUID `json:"id"`
	PromotionItemID uuid.UUID `json:"promotion_item_id"`
	UserID          uuid.UUID `json:"user_id"`
	TransactionID   uuid.UUID `json:"transaction_id"`
	Quantity        int64     `json:"quantity"`
	CreatedAt       NanoTime  `json:"created_at"`
}

type PromotionItemFilter struct {
	PromotionItemIDs,
	PromotionIDs,
	ProductVariantIDs []uuid.UUID
	RecordStatuses []RecordStatus
	// ActiveAt: within the item's dates
	ActiveAt NanoTime
	// Available: ready stock and units left
	Available bool
	Keyword,
	PaginationURL string
	Sortings    []Sorting
	MapSortings Map
	Limit,
	Page int64
	UrlValues url.Values
}

func NewPromotionItemFilter() *PromotionItemFilter {
	return &PromotionItemFilter{
		MapSortings: NewMap(),
		UrlValues:   url.Values{},
	}
}

func (q *PromotionItemFilter) WithPromotionItemIDs(promotionItemIDs ...uuid.UUID) *PromotionItemFilter {
	q.PromotionItemIDs = promotionItemIDs
	return q
}

func (q *PromotionItemFilter) WithPromotionIDs(promotionIDs ...uuid.UUID) *PromotionItemFilter {
	q.PromotionIDs = promotionIDs
	return q
}

func (q *PromotionItemFilter) WithProductVariantIDs(productVariantIDs ...uuid.UUID) *PromotionItemFilter {
	q.ProductVariantIDs = productVariantIDs
	return q
}

func (q *PromotionItemFilter) WithRecordStatuses(recordStatuses ...RecordStatus) *PromotionItemFilter {
	q.RecordStatuses = recordStatuses
	return q
}

func (q *PromotionItemFilter) WithActiveAt(activeAt time.Time) *PromotionItemFilter {
	q.ActiveAt = NanoTime{Time: activeAt}
	return q
}

func (q *PromotionItemFilter) WithAvailable(available bool) *PromotionItemFilter {
	q.Available = available
	return q
}

func (q *PromotionItemFilter) WithKeyword(keyword string) *PromotionItemFilter {
	q.Keyword = keyword
	return q
}

func (q *PromotionItemFilter) WithPaginationURL(paginationURL string) *PromotionItemFilter {
	q.PaginationURL = paginationURL
	return q
}

func (q *PromotionItemFilter) WithSortings(sortings ...Sorting) *PromotionItemFilter {
	q.Sortings = sortings
	q.MapSortings.Clear()
	for _, sorting := range sortings {
		q.MapSortings.Push(strings.ToLower(helper.Sprintf("%s:%s", sorting.Field, sorting.Direction)), struct{}{})
	}
	return q
}

func (q *PromotionItemFilter) WithLimit(limit int64) *PromotionItemFilter {
	q.Limit = limit
	return q
}

func (q *PromotionItemFilter) WithPage(page int64) *PromotionItemFilter {
	q.Page = page
	return q
}

func (q *PromotionItemFilter) WithUrlValues(urlValues url.Values) *PromotionItemFilter {
	q.UrlValues = urlValues
	return q
}
