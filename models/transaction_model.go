package models

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"
	"uuid"

	"github.com/govalues/decimal"
	"github.com/roysitumorang/laukpauk/helper"
)

var ErrTransactionNotFound = errors.New("transaction not found")
var ErrUniqueTransactionCartIdViolation = errors.New("cart_id: already exists")
var ErrUniqueTransactionReferenceNumberViolation = errors.New("reference_number: already exists")
var ErrUniqueTransactionProductVariantIdViolation = errors.New("product_variant_id: already exists")
var MapTransactionSortings = map[string]struct{}{
	SortingFieldID: {},
}

const TransactionReferenceNumberFormat = "LP%s%03d%s"

// TransactionEvent is a change of a transaction someone is notified of: the buyer of what the seller (or the system)
// did, every seller of what the buyer (or the system) did.
type TransactionEvent string

const (
	// to the sellers
	TransactionEventPaid                  TransactionEvent = "paid"
	TransactionEventCancellationRequested TransactionEvent = "cancellation_requested"
	TransactionEventReceived              TransactionEvent = "received"
	TransactionEventComplained            TransactionEvent = "complained"
	TransactionEventAutoCompleted         TransactionEvent = "auto_completed"
	// a payment came for a cancelled order whose buyer is no longer active: refunded by the sellers, outside the app
	TransactionEventLatePaymentReceived TransactionEvent = "late_payment_received"
	// to the buyer
	TransactionEventProcessed TransactionEvent = "processed"
	TransactionEventShipped   TransactionEvent = "shipped"
	TransactionEventCompleted TransactionEvent = "completed"
	TransactionEventCancelled TransactionEvent = "cancelled"
	// a payment came for the buyer's cancelled order: given back to their wallet
	TransactionEventLatePaymentRefunded TransactionEvent = "late_payment_refunded"
)

type TransactionStatus uint8

const (
	TransactionStatusPending TransactionStatus = iota
	TransactionStatusPaid
	// sub-status only: the buyer asked to cancel a paid order (status stays paid)
	TransactionSubStatusCancellationRequested
	TransactionStatusProcessed
	TransactionStatusShipped
	// sub-status only: the buyer confirmed a shipped order arrived (status stays shipped)
	TransactionSubStatusReceived
	// sub-status only: the buyer complained about a shipped order (status stays shipped)
	TransactionSubStatusComplained
	TransactionStatusCompleted
	TransactionStatusCancelled
)

func (q TransactionStatus) Int() uint8 {
	return uint8(q)
}

func (q TransactionStatus) String() string {
	switch q {
	case TransactionStatusCancelled:
		return "cancelled"
	case TransactionStatusPaid:
		return "paid"
	case TransactionSubStatusCancellationRequested:
		return "cancellation_requested"
	case TransactionStatusProcessed:
		return "processed"
	case TransactionStatusShipped:
		return "otw"
	case TransactionSubStatusReceived:
		return "received"
	case TransactionSubStatusComplained:
		return "complained"
	case TransactionStatusCompleted:
		return "delivered"
	case TransactionStatusPending:
		fallthrough
	default:
		return "pending"
	}
}

func (q TransactionStatus) Equal(v TransactionStatus) bool {
	return q.Int() == v.Int()
}

