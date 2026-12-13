package models

import (
	"testing"
	"uuid"
)

// Repeated excluded products are dropped, and the count follows the list.
func TestVoucherValidateExcludedProductIDs(t *testing.T) {
	a, b := uuid.New(), uuid.New()
	q := Voucher{
		ExcludedProductIDs:    []uuid.UUID{a, b, a},
		ExcludedProductsCount: 9,
		ExcludedProducts:      []*VoucherExcludedProduct{{ProductID: a}},
	}
	if err := q.validateExcludedProductIDs(); err != nil {
		t.Fatalf("validateExcludedProductIDs() = %v", err)
	}
	if len(q.ExcludedProductIDs) != 2 || q.ExcludedProductIDs[0] != a || q.ExcludedProductIDs[1] != b {
		t.Fatalf("ExcludedProductIDs = %v, want [%s %s]", q.ExcludedProductIDs, a, b)
	}
	if q.ExcludedProductsCount != 2 || q.ExcludedProducts != nil {
		t.Fatalf("ExcludedProductsCount = %d, ExcludedProducts = %v, want 2 and nil", q.ExcludedProductsCount, q.ExcludedProducts)
	}
}

func TestVoucherValidateExcludedProductIDsEmpty(t *testing.T) {
	var q Voucher
	if err := q.validateExcludedProductIDs(); err != nil {
		t.Fatalf("validateExcludedProductIDs() = %v", err)
	}
	if q.ExcludedProductIDs == nil || q.ExcludedProductsCount != 0 {
		t.Fatalf("ExcludedProductIDs = %v, ExcludedProductsCount = %d, want [] and 0", q.ExcludedProductIDs, q.ExcludedProductsCount)
	}
}

func TestVoucherValidateExcludedProductIDsRejects(t *testing.T) {
	q := Voucher{ExcludedProductIDs: []uuid.UUID{uuid.Nil()}}
	if err := q.validateExcludedProductIDs(); err == nil {
		t.Fatal("a nil product id passed")
	}
	q = Voucher{ExcludedProductIDs: make([]uuid.UUID, MaxVoucherExcludedProducts+1)}
	for i := range q.ExcludedProductIDs {
		q.ExcludedProductIDs[i] = uuid.New()
	}
	if err := q.validateExcludedProductIDs(); err == nil {
		t.Fatal("too many products passed")
	}
}
