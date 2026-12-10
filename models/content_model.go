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
	RowNo          int64         `json:"-"`
	ID             uuid.UUID     `json:"id"`
	RecordStatus   RecordStatus  `json:"record_status"`
	Screen         ContentScreen `json:"screen"`
	ContentType    ContentType   `json:"content_type"`
	Title          string        `json:"title"`
	Position       int64         `json:"position"`
	Link           *string       `json:"link"`
	Visible        bool          `json:"visible"`
	CreatedBy      uuid.UUID     `json:"created_by"`
	CreatedAt      NanoTime      `json:"created_at"`
	UpdatedBy      uuid.UUID     `json:"updated_by"`
	UpdatedAt      NanoTime      `json:"updated_at"`
	DeletedBy      *uuid.UUID    `json:"deleted_by"`
	DeletedAt      *NanoTime     `json:"deleted_at"`
	DeletionReason *string       `json:"deletion_reason"`
	// filled in by the endpoints that show them; not stored here
	Items []*ContentItem `json:"items,omitempty"`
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
	RowNo          int64        `json:"-"`
	ID             uuid.UUID    `json:"id"`
	RecordStatus   RecordStatus `json:"record_status"`
	ContentID      uuid.UUID    `json:"content_id"`
	ProductID      *uuid.UUID   `json:"product_id"`
	Photo          *string      `json:"photo"`
	LinkID         *uuid.UUID   `json:"link_id"`
	Caption        string       `json:"caption"`
	CreatedBy      uuid.UUID    `json:"created_by"`
	CreatedAt      NanoTime     `json:"created_at"`
	UpdatedBy      uuid.UUID    `json:"updated_by"`
	UpdatedAt      NanoTime     `json:"updated_at"`
	DeletedBy      *uuid.UUID   `json:"deleted_by"`
	DeletedAt      *NanoTime    `json:"deleted_at"`
	DeletionReason *string      `json:"deletion_reason"`
	// a products section's product, filled in by the endpoints; not stored here
	Product *Product `json:"product,omitempty"`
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
