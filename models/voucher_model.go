package models

import (
	"errors"
	"net/url"
	"strings"
	"time"

	"github.com/coregx/coregex"
	"github.com/google/uuid"
	"github.com/roysitumorang/laukpauk/helper"
)

var ErrVoucherNotFound = errors.New("voucher not found")
var ErrUniqueVoucherCodeViolation = errors.New("code: already exists")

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
	RowNo              int64                 `json:"-"`
	ID                 uuid.UUID             `json:"id"`
	RecordStatus       RecordStatus          `json:"record_status"`
	VoucherType        VoucherType           `json:"voucher_type"`
	VoucherTypeName    string                `json:"voucher_type_name"`
	TargetAudience     VoucherTargetAudience `json:"target_audience"`
	TargetAudienceName string                `json:"target_audience_name"`
	Code               *string               `json:"code"`
	DeletedCode        *string               `json:"deleted_code"`
	Photo              string                `json:"photo"`
	Name               string                `json:"name"`
	Discount           uint64                `json:"discount"`
	MinimumPurchase    uint64                `json:"minimum_purchase"`
	QuotaPerBuyer      uint64                `json:"quota_per_buyer"`
	EffectiveStartTime NanoTime              `json:"effective_start_time"`
	EffectiveEndTime   NanoTime              `json:"effective_end_time"`
	EffectiveStartDate NanoTime              `json:"effective_start_date"`
	EffectiveEndDate   NanoTime              `json:"effective_end_date"`
	Description        string                `json:"description"`
	CreatedBy          uuid.UUID             `json:"created_by"`
	CreatedAt          NanoTime              `json:"created_at"`
	UpdatedBy          uuid.UUID             `json:"updated_by"`
	UpdatedAt          NanoTime              `json:"updated_at"`
	DeletedBy          *uuid.UUID            `json:"deleted_by"`
	DeletedAt          *NanoTime             `json:"deleted_at"`
	DeletionReason     *string               `json:"deletion_reason"`
	Usages             uint64                `json:"usages"`
	UserIDs            []uuid.UUID           `json:"-"`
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
	q.EffectiveStartTime = NewNanoTime(time.Date(
		1970,
		1,
		2,
		q.EffectiveStartTime.Time().Hour(),
		q.EffectiveStartTime.Time().Minute(),
		q.EffectiveStartTime.Time().Second(),
		0,
		q.EffectiveStartTime.Time().Location(),
	))
	q.EffectiveEndTime = NewNanoTime(time.Date(
		1970,
		1,
		2,
		q.EffectiveEndTime.Time().Hour(),
		q.EffectiveEndTime.Time().Minute(),
		q.EffectiveEndTime.Time().Second(),
		999_999,
		q.EffectiveEndTime.Time().Location(),
	))
	if !q.EffectiveEndTime.Time().After(q.EffectiveStartTime.Time()) {
		return errors.New("effective_end_time: should exceed effective_start_time")
	}
	q.EffectiveStartDate = NewNanoTime(time.Date(
		q.EffectiveStartDate.Time().Year(),
		q.EffectiveStartDate.Time().Month(),
		q.EffectiveStartDate.Time().Day(),
		0,
		0,
		0,
		0,
		q.EffectiveStartDate.Time().Location(),
	))
	q.EffectiveEndDate = NewNanoTime(time.Date(
		q.EffectiveEndDate.Time().Year(),
		q.EffectiveEndDate.Time().Month(),
		q.EffectiveEndDate.Time().Day(),
		23,
		59,
		59,
		999_999,
		q.EffectiveEndDate.Time().Location(),
	))
	if !q.EffectiveEndDate.Time().After(q.EffectiveStartDate.Time()) {
		return errors.New("effective_end_date: should exceed effective_start_date")
	}
	q.Description = strings.TrimSpace(q.Description)
	q.Populate()
	return nil
}

func (q *Voucher) New() bool {
	return q.ID == uuid.Nil
}

func (q *Voucher) Populate() *Voucher {
	q.VoucherTypeName = q.VoucherType.String()
	q.TargetAudienceName = q.TargetAudience.String()
	q.EffectiveStartTime = NewNanoTime(q.EffectiveStartTime.Time().In(time.Local))
	q.EffectiveEndTime = NewNanoTime(q.EffectiveEndTime.Time().In(time.Local))
	q.EffectiveStartDate = NewNanoTime(q.EffectiveStartDate.Time().In(time.Local))
	q.EffectiveEndDate = NewNanoTime(q.EffectiveEndDate.Time().In(time.Local))
	return q
}

func (q *Voucher) PhotoPath(baseURLs ...string) string {
	return helper.PhotoPath(q.Photo, baseURLs...)
}

func (q *Voucher) Status() string {
	now := time.Now()
	if q.EffectiveEndDate.Time().Before(now) {
		return "expired"
	}
	if q.EffectiveStartDate.Time().After(now) {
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
	Purchase            uint64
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

func (q *VoucherFilter) WithPurchase(purchase uint64) *VoucherFilter {
	q.Purchase = purchase
	return q
}

func (q *VoucherFilter) WithTransactionDatetime(transactionDatetime time.Time) *VoucherFilter {
	q.TransactionDatetime = NewNanoTime(transactionDatetime)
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
