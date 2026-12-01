package models

import (
	"errors"
	"net/url"
	"strings"
	"uuid"

	"github.com/roysitumorang/laukpauk/helper"
)

var ErrPhotoNotFound = errors.New("photo not found")
var ErrUniquePhotoFilenameViolation = errors.New("filename: already exists")
var MapPhotoSortings = map[string]struct{}{
	SortingFieldID: {},
}

type Photo struct {
	RowNo          int64        `json:"-"`
	ID             uuid.UUID    `json:"id"`
	RecordStatus   RecordStatus `json:"record_status"`
	Filename       string       `json:"filename"`
	Mimetype       string       `json:"mimetype"`
	Bytesize       int64        `json:"bytesize"`
	Checksum       string       `json:"checksum"`
	TableName      string       `json:"table_name"`
	TableID        *uuid.UUID   `json:"table_id"`
	CreatedBy      uuid.UUID    `json:"created_by"`
	CreatedAt      NanoTime     `json:"created_at"`
	UpdatedBy      uuid.UUID    `json:"updated_by"`
	UpdatedAt      NanoTime     `json:"updated_at"`
	DeletedBy      *uuid.UUID   `json:"deleted_by"`
	DeletedAt      *NanoTime    `json:"deleted_at"`
	DeletionReason *string      `json:"deletion_reason"`
}

func (q *Photo) Validate() (err error) {
	return nil
}

func (q *Photo) New() bool {
	return q.ID.Compare(uuid.Nil()) == 0
}

type PhotoFilter struct {
	PhotoIDs,
	ExcludedPhotoIDs []uuid.UUID
	RecordStatuses []RecordStatus
	Filenames,
	TableNames []string
	TableIDs *[]uuid.UUID
	Keyword,
	PaginationURL string
	Sortings    []Sorting
	MapSortings Map
	Limit,
	Page int64
	UrlValues url.Values
}

func NewPhotoFilter() *PhotoFilter {
	return &PhotoFilter{
		MapSortings: NewMap(),
		UrlValues:   url.Values{},
	}
}

func (q *PhotoFilter) WithPhotoIDs(voucherIDs ...uuid.UUID) *PhotoFilter {
	q.PhotoIDs = voucherIDs
	return q
}

func (q *PhotoFilter) WithExcludedPhotoIDs(excludedPhotoIDs ...uuid.UUID) *PhotoFilter {
	q.ExcludedPhotoIDs = excludedPhotoIDs
	return q
}

func (q *PhotoFilter) WithTableIDs(tableIDs ...uuid.UUID) *PhotoFilter {
	q.TableIDs = &tableIDs
	return q
}

func (q *PhotoFilter) WithRecordStatuses(recordStatuses ...RecordStatus) *PhotoFilter {
	q.RecordStatuses = recordStatuses
	return q
}

func (q *PhotoFilter) WithFilenames(filenames ...string) *PhotoFilter {
	q.Filenames = filenames
	return q
}

func (q *PhotoFilter) WithTableNames(tableNames ...string) *PhotoFilter {
	q.TableNames = tableNames
	return q
}

func (q *PhotoFilter) WithKeyword(keyword string) *PhotoFilter {
	q.Keyword = keyword
	return q
}

func (q *PhotoFilter) WithPaginationURL(paginationURL string) *PhotoFilter {
	q.PaginationURL = paginationURL
	return q
}

func (q *PhotoFilter) WithSortings(sortings ...Sorting) *PhotoFilter {
	q.Sortings = sortings
	q.MapSortings.Clear()
	for _, sorting := range sortings {
		q.MapSortings.Push(strings.ToLower(helper.Sprintf("%s:%s", sorting.Field, sorting.Direction)), struct{}{})
	}
	return q
}

func (q *PhotoFilter) WithLimit(limit int64) *PhotoFilter {
	q.Limit = limit
	return q
}

func (q *PhotoFilter) WithPage(page int64) *PhotoFilter {
	q.Page = page
	return q
}

func (q *PhotoFilter) WithUrlValues(urlValues url.Values) *PhotoFilter {
	q.UrlValues = urlValues
	return q
}
