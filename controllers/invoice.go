package controllers

import (
	"bytes"
	_ "embed"
	"html/template"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/roysitumorang/laukpauk/models"
)

// An order's invoice as an HTML page (legacy Transaksi::invoice, a PDF): the buyer and the seller app open it, and
// print or save it as PDF from there.

//go:embed templates/invoice.html
var invoiceHTML string

var invoiceTemplate = template.Must(template.New("invoice").Parse(invoiceHTML))

var invoiceMonths = [...]string{
	"Januari", "Februari", "Maret", "April", "Mei", "Juni",
	"Juli", "Agustus", "September", "Oktober", "November", "Desember",
}

var invoiceDays = [...]string{"Minggu", "Senin", "Selasa", "Rabu", "Kamis", "Jumat", "Sabtu"}

type invoiceItem struct {
	Name, StockUnit, BuyerNote, RevisionNote string
	Promo, OutOfStock, Revised               bool
	Quantity, RevisedQuantity                int64
	UnitPrice, Subtotal, RevisedSubtotal     string
}

type invoiceLine struct {
	Label, Note, Amount string
	Grand               bool
}

type invoice struct {
	ReferenceNumber, CreatedAt, Status, StatusClass                       string
	RecipientName, RecipientMobilePhone, DeliveryDatetime                 string
	DeliveryStreetAddress, DeliveryStreetAddressNote, DeliveryInstruction string
	PaymentMethod, PaymentStatus, PaymentStatusClass, PaidAt              string
	BuyerNote, CancellationReason, Complaint                              string
	Items                                                                 []invoiceItem
	Totals, Revision, Refunds                                             []invoiceLine
}

// rupiah formats an amount as "Rp12.500" ("−Rp12.500" when negative).
func rupiah(amount int64) string {
	sign := ""
	if amount < 0 {
		sign, amount = "−", -amount
	}
	digits := strconv.FormatInt(amount, 10)
	var sb strings.Builder
	for i, d := range digits {
		if i > 0 && (len(digits)-i)%3 == 0 {
			sb.WriteByte('.')
		}
		sb.WriteRune(d)
	}
	return sign + "Rp" + sb.String()
}

// invoiceTime formats a time in Indonesian, e.g. "Kamis, 10 Desember 2026 18:53"; empty for the zero time.
func invoiceTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	t = t.Local()
	return invoiceDays[t.Weekday()] + ", " + strconv.Itoa(t.Day()) + " " + invoiceMonths[t.Month()-1] + " " +
		strconv.Itoa(t.Year()) + " " + t.Format("15:04")
}

func invoiceStatus(transaction *models.Transaction) (string, string) {
	switch transaction.SubStatus {
	case models.TransactionSubStatusCancellationRequested:
		return "Minta dibatalkan", ""
	case models.TransactionSubStatusReceived:
		return "Diterima", "ok"
	case models.TransactionSubStatusComplained:
		return "Dikomplain", "bad"
	}
	switch transaction.Status {
	case models.TransactionStatusPending:
		return "Menunggu pembayaran", ""
	case models.TransactionStatusPaid:
		return "Dibayar", "ok"
	case models.TransactionStatusProcessed:
		return "Diproses", "ok"
	case models.TransactionStatusShipped:
		return "Dikirim", "ok"
	case models.TransactionStatusCompleted:
		return "Selesai", "ok"
	case models.TransactionStatusCancelled:
		return "Dibatalkan", "bad"
	}
	return transaction.Status.String(), ""
}

