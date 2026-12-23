package models

import (
	"errors"
	"net/url"
	"strings"
	"uuid"

	"github.com/govalues/decimal"
	"github.com/roysitumorang/laukpauk/helper"
)

var ErrProductVariantNotFound = errors.New("product variant not found")
var ErrUniqueProductVariantStockUnitViolation = errors.New("stock_unit: already exists")

// ErrReadyStockWithoutVariant: a ready stock product needs an active variant (every active variant has a cost price).
var ErrReadyStockWithoutVariant = errors.New("ready_stock: add a variant first")

// ErrLastVariantOfReadyStock: deleting the last active variant of a ready stock product.
var ErrLastVariantOfReadyStock = errors.New("product_variant: the last variant of a ready stock product, set the product not ready first")

type ProductVariant struct {
	RowNo int64 `db:"-" json:"-"`
	// id (uuid v7: sorts by creation time)
	ID uuid.UUID `json:"id" example:"01a28efa-0d98-7e84-b68f-9db74be11c82"`
	// 0 active, 1 deleted (soft deletion: deleted rows leave every list)
	RecordStatus RecordStatus `json:"record_status"`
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
	// for delivery
	WeightInGrams int64 `json:"weight_in_grams" example:"1000"`
	// what the shop pays per unit, rupiah (sellers only: hidden from buyers)
	CostPrice int64 `json:"cost_price" example:"30000"`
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
	// free text shown to buyers
	Description string `json:"description" example:"Ayam broiler dipotong 8, dikemas di hari pengiriman."`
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

func (q *ProductVariant) Validate() error {
	if q.ProductID.Compare(uuid.Nil()) == 0 {
		return errors.New("product_id: is required")
	}
	if q.StockUnit = strings.TrimSpace(q.StockUnit); q.StockUnit == "" {
		return errors.New("stock_unit: is required")
	}
	if q.WeightInGrams < 1 {
		return errors.New("weight_in_grams: requires a positive integer minimum 1")
	}
	if q.CostPrice < 1 {
		return errors.New("cost_price: requires a positive integer minimum 1")
	}
	if q.SellingPrice < 1 {
		return errors.New("selling_price: requires a positive integer minimum 1")
	}
	if q.CostPrice > q.SellingPrice {
		return errors.New("selling_price: should exceed or equal cost_price")
	}
	switch q.DiscountType {
	case DiscountTypeFixedAmount:
		if q.DiscountRate < 0 {
			return errors.New("discount_rate: requires a positive integer minimum 0")
		}
		if q.DiscountRate >= q.SellingPrice {
			return errors.New("discount_rate: cannot equal or exceed price")
		}
		q.DiscountAmount = q.DiscountRate
		q.SalePrice = q.SellingPrice - q.DiscountAmount
	case DiscountTypePercentage:
		if q.DiscountRate < 0 || q.DiscountRate > 99 {
			return errors.New("discount_rate: requires a positive integer minimum 0 maximum 99")
		}
		sellingPrice, err := decimal.New(q.SellingPrice, 0)
		if err != nil {
			return err
		}
		discountRate, err := decimal.New(q.DiscountRate, 0)
		if err != nil {
			return err
		}
		discount, err := sellingPrice.Mul(discountRate)
		if err != nil {
			return err
		}
		if discount, err = discount.Quo(decimal.Hundred); err != nil {
			return err
		}
		q.DiscountAmount, _, _ = discount.Ceil(0).Int64(0)
		q.SalePrice = q.SellingPrice - q.DiscountAmount
	default:
		return errors.New("discount_type: not found")
	}
	if q.DiscountMinimumQuantity < 0 {
		return errors.New("discount_minimum_quantity: requires a positive integer minimum 0")
	}
	return nil
}

func (q *ProductVariant) New() bool {
	return q.ID.Compare(uuid.Nil()) == 0
}

func (q *ProductVariant) Populate() *ProductVariant {
	q.DiscountTypeName = q.DiscountType.String()
	return q
}

type ProductVariantFilter struct {
	ProductCategoryIDs,
	ProductIDs,
	ProductVariantIDs,
	ExcludedProductVariantIDs []uuid.UUID
	RecordStatuses []RecordStatus
	StockUnits     []string
	PaginationURL  string
	Sortings       []Sorting
	MapSortings    Map
	Limit,
	Page int64
	UrlValues url.Values
}

func NewProductVariantFilter() *ProductVariantFilter {
	return &ProductVariantFilter{
		MapSortings: NewMap(),
		UrlValues:   url.Values{},
	}
}

func (q *ProductVariantFilter) WithProductCategoryIDs(productCategoryIDs ...uuid.UUID) *ProductVariantFilter {
	q.ProductCategoryIDs = productCategoryIDs
	return q
}

func (q *ProductVariantFilter) WithProductIDs(productIDs ...uuid.UUID) *ProductVariantFilter {
	q.ProductIDs = productIDs
	return q
}

func (q *ProductVariantFilter) WithProductVariantIDs(productVariantIDs ...uuid.UUID) *ProductVariantFilter {
	q.ProductVariantIDs = productVariantIDs
	return q
}

func (q *ProductVariantFilter) WithExcludedProductVariantIDs(excludedProductVariantIDs ...uuid.UUID) *ProductVariantFilter {
	q.ExcludedProductVariantIDs = excludedProductVariantIDs
	return q
}

func (q *ProductVariantFilter) WithRecordStatuses(recordStatuses ...RecordStatus) *ProductVariantFilter {
	q.RecordStatuses = recordStatuses
	return q
}

func (q *ProductVariantFilter) WithStockUnits(stockUnits ...string) *ProductVariantFilter {
	q.StockUnits = stockUnits
	return q
}

func (q *ProductVariantFilter) WithPaginationURL(paginationURL string) *ProductVariantFilter {
	q.PaginationURL = paginationURL
	return q
}

func (q *ProductVariantFilter) WithSortings(sortings ...Sorting) *ProductVariantFilter {
	q.Sortings = sortings
	q.MapSortings.Clear()
	for _, sorting := range sortings {
		q.MapSortings.Push(strings.ToLower(helper.Sprintf("%s:%s", sorting.Field, sorting.Direction)), struct{}{})
	}
	return q
}

func (q *ProductVariantFilter) WithLimit(limit int64) *ProductVariantFilter {
	q.Limit = limit
	return q
}

func (q *ProductVariantFilter) WithPage(page int64) *ProductVariantFilter {
	q.Page = page
	return q
}

func (q *ProductVariantFilter) WithUrlValues(urlValues url.Values) *ProductVariantFilter {
	q.UrlValues = urlValues
	return q
}