type Transaction struct {
	RowNo                int64             `json:"-"`
	ID                   uuid.UUID         `json:"id"`
	ParentID             *uuid.UUID        `json:"parent_id"`
	Reordered            bool              `json:"reordered"`
	UserID               uuid.UUID         `json:"user_id"`
	CartID               *uuid.UUID        `json:"cart_id"`
	ReferenceNumber      string            `json:"reference_number"`
	Status               TransactionStatus `json:"status"`
	SubStatus            TransactionStatus `json:"sub_status"`
	RecipientName        string            `json:"recipient_name"`
	RecipientMobilePhone string            `json:"recipient_mobile_phone"`
	BuyerNote            string            `json:"buyer_note"`
	ShoppingCost         int64             `json:"shopping_cost"`
	ReferrerID           *uuid.UUID        `json:"referrer_id"`
	ReferralCode         *string           `json:"referral_code"`
	ReferrerPoints       int64             `json:"referrer_points"`
	RefereePoints        int64             `json:"referee_points"`
	VoucherID            *uuid.UUID        `json:"voucher_id"`
	VoucherType          *VoucherType      `json:"voucher_type"`
	VoucherDiscount      int64             `json:"voucher_discount"`
	PromotionID          *uuid.UUID        `json:"promotion_id"`
	PromotionCode        *string           `json:"promotion_code"`
	// the gift that came with the order (see Gift), with a copy of its name, description and photo; set by checkout
	// only, never from the request
	GiftID                          *uuid.UUID      `json:"gift_id"`
	GiftName                        *string         `json:"gift_name"`
	GiftDescription                 *string         `json:"gift_description"`
	GiftPhoto                       *string         `json:"gift_photo"`
	PromotionDiscount               int64           `json:"promotion_discount"`
	PointsDiscounted                bool            `json:"points_discounted"`
	PointsDiscount                  int64           `json:"points_discount"`
	WalletDiscounted                bool            `json:"wallet_discounted"`
	WalletAmount                    int64           `json:"wallet_amount"`
	WalletDiscount                  int64           `json:"wallet_discount"`
	DiscountedShoppingCost          int64           `json:"discounted_shopping_cost"`
	DeliveryEstimatedCost           int64           `json:"delivery_estimated_cost"`
	DiscountedDeliveryEstimatedCost int64           `json:"discounted_delivery_estimated_cost"`
	DeliveryAddressID               uuid.UUID       `json:"delivery_address_id"`
	DeliveryDestinationLatitude     decimal.Decimal `json:"delivery_destination_latitude"`
	DeliveryDestinationLongitude    decimal.Decimal `json:"delivery_destination_longitude"`
	DeliveryDistanceKM              int64           `json:"delivery_distance_km"`
	DeliveryStreetAddress           string          `json:"delivery_street_address"`
	DeliveryStreetAddressNote       string          `json:"delivery_street_address_note"`
	DeliveryInstruction             string          `json:"delivery_instruction"`
	DeliveryDatetime                NanoTime        `json:"delivery_datetime"`
	PaymentAmount                   int64           `json:"payment_amount"`
	PaymentDueDate                  *NanoTime       `json:"payment_due_date"`
	PaymentChannelID                *uuid.UUID      `json:"payment_channel_id"`
	PaymentChannelName              *string         `json:"payment_channel_name"`
	// the payment at its gateway: paid through PaymentGateway with the reference it gave; PaymentType decides
	// whether the buyer copies PaymentCode, scans it as a QR code, or opens PaymentURL
	PaymentGateway       *PaymentGateway      `json:"payment_gateway"`
	PaymentReference     *string              `json:"payment_reference"`
	PaymentType          *PaymentType         `json:"payment_type"`
	PaymentCode          *string              `json:"payment_code"`
	PaymentURL           *string              `json:"payment_url"`
	PaymentInstructions  *PaymentInstructions `json:"payment_instructions"`
	CreatedAt            NanoTime             `json:"created_at"`
	UpdatedAt            NanoTime             `json:"updated_at"`
	CancelledAt          *NanoTime            `json:"cancelled_at"`
	PaymentStatus        *PaymentStatus       `json:"payment_status"`
	PaymentFailureReason *string              `json:"payment_failure_reason"`
	PaymentFee           *int64               `json:"payment_fee"`
	// the gateway's notification that marked the order paid
	PaymentNotificationID         *string            `json:"payment_notification_id"`
	PaymentDetails                map[string]any     `json:"-"`
	PaidAt                        *NanoTime          `json:"paid_at"`
	CancellationRequestedAt       *NanoTime          `json:"cancellation_requested_at"`
	CancellationReason            *string            `json:"cancellation_reason"`
	CancelledBy                   *uuid.UUID         `json:"cancelled_by"`
	ProcessedBy                   *uuid.UUID         `json:"processed_by"`
	ProcessedAt                   *NanoTime          `json:"processed_at"`
	RevisedShoppingCost           int64              `json:"revised_shopping_cost"`
	RevisedDiscountedShoppingCost int64              `json:"revised_discounted_shopping_cost"`
	RevisedPaymentAmount          int64              `json:"revised_payment_amount"`
	RevisionRefund                int64              `json:"revision_refund"`
	CancellationRefund            int64              `json:"cancellation_refund"`
	PointsRefund                  int64              `json:"points_refund"`
	ShippedBy                     *uuid.UUID         `json:"shipped_by"`
	ShippedAt                     *NanoTime          `json:"shipped_at"`
	DeliveryActualCost            int64              `json:"delivery_actual_cost"`
	ReceivedAt                    *NanoTime          `json:"received_at"`
	Complaint                     *string            `json:"complaint"`
	CompletedBy                   *uuid.UUID         `json:"completed_by"`
	CompletedAt                   *NanoTime          `json:"completed_at"`
	Items                         []*TransactionItem `json:"items"`
}

