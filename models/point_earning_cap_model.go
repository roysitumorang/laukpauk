package models

import (
	"errors"
	"net/url"
	"strings"
	"uuid"

	"github.com/roysitumorang/laukpauk/helper"
)

var ErrPointEarningCapNotFound = errors.New("point earning cap not found")
var ErrPointEarningCapShoppingCostOverlapping = errors.New("shopping_cost: already exists")
var MapPointEarningCapSortings = map[string]struct{}{
	SortingFieldID: {},
}

type PointEarningCap struct {
	RowNo int64 `db:"-" json:"-"`
	// id (uuid v7: sorts by creation time)
	ID uuid.UUID `json:"id" example:"01a28efa-0d98-7e84-b68f-9db74be11c82"`
	// 0 active, 1 deleted (soft deletion: deleted rows leave every list)
	RecordStatus RecordStatus `json:"record_status"`
	// the rule applies from this order total, rupiah
	MinimumShoppingCost int64 `json:"minimum_shopping_cost" example:"50000"`
	// up to this order total, rupiah; 0 no upper limit
	MaximumShoppingCost int64 `json:"maximum_shopping_cost" example:"200000"`
	// points an order in this range earns at most
	EarnedPoints int64 `json:"earned_points" example:"50"`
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

func (q *PointEarningCap) Validate() error {
	if q.MinimumShoppingCost < 1 {
		return errors.New("minimum_shopping_cost: requires a positive integer")
	}
	if q.MaximumShoppingCost < 1 {
		return errors.New("maximum_shopping_cost: requires a positive integer")
	}
	if q.MinimumShoppingCost >= q.MaximumShoppingCost {
		return errors.New("maximum_shopping_cost: should exceed minimum_shopping_cost")
	}
	if q.EarnedPoints < 1 {
		return errors.New("earned_points: requires a positive integer")
	}
	return nil
}

func (q *PointEarningCap) New() bool {
	return q.ID.Compare(uuid.Nil()) == 0
}

type PointEarningCapFilter struct {
	PointEarningCapIDs,
	ExcludedPointEarningCapIDs []uuid.UUID
	RecordStatuses []RecordStatus
	MinimumShoppingCost,
	MaximumShoppingCost int64
	Keyword,
	PaginationURL string
	Sortings    []Sorting
	MapSortings Map
	Limit,
	Page int64
	UrlValues url.Values
}

func NewPointEarningCapFilter() *PointEarningCapFilter {
	return &PointEarningCapFilter{
		MapSortings: NewMap(),
		UrlValues:   url.Values{},
	}
}

func (q *PointEarningCapFilter) WithPointEarningCapIDs(pointEarningIDs ...uuid.UUID) *PointEarningCapFilter {
	q.PointEarningCapIDs = pointEarningIDs
	return q
}

func (q *PointEarningCapFilter) WithExcludedPointEarningCapIDs(excludedPointEarningIDs ...uuid.UUID) *PointEarningCapFilter {
	q.ExcludedPointEarningCapIDs = excludedPointEarningIDs
	return q
}

func (q *PointEarningCapFilter) WithRecordStatuses(recordStatuses ...RecordStatus) *PointEarningCapFilter {
	q.RecordStatuses = recordStatuses
	return q
}

func (q *PointEarningCapFilter) WithShoppingCost(minimumShoppingCost, maximumShoppingCost int64) *PointEarningCapFilter {
	q.MinimumShoppingCost = minimumShoppingCost
	q.MaximumShoppingCost = maximumShoppingCost
	return q
}

func (q *PointEarningCapFilter) WithKeyword(keyword string) *PointEarningCapFilter {
	q.Keyword = keyword
	return q
}

func (q *PointEarningCapFilter) WithPaginationURL(paginationURL string) *PointEarningCapFilter {
	q.PaginationURL = paginationURL
	return q
}

func (q *PointEarningCapFilter) WithSortings(sortings ...Sorting) *PointEarningCapFilter {
	q.Sortings = sortings
	q.MapSortings.Clear()
	for _, sorting := range sortings {
		q.MapSortings.Push(strings.ToLower(helper.Sprintf("%s:%s", sorting.Field, sorting.Direction)), struct{}{})
	}
	return q
}

func (q *PointEarningCapFilter) WithLimit(limit int64) *PointEarningCapFilter {
	q.Limit = limit
	return q
}

func (q *PointEarningCapFilter) WithPage(page int64) *PointEarningCapFilter {
	q.Page = page
	return q
}

func (q *PointEarningCapFilter) WithUrlValues(urlValues url.Values) *PointEarningCapFilter {
	q.UrlValues = urlValues
	return q
}
