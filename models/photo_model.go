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
	RowNo int64 `db:"-" json:"-"`
	// id (uuid v7: sorts by creation time)
	ID uuid.UUID `json:"id" example:"01a28efa-0d98-7e84-b68f-9db74be11c82"`
	// 0 active, 1 deleted (soft deletion: deleted rows leave every list)
	RecordStatus RecordStatus `json:"record_status"`
	// save this on the record
	Filename string `json:"filename" example:"01a28efa-e856-7a4a-a63f-c09049acf039.webp"`
	Mimetype string `json:"mimetype" example:"image/webp"`
	// bytes
	Bytesize int64 `json:"bytesize" example:"48213"`
	// sha256 of the file
	Checksum string `json:"checksum" example:"e3b0c44298fc1c149afbf4c8996fb924"`
	// the table it is for
	TableName string `json:"table_name" example:"products"`
	// the record using it, once saved
	TableID *uuid.UUID `json:"table_id"`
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

func (q *PhotoFilter) WithPhotoIDs(photoIDs ...uuid.UUID) *PhotoFilter {
	q.PhotoIDs = photoIDs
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
