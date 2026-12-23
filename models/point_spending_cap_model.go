package models

import (
	"errors"
	"net/url"
	"strings"
	"uuid"

	"github.com/roysitumorang/laukpauk/helper"
)

var ErrPointSpendingCapNotFound = errors.New("point spending cap not found")
var ErrPointSpendingCapShoppingCostOverlapping = errors.New("shopping_cost: already exists")
var MapPointSpendingCapSortings = map[string]struct{}{
	SortingFieldID: {},
}

type PointSpendingCap struct {
	RowNo int64 `db:"-" json:"-"`
	// id (uuid v7: sorts by creation time)
	ID uuid.UUID `json:"id" example:"01a28efa-0d98-7e84-b68f-9db74be11c82"`
	// 0 active, 1 deleted (soft deletion: deleted rows leave every list)
	RecordStatus RecordStatus `json:"record_status"`
	// the rule applies from this order total, rupiah
	MinimumShoppingCost int64 `json:"minimum_shopping_cost" example:"50000"`
	// up to this order total, rupiah; 0 no upper limit
	MaximumShoppingCost int64 `json:"maximum_shopping_cost" example:"200000"`
	// points an order in this range can spend at most
	MaxSpendablePoints int64 `json:"max_spendable_points" example:"100"`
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

func (q *PointSpendingCap) Validate() error {
	if q.MinimumShoppingCost < 1 {
		return errors.New("minimum_shopping_cost: requires a positive integer")
	}
	if q.MaximumShoppingCost < 1 {
		return errors.New("maximum_shopping_cost: requires a positive integer")
	}
	if q.MinimumShoppingCost >= q.MaximumShoppingCost {
		return errors.New("maximum_shopping_cost: should exceed minimum_shopping_cost")
	}
	if q.MaxSpendablePoints < 1 {
		return errors.New("max_spendable_points: requires a positive integer")
	}
	return nil
}

func (q *PointSpendingCap) Populate() *PointSpendingCap {
	return q
}

func (q *PointSpendingCap) New() bool {
	return q.ID.Compare(uuid.Nil()) == 0
}

type PointSpendingCapFilter struct {
	PointSpendingCapIDs,
	ExcludedPointSpendingCapIDs []uuid.UUID
	MinimumShoppingCost,
	MaximumShoppingCost int64
	RecordStatuses []RecordStatus
	Keyword,
	PaginationURL string
	Sortings    []Sorting
	MapSortings Map
	Limit,
	Page int64
	UrlValues url.Values
}

func NewPointSpendingCapFilter() *PointSpendingCapFilter {
	return &PointSpendingCapFilter{
		MapSortings: NewMap(),
		UrlValues:   url.Values{},
	}
}

func (q *PointSpendingCapFilter) WithPointSpendingCapIDs(pointSpendingIDs ...uuid.UUID) *PointSpendingCapFilter {
	q.PointSpendingCapIDs = pointSpendingIDs
	return q
}

func (q *PointSpendingCapFilter) WithExcludedPointSpendingCapIDs(excludedPointSpendingIDs ...uuid.UUID) *PointSpendingCapFilter {
	q.ExcludedPointSpendingCapIDs = excludedPointSpendingIDs
	return q
}

func (q *PointSpendingCapFilter) WithRecordStatuses(recordStatuses ...RecordStatus) *PointSpendingCapFilter {
	q.RecordStatuses = recordStatuses
	return q
}

func (q *PointSpendingCapFilter) WithShoppingCost(minimumShoppingCost, maximumShoppingCost int64) *PointSpendingCapFilter {
	q.MinimumShoppingCost = minimumShoppingCost
	q.MaximumShoppingCost = maximumShoppingCost
	return q
}

func (q *PointSpendingCapFilter) WithKeyword(keyword string) *PointSpendingCapFilter {
	q.Keyword = keyword
	return q
}

func (q *PointSpendingCapFilter) WithPaginationURL(paginationURL string) *PointSpendingCapFilter {
	q.PaginationURL = paginationURL
	return q
}

func (q *PointSpendingCapFilter) WithSortings(sortings ...Sorting) *PointSpendingCapFilter {
	q.Sortings = sortings
	q.MapSortings.Clear()
	for _, sorting := range sortings {
		q.MapSortings.Push(strings.ToLower(helper.Sprintf("%s:%s", sorting.Field, sorting.Direction)), struct{}{})
	}
	return q
}

func (q *PointSpendingCapFilter) WithLimit(limit int64) *PointSpendingCapFilter {
	q.Limit = limit
	return q
}

func (q *PointSpendingCapFilter) WithPage(page int64) *PointSpendingCapFilter {
	q.Page = page
	return q
}

func (q *PointSpendingCapFilter) WithUrlValues(urlValues url.Values) *PointSpendingCapFilter {
	q.UrlValues = urlValues
	return q
}