type TransactionItem struct {
	RowNo         int64     `json:"-"`
	ID            uuid.UUID `json:"id"`
	TransactionID uuid.UUID `json:"transaction_id"`
	// CartItemID is input only: it picks the cart item a new transaction item
	// comes from. It is not stored, so it is empty when read back.
	CartItemID              *uuid.UUID `json:"cart_item_id,omitempty"`
	ProductVariantID        uuid.UUID  `json:"product_variant_id"`
	ProductID               uuid.UUID  `json:"product_id"`
	ProductName             string     `json:"product_name"`
	ProductPhoto            string     `json:"product_photo"`
	StockUnit               string     `json:"stock_unit"`
	CostPrice               int64      `json:"-"`
	SellingPrice            int64      `json:"selling_price"`
	DiscountMinimumQuantity int64      `json:"discount_minimum_quantity"`
	DiscountAmount          int64      `json:"discount_amount"`
	Quantity                int64      `json:"quantity"`
	Subtotal                int64      `json:"subtotal"`
	BuyerNote               string     `json:"buyer_note"`
	RevisedQuantity         int64      `json:"revised_quantity"`
	RevisedSubtotal         int64      `json:"revised_subtotal"`
	RevisionNote            string     `json:"revision_note"`
	OutOfStock              bool       `json:"out_of_stock"`
	// bought at a promotion item's price: promo_price = selling_price - discount_amount - promotion_discount for
	// every unit (set by checkout only, never from the request)
	PromotionItemID   *uuid.UUID `json:"promotion_item_id"`
	PromotionDiscount int64      `json:"promotion_discount"`
	// the item's product is excluded from the order's voucher: its subtotal counts toward neither the voucher's
	// minimum purchase nor its discount (set by checkout only, never from the request)
	ExcludedFromVoucher bool `json:"excluded_from_voucher"`
}

// UnitPrice is what one unit costs when quantity units are bought: the promotion item's promo price, else the
// variant's discounted price from its minimum quantity, else its selling price.
func (q *TransactionItem) UnitPrice(quantity int64) int64 {
	switch {
	case q.PromotionItemID != nil:
		return max(0, q.SellingPrice-q.DiscountAmount-q.PromotionDiscount)
	case q.Discounted(quantity):
		return max(0, q.SellingPrice-q.DiscountAmount)
	default:
		return q.SellingPrice
	}
}

// Discounted tells whether the variant's discount applies to quantity units: it has one, and quantity reaches its
// minimum (no minimum: from 1 unit).
func (q *TransactionItem) Discounted(quantity int64) bool {
	return q.DiscountAmount > 0 && quantity >= max(1, q.DiscountMinimumQuantity)
}

