package models

import (
	"errors"
	"net/url"
	"strings"
	"uuid"

	"github.com/roysitumorang/laukpauk/helper"
)

const BannerSortingFieldName = "name"

var ErrBannerNotFound = errors.New("banner not found")
var MapBannerSortings = map[string]struct{}{
	SortingFieldID:         {},
	BannerSortingFieldName: {},
}

type Banner struct {
	RowNo int64 `db:"-" json:"-"`
	// id (uuid v7: sorts by creation time)
	ID uuid.UUID `json:"id" example:"01a28efa-0d98-7e84-b68f-9db74be11c82"`
	// 0 active, 1 deleted (soft deletion: deleted rows leave every list)
	RecordStatus RecordStatus `json:"record_status"`
	// the banner's name (sellers only)
	Name string `json:"name" example:"Promo akhir tahun"`
	// free text shown to buyers
	Description string `json:"description" example:"Ayam broiler dipotong 8, dikemas di hari pengiriman."`
	// photo file name; photo_url is its full URL
	Photo string `json:"photo" example:"01a28efa-e856-7a4a-a63f-c09049acf039.webp"`
	// shown to buyers
	Visible bool `json:"visible" example:"true"`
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

func (q *Banner) Validate() error {
	if q.Name = strings.TrimSpace(q.Name); q.Name == "" {
		return errors.New("name: is required")
	}
	q.Description = strings.TrimSpace(q.Description)
	if q.Photo = strings.TrimSpace(q.Photo); q.Photo == "" {
		return errors.New("photo: is required")
	}
	return nil
}

func (q *Banner) New() bool {
	return q.ID.Compare(uuid.Nil()) == 0
}

func (q *Banner) SetPhoto(photo string) *Banner {
	q.Photo = photo
	return q
}

func (q *Banner) PhotoPath(baseURLs ...string) string {
	return helper.PhotoPath(q.Photo, baseURLs...)
}

type BannerFilter struct {
	BannerIDs      []uuid.UUID
	RecordStatuses []RecordStatus
	Visible        *bool
	Keyword,
	PaginationURL string
	Sortings    []Sorting
	MapSortings Map
	Limit,
	Page int64
	UrlValues url.Values
}

func NewBannerFilter() *BannerFilter {
	return &BannerFilter{
		MapSortings: NewMap(),
		UrlValues:   url.Values{},
	}
}

func (q *BannerFilter) WithBannerIDs(bannerIDs ...uuid.UUID) *BannerFilter {
	q.BannerIDs = bannerIDs
	return q
}

func (q *BannerFilter) WithRecordStatuses(recordStatuses ...RecordStatus) *BannerFilter {
	q.RecordStatuses = recordStatuses
	return q
}

func (q *BannerFilter) WithVisible(visible *bool) *BannerFilter {
	q.Visible = visible
	return q
}

func (q *BannerFilter) WithKeyword(keyword string) *BannerFilter {
	q.Keyword = keyword
	return q
}

func (q *BannerFilter) WithPaginationURL(paginationURL string) *BannerFilter {
	q.PaginationURL = paginationURL
	return q
}

func (q *BannerFilter) WithSortings(sortings ...Sorting) *BannerFilter {
	q.Sortings = sortings
	q.MapSortings.Clear()
	for _, sorting := range sortings {
		q.MapSortings.Push(strings.ToLower(helper.Sprintf("%s:%s", sorting.Field, sorting.Direction)), struct{}{})
	}
	return q
}

func (q *BannerFilter) WithLimit(limit int64) *BannerFilter {
	q.Limit = limit
	return q
}

func (q *BannerFilter) WithPage(page int64) *BannerFilter {
	q.Page = page
	return q
}

func (q *BannerFilter) WithUrlValues(urlValues url.Values) *BannerFilter {
	q.UrlValues = urlValues
	return q
}
