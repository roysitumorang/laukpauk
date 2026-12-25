package models

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"
	"uuid"

	"github.com/coregx/coregex"
	"github.com/roysitumorang/laukpauk/helper"
)

var ErrVoucherNotFound = errors.New("voucher not found")
var ErrUniqueVoucherCodeViolation = errors.New("code: already exists")

// ErrVoucherNoEligibleProducts: every product of the order is excluded from the voucher
var ErrVoucherNoEligibleProducts = errors.New("voucher_id: no eligible products")

// ErrVoucherExcludedProductNotFound: an excluded product id isn't an active product
var ErrVoucherExcludedProductNotFound = errors.New("excluded_product_ids: product not found")

// MaxVoucherExcludedProducts is how many products one voucher may exclude
const MaxVoucherExcludedProducts = 1000

var VoucherCodeRegex = coregex.MustCompile("^[a-zA-Z0-9-]+$")

type VoucherType uint8

const (
	VoucherTypeDeliveryCost VoucherType = iota
	VoucherTypeShoppingCost
)

func (q VoucherType) String() string {
	if q == VoucherTypeShoppingCost {
		return "shopping cost"
	}
	return "delivery cost"
}

func (q VoucherType) Int() uint8 {
	return uint8(q)
}

func (q VoucherType) Equal(v VoucherType) bool {
	return q.Int() == v.Int()
}

var VoucherTypes = []VoucherType{
	VoucherTypeDeliveryCost,
	VoucherTypeShoppingCost,
}
var MapVoucherTypes = map[VoucherType]struct{}{
	VoucherTypeDeliveryCost: {},
	VoucherTypeShoppingCost: {},
}

type VoucherTargetAudience uint8

const (
	VoucherTargetAudienceAllBuyers VoucherTargetAudience = iota
	VoucherTargetAudienceNewBuyers
	VoucherTargetAudienceLoyalty
	VoucherTargetAudienceEarlyShopping
	VoucherTargetAudienceInactiveBuyers
)

func (q VoucherTargetAudience) Equal(v VoucherTargetAudience) bool {
	return q.Int() == v.Int()
}

func (q VoucherTargetAudience) Int() uint8 {
	return uint8(q)
}

func (q VoucherTargetAudience) String() string {
	if q == VoucherTargetAudienceNewBuyers {
		return "new buyers"
	}
	if q == VoucherTargetAudienceLoyalty {
		return "loyalty"
	}
	if q == VoucherTargetAudienceEarlyShopping {
		return "belanja lebih awal"
	}
	if q == VoucherTargetAudienceInactiveBuyers {
		return "inactive buyers"
	}
	return "all buyers"
}

var VoucherTargetAudiences = []VoucherTargetAudience{
	VoucherTargetAudienceAllBuyers,
	VoucherTargetAudienceNewBuyers,
	VoucherTargetAudienceLoyalty,
	VoucherTargetAudienceEarlyShopping,
	VoucherTargetAudienceInactiveBuyers,
}
var MapVoucherTargetAudiences = map[VoucherTargetAudience]struct{}{
	VoucherTargetAudienceAllBuyers:      {},
	VoucherTargetAudienceNewBuyers:      {},
	VoucherTargetAudienceLoyalty:        {},
	VoucherTargetAudienceEarlyShopping:  {},
	VoucherTargetAudienceInactiveBuyers: {},
}

const VoucherSortingFieldName = "name"

var MapVoucherSortings = map[string]struct{}{
	SortingFieldID:          {},
	VoucherSortingFieldName: {},
}

type Voucher struct {
	RowNo int64 `db:"-" json:"-"`
	// id (uuid v7: sorts by creation time)
	ID uuid.UUID `json:"id" example:"01a28efa-0d98-7e84-b68f-9db74be11c82"`
	// 0 active, 1 deleted (soft deletion: deleted rows leave every list)
	RecordStatus RecordStatus `json:"record_status"`
	// 0 delivery, 1 shopping
	VoucherType     VoucherType `json:"voucher_type"`
	VoucherTypeName string      `db:"-" json:"voucher_type_name" example:"shopping"`
	// 0 all buyers, 1 new buyers, 2 loyal buyers, 3 early shoppers
	TargetAudience     VoucherTargetAudience `json:"target_audience"`
	TargetAudienceName string                `db:"-" json:"target_audience_name" example:"all"`
	Code               *string               `json:"code" example:"HEMAT10"`
	// the code it had before deletion (the code is freed for reuse)
	DeletedCode *string `json:"deleted_code"`
	// photo file name; photo_url is its full URL
	Photo string `json:"photo" example:"01a28efa-e856-7a4a-a63f-c09049acf039.webp"`
	Name  string `json:"name" example:"Hemat Rp10.000"`
	// rupiah off
	Discount int64 `json:"discount" example:"10000"`
	// the order's eligible items must reach this, rupiah
	MinimumPurchase int64 `json:"minimum_purchase" example:"100000"`
	// uses per buyer
	QuotaPerBuyer int64 `json:"quota_per_buyer" example:"1"`
	// daily start (only the time of day counts)
	EffectiveStartTime NanoTime `json:"effective_start_time" example:"2026-12-01T00:00:00Z"`
	// daily end (only the time of day counts)
	EffectiveEndTime NanoTime `json:"effective_end_time" example:"2026-12-01T16:59:59Z"`
	// first moment it applies
	EffectiveStartDate NanoTime `json:"effective_start_date" example:"2026-12-01T00:00:00Z"`
	// last moment it applies
	EffectiveEndDate NanoTime `json:"effective_end_date" example:"2026-12-31T16:59:59Z"`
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
	// how many times the signed-in buyer used it (buyer endpoints)
	Usages  int64       `db:"-" json:"usages" example:"0"`
	UserIDs []uuid.UUID `db:"-" json:"-"`
	// the products the voucher doesn't apply to, with all their variants: they count toward neither the minimum
	// purchase nor the discount. ExcludedProductIDs is what the seller sends; the details answer both it and
	// ExcludedProducts, the buyer list ExcludedProductIDs (to check the cart), the seller list neither.
	ExcludedProductsCount int64 `json:"excluded_products_count" example:"2"`
	// request: products that don't count toward the minimum and get no discount
	ExcludedProductIDs []uuid.UUID `db:"-" json:"excluded_product_ids,omitzero"`
	// those products (detail)
	ExcludedProducts []*VoucherExcludedProduct `db:"-" json:"excluded_products,omitzero"`
}

