package models

import (
	"testing"

	"github.com/google/uuid"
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
		ShoppingCost:           6000,
		DeliveryEstimatedCost:  8000,
		RewardPointsDiscounted: true,
		RewardPointsDiscount:   20000,
	}
	q.CalculateDiscount()
	if q.RewardPointsDiscount != 14000 || q.PaymentAmount != 0 {
		t.Fatalf("RewardPointsDiscount = %d, PaymentAmount = %d; want 14000 and 0", q.RewardPointsDiscount, q.PaymentAmount)
	}
}

// The promotion comes off the shopping cost before the voucher and the wallet; only what is used is recorded.
func TestCalculateDiscountPromotionComesOffTheShoppingCost(t *testing.T) {
	promotionID := uuid.Nil
	voucherType := VoucherTypeShoppingCost
	voucherID := uuid.Nil
	q := Transaction{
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
	promotionID := uuid.Nil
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
	promotionID := uuid.Nil
	q := Transaction{
		PromotionID:       &promotionID,
		PromotionDiscount: 10000,
		PaymentAmount:     20000,
		Items: []*TransactionItem{
			{SellingPrice: 5000, Quantity: 6, RevisedQuantity: 2},
		},
	}
	q.Revise()
	if q.RevisedPaymentAmount != 0 || q.RefundAmount != 20000 {
		t.Fatalf("RevisedPaymentAmount = %d, RefundAmount = %d, want 0 and 20000", q.RevisedPaymentAmount, q.RefundAmount)
	}
}

func TestTransactionRevisionValidate(t *testing.T) {
	itemID, err := uuid.NewV7()
	if err != nil {
		t.Fatal(err)
	}
	ok := TransactionRevision{Items: []*TransactionItemRevision{{ID: itemID, Quantity: 1, RevisionNote: "  stok tinggal 1  "}}}
	if err := ok.Validate(); err != nil || ok.Items[0].RevisionNote != "stok tinggal 1" {
		t.Fatalf("valid revision: %v, note %q", err, ok.Items[0].RevisionNote)
	}
	if err := (&TransactionRevision{}).Validate(); err != nil {
		t.Fatalf("no items: %v", err)
	}
	for name, items := range map[string][]*TransactionItemRevision{
		"missing id": {{Quantity: 1}},
		"nil item":   {nil},
	} {
		if err := (&TransactionRevision{Items: items}).Validate(); err == nil {
			t.Fatalf("%s: no error", name)
		}
	}
}

func TestSubtractOrZero(t *testing.T) {
	for _, c := range []struct{ a, b, want uint64 }{{5, 3, 2}, {3, 3, 0}, {3, 5, 0}, {0, 1, 0}} {
		if got := SubtractOrZero(c.a, c.b); got != c.want {
			t.Fatalf("SubtractOrZero(%d, %d) = %d, want %d", c.a, c.b, got, c.want)
		}
	}
}

// A voucher larger than the cost it discounts leaves 0, not a wrapped-around amount.
func TestCalculateDiscountVoucherLargerThanTheCost(t *testing.T) {
	voucherID := uuid.New()
	for _, voucherType := range []VoucherType{VoucherTypeShoppingCost, VoucherTypeDeliveryCost} {
		q := &Transaction{
			ShoppingCost:          1000,
			DeliveryEstimatedCost: 500,
			VoucherID:             &voucherID,
			VoucherType:           &voucherType,
			VoucherDiscount:       5000,
		}
		q.CalculateDiscount()
		if voucherType == VoucherTypeShoppingCost && (q.DiscountedShoppingCost != 0 || q.PaymentAmount != 500) {
			t.Fatalf("shopping voucher: shopping %d, payment %d; want 0, 500", q.DiscountedShoppingCost, q.PaymentAmount)
		}
		if voucherType == VoucherTypeDeliveryCost && (q.DiscountedDeliveryEstimatedCost != 0 || q.PaymentAmount != 1000) {
			t.Fatalf("delivery voucher: delivery %d, payment %d; want 0, 1000", q.DiscountedDeliveryEstimatedCost, q.PaymentAmount)
		}
	}
}

// A revision that costs more than what was paid refunds nothing instead of a wrapped-around amount.
func TestReviseRefundNeverWraps(t *testing.T) {
	q := &Transaction{
		PaymentAmount: 1000,
		Items:         []*TransactionItem{{SellingPrice: 5000, RevisedQuantity: 1}},
	}
	q.Revise()
	if q.RevisedPaymentAmount != 5000 || q.RefundAmount != 0 {
		t.Fatalf("revised %d, refund %d; want 5000, 0", q.RevisedPaymentAmount, q.RefundAmount)
	}
}
