package models

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
	"uuid"

	"github.com/roysitumorang/laukpauk/helper"
)

var ErrCartNotFound = errors.New("cart not found")

type Cart struct {
	RowNo         int64       `json:"-"`
	ID            uuid.UUID   `json:"id"`
	UserID        *uuid.UUID  `json:"user_id"`
	DeletedUserID *uuid.UUID  `json:"-"`
	Quantity      int64       `json:"quantity"`
	CreatedAt     NanoTime    `json:"-"`
	UpdatedAt     NanoTime    `json:"-"`
	Items         []*CartItem `json:"items"`
	// the gift the cart reached (see Gift), checked again on every change of the cart; Gift is answered with the cart
	GiftID *uuid.UUID `json:"gift_id"`
	Gift   *Gift      `json:"gift"`
	// SkipUnavailable (request only): leave out the items whose variant is gone or out of stock instead of
	// answering 400; they are listed in SkippedProductVariantIDs.
	SkipUnavailable          bool        `json:"skip_unavailable,omitempty"`
	SkippedProductVariantIDs []uuid.UUID `json:"skipped_product_variant_ids,omitempty"`
}

func (q *Cart) Validate() error {
	for i, cartItem := range q.Items {
		if cartItem.ProductVariantID.Compare(uuid.Nil()) == 0 {
			return fmt.Errorf("items[%d].product_variant_id: is required", i)
		}
		cartItem.Quantity = max(cartItem.Quantity, 0)
		cartItem.Note = strings.TrimSpace(cartItem.Note)
		q.Items[i] = cartItem
	}
	return nil
}

func (q *Cart) New() bool {
	return q.ID.Compare(uuid.Nil()) == 0
}

type CartItem struct {
	RowNo                   int64        `json:"-"`
	ID                      uuid.UUID    `json:"id"`
	CartID                  uuid.UUID    `json:"-"`
	ProductVariantID        uuid.UUID    `json:"product_variant_id"`
	ProductCategoryID       uuid.UUID    `json:"product_category_id"`
	ProductCategoryName     string       `json:"product_category_name"`
	ProductID               uuid.UUID    `json:"product_id"`
	ProductName             string       `json:"product_name"`
	ProductPhoto            string       `json:"product_photo"`
	ProductReadyStock       bool         `json:"product_ready_stock"`
	StockUnit               string       `json:"stock_unit"`
	CostPrice               int64        `json:"-"` // never answered: buyers see the cart
	SellingPrice            int64        `json:"selling_price"`
	DiscountType            DiscountType `json:"discount_type"`
	DiscountTypeName        string       `json:"discount_type_name"`
	DiscountRate            int64        `json:"discount_rate"`
	DiscountMinimumQuantity int64        `json:"discount_minimum_quantity"`
	DiscountAmount          int64        `json:"discount_amount"`
	SalePrice               int64        `json:"sale_price"`
	Description             string       `json:"description"`
	Quantity                int64        `json:"quantity"`
	Note                    string       `json:"note"`
	CreatedAt               NanoTime     `json:"-"`
	UpdatedAt               NanoTime     `json:"-"`
}

// UnitPrice is what one unit costs at the item's quantity, as TransactionItem.UnitPrice without a promotion: the
// variant's discounted price from its minimum quantity (no minimum: from 1 unit), else its selling price
func (q *CartItem) UnitPrice() int64 {
	if q.DiscountAmount > 0 && q.Quantity >= max(1, q.DiscountMinimumQuantity) {
		return max(0, q.SellingPrice-q.DiscountAmount)
	}
	return q.SellingPrice
}

// ShoppingCost sums the items' unit price times quantity: what a gift's minimum purchase is checked against
func (q *Cart) ShoppingCost() int64 {
	var shoppingCost int64
	for _, item := range q.Items {
		shoppingCost += item.UnitPrice() * item.Quantity
	}
	return shoppingCost
}

func (q *CartItem) ProductPhotoPath(baseURLs ...string) string {
	return helper.PhotoPath(q.ProductPhoto, baseURLs...)
}

type CartFilter struct {
	UserIDs       []uuid.UUID
	PaginationURL string
	Sortings      []Sorting
	MapSortings   Map
	Limit,
	Page int64
	UrlValues url.Values
}

func NewCartFilter() *CartFilter {
	return &CartFilter{
		MapSortings: NewMap(),
		UrlValues:   url.Values{},
	}
}

func (q *CartFilter) WithUserIDs(userIDs ...uuid.UUID) *CartFilter {
	q.UserIDs = userIDs
	return q
}

func (q *CartFilter) WithPaginationURL(paginationURL string) *CartFilter {
	q.PaginationURL = paginationURL
	return q
}

func (q *CartFilter) WithSortings(sortings ...Sorting) *CartFilter {
	q.Sortings = sortings
	q.MapSortings.Clear()
	for _, sorting := range sortings {
		q.MapSortings.Push(strings.ToLower(helper.Sprintf("%s:%s", sorting.Field, sorting.Direction)), struct{}{})
	}
	return q
}

func (q *CartFilter) WithLimit(limit int64) *CartFilter {
	q.Limit = limit
	return q
}

func (q *CartFilter) WithPage(page int64) *CartFilter {
	q.Page = page
	return q
}

func (q *CartFilter) WithUrlValues(urlValues url.Values) *CartFilter {
	q.UrlValues = urlValues
	return q
}
