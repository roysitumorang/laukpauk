package models

import (
	"errors"
	"testing"
	"time"
	"uuid"
)

func giftValidFor(minimumPurchase int64, from, until time.Time) *Gift {
	return &Gift{
		ID:              uuid.New(),
		MinimumPurchase: minimumPurchase,
		ValidFrom:       NanoTime{Time: from},
		ValidUntil:      NanoTime{Time: until},
	}
}

// The legacy cart check: a cart without a gift gets the oldest valid one it reaches; its gift stays while it still
// reaches it and it is valid, otherwise it goes without another being picked; with gifts off, none.
func TestCartGiftCheck(t *testing.T) {
	now := NanoTime{Time: time.Date(2026, 12, 14, 10, 0, 0, 0, time.Local)}
	current := giftValidFor(50000, now.Add(-time.Hour), now.Add(time.Hour))
	other := giftValidFor(10000, now.Add(-time.Hour), now.Add(time.Hour))
	picks := 0
	pick := func() (*Gift, error) {
		picks++
		return other, nil
	}
	if got, _ := CartGiftCheck(false, current, 90000, now, pick); got != nil {
		t.Fatal("gifts off: a gift was kept")
	}
	if got, _ := CartGiftCheck(true, current, 50000, now, pick); got != current {
		t.Fatal("a cart reaching its gift lost it")
	}
	if got, _ := CartGiftCheck(true, current, 49999, now, pick); got != nil {
		t.Fatal("a cart below its gift's minimum kept it")
	}
	expired := giftValidFor(50000, now.Add(-2*time.Hour), now.Add(-time.Hour))
	if got, _ := CartGiftCheck(true, expired, 90000, now, pick); got != nil {
		t.Fatal("an expired gift was kept")
	}
	deleted := giftValidFor(50000, now.Add(-time.Hour), now.Add(time.Hour))
	deleted.RecordStatus = RecordStatusDeleted
	if got, _ := CartGiftCheck(true, deleted, 90000, now, pick); got != nil {
		t.Fatal("a deleted gift was kept")
	}
	if picks != 0 {
		t.Fatalf("a cart holding a gift picked another (%d times)", picks)
	}
	if got, _ := CartGiftCheck(true, nil, 20000, now, pick); got != other || picks != 1 {
		t.Fatal("a cart without a gift did not get one")
	}
	failed := errors.New("db down")
	if _, err := CartGiftCheck(true, nil, 20000, now, func() (*Gift, error) { return nil, failed }); err != failed {
		t.Fatalf("err = %v, want %v", err, failed)
	}
}

func TestGiftValidate(t *testing.T) {
	from := time.Date(2026, 12, 1, 0, 0, 0, 0, time.Local)
	valid := func() *Gift {
		return &Gift{Name: " Tas Belanja ", Description: " Untuk belanja ", MinimumPurchase: 100000, Quota: 50,
			ValidFrom: NanoTime{Time: from}, ValidUntil: NanoTime{Time: from.AddDate(0, 1, 0)}, Photo: new("  ")}
	}
	q := valid()
	if err := q.Validate(); err != nil {
		t.Fatalf("Validate() = %v", err)
	}
	if q.Name != "Tas Belanja" || q.Description != "Untuk belanja" || q.Photo != nil {
		t.Fatalf("not trimmed: %q %q %v", q.Name, q.Description, q.Photo)
	}
	for name, change := range map[string]func(*Gift){
		"name":             func(g *Gift) { g.Name = " " },
		"minimum_purchase": func(g *Gift) { g.MinimumPurchase = 0 },
		"quota":            func(g *Gift) { g.Quota = 0 },
		"description":      func(g *Gift) { g.Description = "" },
		"valid_until":      func(g *Gift) { g.ValidUntil = g.ValidFrom },
		"valid_from":       func(g *Gift) { g.ValidFrom = NanoTime{} },
	} {
		g := valid()
		change(g)
		if err := g.Validate(); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

// The cart's shopping cost, what a gift's minimum purchase is checked against, prices units as orders do.
func TestCartShoppingCost(t *testing.T) {
	q := Cart{Items: []*CartItem{
		{SellingPrice: 5000, DiscountAmount: 1000, DiscountMinimumQuantity: 3, Quantity: 2},
		{SellingPrice: 5000, DiscountAmount: 1000, DiscountMinimumQuantity: 3, Quantity: 3},
		{SellingPrice: 12000, Quantity: 1},
	}}
	if got := q.ShoppingCost(); got != 10000+12000+12000 {
		t.Fatalf("ShoppingCost() = %d, want 34000", got)
	}
}