func newInvoice(transaction *models.Transaction) *invoice {
	response := &invoice{
		ReferenceNumber:           transaction.ReferenceNumber,
		CreatedAt:                 invoiceTime(transaction.CreatedAt.Time),
		RecipientName:             transaction.RecipientName,
		RecipientMobilePhone:      transaction.RecipientMobilePhone,
		DeliveryDatetime:          invoiceTime(transaction.DeliveryDatetime.Time),
		DeliveryStreetAddress:     transaction.DeliveryStreetAddress,
		DeliveryStreetAddressNote: transaction.DeliveryStreetAddressNote,
		DeliveryInstruction:       transaction.DeliveryInstruction,
		BuyerNote:                 transaction.BuyerNote,
	}
	response.Status, response.StatusClass = invoiceStatus(transaction)
	if transaction.CancellationReason != nil {
		response.CancellationReason = *transaction.CancellationReason
	}
	if transaction.Complaint != nil {
		response.Complaint = *transaction.Complaint
	}
	switch {
	case transaction.PaymentChannelName != nil && *transaction.PaymentChannelName != "":
		response.PaymentMethod = *transaction.PaymentChannelName
	case transaction.PaymentAmount == 0:
		response.PaymentMethod = "Dompet / poin"
	default:
		response.PaymentMethod = "-"
	}
	switch {
	case transaction.PaidAt != nil:
		response.PaymentStatus, response.PaymentStatusClass = "LUNAS", "ok"
		response.PaidAt = invoiceTime(transaction.PaidAt.Time)
	case transaction.Status == models.TransactionStatusCancelled:
		response.PaymentStatus, response.PaymentStatusClass = "BATAL", "bad"
	default:
		response.PaymentStatus = "BELUM DIBAYAR"
	}
	// processed orders were checked: quantities may have changed and items run out
	checked := transaction.ProcessedAt != nil
	for _, item := range transaction.Items {
		quantity := item.Quantity
		if checked {
			quantity = item.RevisedQuantity
		}
		response.Items = append(response.Items, invoiceItem{
			Name:            item.ProductName,
			StockUnit:       item.StockUnit,
			BuyerNote:       item.BuyerNote,
			RevisionNote:    item.RevisionNote,
			Promo:           item.PromotionItemID != nil,
			OutOfStock:      item.OutOfStock,
			Revised:         checked && (item.RevisedQuantity != item.Quantity || item.RevisedSubtotal != item.Subtotal),
			Quantity:        item.Quantity,
			RevisedQuantity: item.RevisedQuantity,
			UnitPrice:       rupiah(item.UnitPrice(max(1, quantity))),
			Subtotal:        rupiah(item.Subtotal),
			RevisedSubtotal: rupiah(item.RevisedSubtotal),
		})
	}
	// the amounts as ordered, in the order CalculateDiscount takes them: they add up to payment_amount
	response.Totals = append(response.Totals,
		invoiceLine{Label: "Total belanja", Amount: rupiah(transaction.ShoppingCost)},
		invoiceLine{Label: "Ongkos kirim", Amount: rupiah(transaction.DeliveryEstimatedCost)},
	)
	discounts := transaction.PromotionDiscount
	if transaction.PromotionDiscount > 0 {
		line := invoiceLine{Label: "Potongan kode promo", Amount: rupiah(-transaction.PromotionDiscount)}
		if transaction.PromotionCode != nil {
			line.Note = *transaction.PromotionCode
		}
		response.Totals = append(response.Totals, line)
	}
	if transaction.PointsDiscounted && transaction.PointsDiscount > 0 {
		discounts += transaction.PointsDiscount
		response.Totals = append(response.Totals, invoiceLine{Label: "Pemakaian poin", Amount: rupiah(-transaction.PointsDiscount)})
	} else if transaction.VoucherID != nil && transaction.VoucherType != nil && transaction.VoucherDiscount > 0 {
		label, used := "Potongan voucher ongkir", min(transaction.VoucherDiscount, transaction.DeliveryEstimatedCost)
		if *transaction.VoucherType == models.VoucherTypeShoppingCost {
			label, used = "Potongan voucher belanja", min(transaction.VoucherDiscount, max(0, transaction.ShoppingCost-transaction.PromotionDiscount))
		}
		discounts += used
		response.Totals = append(response.Totals, invoiceLine{Label: label, Amount: rupiah(-used)})
	}
	// what the dompet paid when ordering: the rest of the costs after the discounts above
	if wallet := transaction.ShoppingCost + transaction.DeliveryEstimatedCost - discounts - transaction.PaymentAmount; transaction.WalletDiscounted && wallet > 0 {
		response.Totals = append(response.Totals, invoiceLine{Label: "Dibayar dengan dompet", Amount: rupiah(-wallet)})
	}
	response.Totals = append(response.Totals, invoiceLine{Label: "Total pembayaran", Amount: rupiah(transaction.PaymentAmount), Grand: true})
	if checked && (transaction.RevisedShoppingCost != transaction.ShoppingCost || transaction.RevisionRefund != 0) {
		response.Revision = []invoiceLine{
			{Label: "Total belanja", Amount: rupiah(transaction.RevisedShoppingCost)},
			{Label: "Total pembayaran", Amount: rupiah(transaction.RevisedPaymentAmount)},
		}
		if transaction.RevisionRefund > 0 {
			note := "Masuk ke dompet saat pesanan selesai"
			if transaction.CompletedAt != nil {
				note = "Sudah masuk ke dompet"
			}
			response.Revision = append(response.Revision, invoiceLine{Label: "Dikembalikan", Note: note, Amount: rupiah(transaction.RevisionRefund), Grand: true})
		}
	}
	if transaction.Status == models.TransactionStatusCancelled {
		if transaction.CancellationRefund > 0 {
			response.Refunds = append(response.Refunds, invoiceLine{Label: "Ke dompet", Amount: rupiah(transaction.CancellationRefund)})
		}
		if transaction.PointsRefund > 0 {
			response.Refunds = append(response.Refunds, invoiceLine{Label: "Poin", Amount: strconv.FormatInt(transaction.PointsRefund, 10) + " poin"})
		}
	}
	return response
}

// sendInvoice answers the invoice page of a transaction (with its items).
func sendInvoice(c fiber.Ctx, transaction *models.Transaction) error {
	var page bytes.Buffer
	if err := invoiceTemplate.Execute(&page, newInvoice(transaction)); err != nil {
		return err
	}
	c.Set(fiber.HeaderContentType, fiber.MIMETextHTMLCharsetUTF8)
	c.Set(fiber.HeaderCacheControl, "no-store")
	return c.Status(fiber.StatusOK).Send(page.Bytes())
}
