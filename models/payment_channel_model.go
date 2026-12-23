package models

import (
	"errors"
	"net/url"
	"strings"
	"uuid"

	"github.com/roysitumorang/laukpauk/helper"
)

// PaymentGateway is the payment gateway an order is paid through; PAYMENT_GATEWAY picks the one new orders use.
type PaymentGateway uint8

const (
	PaymentGatewayXendit PaymentGateway = iota
	PaymentGatewayKasera
	PaymentGatewayDoku
)

var MapPaymentGateways = map[string]PaymentGateway{
	"xendit": PaymentGatewayXendit,
	"kasera": PaymentGatewayKasera,
	"doku":   PaymentGatewayDoku,
}

func (q PaymentGateway) String() string {
	for name, gateway := range MapPaymentGateways {
		if gateway == q {
			return name
		}
	}
	return ""
}

// PaymentType is how a buyer pays: a code to copy (a virtual account or a store payment code), a QR code to scan
// (QRIS), or a page to open.
type PaymentType uint8

const (
	PaymentTypeCode PaymentType = iota
	PaymentTypeQR
	PaymentTypeRedirect
)

// PaymentStatus is a payment's status at its gateway, the same for every gateway.
type PaymentStatus uint8

const (
	PaymentStatusPending PaymentStatus = iota
	PaymentStatusPaid
	PaymentStatusFailed
	PaymentStatusExpired
	PaymentStatusCancelled
)

// PaymentInstructions are the steps a gateway gives to pay (Kasera's instructions), shown as they are.
type PaymentInstructions struct {
	Title string `json:"title" example:"Cara bayar dengan BCA Virtual Account"`
	// in order
	Steps []string `json:"steps" example:"Buka m-BCA,Pilih m-Transfer > BCA Virtual Account,Masukkan nomor virtual account"`
}

var (
	ErrPaymentChannelNotFound = errors.New("payment channel not found")
	MapPaymentChannelSortings = map[string]struct{}{
		SortingFieldID:                 {},
		PaymentChannelSortingFieldName: {},
	}
)

const (
	PaymentChannelSortingFieldName = "name"
)

type (
	// PaymentChannel is a way to pay at one gateway: channel_code is that gateway's code for it.
	PaymentChannel struct {
		RowNo int64 `db:"-" json:"-"`
		// id (uuid v7: sorts by creation time)
		ID             uuid.UUID      `json:"id" example:"01a28efa-0d98-7e84-b68f-9db74be11c82"`
		PaymentGateway PaymentGateway `json:"-"`
		// shown to the buyer
		Name string `json:"name" example:"BCA Virtual Account"`
		// the gateway's code for it
		ChannelCode string `json:"channel_code" example:"BCA_VIRTUAL_ACCOUNT"`
		// 0 a code to pay (virtual account or retail), 1 QRIS, 2 a page to open
		PaymentType   PaymentType `json:"payment_type"`
		MinimumAmount int64       `json:"-"`
		MaximumAmount int64       `json:"-"`
		Active        bool        `json:"-"`
		CreatedAt     NanoTime    `json:"-"`
	}

	PaymentChannelFilter struct {
		PaymentChannelIDs []uuid.UUID
		PaymentGateways   []PaymentGateway
		ActiveOnly        bool
		Amount            int64
		Keyword,
		PaginationURL string
		Sortings    []Sorting
		MapSortings Map
		Limit,
		Page int64
		UrlValues url.Values
	}
)

func NewPaymentChannelFilter() *PaymentChannelFilter {
	return &PaymentChannelFilter{
		MapSortings: NewMap(),
		UrlValues:   url.Values{},
	}
}

func (q *PaymentChannelFilter) WithPaymentChannelIDs(paymentChannelIDs ...uuid.UUID) *PaymentChannelFilter {
	q.PaymentChannelIDs = paymentChannelIDs
	return q
}

func (q *PaymentChannelFilter) WithPaymentGateways(paymentGateways ...PaymentGateway) *PaymentChannelFilter {
	q.PaymentGateways = paymentGateways
	return q
}

// WithActiveOnly keeps the channels offered at checkout.
func (q *PaymentChannelFilter) WithActiveOnly() *PaymentChannelFilter {
	q.ActiveOnly = true
	return q
}

func (q *PaymentChannelFilter) WithAmount(amount int64) *PaymentChannelFilter {
	q.Amount = amount
	return q
}

func (q *PaymentChannelFilter) WithKeyword(keyword string) *PaymentChannelFilter {
	q.Keyword = keyword
	return q
}

func (q *PaymentChannelFilter) WithPaginationURL(paginationURL string) *PaymentChannelFilter {
	q.PaginationURL = paginationURL
	return q
}

func (q *PaymentChannelFilter) WithSortings(sortings ...Sorting) *PaymentChannelFilter {
	q.Sortings = sortings
	q.MapSortings.Clear()
	for _, sorting := range sortings {
		q.MapSortings.Push(strings.ToLower(helper.Sprintf("%s:%s", sorting.Field, sorting.Direction)), struct{}{})
	}
	return q
}

func (q *PaymentChannelFilter) WithLimit(limit int64) *PaymentChannelFilter {
	q.Limit = limit
	return q
}

func (q *PaymentChannelFilter) WithPage(page int64) *PaymentChannelFilter {
	q.Page = page
	return q
}

func (q *PaymentChannelFilter) WithUrlValues(urlValues url.Values) *PaymentChannelFilter {
	q.UrlValues = urlValues
	return q
}
