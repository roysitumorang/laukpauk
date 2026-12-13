package controllers

import (
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/roysitumorang/laukpauk/models"
)

func TestRupiah(t *testing.T) {
	for amount, want := range map[int64]string{0: "Rp0", 500: "Rp500", 12500: "Rp12.500", 1234567: "Rp1.234.567", -2000: "−Rp2.000"} {
		if got := rupiah(amount); got != want {
			t.Errorf("rupiah(%d) = %q, want %q", amount, got, want)
		}
	}
}

// The invoice's lines add up to what was paid: a promotion, a shopping voucher and the dompet.
func TestInvoiceTotals(t *testing.T) {
	voucherID, promotionID := uuid.New(), uuid.New()
	voucherType := models.VoucherTypeShoppingCost
	code := "HEMAT"
	transaction := &models.Transaction{
		ReferenceNumber:       "LP<1>",
		Status:                models.TransactionStatusPaid,
		CreatedAt:             models.NanoTime{Time: time.Date(2026, 12, 10, 18, 53, 0, 0, time.Local)},
		DeliveryEstimatedCost: 10000,
		PromotionID:           &promotionID,
		PromotionCode:         &code,
		PromotionDiscount:     5000,
		VoucherID:             &voucherID,
		VoucherType:           &voucherType,
		VoucherDiscount:       3000,
		WalletDiscounted:      true,
		WalletAmount:          20000,
		Items: []*models.TransactionItem{
			{ProductName: "Bayam <segar>", StockUnit: "ikat", SellingPrice: 5000, Quantity: 4},
			{ProductName: "Daging", StockUnit: "kg", SellingPrice: 120000, DiscountAmount: 10000, Quantity: 1},
		},
	}
	transaction.CalculateShoppingCost()
	transaction.CalculateDiscount()
	page := newInvoice(transaction)
	var lines []string
	for _, line := range page.Totals {
		lines = append(lines, line.Label+" "+line.Amount)
	}
	want := []string{
		"Total belanja Rp130.000",
		"Ongkos kirim Rp10.000",
		"Potongan kode promo −Rp5.000",
		"Potongan voucher belanja −Rp3.000",
		"Dibayar dengan dompet −Rp20.000",
		"Total pembayaran Rp112.000",
	}
	if strings.Join(lines, "; ") != strings.Join(want, "; ") {
		t.Fatalf("totals:\n%s\nwant:\n%s", strings.Join(lines, "\n"), strings.Join(want, "\n"))
	}
	if page.Items[1].UnitPrice != "Rp110.000" || page.CreatedAt != "Kamis, 10 Desember 2026 18:53" {
		t.Fatalf("item price %s, created %s", page.Items[1].UnitPrice, page.CreatedAt)
	}
	var html strings.Builder
	if err := invoiceTemplate.Execute(&html, page); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(html.String(), "Bayam &lt;segar&gt;") || strings.Contains(html.String(), "<segar>") {
		t.Fatal("the product name is not escaped")
	}
}

// A shopping voucher's invoice line is at most the subtotal of the items it applies to.
func TestInvoiceVoucherLineCappedByEligibleItems(t *testing.T) {
	voucherID := uuid.New()
	voucherType := models.VoucherTypeShoppingCost
	transaction := &models.Transaction{
		ReferenceNumber:       "LP<2>",
		Status:                models.TransactionStatusPaid,
		CreatedAt:             models.NanoTime{Time: time.Date(2026, 12, 10, 18, 53, 0, 0, time.Local)},
		DeliveryEstimatedCost: 10000,
		VoucherID:             &voucherID,
		VoucherType:           &voucherType,
		VoucherDiscount:       50000,
		Items: []*models.TransactionItem{
			{ProductName: "Bayam", StockUnit: "ikat", SellingPrice: 5000, Quantity: 2},
			{ProductName: "Beras", StockUnit: "karung", SellingPrice: 100000, Quantity: 1, ExcludedFromVoucher: true},
		},
	}
	transaction.CalculateShoppingCost()
	transaction.CalculateDiscount()
	page := newInvoice(transaction)
	var lines []string
	for _, line := range page.Totals {
		lines = append(lines, line.Label+" "+line.Amount)
	}
	want := []string{
		"Total belanja Rp110.000",
		"Ongkos kirim Rp10.000",
		"Potongan voucher belanja −Rp10.000",
		"Total pembayaran Rp110.000",
	}
	if strings.Join(lines, "; ") != strings.Join(want, "; ") {
		t.Fatalf("totals:\n%s\nwant:\n%s", strings.Join(lines, "\n"), strings.Join(want, "\n"))
	}
}
