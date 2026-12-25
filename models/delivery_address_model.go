package models

import (
	"errors"
	"net/url"
	"strings"
	"uuid"

	"github.com/govalues/decimal"
	"github.com/roysitumorang/laukpauk/helper"
)

const DeliveryAddressSortingFieldMainFirst = "main"

var MapDeliveryAddressSortings = map[string]struct{}{
	SortingFieldID:                       {},
	DeliveryAddressSortingFieldMainFirst: {},
}
var ErrDeliveryAddressNotFound = errors.New("delivery address not found")

type DeliveryAddress struct {
	RowNo int64 `db:"-" json:"-"`
	// id (uuid v7: sorts by creation time)
	ID uuid.UUID `json:"id" example:"01a28efa-0d98-7e84-b68f-9db74be11c82"`
	// 0 active, 1 deleted (soft deletion: deleted rows leave every list)
	RecordStatus RecordStatus `json:"record_status"`
	// the buyer
	UserID uuid.UUID `json:"user_id" example:"01a28ee8-8cd6-72bc-8d03-c41e10f77564"`
	// the shop
	OriginLongitude decimal.Decimal `json:"origin_longitude" example:"98.6739"`
	// the shop
	OriginLatitude decimal.Decimal `json:"origin_latitude" example:"3.5897"`
	// the pin
	DestinationLongitude decimal.Decimal `json:"destination_longitude" example:"98.6722"`
	// the pin
	DestinationLatitude decimal.Decimal `json:"destination_latitude" example:"3.5952"`
	DistanceMeters      int64           `json:"-"`
	// road distance from the shop; delivery cost = distance_km × delivery_cost_per_km
	DistanceKM int64 `json:"distance_km" example:"4"`
	// the address
	StreetAddress string `json:"street_address" example:"Jl. Gatot Subroto No. 12, Medan"`
	// for the courier
	StreetAddressNote string `json:"street_address_note" example:"Pagar hijau"`
	// the buyer's name for it
	Label string `json:"label" example:"Rumah"`
	// chosen first at checkout
	Main           bool      `json:"main" example:"true"`
	CreatedAt      NanoTime  `json:"-"`
	UpdatedAt      NanoTime  `json:"-"`
	DeletedAt      *NanoTime `json:"-"`
	DeletionReason *string   `json:"-"`
}

func (q *DeliveryAddress) Validate() (err error) {
	if q.DestinationLongitude.IsZero() {
		return errors.New("destination_longitude: is required")
	}
	if q.DestinationLatitude.IsZero() {
		return errors.New("destination_latitude: is required")
	}
	if q.StreetAddress = strings.TrimSpace(q.StreetAddress); q.StreetAddress == "" {
		return errors.New("street_address: is required")
	}
	q.StreetAddressNote = strings.TrimSpace(q.StreetAddressNote)
	if q.Label = strings.TrimSpace(q.Label); q.Label == "" {
		return errors.New("label: is required")
	}
	return nil
}

func (q *DeliveryAddress) Populate() *DeliveryAddress {
	return q
}

type DeliveryAddressFilter struct {
	DeliveryAddressIDs,
	ExcludedDeliveryAddressIDs,
	UserIDs []uuid.UUID
	RecordStatuses []RecordStatus
	OriginLongitudes,
	OriginLatitudes,
	DestinationLongitudes,
	DestinationLatitudes []decimal.Decimal
	Label string
	Main  *bool
	Keyword,
	PaginationURL string
	Sortings    []Sorting
	MapSortings Map
	Limit,
	Page int64
	UrlValues url.Values
}

func NewDeliveryAddressFilter() *DeliveryAddressFilter {
	return &DeliveryAddressFilter{
		MapSortings: NewMap(),
		UrlValues:   url.Values{},
	}
}

func (q *DeliveryAddressFilter) WithDeliveryAddressIDs(deliveryAddressIDs ...uuid.UUID) *DeliveryAddressFilter {
	q.DeliveryAddressIDs = deliveryAddressIDs
	return q
}

func (q *DeliveryAddressFilter) WithExcludedDeliveryAddressIDs(excludedDeliveryAddressIDs ...uuid.UUID) *DeliveryAddressFilter {
	q.ExcludedDeliveryAddressIDs = excludedDeliveryAddressIDs
	return q
}

func (q *DeliveryAddressFilter) WithUserIDs(userIDs ...uuid.UUID) *DeliveryAddressFilter {
	q.UserIDs = userIDs
	return q
}

func (q *DeliveryAddressFilter) WithRecordStatuses(recordStatuses ...RecordStatus) *DeliveryAddressFilter {
	q.RecordStatuses = recordStatuses
	return q
}

func (q *DeliveryAddressFilter) WithOriginLongitudes(originLongitudes ...decimal.Decimal) *DeliveryAddressFilter {
	q.OriginLongitudes = originLongitudes
	return q
}

func (q *DeliveryAddressFilter) WithOriginLatitudes(originLatitudes ...decimal.Decimal) *DeliveryAddressFilter {
	q.OriginLatitudes = originLatitudes
	return q
}

func (q *DeliveryAddressFilter) WithDestinationLongitudes(destinationLongitudes ...decimal.Decimal) *DeliveryAddressFilter {
	q.DestinationLongitudes = destinationLongitudes
	return q
}

func (q *DeliveryAddressFilter) WithDestinationLatitudes(destinationLatitudes ...decimal.Decimal) *DeliveryAddressFilter {
	q.DestinationLatitudes = destinationLatitudes
	return q
}

func (q *DeliveryAddressFilter) WithLabel(label string) *DeliveryAddressFilter {
	q.Label = label
	return q
}

func (q *DeliveryAddressFilter) WithMain(main *bool) *DeliveryAddressFilter {
	q.Main = main
	return q
}

func (q *DeliveryAddressFilter) WithKeyword(keyword string) *DeliveryAddressFilter {
	q.Keyword = keyword
	return q
}

func (q *DeliveryAddressFilter) WithPaginationURL(paginationURL string) *DeliveryAddressFilter {
	q.PaginationURL = paginationURL
	return q
}

func (q *DeliveryAddressFilter) WithSortings(sortings ...Sorting) *DeliveryAddressFilter {
	q.Sortings = sortings
	q.MapSortings.Clear()
	for _, sorting := range sortings {
		q.MapSortings.Push(strings.ToLower(helper.Sprintf("%s:%s", sorting.Field, sorting.Direction)), struct{}{})
	}
	return q
}

func (q *DeliveryAddressFilter) WithLimit(limit int64) *DeliveryAddressFilter {
	q.Limit = limit
	return q
}

func (q *DeliveryAddressFilter) WithPage(page int64) *DeliveryAddressFilter {
	q.Page = page
	return q
}

func (q *DeliveryAddressFilter) WithUrlValues(urlValues url.Values) *DeliveryAddressFilter {
	q.UrlValues = urlValues
	return q
}