// VoucherExcludedProduct is a product a voucher doesn't apply to
type VoucherExcludedProduct struct {
	// the product
	ProductID uuid.UUID `json:"product_id" example:"01a28efa-e842-722b-b2f9-ddc3edab080d"`
	// the product's name, copied
	ProductName string `json:"product_name" example:"Ayam Potong Segar"`
	// the product's photo file name, copied (product_photo_url is its URL)
	ProductPhoto string `json:"product_photo" example:"01a28efa-e856-7a4a-a63f-c09049acf039.webp"`
	// 0 active, 1 deleted
	ProductRecordStatus RecordStatus `json:"product_record_status"`
}

func (q *Voucher) Validate() (err error) {
	if _, ok := MapVoucherTypes[q.VoucherType]; !ok {
		return errors.New("voucher_type: not found")
	}
	if _, ok := MapVoucherTargetAudiences[q.TargetAudience]; !ok {
		return errors.New("target_audience: not found")
	}
	if q.Code != nil {
		if *q.Code = strings.TrimSpace(*q.Code); *q.Code == "" {
			q.Code = nil
		}
	}
	if q.Code == nil {
		return errors.New("code: is required")
	}
	if !VoucherCodeRegex.MatchString(*q.Code) {
		return errors.New("code: is invalid")
	}
	if q.Name = strings.TrimSpace(q.Name); q.Name == "" {
		return errors.New("name: is required")
	}
	if q.Discount < 1 {
		return errors.New("discount: is required")
	}
	if q.MinimumPurchase < 1 {
		return errors.New("minimum_purchase: is required")
	}
	if q.QuotaPerBuyer < 1 {
		return errors.New("quota_per_buyer: is required")
	}
	q.EffectiveStartTime = NanoTime{Time: time.Date(
		1970,
		1,
		1,
		q.EffectiveStartTime.Hour(),
		q.EffectiveStartTime.Minute(),
		q.EffectiveStartTime.Second(),
		0,
		q.EffectiveStartTime.Location(),
	)}
	q.EffectiveEndTime = NanoTime{Time: time.Date(
		1970,
		1,
		1,
		q.EffectiveEndTime.Hour(),
		q.EffectiveEndTime.Minute(),
		q.EffectiveEndTime.Second(),
		999_999_999,
		q.EffectiveEndTime.Location(),
	)}
	if !q.EffectiveEndTime.After(q.EffectiveStartTime.Time) {
		return errors.New("effective_end_time: should exceed effective_start_time")
	}
	q.EffectiveStartDate = NanoTime{Time: time.Date(
		q.EffectiveStartDate.Year(),
		q.EffectiveStartDate.Month(),
		q.EffectiveStartDate.Day(),
		0,
		0,
		0,
		0,
		q.EffectiveStartDate.Location(),
	)}
	q.EffectiveEndDate = NanoTime{Time: time.Date(
		q.EffectiveEndDate.Year(),
		q.EffectiveEndDate.Month(),
		q.EffectiveEndDate.Day(),
		23,
		59,
		59,
		999_999_999,
		q.EffectiveEndDate.Location(),
	)}
	if !q.EffectiveEndDate.After(q.EffectiveStartDate.Time) {
		return errors.New("effective_end_date: should exceed effective_start_date")
	}
	q.Description = strings.TrimSpace(q.Description)
	if err := q.validateExcludedProductIDs(); err != nil {
		return err
	}
	q.Populate()
	if q.Photo = strings.TrimSpace(q.Photo); q.Photo == "" {
		return errors.New("photo: is required")
	}
	return nil
}

