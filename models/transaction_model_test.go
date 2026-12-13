package models

import (
	"testing"
	"uuid"
)

// The wallet pays the shopping cost first, then the delivery cost with what is left of the balance.
func TestCalculateDiscountWalletCoversDeliveryWithRemainingBalance(t *testing.T) {
	q := Transaction{
		ShoppingCost:          6000,
		DeliveryEstimatedCost: 8000,
		WalletDiscounted:      true,
		WalletAmount:          10000,
	}
	q.CalculateDiscount()
	if q.WalletDiscount != 10000 {
		t.Fatalf("WalletDiscount = %d, want 10000", q.WalletDiscount)
	}
	if q.DiscountedShoppingCost != 0 || q.DiscountedDeliveryEstimatedCost != 4000 {
		t.Fatalf("discounted costs = %d + %d, want 0 + 4000", q.DiscountedShoppingCost, q.DiscountedDeliveryEstimatedCost)
	}
	if q.PaymentAmount != 4000 {
		t.Fatalf("PaymentAmount = %d, want 4000", q.PaymentAmount)
	}
}

func TestCalculateDiscountWalletLargerThanTotal(t *testing.T) {
	q := Transaction{
		ShoppingCost:          6000,
		DeliveryEstimatedCost: 8000,
		WalletDiscounted:      true,
		WalletAmount:          25000,
	}
	q.CalculateDiscount()
	if q.WalletDiscount != 14000 || q.PaymentAmount != 0 {
		t.Fatalf("WalletDiscount = %d, PaymentAmount = %d, want 14000 and 0", q.WalletDiscount, q.PaymentAmount)
	}
}

func TestReviseWalletCoversDeliveryWithRemainingBalance(t *testing.T) {
	q := Transaction{
		Items:                 []*TransactionItem{{SellingPrice: 6000, Quantity: 1, RevisedQuantity: 1}},
		DeliveryEstimatedCost: 8000,
		WalletDiscounted:      true,
		WalletAmount:          10000,
		PaymentAmount:         4000,
	}
	q.Revise()
	if q.WalletDiscount != 10000 {
		t.Fatalf("WalletDiscount = %d, want 10000", q.WalletDiscount)
	}
	if q.RevisedPaymentAmount != 4000 {
		t.Fatalf("RevisedPaymentAmount = %d, want 4000", q.RevisedPaymentAmount)
	}
}

// Only the points actually used are kept as the discount (they are what is debited and refunded).
func TestCalculateDiscountKeepsOnlyTheUsedPoints(t *testing.T) {
	q := Transaction{
		ShoppingCost:          6000,
		DeliveryEstimatedCost: 8000,
		PointsDiscounted:      true,
		PointsDiscount:        20000,
	}
	q.CalculateDiscount()
	if q.PointsDiscount != 14000 || q.PaymentAmount != 0 {
		t.Fatalf("PointsDiscount = %d, PaymentAmount = %d; want 14000 and 0", q.PointsDiscount, q.PaymentAmount)
	}
}

// The promotion comes off the shopping cost before the voucher and the wallet; only what is used is recorded.
func TestCalculateDiscountPromotionComesOffTheShoppingCost(t *testing.T) {
	promotionID := uuid.Nil()
	voucherType := VoucherTypeShoppingCost
	voucherID := uuid.Nil()
	q := Transaction{
		Items:                 []*TransactionItem{{Subtotal: 50000}},
		ShoppingCost:          50000,
		DeliveryEstimatedCost: 8000,
		PromotionID:           &promotionID,
		PromotionDiscount:     10000,
		VoucherID:             &voucherID,
		VoucherType:           &voucherType,
		VoucherDiscount:       5000,
		WalletDiscounted:      true,
		WalletAmount:          20000,
	}
	q.CalculateDiscount()
	if q.PromotionDiscount != 10000 {
		t.Fatalf("PromotionDiscount = %d, want 10000", q.PromotionDiscount)
	}
	if q.DiscountedShoppingCost != 15000 || q.WalletDiscount != 20000 {
		t.Fatalf("DiscountedShoppingCost = %d, WalletDiscount = %d, want 15000 and 20000",
			q.DiscountedShoppingCost, q.WalletDiscount)
	}
	if q.PaymentAmount != 23000 {
		t.Fatalf("PaymentAmount = %d, want 23000", q.PaymentAmount)
	}
}

func TestCalculateDiscountPromotionLargerThanTheShoppingCost(t *testing.T) {
	promotionID := uuid.Nil()
	q := Transaction{
		ShoppingCost:          6000,
		DeliveryEstimatedCost: 8000,
		PromotionID:           &promotionID,
		PromotionDiscount:     10000,
	}
	q.CalculateDiscount()
	if q.PromotionDiscount != 6000 || q.DiscountedShoppingCost != 0 || q.PaymentAmount != 8000 {
		t.Fatalf("PromotionDiscount = %d, DiscountedShoppingCost = %d, PaymentAmount = %d, want 6000, 0 and 8000",
			q.PromotionDiscount, q.DiscountedShoppingCost, q.PaymentAmount)
	}
}

func TestCalculateDiscountWithoutPromotionIgnoresItsDiscount(t *testing.T) {
	q := Transaction{ShoppingCost: 6000, PromotionDiscount: 1000}
	q.CalculateDiscount()
	if q.PromotionDiscount != 0 || q.PaymentAmount != 6000 {
		t.Fatalf("PromotionDiscount = %d, PaymentAmount = %d, want 0 and 6000", q.PromotionDiscount, q.PaymentAmount)
	}
}