func (q *Transaction) Validate() error {
	if q.New() &&
		(q.CartID == nil ||
			q.CartID.Compare(uuid.Nil()) == 0) {
		return errors.New("cart_id: is required")
	}
	q.BuyerNote = strings.TrimSpace(q.BuyerNote)
	if q.ReferralCode != nil {
		if *q.ReferralCode = strings.TrimSpace(*q.ReferralCode); *q.ReferralCode == "" {
			q.ReferralCode = nil
		}
	}
	if !q.PointsDiscounted &&
		q.VoucherID != nil &&
		q.VoucherID.Compare(uuid.Nil()) == 0 {
		q.VoucherID = nil
	}
	if q.DeliveryAddressID.Compare(uuid.Nil()) == 0 {
		return errors.New("delivery_address_id: is required")
	}
	q.DeliveryInstruction = strings.TrimSpace(q.DeliveryInstruction)
	if q.DeliveryDatetime.IsZero() {
		return errors.New("delivery_datetime: is required")
	}
	if !q.DeliveryDatetime.After(time.Now()) {
		return errors.New("delivery_datetime: should exceed current date")
	}
	if len(q.Items) == 0 {
		return errors.New("items: is required")
	}
	for i, item := range q.Items {
		if item.CartItemID == nil || item.CartItemID.Compare(uuid.Nil()) == 0 {
			return fmt.Errorf("items[%d].cart_item_id: is required", i)
		}
		item.BuyerNote = strings.TrimSpace(item.BuyerNote)
	}
	return nil
}

func (q *Transaction) New() bool {
	return q.ID.Compare(uuid.Nil()) == 0
}

// CalculateShoppingCost sums the items.
func (q *Transaction) CalculateShoppingCost() {
	q.ShoppingCost = 0
	for i, item := range q.Items {
		if item.OutOfStock {
			item.Subtotal = 0
		} else {
			item.Subtotal = item.UnitPrice(item.Quantity) * item.Quantity
		}
		item.RevisedQuantity = item.Quantity
		item.RevisedSubtotal = item.Subtotal
		q.ShoppingCost += item.Subtotal
		q.Items[i] = item
	}
	q.RevisedShoppingCost = q.ShoppingCost
}

// VoucherEligibleShoppingCost sums the subtotals (the revised ones with revised) of the items not excluded from the
// voucher: what counts toward its minimum purchase and caps its shopping cost discount.
func (q *Transaction) VoucherEligibleShoppingCost(revised bool) int64 {
	var eligibleShoppingCost int64
	for _, item := range q.Items {
		if item.ExcludedFromVoucher {
			continue
		}
		if revised {
			eligibleShoppingCost += item.RevisedSubtotal
		} else {
			eligibleShoppingCost += item.Subtotal
		}
	}
	return eligibleShoppingCost
}

// CalculateDiscount applies, in order: the promotion (shopping cost only), the points or the voucher, then the
// wallet.
func (q *Transaction) CalculateDiscount() {
	q.DiscountedShoppingCost = q.ShoppingCost
	q.DiscountedDeliveryEstimatedCost = q.DeliveryEstimatedCost
	// only the discount actually used, at most the shopping cost
	q.PromotionDiscount = q.promotionDeduction(q.DiscountedShoppingCost)
	q.DiscountedShoppingCost -= q.PromotionDiscount
	if q.PointsDiscounted && q.PointsDiscount > 0 {
		pointsAmount := q.PointsDiscount
		if q.DiscountedShoppingCost > 0 {
			rewardPointsDiscount := min(q.DiscountedShoppingCost, pointsAmount)
			q.DiscountedShoppingCost -= rewardPointsDiscount
			pointsAmount -= rewardPointsDiscount
		}
		if q.DiscountedDeliveryEstimatedCost > 0 && pointsAmount > 0 {
			rewardPointsDiscount := min(q.DiscountedDeliveryEstimatedCost, pointsAmount)
			q.DiscountedDeliveryEstimatedCost -= rewardPointsDiscount
			pointsAmount -= rewardPointsDiscount
		}
		// only the points actually used: they are debited from the buyer and refunded on cancellation
		q.PointsDiscount -= pointsAmount
	} else if q.VoucherID != nil && q.VoucherType != nil {
		if *q.VoucherType == VoucherTypeShoppingCost {
			// at most the subtotal of the items the voucher applies to
			voucherDeduction := min(q.VoucherDiscount, q.VoucherEligibleShoppingCost(false))
			q.DiscountedShoppingCost = max(0, q.DiscountedShoppingCost-voucherDeduction)
		} else {
			q.DiscountedDeliveryEstimatedCost = max(0, q.DeliveryEstimatedCost-q.VoucherDiscount)
		}
	}
	q.WalletDiscount = 0
	if q.WalletDiscounted && q.WalletAmount > 0 {
		walletAmount := q.WalletAmount
		if q.DiscountedShoppingCost > 0 {
			walletDiscount := min(q.DiscountedShoppingCost, q.WalletAmount)
			q.DiscountedShoppingCost -= walletDiscount
			walletAmount -= walletDiscount
			q.WalletDiscount += walletDiscount
		}
		if q.DiscountedDeliveryEstimatedCost > 0 && walletAmount > 0 {
			walletDiscount := min(q.DiscountedDeliveryEstimatedCost, walletAmount)
			q.DiscountedDeliveryEstimatedCost -= walletDiscount
			q.WalletDiscount += walletDiscount
		}
	}
	q.DeliveryActualCost = q.DiscountedDeliveryEstimatedCost
	q.PaymentAmount = q.DiscountedShoppingCost + q.DiscountedDeliveryEstimatedCost
	q.RevisedDiscountedShoppingCost = q.DiscountedShoppingCost
	q.RevisedPaymentAmount = q.PaymentAmount
}

