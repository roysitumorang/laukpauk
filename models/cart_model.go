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
	RowNo int64 `db:"-" json:"-"`
	// the cart
	ID uuid.UUID `json:"id" example:"01a28efa-0d98-7e84-b68f-9db74be11c82"`
	// the buyer
	UserID        *uuid.UUID `json:"user_id" example:"01a28ee8-8cd6-72bc-8d03-c41e10f77564"`
	DeletedUserID *uuid.UUID `json:"-"`
	// units in the cart (the cart badge)
	Quantity  int64    `db:"-" json:"quantity" example:"5"`
	CreatedAt NanoTime `json:"-"`
	UpdatedAt NanoTime `json:"-"`
	// the lines
	Items []*CartItem `db:"-" json:"items"`
	// the gift the cart reached (see Gift), checked again on every change of the cart; Gift is answered with the cart
	GiftID *uuid.UUID `json:"gift_id"`
	// the gift the cart reached, when gifts are on
	Gift *Gift `db:"-" json:"gift"`
	// SkipUnavailable (request only): leave out the items whose variant is gone or out of stock instead of
	// answering 400; they are listed in SkippedProductVariantIDs.
	SkipUnavailable bool `db:"-" json:"skip_unavailable,omitempty" example:"true"`
	// variants left out because they are gone or out of stock
	SkippedProductVariantIDs []uuid.UUID `db:"-" json:"skipped_product_variant_ids,omitempty"`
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
	RowNo int64 `db:"-" json:"-"`
	// the cart line: send it as cart_item_id at checkout
	ID     uuid.UUID `json:"id" example:"01a28efa-0d98-7e84-b68f-9db74be11c82"`
	CartID uuid.UUID `json:"-"`
	// the variant
	ProductVariantID uuid.UUID `json:"product_variant_id" example:"01a28efa-0d98-7e84-b68f-9db74be11c82"`
	// the product's category
	ProductCategoryID uuid.UUID `json:"product_category_id" example:"01a28ee8-8cd6-72bc-8d03-c41e10f77564"`
	// the category's name, copied
	ProductCategoryName string `json:"product_category_name" example:"Daging"`
	// the product
	ProductID uuid.UUID `json:"product_id" example:"01a28efa-e842-722b-b2f9-ddc3edab080d"`
	// the product's name, copied
	ProductName string `json:"product_name" example:"Ayam Potong Segar"`
	// the product's photo file name, copied (product_photo_url is its URL)
	ProductPhoto string `json:"product_photo" example:"01a28efa-e856-7a4a-a63f-c09049acf039.webp"`
	// whether the product can be ordered now
	ProductReadyStock bool `json:"product_ready_stock" example:"true"`
	// the unit a variant is sold in
	StockUnit string `json:"stock_unit" example:"1 kg"`
	CostPrice int64  `json:"-"` // never answered: buyers see the cart
	// price per unit before discounts, rupiah
	SellingPrice int64 `json:"selling_price" example:"40000"`
	// 0 fixed amount, 1 percentage
	DiscountType DiscountType `json:"discount_type"`
	// discount_type as text
	DiscountTypeName string `db:"-" json:"discount_type_name" example:"percentage"`
	// percent off, with discount_type 1
	DiscountRate int64 `json:"discount_rate" example:"10"`
	// the discount applies from this many units
	DiscountMinimumQuantity int64 `json:"discount_minimum_quantity" example:"1"`
	// rupiah off each unit
	DiscountAmount int64 `json:"discount_amount" example:"4000"`
	// price per unit after the variant's discount, rupiah
	SalePrice int64 `json:"sale_price" example:"36000"`
	// the variant's description
	Description string `json:"description" example:""`
	// units
	Quantity int64 `json:"quantity" example:"2"`
	// the buyer's note
	Note      string   `json:"note" example:"Potong kecil-kecil"`
	CreatedAt NanoTime `json:"-"`
	UpdatedAt NanoTime `json:"-"`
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