// validateExcludedProductIDs drops repeated product ids and counts them
func (q *Voucher) validateExcludedProductIDs() error {
	productIDs := make([]uuid.UUID, 0, len(q.ExcludedProductIDs))
	seen := make(map[uuid.UUID]struct{}, len(q.ExcludedProductIDs))
	for _, productID := range q.ExcludedProductIDs {
		if productID.Compare(uuid.Nil()) == 0 {
			return errors.New("excluded_product_ids: is invalid")
		}
		if _, ok := seen[productID]; ok {
			continue
		}
		seen[productID] = struct{}{}
		productIDs = append(productIDs, productID)
	}
	if len(productIDs) > MaxVoucherExcludedProducts {
		return fmt.Errorf("excluded_product_ids: at most %d products", MaxVoucherExcludedProducts)
	}
	q.ExcludedProductIDs = productIDs
	q.ExcludedProductsCount = int64(len(productIDs))
	q.ExcludedProducts = nil
	return nil
}

func (q *Voucher) New() bool {
	return q.ID.Compare(uuid.Nil()) == 0
}

func (q *Voucher) Populate() *Voucher {
	q.VoucherTypeName = q.VoucherType.String()
	q.TargetAudienceName = q.TargetAudience.String()
	q.EffectiveStartTime = NanoTime{Time: q.EffectiveStartTime.In(time.Local)}
	q.EffectiveEndTime = NanoTime{Time: q.EffectiveEndTime.In(time.Local)}
	q.EffectiveStartDate = NanoTime{Time: q.EffectiveStartDate.In(time.Local)}
	q.EffectiveEndDate = NanoTime{Time: q.EffectiveEndDate.In(time.Local)}
	return q
}

func (q *Voucher) PhotoPath(baseURLs ...string) string {
	return helper.PhotoPath(q.Photo, baseURLs...)
}

func (q *Voucher) Status() string {
	now := time.Now()
	if q.EffectiveEndDate.Before(now) {
		return "expired"
	}
	if q.EffectiveStartDate.After(now) {
		return "pending"
	}
	return "active"
}

type VoucherFilter struct {
	VoucherIDs,
	ExcludedVoucherIDs,
	UserIDs []uuid.UUID
	RecordStatuses      []RecordStatus
	VoucherTypes        []VoucherType
	TargetAudiences     []VoucherTargetAudience
	Codes               []string
	Purchase            int64
	TransactionDatetime NanoTime
	Keyword,
	PaginationURL string
	Sortings    []Sorting
	MapSortings Map
	Limit,
	Page int64
	UrlValues url.Values
}

func NewVoucherFilter() *VoucherFilter {
	return &VoucherFilter{
		MapSortings: NewMap(),
		UrlValues:   url.Values{},
	}
}

func (q *VoucherFilter) WithVoucherIDs(voucherIDs ...uuid.UUID) *VoucherFilter {
	q.VoucherIDs = voucherIDs
	return q
}

func (q *VoucherFilter) WithExcludedVoucherIDs(excludedVoucherIDs ...uuid.UUID) *VoucherFilter {
	q.ExcludedVoucherIDs = excludedVoucherIDs
	return q
}

func (q *VoucherFilter) WithUserIDs(userIDs ...uuid.UUID) *VoucherFilter {
	q.UserIDs = userIDs
	return q
}

func (q *VoucherFilter) WithRecordStatuses(recordStatuses ...RecordStatus) *VoucherFilter {
	q.RecordStatuses = recordStatuses
	return q
}

func (q *VoucherFilter) WithVoucherTypes(voucherTypes ...VoucherType) *VoucherFilter {
	q.VoucherTypes = voucherTypes
	return q
}

func (q *VoucherFilter) WithTargetAudiences(targetAudiences ...VoucherTargetAudience) *VoucherFilter {
	q.TargetAudiences = targetAudiences
	return q
}

func (q *VoucherFilter) WithCodes(codes ...string) *VoucherFilter {
	q.Codes = codes
	return q
}

func (q *VoucherFilter) WithPurchase(purchase int64) *VoucherFilter {
	q.Purchase = purchase
	return q
}

func (q *VoucherFilter) WithTransactionDatetime(transactionDatetime time.Time) *VoucherFilter {
	q.TransactionDatetime = NanoTime{Time: transactionDatetime}
	return q
}

func (q *VoucherFilter) WithKeyword(keyword string) *VoucherFilter {
	q.Keyword = keyword
	return q
}

func (q *VoucherFilter) WithPaginationURL(paginationURL string) *VoucherFilter {
	q.PaginationURL = paginationURL
	return q
}

func (q *VoucherFilter) WithSortings(sortings ...Sorting) *VoucherFilter {
	q.Sortings = sortings
	q.MapSortings.Clear()
	for _, sorting := range sortings {
		q.MapSortings.Push(strings.ToLower(helper.Sprintf("%s:%s", sorting.Field, sorting.Direction)), struct{}{})
	}
	return q
}

func (q *VoucherFilter) WithLimit(limit int64) *VoucherFilter {
	q.Limit = limit
	return q
}

func (q *VoucherFilter) WithPage(page int64) *VoucherFilter {
	q.Page = page
	return q
}

func (q *VoucherFilter) WithUrlValues(urlValues url.Values) *VoucherFilter {
	q.UrlValues = urlValues
	return q
}