// A revision takes the promotion off the revised items, and refunds the difference.
func TestRevisePromotionComesOffTheRevisedItems(t *testing.T) {
	promotionID := uuid.Nil()
	q := Transaction{
		PromotionID:       &promotionID,
		PromotionDiscount: 10000,
		PaymentAmount:     20000,
		Items: []*TransactionItem{
			{SellingPrice: 5000, Quantity: 6, RevisedQuantity: 2},
		},
	}
	q.Revise()
	if q.RevisedPaymentAmount != 0 || q.RevisionRefund != 20000 {
		t.Fatalf("RevisedPaymentAmount = %d, RevisionRefund = %d, want 0 and 20000", q.RevisedPaymentAmount, q.RevisionRefund)
	}
}

func TestTransactionRevisionValidate(t *testing.T) {
	itemID := uuid.NewV7()
	ok := TransactionRevision{Items: []*TransactionItemRevision{{ID: itemID, Quantity: 1, RevisionNote: "  stok tinggal 1  "}}}
	if err := ok.Validate(); err != nil || ok.Items[0].RevisionNote != "stok tinggal 1" {
		t.Fatalf("valid revision: %v, note %q", err, ok.Items[0].RevisionNote)
	}
	if err := (&TransactionRevision{}).Validate(); err != nil {
		t.Fatalf("no items: %v", err)
	}
	for name, items := range map[string][]*TransactionItemRevision{
		"missing id":        {{Quantity: 1}},
		"negative quantity": {{ID: itemID, Quantity: -1}},
		"nil item":          {nil},
	} {
		if err := (&TransactionRevision{Items: items}).Validate(); err == nil {
			t.Fatalf("%s: no error", name)
		}
	}
}

// The items whose products a voucher excludes neither reach its minimum purchase nor take its discount.
func TestVoucherEligibleShoppingCost(t *testing.T) {
	q := Transaction{Items: []*TransactionItem{
		{Subtotal: 30000, RevisedSubtotal: 20000},
		{Subtotal: 15000, RevisedSubtotal: 15000, ExcludedFromVoucher: true},
		{Subtotal: 5000, RevisedSubtotal: 0},
	}}
	if got := q.VoucherEligibleShoppingCost(false); got != 35000 {
		t.Fatalf("VoucherEligibleShoppingCost(false) = %d, want 35000", got)
	}
	if got := q.VoucherEligibleShoppingCost(true); got != 20000 {
		t.Fatalf("VoucherEligibleShoppingCost(true) = %d, want 20000", got)
	}
}

func TestCalculateDiscountShoppingVoucherCappedByEligibleItems(t *testing.T) {
	voucherID := uuid.New()
	voucherType := VoucherTypeShoppingCost
	q := Transaction{
		Items: []*TransactionItem{
			{SellingPrice: 4000, Quantity: 1},
			{SellingPrice: 50000, Quantity: 1, ExcludedFromVoucher: true},
		},
		DeliveryEstimatedCost: 8000,
		VoucherID:             &voucherID,
		VoucherType:           &voucherType,
		VoucherDiscount:       10000,
	}
	q.CalculateShoppingCost()
	q.CalculateDiscount()
	// only the 4.000 item takes the voucher
	if q.DiscountedShoppingCost != 50000 || q.PaymentAmount != 58000 {
		t.Fatalf("DiscountedShoppingCost = %d, PaymentAmount = %d, want 50000 and 58000", q.DiscountedShoppingCost, q.PaymentAmount)
	}
}

func TestCalculateDiscountDeliveryVoucherIgnoresExclusions(t *testing.T) {
	voucherID := uuid.New()
	voucherType := VoucherTypeDeliveryCost
	q := Transaction{
		Items:                 []*TransactionItem{{SellingPrice: 50000, Quantity: 1, ExcludedFromVoucher: true}},
		DeliveryEstimatedCost: 8000,
		VoucherID:             &voucherID,
		VoucherType:           &voucherType,
		VoucherDiscount:       5000,
	}
	q.CalculateShoppingCost()
	q.CalculateDiscount()
	if q.DiscountedDeliveryEstimatedCost != 3000 {
		t.Fatalf("DiscountedDeliveryEstimatedCost = %d, want 3000", q.DiscountedDeliveryEstimatedCost)
	}
}

func TestReviseShoppingVoucherCappedByRevisedEligibleItems(t *testing.T) {
	voucherID := uuid.New()
	voucherType := VoucherTypeShoppingCost
	q := Transaction{
		Items: []*TransactionItem{
			{SellingPrice: 6000, Quantity: 2, RevisedQuantity: 1},
			{SellingPrice: 30000, Quantity: 1, RevisedQuantity: 1, ExcludedFromVoucher: true},
		},
		VoucherID:       &voucherID,
		VoucherType:     &voucherType,
		VoucherDiscount: 10000,
	}
	q.Revise()
	// 36.000 revised, of which the voucher takes at most the 6.000 eligible
	if q.RevisedDiscountedShoppingCost != 30000 {
		t.Fatalf("RevisedDiscountedShoppingCost = %d, want 30000", q.RevisedDiscountedShoppingCost)
	}
}
