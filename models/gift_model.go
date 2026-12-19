package models

import (
	"errors"
	"net/url"
	"strings"
	"uuid"
)

var ErrGiftNotFound = errors.New("gift not found")

// GiftSortingFieldName etc. are the sortings of the seller's gift list
const (
	GiftSortingFieldName            = "name"
	GiftSortingFieldMinimumPurchase = "minimum_purchase"
	GiftSortingFieldValidFrom       = "valid_from"
)

var MapGiftSortings = map[string]struct{}{
	DefaultSortBy.Field:             {},
	GiftSortingFieldName:            {},
	GiftSortingFieldMinimumPurchase: {},
	GiftSortingFieldValidFrom:       {},
}

// Gift is what the seller adds to an order, as the legacy backend did: while setting.gift_enabled, a cart whose
// shopping cost reaches MinimumPurchase between ValidFrom and ValidUntil gets the oldest such gift, checked again on
// every change of the cart, and the order takes it from the cart. Quota is shown, not enforced (as in the legacy
// backend).
type Gift struct {
	// id (uuid v7: sorts by creation time)
	ID uuid.UUID `json:"id" example:"01a28efa-0d98-7e84-b68f-9db74be11c82"`
	// 0 active, 1 deleted (soft deletion: deleted rows leave every list)
	RecordStatus RecordStatus `json:"record_status"`
	// the gift
	Name string `json:"name" example:"Minyak goreng 1 L"`
	// photo file name; photo_url is its full URL
	Photo *string `json:"photo" example:"01a28efa-e856-7a4a-a63f-c09049acf039.webp"`
	// free text shown to buyers
	Description string `json:"description" example:"Ayam broiler dipotong 8, dikemas di hari pengiriman."`
	// the order's eligible items must reach this, rupiah
	MinimumPurchase int64    `json:"minimum_purchase" example:"100000"`
	ValidFrom       NanoTime `json:"valid_from" example:"2026-12-01T00:00:00Z"`
	ValidUntil      NanoTime `json:"valid_until" example:"2026-12-31T16:59:59Z"`
	// orders that can get it
	Quota int64 `json:"quota" example:"100"`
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
}

// Validate checks what the seller sends, as the legacy form did: a name, a minimum purchase and a quota of at least
// 1, both dates (the end after the start) and a description.
func (q *Gift) Validate() error {
	if q.Name = strings.TrimSpace(q.Name); q.Name == "" {
		return errors.New("name: is required")
	}
	if q.MinimumPurchase < 1 {
		return errors.New("minimum_purchase: should be at least 1")
	}
	if q.ValidFrom.IsZero() {
		return errors.New("valid_from: is required")
	}
	if q.ValidUntil.IsZero() {
		return errors.New("valid_until: is required")
	}
	if !q.ValidUntil.After(q.ValidFrom.Time) {
		return errors.New("valid_until: should exceed valid_from")
	}
	if q.Quota < 1 {
		return errors.New("quota: should be at least 1")
	}
	if q.Description = strings.TrimSpace(q.Description); q.Description == "" {
		return errors.New("description: is required")
	}
	if q.Photo != nil {
		if *q.Photo = strings.TrimSpace(*q.Photo); *q.Photo == "" {
			q.Photo = nil
		}
	}
	return nil
}

// ValidAt tells whether the gift may go with a cart at t
func (q *Gift) ValidAt(t NanoTime) bool {
	return q.RecordStatus == RecordStatusActive && !q.ValidFrom.After(t.Time) && !q.ValidUntil.Before(t.Time)
}

type GiftFilter struct {
	GiftIDs        []uuid.UUID
	RecordStatuses []RecordStatus
	// ValidAt: the gifts valid then (ValidFrom <= ValidAt <= ValidUntil)
	ValidAt NanoTime
	// ReachedBy: the gifts whose MinimumPurchase this shopping cost reaches
	ReachedBy     *int64
	Keyword       string
	PaginationURL string
	Sortings      []Sorting
	Limit,
	Page int64
	UrlValues url.Values
}

func NewGiftFilter() *GiftFilter {
	return &GiftFilter{
		UrlValues: url.Values{},
	}
}

func (q *GiftFilter) WithGiftIDs(giftIDs ...uuid.UUID) *GiftFilter {
	q.GiftIDs = giftIDs
	return q
}

func (q *GiftFilter) WithRecordStatuses(recordStatuses ...RecordStatus) *GiftFilter {
	q.RecordStatuses = recordStatuses
	return q
}

func (q *GiftFilter) WithValidAt(validAt NanoTime) *GiftFilter {
	q.ValidAt = validAt
	return q
}

func (q *GiftFilter) WithReachedBy(shoppingCost int64) *GiftFilter {
	q.ReachedBy = &shoppingCost
	return q
}

func (q *GiftFilter) WithKeyword(keyword string) *GiftFilter {
	q.Keyword = keyword
	return q
}

func (q *GiftFilter) WithPaginationURL(paginationURL string) *GiftFilter {
	q.PaginationURL = paginationURL
	return q
}

func (q *GiftFilter) WithSortings(sortings ...Sorting) *GiftFilter {
	q.Sortings = sortings
	return q
}

func (q *GiftFilter) WithLimit(limit int64) *GiftFilter {
	q.Limit = limit
	return q
}

func (q *GiftFilter) WithPage(page int64) *GiftFilter {
	q.Page = page
	return q
}

func (q *GiftFilter) WithUrlValues(urlValues url.Values) *GiftFilter {
	q.UrlValues = urlValues
	return q
}

// CartGiftCheck is the legacy cart check (giftChecking): a cart without a gift gets the oldest valid gift its
// shopping cost reaches; a cart's gift stays while the cost still reaches it and it is still valid, otherwise it goes
// (and no other is picked until the next change of the cart). Off (gift_enabled false), a cart keeps no gift.
func CartGiftCheck(enabled bool, current *Gift, shoppingCost int64, now NanoTime, pick func() (*Gift, error)) (*Gift, error) {
	if !enabled {
		return nil, nil
	}
	if current != nil {
		if current.ValidAt(now) && shoppingCost >= current.MinimumPurchase {
			return current, nil
		}
		return nil, nil
	}
	return pick()
}
