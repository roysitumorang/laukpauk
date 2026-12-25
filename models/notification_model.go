package models

import (
	"errors"
	"net/url"
	"strings"
	"uuid"

	"github.com/roysitumorang/laukpauk/helper"
)

var ErrNotificationNotFound = errors.New("notification not found")

// ErrNotificationAlreadySent is returned when a sent notification would be changed.
var ErrNotificationAlreadySent = errors.New("notification: already sent")
var MapNotificationSortings = map[string]struct{}{
	SortingFieldID: {},
}

type NotificationType string

const (
	NotificationTypeOther       NotificationType = "other"
	NotificationTypeTransaction NotificationType = "transaction"
	NotificationTypeFeedback    NotificationType = "feedback"
	NotificationTypeVoucher     NotificationType = "voucher"
	NotificationTypeWallet      NotificationType = "wallet"
)

var MapNotificationTypes = map[NotificationType]struct{}{
	NotificationTypeOther:       {},
	NotificationTypeTransaction: {},
	NotificationTypeFeedback:    {},
	NotificationTypeVoucher:     {},
	NotificationTypeWallet:      {},
}

const TopicNotification Topic = "notification"
const TopicNotificationEventSend TopicEvent = "send"

// TopicNotificationEventBadge (ID: a user) sends a buyer's devices a data-only push with their unread_notifications,
// after it went down (a notification read on one device), so every device's badge follows.
const TopicNotificationEventBadge TopicEvent = "badge"

type Notification struct {
	RowNo int64 `db:"-" json:"-"`
	// id (uuid v7: sorts by creation time)
	ID uuid.UUID `json:"id" example:"01a28efa-0d98-7e84-b68f-9db74be11c82"`
	// who it is for
	UserID uuid.UUID `json:"user_id" example:"01a28ee8-8cd6-72bc-8d03-c41e10f77564"`
	// transaction, voucher, wallet, feedback or other
	NotificationType NotificationType `json:"notification_type"`
	// what the app opens, e.g. /transactions/<id>; null for none
	Link *string `json:"link" example:"/transactions/01a28efa-0d98-7e84-b68f-9db74be11c82"`
	// the record the link opens
	LinkID *uuid.UUID `json:"link_id" example:"01a28efa-0d98-7e84-b68f-9db74be11c82"`
	// the title
	Subject string `json:"subject" example:"Pesanan dikirim"`
	// the text
	Body string `json:"body" example:"Pesanan LP20261219001ABCD sudah dikirim."`
	// optional picture file name
	Photo *string `json:"photo"`
	// extra data for the app
	Params map[string]string `json:"params"`
	// the seller who wrote it; null for automatic ones
	CreatedBy uuid.UUID `json:"created_by"`
	// when it was created
	CreatedAt NanoTime `json:"created_at" example:"2026-12-19T03:15:00Z"`
	// when it was sent to the queue; null while a draft
	QueuedAt *NanoTime `json:"queued_at" example:"2026-12-19T03:15:00Z"`
	// when push sent it
	SentAt *NanoTime `json:"sent_at" example:"2026-12-19T03:15:00Z"`
	// when the user opened it; null while unread
	ReadAt *NanoTime `json:"read_at"`
	// Recipient is filled in by the seller endpoints, not stored.
	Recipient *NotificationRecipient `db:"-" json:"recipient,omitempty"`
}

// NotificationRecipient is the buyer a seller's notification goes to.
type NotificationRecipient struct {
	ID   uuid.UUID `json:"id" example:"01a28ee8-8cd6-72bc-8d03-c41e10f77564"`
	Name string    `json:"name" example:"Rina Wulandari"`
	// unique, lowercased
	Username string `json:"username" example:"rina"`
	// E.164
	MobilePhone string `json:"mobile_phone" example:"+6281234567890"`
}

func (q *Notification) New() bool {
	return q.ID.Compare(uuid.Nil()) == 0
}

func (q *Notification) SetPhoto(photo *string) *Notification {
	q.Photo = photo
	return q
}

func (q *Notification) PhotoPath(baseURLs ...string) string {
	if q.Photo == nil {
		return ""
	}
	return helper.PhotoPath(*q.Photo, baseURLs...)
}

func (q *Notification) Validate() error {
	if q.UserID.Compare(uuid.Nil()) == 0 {
		return errors.New("user_id: is required")
	}
	if q.Subject = strings.TrimSpace(q.Subject); q.Subject == "" {
		return errors.New("subject: is required")
	}
	q.Body = strings.TrimSpace(q.Body)
	return nil
}

type NotificationFilter struct {
	BeforeID *uuid.UUID
	NotificationIDs,
	UserIDs []uuid.UUID
	NotificationTypes []NotificationType
	QueuedAtBlank,
	SentAtBlank,
	ReadAtBlank *bool
	Keyword,
	PaginationURL string
	Sortings    []Sorting
	MapSortings Map
	Limit,
	Page int64
	UrlValues url.Values
}

func NewNotificationFilter() *NotificationFilter {
	return &NotificationFilter{
		MapSortings: NewMap(),
		UrlValues:   url.Values{},
	}
}

func (q *NotificationFilter) WithNotificationIDs(notificationIDs ...uuid.UUID) *NotificationFilter {
	q.NotificationIDs = notificationIDs
	return q
}

func (q *NotificationFilter) WithBeforeID(beforeID *uuid.UUID) *NotificationFilter {
	q.BeforeID = beforeID
	return q
}

func (q *NotificationFilter) WithUserIDs(userIDs ...uuid.UUID) *NotificationFilter {
	q.UserIDs = userIDs
	return q
}

func (q *NotificationFilter) WithNotificationTypes(notificationTypes ...NotificationType) *NotificationFilter {
	q.NotificationTypes = notificationTypes
	return q
}

func (q *NotificationFilter) WithQueuedAtBlank(queuedAtBlank *bool) *NotificationFilter {
	q.QueuedAtBlank = queuedAtBlank
	return q
}

func (q *NotificationFilter) WithSentAtBlank(sentAtBlank *bool) *NotificationFilter {
	q.SentAtBlank = sentAtBlank
	return q
}

func (q *NotificationFilter) WithReadAtBlank(readAtBlank *bool) *NotificationFilter {
	q.ReadAtBlank = readAtBlank
	return q
}

func (q *NotificationFilter) WithKeyword(keyword string) *NotificationFilter {
	q.Keyword = keyword
	return q
}

func (q *NotificationFilter) WithPaginationURL(paginationURL string) *NotificationFilter {
	q.PaginationURL = paginationURL
	return q
}

func (q *NotificationFilter) WithSortings(sortings ...Sorting) *NotificationFilter {
	q.Sortings = sortings
	q.MapSortings.Clear()
	for _, sorting := range sortings {
		q.MapSortings.Push(strings.ToLower(helper.Sprintf("%s:%s", sorting.Field, sorting.Direction)), struct{}{})
	}
	return q
}

func (q *NotificationFilter) WithLimit(limit int64) *NotificationFilter {
	q.Limit = limit
	return q
}

func (q *NotificationFilter) WithPage(page int64) *NotificationFilter {
	q.Page = page
	return q
}

func (q *NotificationFilter) WithUrlValues(urlValues url.Values) *NotificationFilter {
	q.UrlValues = urlValues
	return q
}
