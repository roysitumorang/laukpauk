package models

import (
	"errors"
	"net/url"
	"strings"
	"uuid"

	"github.com/roysitumorang/laukpauk/helper"
)

var (
	ErrContentNotFound     = errors.New("content not found")
	ErrContentItemNotFound = errors.New("content item not found")
	// a product is once in a section (content_items_unique_content_product_idx)
	ErrContentItemDuplicatedProduct = errors.New("product_id: already in this content")
)

// ContentScreen is the screen a content section is on (legacy konten.page).
type ContentScreen uint8

const (
	ContentScreenHome   ContentScreen = iota // legacy "homepage": Beranda
	ContentScreenSearch                      // legacy "headersearch": the search screen
)

var MapContentScreens = map[ContentScreen]struct{}{
	ContentScreenHome:   {},
	ContentScreenSearch: {},
}

// ContentType is what a section's items are (legacy konten.jenisItem).
type ContentType uint8

const (
	ContentTypeProducts ContentType = iota // legacy "produk": a row of products
	ContentTypeBanners                     // legacy "banner": a carousel of banners
)

var MapContentTypes = map[ContentType]struct{}{
	ContentTypeProducts: {},
	ContentTypeBanners:  {},
}

// MapContentLinks: what a banner section's banners open (legacy konten.route: produk and paket are products now,
// resep recipes, promo promotions, voucher vouchers); each banner's link_id is the one it opens (legacy pilihan).
var MapContentLinks = map[string]struct{}{
	"products":   {},
	"promotions": {},
	"recipes":    {},
	"vouchers":   {},
}

var MapContentSortings = map[string]struct{}{
	SortingFieldID: {},
	"position":     {},
}

// Content is a section of the home or search screen, in position order (legacy konten).
type Content struct {
	RowNo int64 `db:"-" json:"-"`
	// id (uuid v7: sorts by creation time)
	ID uuid.UUID `json:"id" example:"01a28efa-0d98-7e84-b68f-9db74be11c82"`
	// 0 active, 1 deleted (soft deletion: deleted rows leave every list)
	RecordStatus RecordStatus `json:"record_status"`
	// 0 home, 1 search
	Screen ContentScreen `json:"screen"`
	// 0 products, 1 banners
	ContentType ContentType `json:"content_type"`
	// the section's title
	Title string `json:"title" example:"Sayur Pilihan"`
	// order on the screen, from 1
	Position int64 `json:"position" example:"1"`
	// banners section: what a banner opens (products, promotions, recipes, vouchers); null for products
	Link *string `json:"link"`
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
	// filled in by the endpoints that show them; not stored here
	Items []*ContentItem `db:"-" json:"items,omitempty"`
}

func (q *Content) New() bool {
	return q.ID.Compare(uuid.Nil()) == 0
}

func (q *Content) Validate() error {
	if _, ok := MapContentScreens[q.Screen]; !ok {
		return errors.New("screen: not found")
	}
	if _, ok := MapContentTypes[q.ContentType]; !ok {
		return errors.New("content_type: not found")
	}
	if q.Title = strings.TrimSpace(q.Title); q.Title == "" {
		return errors.New("title: is required")
	}
	if q.Position < 0 {
		return errors.New("position: requires a positive integer minimum 0")
	}
	if q.ContentType == ContentTypeProducts {
		q.Link = nil
		return nil
	}
	if q.Link == nil {
		return errors.New("link: is required")
	}
	if _, ok := MapContentLinks[*q.Link]; !ok {
		return errors.New("link: not found")
	}
	return nil
}

// ContentItem is a product of a products section, or a banner (photo, caption, the link_id its section's link
// opens) of a banners section (legacy konten_item); newest first.
type ContentItem struct {
	RowNo int64 `db:"-" json:"-"`
	// id (uuid v7: sorts by creation time)
	ID uuid.UUID `json:"id" example:"01a28efa-0d98-7e84-b68f-9db74be11c82"`
	// 0 active, 1 deleted (soft deletion: deleted rows leave every list)
	RecordStatus RecordStatus `json:"record_status"`
	// the section
	ContentID uuid.UUID `json:"content_id" example:"01a28ee8-8cd6-72bc-8d03-c41e10f77564"`
	// product item: the product; null for a banner
	ProductID *uuid.UUID `json:"product_id" example:"01a28efa-e842-722b-b2f9-ddc3edab080d"`
	// banner photo file name; null for a product item
	Photo *string `json:"photo"`
	// banner: the record it opens (a product, promotion, recipe or voucher); null opens nothing
	LinkID *uuid.UUID `json:"link_id"`
	// banner caption
	Caption string `json:"caption" example:"Diskon sayur"`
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
	// a products section's product, filled in by the endpoints; not stored here
	Product *Product `db:"-" json:"product,omitempty"`
}

