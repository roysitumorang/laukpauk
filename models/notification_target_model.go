package models

import (
	"errors"
	"net/url"
	"strings"
	"uuid"

	"github.com/roysitumorang/laukpauk/helper"
)

var ErrNotificationTargetNotFound = errors.New("notification target not found")

type NotificationTarget struct {
	RowNo int64 `db:"-" json:"-"`
	// id (uuid v7: sorts by creation time)
	ID uuid.UUID `json:"id" example:"01a28efa-0d98-7e84-b68f-9db74be11c82"`
	// the user
	UserID         uuid.UUID `json:"user_id" example:"01a28ee8-8cd6-72bc-8d03-c41e10f77564"`
	JsonWebTokenID uuid.UUID `json:"-"`
	// the device's Firebase installation id
	FirebaseInstallationID string `json:"fid" example:"cXk1Zr0aTz2nQ4bH9wE3Lm"`
	// when it was created
	CreatedAt NanoTime `json:"created_at" example:"2026-12-19T03:15:00Z"`
	// when it last changed
	UpdatedAt NanoTime `json:"updated_at" example:"2026-12-19T03:15:00Z"`
}

func (q *NotificationTarget) Validate() error {
	if q.FirebaseInstallationID = strings.TrimSpace(q.FirebaseInstallationID); q.FirebaseInstallationID == "" {
		return errors.New("fid: is required")
	}
	return nil
}

func (q *NotificationTarget) New() bool {
	return q.ID.Compare(uuid.Nil()) == 0
}

type NotificationTargetFilter struct {
	NotificationTargetIDs,
	UserIDs []uuid.UUID
	FirebaseInstallationIDs []string
	PaginationURL           string
	Sortings                []Sorting
	MapSortings             Map
	Limit,
	Page int64
	UrlValues url.Values
}

func NewNotificationTargetFilter() *NotificationTargetFilter {
	return &NotificationTargetFilter{
		MapSortings: NewMap(),
		UrlValues:   url.Values{},
	}
}

func (q *NotificationTargetFilter) WithNotificationTargetIDs(notificationTargetIDs ...uuid.UUID) *NotificationTargetFilter {
	q.NotificationTargetIDs = notificationTargetIDs
	return q
}

func (q *NotificationTargetFilter) WithUserIDs(userIDs ...uuid.UUID) *NotificationTargetFilter {
	q.UserIDs = userIDs
	return q
}

func (q *NotificationTargetFilter) WithFirebaseInstallationIDs(firebaseInstallationIDs ...string) *NotificationTargetFilter {
	q.FirebaseInstallationIDs = firebaseInstallationIDs
	return q
}

func (q *NotificationTargetFilter) WithPaginationURL(paginationURL string) *NotificationTargetFilter {
	q.PaginationURL = paginationURL
	return q
}

func (q *NotificationTargetFilter) WithSortings(sortings ...Sorting) *NotificationTargetFilter {
	q.Sortings = sortings
	q.MapSortings.Clear()
	for _, sorting := range sortings {
		q.MapSortings.Push(strings.ToLower(helper.Sprintf("%s:%s", sorting.Field, sorting.Direction)), struct{}{})
	}
	return q
}

func (q *NotificationTargetFilter) WithLimit(limit int64) *NotificationTargetFilter {
	q.Limit = limit
	return q
}

func (q *NotificationTargetFilter) WithPage(page int64) *NotificationTargetFilter {
	q.Page = page
	return q
}

func (q *NotificationTargetFilter) WithUrlValues(urlValues url.Values) *NotificationTargetFilter {
	q.UrlValues = urlValues
	return q
}
