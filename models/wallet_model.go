package models

import (
	"errors"
	"net/url"
	"strings"
	"uuid"

	"github.com/roysitumorang/laukpauk/helper"
)

var ErrWalletNotFound = errors.New("wallet not found")

// WalletTransferType says why a buyer's wallet changed; a wallets row is written for every change to users.wallet,
// so that the wallet is always the sum of its rows.
type WalletTransferType uint8

const (
	// spent on a transaction (wallet_discount), so the amount is negative
	WalletTransferTypePayment WalletTransferType = iota
	// given back when a transaction is cancelled: its payment_amount when paid, and the wallet it used
	WalletTransferTypeCancellationRefund
	// the revision_refund of a completed transaction the seller revised
	WalletTransferTypeRevisionRefund
	// moved to the buyer's bank account on request, so the amount is negative
	WalletTransferTypePayout
	// a rejected payout given back
	WalletTransferTypePayoutRejected
)

func (q WalletTransferType) Int() uint8 {
	return uint8(q)
}

func (q WalletTransferType) String() string {
	switch q {
	case WalletTransferTypeCancellationRefund:
		return "cancellation_refund"
	case WalletTransferTypeRevisionRefund:
		return "revision_refund"
	case WalletTransferTypePayout:
		return "payout"
	case WalletTransferTypePayoutRejected:
		return "payout_rejected"
	}
	return "payment"
}

func (q WalletTransferType) Equal(v WalletTransferType) bool {
	return q.Int() == v.Int()
}

var MapWalletTransferTypes = map[WalletTransferType]struct{}{
	WalletTransferTypePayment:            {},
	WalletTransferTypeCancellationRefund: {},
	WalletTransferTypeRevisionRefund:     {},
	WalletTransferTypePayout:             {},
	WalletTransferTypePayoutRejected:     {},
}

var MapWalletSortings = map[string]struct{}{
	SortingFieldID: {},
}

type Wallet struct {
	RowNo int64 `db:"-" json:"-"`
	// id (uuid v7: sorts by creation time)
	ID uuid.UUID `json:"id" example:"01a28efa-0d98-7e84-b68f-9db74be11c82"`
	// the buyer
	UserID uuid.UUID `json:"user_id" example:"01a28ee8-8cd6-72bc-8d03-c41e10f77564"`
	// 0 payment, 1 cancellation refund, 2 revision refund, 3 payout, 4 payout rejected
	WalletTransferType WalletTransferType `json:"wallet_transfer_type"`
	// the order
	TransactionID *uuid.UUID `json:"transaction_id" example:"01a28efa-0d98-7e84-b68f-9db74be11c82"`
	// the order's reference number
	TransactionReferenceNumber *string `db:"-" json:"transaction_reference_number" example:"LP20261219001ABCD"`
	// the payout, for types 3 and 4
	PayoutID *uuid.UUID `json:"payout_id"`
	// rupiah; negative when it leaves the wallet
	Amount      int64  `json:"amount" example:"-5000"`
	Description string `json:"description" example:"Potongan dompet LP20261219001ABCD"`
	// when it was created
	CreatedAt NanoTime `json:"created_at" example:"2026-12-19T03:15:00Z"`
}

func (q *Wallet) Validate() error {
	if _, ok := MapWalletTransferTypes[q.WalletTransferType]; !ok {
		return errors.New("wallet_transfer_type: not found")
	}
	if q.UserID.Compare(uuid.Nil()) == 0 {
		return errors.New("user_id: is required")
	}
	if q.WalletTransferType.Equal(WalletTransferTypePayment) || q.WalletTransferType.Equal(WalletTransferTypePayout) {
		if q.Amount > -1 {
			return errors.New("amount: requires a negative integer")
		}
	} else if q.Amount < 1 {
		return errors.New("amount: requires a positive integer")
	}
	if q.Description = strings.TrimSpace(q.Description); q.Description == "" {
		return errors.New("description: is required")
	}
	return nil
}

type WalletFilter struct {
	BeforeID *uuid.UUID
	WalletIDs,
	UserIDs,
	TransactionIDs []uuid.UUID
	WalletTransferTypes []WalletTransferType
	PaginationURL       string
	Sortings            []Sorting
	MapSortings         Map
	Limit,
	Page int64
	UrlValues url.Values
}

func NewWalletFilter() *WalletFilter {
	return &WalletFilter{
		MapSortings: NewMap(),
		UrlValues:   url.Values{},
	}
}

func (q *WalletFilter) WithWalletIDs(walletIDs ...uuid.UUID) *WalletFilter {
	q.WalletIDs = walletIDs
	return q
}

func (q *WalletFilter) WithBeforeID(beforeID *uuid.UUID) *WalletFilter {
	q.BeforeID = beforeID
	return q
}

func (q *WalletFilter) WithUserIDs(userIDs ...uuid.UUID) *WalletFilter {
	q.UserIDs = userIDs
	return q
}

func (q *WalletFilter) WithTransactionIDs(transactionIDs ...uuid.UUID) *WalletFilter {
	q.TransactionIDs = transactionIDs
	return q
}

func (q *WalletFilter) WithWalletTransferTypes(walletTransferTypes ...WalletTransferType) *WalletFilter {
	q.WalletTransferTypes = walletTransferTypes
	return q
}

func (q *WalletFilter) WithPaginationURL(paginationURL string) *WalletFilter {
	q.PaginationURL = paginationURL
	return q
}

func (q *WalletFilter) WithSortings(sortings ...Sorting) *WalletFilter {
	q.Sortings = sortings
	q.MapSortings.Clear()
	for _, sorting := range sortings {
		q.MapSortings.Push(strings.ToLower(helper.Sprintf("%s:%s", sorting.Field, sorting.Direction)), struct{}{})
	}
	return q
}

func (q *WalletFilter) WithLimit(limit int64) *WalletFilter {
	q.Limit = limit
	return q
}

func (q *WalletFilter) WithPage(page int64) *WalletFilter {
	q.Page = page
	return q
}

func (q *WalletFilter) WithUrlValues(urlValues url.Values) *WalletFilter {
	q.UrlValues = urlValues
	return q
}
