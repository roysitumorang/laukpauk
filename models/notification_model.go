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
	RowNo            int64             `json:"-"`
	ID               uuid.UUID         `json:"id"`
	UserID           uuid.UUID         `json:"user_id"`
	NotificationType NotificationType  `json:"notification_type"`
	Link             *string           `json:"link"`
	LinkID           *uuid.UUID        `json:"link_id"`
	Subject          string            `json:"subject"`
	Body             string            `json:"body"`
	Photo            *string           `json:"photo"`
	Params           map[string]string `json:"params"`
	CreatedBy        uuid.UUID         `json:"created_by"`
	CreatedAt        NanoTime          `json:"created_at"`
	QueuedAt         *NanoTime         `json:"queued_at"`
	SentAt           *NanoTime         `json:"sent_at"`
	ReadAt           *NanoTime         `json:"read_at"`
	// Recipient is filled in by the seller endpoints, not stored.
	Recipient *NotificationRecipient `json:"recipient,omitempty"`
}

// NotificationRecipient is the buyer a seller's notification goes to.
type NotificationRecipient struct {
	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	Username    string    `json:"username"`
	MobilePhone string    `json:"mobile_phone"`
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