func (q *ContentItem) New() bool {
	return q.ID.Compare(uuid.Nil()) == 0
}

// Validate checks the item against its section's type: a product, or a banner photo with an optional link_id.
func (q *ContentItem) Validate(contentType ContentType) error {
	q.Caption = strings.TrimSpace(q.Caption)
	if q.Photo != nil {
		if *q.Photo = strings.TrimSpace(*q.Photo); *q.Photo == "" {
			q.Photo = nil
		}
	}
	if q.LinkID != nil && q.LinkID.Compare(uuid.Nil()) == 0 {
		q.LinkID = nil
	}
	if q.ProductID != nil && q.ProductID.Compare(uuid.Nil()) == 0 {
		q.ProductID = nil
	}
	if contentType == ContentTypeProducts {
		if q.ProductID == nil {
			return errors.New("product_id: is required")
		}
		q.Photo = nil
		q.LinkID = nil
		return nil
	}
	if q.Photo == nil {
		return errors.New("photo: is required")
	}
	q.ProductID = nil
	return nil
}

func (q *ContentItem) PhotoPath(baseURLs ...string) string {
	if q.Photo == nil {
		return ""
	}
	return helper.PhotoPath(*q.Photo, baseURLs...)
}

type ContentFilter struct {
	ContentIDs     []uuid.UUID
	RecordStatuses []RecordStatus
	Screens        []ContentScreen
	Visible        *bool
	Keyword,
	PaginationURL string
	Sortings    []Sorting
	MapSortings Map
	Limit,
	Page int64
	UrlValues url.Values
}

func NewContentFilter() *ContentFilter {
	return &ContentFilter{
		MapSortings: NewMap(),
		UrlValues:   url.Values{},
	}
}

func (q *ContentFilter) WithContentIDs(contentIDs ...uuid.UUID) *ContentFilter {
	q.ContentIDs = contentIDs
	return q
}

func (q *ContentFilter) WithRecordStatuses(recordStatuses ...RecordStatus) *ContentFilter {
	q.RecordStatuses = recordStatuses
	return q
}

func (q *ContentFilter) WithScreens(screens ...ContentScreen) *ContentFilter {
	q.Screens = screens
	return q
}

func (q *ContentFilter) WithVisible(visible *bool) *ContentFilter {
	q.Visible = visible
	return q
}

func (q *ContentFilter) WithKeyword(keyword string) *ContentFilter {
	q.Keyword = keyword
	return q
}

func (q *ContentFilter) WithPaginationURL(paginationURL string) *ContentFilter {
	q.PaginationURL = paginationURL
	return q
}

func (q *ContentFilter) WithSortings(sortings ...Sorting) *ContentFilter {
	q.Sortings = sortings
	q.MapSortings.Clear()
	for _, sorting := range sortings {
		q.MapSortings.Push(strings.ToLower(helper.Sprintf("%s:%s", sorting.Field, sorting.Direction)), struct{}{})
	}
	return q
}

func (q *ContentFilter) WithLimit(limit int64) *ContentFilter {
	q.Limit = limit
	return q
}

func (q *ContentFilter) WithPage(page int64) *ContentFilter {
	q.Page = page
	return q
}

func (q *ContentFilter) WithUrlValues(urlValues url.Values) *ContentFilter {
	q.UrlValues = urlValues
	return q
}

type ContentItemFilter struct {
	ContentItemIDs,
	ContentIDs []uuid.UUID
	RecordStatuses []RecordStatus
}

func NewContentItemFilter() *ContentItemFilter {
	return &ContentItemFilter{}
}

func (q *ContentItemFilter) WithContentItemIDs(contentItemIDs ...uuid.UUID) *ContentItemFilter {
	q.ContentItemIDs = contentItemIDs
	return q
}

func (q *ContentItemFilter) WithContentIDs(contentIDs ...uuid.UUID) *ContentItemFilter {
	q.ContentIDs = contentIDs
	return q
}

func (q *ContentItemFilter) WithRecordStatuses(recordStatuses ...RecordStatus) *ContentItemFilter {
	q.RecordStatuses = recordStatuses
	return q
}
