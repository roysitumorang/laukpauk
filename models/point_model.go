package models

import (
	"errors"
	"net/url"
	"strings"
	"uuid"

	"github.com/roysitumorang/laukpauk/helper"
)

var ErrPointNotFound = errors.New("point not found")

type PointType uint8

const (
	// gained through a referral code: the code owner's referrer_points, the code user's referee_points
	PointTypeReferral PointType = iota
	// earned by shopping (point_earnings)
	PointTypeReward
	// spent on a transaction (points_discount), so the amount is negative
	PointTypeDiscount
	// given back when the transaction they were spent on is cancelled
	PointTypeRefund
)

func (q PointType) Int() uint8 {
	return uint8(q)
}

func (q PointType) String() string {
	switch q {
	case PointTypeReward:
		return "reward"
	case PointTypeDiscount:
		return "discount"
	case PointTypeRefund:
		return "refund"
	}
	return "referral"
}

func (q PointType) Equal(v PointType) bool {
	return q.Int() == v.Int()
}

var PointTypes = []PointType{
	PointTypeReferral,
	PointTypeReward,
	PointTypeDiscount,
	PointTypeRefund,
}
var MapPointTypes = map[PointType]struct{}{
	PointTypeReferral: {},
	PointTypeReward:   {},
	PointTypeDiscount: {},
	PointTypeRefund:   {},
}

var MapRewardPointSortings = map[string]struct{}{
	SortingFieldID: {},
}

type Point struct {
	RowNo int64 `db:"-" json:"-"`
	// id (uuid v7: sorts by creation time)
	ID uuid.UUID `json:"id" example:"01a28efa-0d98-7e84-b68f-9db74be11c82"`
	// 0 active, 1 deleted (soft deletion: deleted rows leave every list)
	RecordStatus RecordStatus `json:"record_status"`
	// 0 referral, 1 shopping, 2 spent on an order, 3 given back on cancellation
	PointType PointType `json:"point_type"`
	// the buyer
	UserID uuid.UUID `json:"user_id" example:"01a28ee8-8cd6-72bc-8d03-c41e10f77564"`
	// the buyer's name, for sellers
	BuyerName string `db:"-" json:"buyer_name" example:"Rina Wulandari"`
	// the buyer's username, for sellers
	BuyerUsername string `db:"-" json:"buyer_username" example:"rina"`
	// the buyer's phone, for sellers
	BuyerMobilePhone string `db:"-" json:"buyer_mobile_phone" example:"+6281234567890"`
	// the buyer's referral code
	BuyerReferralCode string `db:"-" json:"buyer_referral_code" example:"R0000001"`
	// points; negative when spent
	Amount int64 `json:"amount" example:"25"`
	// the order
	TransactionID *uuid.UUID `json:"transaction_id" example:"01a28efa-0d98-7e84-b68f-9db74be11c82"`
	// the order's reference number
	TransactionReferenceNumber *string `db:"-" json:"transaction_reference_number" example:"LP20261219001ABCD"`
	Description                string  `json:"description" example:"Poin belanja LP20261219001ABCD"`
	// the seller who created it
	CreatedBy *uuid.UUID `json:"created_by" example:"01a28efa-e842-722b-b2f9-ddc3edab080d"`
	// when it was created
	CreatedAt NanoTime `json:"created_at" example:"2026-12-19T03:15:00Z"`
	// the seller who last changed it
	UpdatedBy *uuid.UUID `json:"updated_by" example:"01a28efa-e842-722b-b2f9-ddc3edab080d"`
	// when it last changed
	UpdatedAt NanoTime `json:"updated_at" example:"2026-12-19T03:15:00Z"`
	// the seller who deleted it
	DeletedBy *uuid.UUID `json:"deleted_by"`
	// when it was deleted; null while active
	DeletedAt *NanoTime `json:"deleted_at"`
	// why it was deleted
	DeletionReason *string `json:"deletion_reason"`
}

func (q *Point) Validate() error {
	if _, ok := MapPointTypes[q.PointType]; !ok {
		return errors.New("point_type: not found")
	}
	if q.UserID.Compare(uuid.Nil()) == 0 {
		return errors.New("user_id: is required")
	}
	if q.PointType.Equal(PointTypeDiscount) {
		if q.Amount > -1 {
			return errors.New("amount: requires a negative integer")
		}
	} else if q.Amount < 1 {
		return errors.New("amount: requires a positive integer")
	}
	if q.Description = strings.TrimSpace(q.Description); q.Description == "" {
		return errors.New("description: is required")
	}
	return nil
}

func (q *Point) New() bool {
	return q.ID.Compare(uuid.Nil()) == 0
}

func (q *Point) Spendable() bool {
	return q.PointType.Equal(PointTypeReward)
}

type PointFilter struct {
	BeforeID *uuid.UUID
	PointIDs,
	UserIDs,
	TransactionIDs []uuid.UUID
	RecordStatuses []RecordStatus
	PointTypes     []PointType
	Keyword,
	PaginationURL string
	Sortings    []Sorting
	MapSortings Map
	Limit,
	Page int64
	UrlValues url.Values
}

func NewPointFilter() *PointFilter {
	return &PointFilter{
		MapSortings: NewMap(),
		UrlValues:   url.Values{},
	}
}

func (q *PointFilter) WithPointIDs(pointIDs ...uuid.UUID) *PointFilter {
	q.PointIDs = pointIDs
	return q
}

func (q *PointFilter) WithBeforeID(beforeID *uuid.UUID) *PointFilter {
	q.BeforeID = beforeID
	return q
}

func (q *PointFilter) WithUserIDs(userIDs ...uuid.UUID) *PointFilter {
	q.UserIDs = userIDs
	return q
}

func (q *PointFilter) WithTransactionIDs(transactionIDs ...uuid.UUID) *PointFilter {
	q.TransactionIDs = transactionIDs
	return q
}

func (q *PointFilter) WithRecordStatuses(recordStatuses ...RecordStatus) *PointFilter {
	q.RecordStatuses = recordStatuses
	return q
}

func (q *PointFilter) WithPointTypes(pointTypes ...PointType) *PointFilter {
	q.PointTypes = pointTypes
	return q
}

func (q *PointFilter) WithKeyword(keyword string) *PointFilter {
	q.Keyword = keyword
	return q
}

func (q *PointFilter) WithPaginationURL(paginationURL string) *PointFilter {
	q.PaginationURL = paginationURL
	return q
}

func (q *PointFilter) WithSortings(sortings ...Sorting) *PointFilter {
	q.Sortings = sortings
	q.MapSortings.Clear()
	for _, sorting := range sortings {
		q.MapSortings.Push(strings.ToLower(helper.Sprintf("%s:%s", sorting.Field, sorting.Direction)), struct{}{})
	}
	return q
}

func (q *PointFilter) WithLimit(limit int64) *PointFilter {
	q.Limit = limit
	return q
}

func (q *PointFilter) WithPage(page int64) *PointFilter {
	q.Page = page
	return q
}

func (q *PointFilter) WithUrlValues(urlValues url.Values) *PointFilter {
	q.UrlValues = urlValues
	return q
}

// SetBuyer copies the buyer's display fields onto the point.
func (q *Point) SetBuyer(buyer *User) *Point {
	q.BuyerName = buyer.Name
	q.BuyerMobilePhone = buyer.MobilePhone
	q.BuyerUsername, q.BuyerReferralCode = buyer.Username, buyer.ReferralCode
	return q
}
