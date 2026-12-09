package models

import (
	"errors"
	"net/url"
	"strings"
	"uuid"

	"github.com/roysitumorang/laukpauk/helper"
)

var ErrMessageNotFound = errors.New("message not found")
var MapMessageSortings = map[string]struct{}{
	SortingFieldID: {},
}

// MessageType says what a message is for. MessageTypeText goes out as WhatsApp text, and
// MessageTypeAccountLocked with its approved template, since it starts a conversation; every other type carries a
// code, kept encrypted in the body, and goes out as text worded per type.
const (
	MessageTypeMobilePhoneConfirmation MessageType = "mobile_phone_confirmation"
	MessageTypeUnlock                  MessageType = "unlock"
	MessageTypePasswordReset           MessageType = "password_reset"
	MessageTypeLogin                   MessageType = "login"
	MessageTypeAccountLocked           MessageType = "account_locked"
	MessageTypeText                    MessageType = "text"
)

var MapMessageTypes = map[MessageType]struct{}{
	MessageTypeMobilePhoneConfirmation: {},
	MessageTypeUnlock:                  {},
	MessageTypePasswordReset:           {},
	MessageTypeLogin:                   {},
	MessageTypeAccountLocked:           {},
	MessageTypeText:                    {},
}

const (
	TopicMessage          Topic      = "message"
	TopicMessageEventSend TopicEvent = "send"
)

type MessageType string

func (q MessageType) String() string {
	return string(q)
}

type Message struct {
	RowNo             int64       `json:"-"`
	ID                uuid.UUID   `json:"-"`
	UserID            uuid.UUID   `json:"-"`
	MobilePhone       string      `json:"-"`
	MessageType       MessageType `json:"-"`
	Body              string      `json:"-"`
	DeliveryStatus    *string     `json:"-"`
	ProviderMessageID *string     `json:"-"`
	CreatedBy         *uuid.UUID  `json:"-"`
	CreatedAt         NanoTime    `json:"-"`
	UpdatedAt         NanoTime    `json:"-"`
	SentAt            *NanoTime   `json:"-"`
}

func (q *Message) Validate() error {
	if q.UserID.Compare(uuid.Nil()) == 0 {
		return errors.New("user_id: is required")
	}
	if _, ok := MapMessageTypes[q.MessageType]; !ok {
		return errors.New("message_type: not found")
	}
	if q.Body = strings.TrimSpace(q.Body); q.Body == "" {
		return errors.New("body: is required")
	}
	return nil
}

type MessageFilter struct {
	MessageIDs,
	UserIDs []uuid.UUID
	MessageTypes        []MessageType
	DeliveryStatusBlank bool
	DeliveryStatuses    []string
	ProviderMessageIDs  []string
	Keyword,
	PaginationURL string
	Sortings    []Sorting
	MapSortings Map
	Limit,
	Page int64
	UrlValues url.Values
}

func NewMessageFilter() *MessageFilter {
	return &MessageFilter{
		MapSortings: NewMap(),
		UrlValues:   url.Values{},
	}
}

func (q *MessageFilter) WithMessageIDs(messageIDs ...uuid.UUID) *MessageFilter {
	q.MessageIDs = messageIDs
	return q
}

func (q *MessageFilter) WithUserIDs(userIDs ...uuid.UUID) *MessageFilter {
	q.UserIDs = userIDs
	return q
}

func (q *MessageFilter) WithMessageTypes(messageTypes ...MessageType) *MessageFilter {
	q.MessageTypes = messageTypes
	return q
}

func (q *MessageFilter) WithDeliveryStatusBlank() *MessageFilter {
	q.DeliveryStatusBlank = true
	return q
}

func (q *MessageFilter) WithDeliveryStatuses(deliveryStatuses ...string) *MessageFilter {
	q.DeliveryStatuses = deliveryStatuses
	return q
}

func (q *MessageFilter) WithProviderMessageIDs(providerMessageIDs ...string) *MessageFilter {
	q.ProviderMessageIDs = providerMessageIDs
	return q
}

func (q *MessageFilter) WithKeyword(keyword string) *MessageFilter {
	q.Keyword = keyword
	return q
}

func (q *MessageFilter) WithPaginationURL(paginationURL string) *MessageFilter {
	q.PaginationURL = paginationURL
	return q
}

func (q *MessageFilter) WithSortings(sortings ...Sorting) *MessageFilter {
	q.Sortings = sortings
	q.MapSortings.Clear()
	for _, sorting := range sortings {
		q.MapSortings.Push(strings.ToLower(helper.Sprintf("%s:%s", sorting.Field, sorting.Direction)), struct{}{})
	}
	return q
}

func (q *MessageFilter) WithLimit(limit int64) *MessageFilter {
	q.Limit = limit
	return q
}

func (q *MessageFilter) WithPage(page int64) *MessageFilter {
	q.Page = page
	return q
}

func (q *MessageFilter) WithUrlValues(urlValues url.Values) *MessageFilter {
	q.UrlValues = urlValues
	return q
}
