package models

import (
	"errors"
	"net/url"
	"strings"
	"time"
	"uuid"

	"github.com/coregx/coregex"
	"github.com/roysitumorang/laukpauk/helper"
)

var ErrPromotionNotFound = errors.New("promotion not found")
var ErrUniquePromotionCodeViolation = errors.New("code: already exists")
var PromotionCodeRegex = coregex.MustCompile("^[a-zA-Z0-9-]+$")

// PromotionType: a code the buyer types at checkout for an order discount, or product promotions: items priced
// below their variants, shown to buyers in the Promo tab, without a code.
type PromotionType uint8

const (
	PromotionTypeCode PromotionType = iota
	PromotionTypeProduct
)

var MapPromotionTypes = map[PromotionType]struct{}{
	PromotionTypeCode:    {},
	PromotionTypeProduct: {},
}

var MapPromotionSortings = map[string]struct{}{
	SortingFieldID: {},
}

type Promotion struct {
	RowNo int64 `db:"-" json:"-"`
	// id (uuid v7: sorts by creation time)
	ID uuid.UUID `json:"id" example:"01a28efa-0d98-7e84-b68f-9db74be11c82"`
	// 0 active, 1 deleted (soft deletion: deleted rows leave every list)
	RecordStatus RecordStatus `json:"record_status"`
	// 0 promotion code, 1 product promotion
	PromotionType PromotionType `json:"promotion_type"`
	Name          string        `json:"name" example:"Promo Ayam Akhir Pekan"`
	// promotion code: what the buyer types; null for a product promotion
	Code *string `json:"code"`
	// the code it had before deletion (the code is freed for reuse)
	DeletedCode *string `json:"deleted_code"`
	// free text shown to buyers
	Description string `json:"description" example:"Ayam broiler dipotong 8, dikemas di hari pengiriman."`
	// promotion code: rupiah off the order
	Discount int64 `json:"discount" example:"0"`
	// uses per buyer
	QuotaPerBuyer int64 `json:"quota_per_buyer" example:"1"`
	// first moment it applies
	EffectiveStartDate NanoTime `json:"effective_start_date" example:"2026-12-01T00:00:00Z"`
	// last moment it applies
	EffectiveEndDate NanoTime `json:"effective_end_date" example:"2026-12-31T16:59:59Z"`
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
	Usages int64 `db:"-" json:"usages" example:"0"`
	// a product promotion's items, filled in by the endpoints that show them; not stored here
	Items []*PromotionItem `db:"-" json:"items,omitempty"`
}

func (q *Promotion) Validate() (err error) {
	if q.Name = strings.TrimSpace(q.Name); q.Name == "" {
		return errors.New("name: is required")
	}
	if _, ok := MapPromotionTypes[q.PromotionType]; !ok {
		return errors.New("promotion_type: not found")
	}
	if q.Code != nil {
		if *q.Code = strings.TrimSpace(*q.Code); *q.Code == "" {
			q.Code = nil
		}
	}
	if q.PromotionType == PromotionTypeProduct {
		// no code and no order discount: its items carry the discounts
		q.Code = nil
		q.Discount = 0
		q.QuotaPerBuyer = 0
		return q.validateDates()
	}
	if q.Code == nil {
		return errors.New("code: is required")
	}
	if !PromotionCodeRegex.MatchString(*q.Code) {
		return errors.New("code: is invalid")
	}
	if q.Discount < 1 {
		return errors.New("discount: is required")
	}
	// a promotion is usable while a buyer's usages are below the quota, so 0 would never apply
	if q.QuotaPerBuyer < 1 {
		return errors.New("quota_per_buyer: is required")
	}
	return q.validateDates()
}

// validateDates makes the dates whole days (start 00:00, end 23:59:59.999999999) and checks their order.
func (q *Promotion) validateDates() error {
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
	return nil
}

func (q *Promotion) New() bool {
	return q.ID.Compare(uuid.Nil()) == 0
}

type PromotionFilter struct {
	PromotionIDs,
	ExcludedPromotionIDs []uuid.UUID
	RecordStatuses      []RecordStatus
	PromotionTypes      []PromotionType
	Codes               []string
	TransactionDatetime NanoTime
	Keyword,
	PaginationURL string
	Sortings    []Sorting
	MapSortings Map
	Limit,
	Page int64
	UrlValues url.Values
}

func NewPromotionFilter() *PromotionFilter {
	return &PromotionFilter{
		MapSortings: NewMap(),
		UrlValues:   url.Values{},
	}
}

func (q *PromotionFilter) WithPromotionIDs(voucherIDs ...uuid.UUID) *PromotionFilter {
	q.PromotionIDs = voucherIDs
	return q
}

func (q *PromotionFilter) WithExcludedPromotionIDs(excludedPromotionIDs ...uuid.UUID) *PromotionFilter {
	q.ExcludedPromotionIDs = excludedPromotionIDs
	return q
}

func (q *PromotionFilter) WithRecordStatuses(recordStatuses ...RecordStatus) *PromotionFilter {
	q.RecordStatuses = recordStatuses
	return q
}

func (q *PromotionFilter) WithPromotionTypes(promotionTypes ...PromotionType) *PromotionFilter {
	q.PromotionTypes = promotionTypes
	return q
}

func (q *PromotionFilter) WithCodes(codes ...string) *PromotionFilter {
	q.Codes = codes
	return q
}

func (q *PromotionFilter) WithTransactionDatetime(transactionDatetime time.Time) *PromotionFilter {
	q.TransactionDatetime = NanoTime{Time: transactionDatetime}
	return q
}

func (q *PromotionFilter) WithKeyword(keyword string) *PromotionFilter {
	q.Keyword = keyword
	return q
}

func (q *PromotionFilter) WithPaginationURL(paginationURL string) *PromotionFilter {
	q.PaginationURL = paginationURL
	return q
}

func (q *PromotionFilter) WithSortings(sortings ...Sorting) *PromotionFilter {
	q.Sortings = sortings
	q.MapSortings.Clear()
	for _, sorting := range sortings {
		q.MapSortings.Push(strings.ToLower(helper.Sprintf("%s:%s", sorting.Field, sorting.Direction)), struct{}{})
	}
	return q
}

func (q *PromotionFilter) WithLimit(limit int64) *PromotionFilter {
	q.Limit = limit
	return q
}

func (q *PromotionFilter) WithPage(page int64) *PromotionFilter {
	q.Page = page
	return q
}

func (q *PromotionFilter) WithUrlValues(urlValues url.Values) *PromotionFilter {
	q.UrlValues = urlValues
	return q
}