func (q *Transaction) Revise() {
	q.RevisedShoppingCost = 0
	for i, item := range q.Items {
		if item.OutOfStock {
			item.RevisedSubtotal = 0
		} else {
			item.RevisedSubtotal = item.UnitPrice(item.RevisedQuantity) * item.RevisedQuantity
		}
		q.RevisedShoppingCost += item.RevisedSubtotal
		q.Items[i] = item
	}
	q.RevisedDiscountedShoppingCost = q.RevisedShoppingCost
	q.DiscountedDeliveryEstimatedCost = q.DeliveryEstimatedCost
	q.RevisedDiscountedShoppingCost -= q.promotionDeduction(q.RevisedDiscountedShoppingCost)
	if q.PointsDiscounted && q.PointsDiscount > 0 {
		pointsAmount := q.PointsDiscount
		if q.RevisedDiscountedShoppingCost > 0 {
			rewardPointsDiscount := min(q.RevisedDiscountedShoppingCost, pointsAmount)
			q.RevisedDiscountedShoppingCost -= rewardPointsDiscount
			pointsAmount -= rewardPointsDiscount
		}
		if q.DiscountedDeliveryEstimatedCost > 0 && pointsAmount > 0 {
			rewardPointsDiscount := min(q.DiscountedDeliveryEstimatedCost, pointsAmount)
			q.DiscountedDeliveryEstimatedCost -= rewardPointsDiscount
		}
	} else if q.VoucherID != nil && q.VoucherType != nil {
		if *q.VoucherType == VoucherTypeShoppingCost {
			// at most the revised subtotal of the items the voucher applies to
			voucherDeduction := min(q.VoucherDiscount, q.VoucherEligibleShoppingCost(true))
			q.RevisedDiscountedShoppingCost = max(0, q.RevisedDiscountedShoppingCost-voucherDeduction)
		} else {
			q.DiscountedDeliveryEstimatedCost = max(0, q.DeliveryEstimatedCost-q.VoucherDiscount)
		}
	}
	q.WalletDiscount = 0
	if q.WalletDiscounted && q.WalletAmount > 0 {
		walletAmount := q.WalletAmount
		if q.RevisedDiscountedShoppingCost > 0 {
			walletDiscount := min(q.RevisedDiscountedShoppingCost, q.WalletAmount)
			q.RevisedDiscountedShoppingCost -= walletDiscount
			walletAmount -= walletDiscount
			q.WalletDiscount += walletDiscount
		}
		if q.DiscountedDeliveryEstimatedCost > 0 && walletAmount > 0 {
			walletDiscount := min(q.DiscountedDeliveryEstimatedCost, walletAmount)
			q.DiscountedDeliveryEstimatedCost -= walletDiscount
			q.WalletDiscount += walletDiscount
		}
	}
	q.RevisedPaymentAmount = q.RevisedDiscountedShoppingCost + q.DiscountedDeliveryEstimatedCost
	q.RevisionRefund = q.PaymentAmount - q.RevisedPaymentAmount
}

