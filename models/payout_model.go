package models

import (
	"errors"
	"net/url"
	"strings"
	"uuid"

	"github.com/roysitumorang/laukpauk/helper"
)

var (
	ErrPayoutNotFound = errors.New("payout not found")
	// ErrPayoutPending: the buyer already has a payout waiting for the seller
	ErrPayoutPending = errors.New("payout: a pending one exists")
	// ErrPayoutExceedsWallet: the amount is more than the buyer's wallet
	ErrPayoutExceedsWallet = errors.New("amount: exceeds the wallet")
)

// PayoutStatus: a payout waits for the seller, who transfers it and approves it, or rejects it.
type PayoutStatus uint8

const (
	PayoutStatusPending PayoutStatus = iota
	// transferred by the seller, with the bank's reference
	PayoutStatusApproved
	// rejected by the seller; the amount went back to the wallet
	PayoutStatusRejected
)

func (q PayoutStatus) Int() uint8 {
	return uint8(q)
}

func (q PayoutStatus) String() string {
	switch q {
	case PayoutStatusApproved:
		return "approved"
	case PayoutStatusRejected:
		return "rejected"
	}
	return "pending"
}

var MapPayoutStatuses = map[PayoutStatus]struct{}{
	PayoutStatusPending:  {},
	PayoutStatusApproved: {},
	PayoutStatusRejected: {},
}

var MapPayoutSortings = map[string]struct{}{
	SortingFieldID: {},
}

type Payout struct {
	RowNo int64 `db:"-" json:"-"`
	// id (uuid v7: sorts by creation time)
	ID uuid.UUID `json:"id" example:"01a28efa-0d98-7e84-b68f-9db74be11c82"`
	// the buyer
	UserID uuid.UUID `json:"user_id" example:"01a28ee8-8cd6-72bc-8d03-c41e10f77564"`
	// the buyer's name, for sellers
	BuyerName string `db:"-" json:"buyer_name" example:"Rina Wulandari"`
	// the buyer's phone, for sellers
	BuyerMobilePhone string `db:"-" json:"buyer_mobile_phone" example:"+6281234567890"`
	// 0 pending, 1 approved (transferred), 2 rejected
	Status PayoutStatus `json:"status"`
	// rupiah; left the wallet when asked
	Amount            int64  `json:"amount" example:"50000"`
	BankName          string `json:"bank_name" example:"BCA"`
	BankAccountNumber string `json:"bank_account_number" example:"1234567890"`
	BankAccountHolder string `json:"bank_account_holder" example:"Rina Wulandari"`
	// the buyer's note
	Note       *string    `json:"note" example:""`
	ReviewedBy *uuid.UUID `json:"reviewed_by"`
	// when the seller approved or rejected it
	ReviewedAt *NanoTime `json:"reviewed_at"`
	// the bank's reference, once approved
	TransferReference *string `json:"transfer_reference"`
	// once rejected
	RejectionReason *string `json:"rejection_reason"`
	// when it was created
	CreatedAt NanoTime `json:"created_at" example:"2026-12-19T03:15:00Z"`
	// when it last changed
	UpdatedAt NanoTime `json:"updated_at" example:"2026-12-19T03:15:00Z"`
}

// PayoutRequest is what a buyer sends to move wallet money to their bank account, typed in for each payout.
type PayoutRequest struct {
	// rupiah, at least the setting's minimum_payout_amount
	Amount int64 `json:"amount" example:"50000"`
	// bank
	BankName string `json:"bank_name" example:"BCA"`
	// digits only
	BankAccountNumber string `json:"bank_account_number" example:"1234567890"`
	// name on the account
	BankAccountHolder string `json:"bank_account_holder" example:"Rina Wulandari"`
	// optional
	Note string `json:"note" example:""`
}

func (q *PayoutRequest) Validate() error {
	if q.Amount < 1 {
		return errors.New("amount: requires a positive integer")
	}
	if q.BankName = strings.TrimSpace(q.BankName); q.BankName == "" {
		return errors.New("bank_name: is required")
	}
	if q.BankAccountNumber = strings.ReplaceAll(strings.TrimSpace(q.BankAccountNumber), " ", ""); q.BankAccountNumber == "" {
		return errors.New("bank_account_number: is required")
	}
	for _, r := range q.BankAccountNumber {
		if r < '0' || r > '9' {
			return errors.New("bank_account_number: digits only")
		}
	}
	if q.BankAccountHolder = strings.TrimSpace(q.BankAccountHolder); q.BankAccountHolder == "" {
		return errors.New("bank_account_holder: is required")
	}
	q.Note = strings.TrimSpace(q.Note)
	return nil
}

// PayoutApproval: the seller transferred the payout; transfer_reference is the bank's reference of the transfer.
type PayoutApproval struct {
	// the bank's reference of the transfer
	TransferReference string `json:"transfer_reference" example:"TRF2612200001"`
}

func (q *PayoutApproval) Validate() error {
	if q.TransferReference = strings.TrimSpace(q.TransferReference); q.TransferReference == "" {
		return errors.New("transfer_reference: is required")
	}
	return nil
}

// PayoutRejection: why the seller rejects a payout (shown to the buyer).
type PayoutRejection struct {
	// why; the amount goes back to the wallet
	RejectionReason string `json:"rejection_reason" example:"Nomor rekening tidak cocok"`
}

func (q *PayoutRejection) Validate() error {
	if q.RejectionReason = strings.TrimSpace(q.RejectionReason); q.RejectionReason == "" {
		return errors.New("rejection_reason: is required")
	}
	return nil
}

type PayoutFilter struct {
	BeforeID *uuid.UUID
	PayoutIDs,
	UserIDs []uuid.UUID
	PayoutStatuses []PayoutStatus
	PaginationURL  string
	Sortings       []Sorting
	MapSortings    Map
	Limit,
	Page int64
	UrlValues url.Values
}

func NewPayoutFilter() *PayoutFilter {
	return &PayoutFilter{
		MapSortings: NewMap(),
		UrlValues:   url.Values{},
	}
}

func (q *PayoutFilter) WithPayoutIDs(payoutIDs ...uuid.UUID) *PayoutFilter {
	q.PayoutIDs = payoutIDs
	return q
}

func (q *PayoutFilter) WithBeforeID(beforeID *uuid.UUID) *PayoutFilter {
	q.BeforeID = beforeID
	return q
}

func (q *PayoutFilter) WithUserIDs(userIDs ...uuid.UUID) *PayoutFilter {
	q.UserIDs = userIDs
	return q
}

func (q *PayoutFilter) WithPayoutStatuses(payoutStatuses ...PayoutStatus) *PayoutFilter {
	q.PayoutStatuses = payoutStatuses
	return q
}

func (q *PayoutFilter) WithPaginationURL(paginationURL string) *PayoutFilter {
	q.PaginationURL = paginationURL
	return q
}

func (q *PayoutFilter) WithSortings(sortings ...Sorting) *PayoutFilter {
	q.Sortings = sortings
	q.MapSortings.Clear()
	for _, sorting := range sortings {
		q.MapSortings.Push(strings.ToLower(helper.Sprintf("%s:%s", sorting.Field, sorting.Direction)), struct{}{})
	}
	return q
}

func (q *PayoutFilter) WithLimit(limit int64) *PayoutFilter {
	q.Limit = limit
	return q
}

func (q *PayoutFilter) WithPage(page int64) *PayoutFilter {
	q.Page = page
	return q
}

func (q *PayoutFilter) WithUrlValues(urlValues url.Values) *PayoutFilter {
	q.UrlValues = urlValues
	return q
}