// promotionDeduction is the promotion's discount taken off a shopping cost: at most that cost, 0 without a promotion.
func (q *Transaction) promotionDeduction(shoppingCost int64) int64 {
	if q.PromotionID == nil || q.PromotionDiscount <= 0 || shoppingCost <= 0 {
		return 0
	}
	return min(shoppingCost, q.PromotionDiscount)
}

func (q *TransactionItem) PhotoPath(baseURLs ...string) string {
	return helper.PhotoPath(q.ProductPhoto, baseURLs...)
}

type TransactionFilter struct {
	TransactionIDs,
	ExcludedTransactionIDs,
	UserIDs,
	CartIDs,
	ReferrerIDs,
	VoucherIDs []uuid.UUID
	PaymentReferences,
	PaymentNotificationIDs []string
	CreatedAtStart,
	CreatedAtEnd,
	PaymentDueDate,
	ShippedAt NanoTime
	TransactionStatuses,
	ExcludedTransactionStatuses,
	TransactionSubStatuses []TransactionStatus
	ReturnCountOnly bool
	Keyword,
	PaginationURL string
	Sortings    []Sorting
	MapSortings Map
	Limit,
	Page int64
	UrlValues url.Values
}

func NewTransactionFilter() *TransactionFilter {
	return &TransactionFilter{
		MapSortings: NewMap(),
		UrlValues:   url.Values{},
	}
}

func (q *TransactionFilter) WithTransactionIDs(transactionIDs ...uuid.UUID) *TransactionFilter {
	q.TransactionIDs = transactionIDs
	return q
}

func (q *TransactionFilter) WithExcludedTransactionIDs(excludedTransactionIDs ...uuid.UUID) *TransactionFilter {
	q.ExcludedTransactionIDs = excludedTransactionIDs
	return q
}

func (q *TransactionFilter) WithUserIDs(userIDs ...uuid.UUID) *TransactionFilter {
	q.UserIDs = userIDs
	return q
}

func (q *TransactionFilter) WithCartIDs(cartIDs ...uuid.UUID) *TransactionFilter {
	q.CartIDs = cartIDs
	return q
}

func (q *TransactionFilter) WithReferrerIDs(referrerIDs ...uuid.UUID) *TransactionFilter {
	q.ReferrerIDs = referrerIDs
	return q
}

func (q *TransactionFilter) WithVoucherIDs(voucherIDs ...uuid.UUID) *TransactionFilter {
	q.VoucherIDs = voucherIDs
	return q
}

func (q *TransactionFilter) WithPaymentReferences(paymentReferences ...string) *TransactionFilter {
	q.PaymentReferences = paymentReferences
	return q
}

func (q *TransactionFilter) WithPaymentNotificationIDs(paymentNotificationIDs ...string) *TransactionFilter {
	q.PaymentNotificationIDs = paymentNotificationIDs
	return q
}

func (q *TransactionFilter) WithPaymentDueDate(paymentDueDate time.Time) *TransactionFilter {
	q.PaymentDueDate = NanoTime{Time: paymentDueDate}
	return q
}

func (q *TransactionFilter) WithCreatedAtStart(createdAtStart time.Time) *TransactionFilter {
	q.CreatedAtStart = NanoTime{Time: createdAtStart}
	return q
}

func (q *TransactionFilter) WithCreatedAtEnd(createdAtEnd time.Time) *TransactionFilter {
	q.CreatedAtEnd = NanoTime{Time: createdAtEnd}
	return q
}

func (q *TransactionFilter) WithShippedAt(shippedAt time.Time) *TransactionFilter {
	q.ShippedAt = NanoTime{Time: shippedAt}
	return q
}

func (q *TransactionFilter) WithTransactionStatuses(transactionStatuses ...TransactionStatus) *TransactionFilter {
	q.TransactionStatuses = transactionStatuses
	return q
}

func (q *TransactionFilter) WithExcludedTransactionStatuses(excludedTransactionStatuses ...TransactionStatus) *TransactionFilter {
	q.ExcludedTransactionStatuses = excludedTransactionStatuses
	return q
}

func (q *TransactionFilter) WithTransactionSubStatuses(transactionSubStatuses ...TransactionStatus) *TransactionFilter {
	q.TransactionSubStatuses = transactionSubStatuses
	return q
}

func (q *TransactionFilter) WithReturnCountOnly(returnCountOnly bool) *TransactionFilter {
	q.ReturnCountOnly = returnCountOnly
	return q
}

func (q *TransactionFilter) WithKeyword(keyword string) *TransactionFilter {
	q.Keyword = keyword
	return q
}

func (q *TransactionFilter) WithPaginationURL(paginationURL string) *TransactionFilter {
	q.PaginationURL = paginationURL
	return q
}

func (q *TransactionFilter) WithSortings(sortings ...Sorting) *TransactionFilter {
	q.Sortings = sortings
	q.MapSortings.Clear()
	for _, sorting := range sortings {
		q.MapSortings.Push(strings.ToLower(helper.Sprintf("%s:%s", sorting.Field, sorting.Direction)), struct{}{})
	}
	return q
}

func (q *TransactionFilter) WithLimit(limit int64) *TransactionFilter {
	q.Limit = limit
	return q
}

func (q *TransactionFilter) WithPage(page int64) *TransactionFilter {
	q.Page = page
	return q
}

func (q *TransactionFilter) WithUrlValues(urlValues url.Values) *TransactionFilter {
	q.UrlValues = urlValues
	return q
}

type TransactionCancellation struct {
	// required when the order is paid
	Reason string `json:"reason" example:"Salah pilih alamat"`
}

func (q *TransactionCancellation) Validate() error {
	if q.Reason = strings.TrimSpace(q.Reason); q.Reason == "" {
		return errors.New("reason: is required")
	}
	return nil
}

// TransactionReceipt is what a buyer sends to confirm a shipped transaction arrived: a complaint, or nothing for a
// plain receipt.
type TransactionReceipt struct {
	// optional: what was wrong; keeps the order open for the shop
	Complaint string `json:"complaint" example:"Bayamnya layu"`
}

func (q *TransactionReceipt) Validate() error {
	q.Complaint = strings.TrimSpace(q.Complaint)
	return nil
}

// TransactionRevision is what a seller sends to process a paid transaction: the quantity each item can be supplied
// with, and a note when that is less than ordered. Items left out keep their quantity.
type TransactionRevision struct {
	Items []*TransactionItemRevision `json:"items"`
}

type TransactionItemRevision struct {
	// the order item's id
	ID uuid.UUID `json:"id" example:"01a28efa-0d98-7e84-b68f-9db74be11c82"`
	// the quantity actually sent, not above the ordered one
	Quantity int64 `json:"quantity" example:"1"`
	// why it changed
	RevisionNote string `json:"revision_note" example:"Stok habis"`
}

func (q *TransactionRevision) Validate() error {
	for i, item := range q.Items {
		if item == nil || item.ID.Compare(uuid.Nil()) == 0 {
			return fmt.Errorf("items[%d].id: is required", i)
		}
		if item.Quantity < 0 {
			return fmt.Errorf("items[%d].quantity: requires a positive integer minimum 0", i)
		}
		item.RevisionNote = strings.TrimSpace(item.RevisionNote)
	}
	return nil
}

type TransactionShipment struct {
	// what the delivery really cost, rupiah
	DeliveryActualCost int64 `json:"delivery_actual_cost" example:"12000"`
}

func (q *TransactionShipment) Validate() error {
	if q.DeliveryActualCost < 1 {
		return errors.New("delivery_actual_cost: is required")
	}
	return nil
}
