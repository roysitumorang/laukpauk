package models

import (
	"testing"
	"time"
)

func TestParseStatisticPeriod(t *testing.T) {
	local := time.Local
	time.Local = time.FixedZone("WIB", 7*3600)
	defer func() { time.Local = local }()

	q, err := ParseStatisticPeriod("2026-12-01T00:00:00+07:00", "2026-12-14T23:59:59+07:00", "")
	if err != nil {
		t.Fatal(err)
	}
	if q.Days() != 14 || q.Interval != StatisticIntervalDay || q.Start.Format(DateLayout) != "2026-12-01" || q.End.Format(DateLayout) != "2026-12-14" {
		t.Fatalf("period %v %v %s %d", q.Start, q.End, q.Interval, q.Days())
	}
	previous := q.Previous()
	if previous.Start.Format(DateLayout) != "2026-11-17" || previous.End.Format(DateLayout) != "2026-11-30" {
		t.Fatalf("previous %v %v", previous.Start, previous.End)
	}
	// a UTC time is read as the store's day it falls on: 17:00 UTC on 30 Nov is 1 Dec 00:00 WIB
	q, err = ParseStatisticPeriod("2026-11-30T17:00:00Z", "2026-11-30T17:00:00Z", "")
	if err != nil || q.Start.Format(DateLayout) != "2026-12-01" || q.Days() != 1 {
		t.Fatalf("utc %v %v", q, err)
	}
	// longer than StatisticAutoMonthDays: by month unless asked
	q, err = ParseStatisticPeriod("2026-01-01T00:00:00+07:00", "2026-12-31T00:00:00+07:00", "")
	if err != nil || q.Interval != StatisticIntervalMonth {
		t.Fatalf("auto month %v %v", q, err)
	}
	for _, c := range []struct{ start, end, interval string }{
		{"", "2026-12-01T00:00:00+07:00", ""},
		{"2026-12-01", "2026-12-01T00:00:00+07:00", ""},
		{"2026-12-01T00:00:00+07:00", "x", ""},
		{"2026-12-02T00:00:00+07:00", "2026-12-01T00:00:00+07:00", ""},
		{"2026-12-01T00:00:00+07:00", "2026-12-02T00:00:00+07:00", "week"},
		{"2025-01-01T00:00:00+07:00", "2026-12-31T00:00:00+07:00", "day"},
		{"2015-01-01T00:00:00+07:00", "2026-12-31T00:00:00+07:00", "month"},
	} {
		if _, err := ParseStatisticPeriod(c.start, c.end, c.interval); err == nil {
			t.Errorf("%q %q %q: no error", c.start, c.end, c.interval)
		}
	}
}

func TestStatisticFiguresSetMoney(t *testing.T) {
	var q StatisticFigures
	// goods 100.000 + delivery 10.000, paid 95.000 (15.000 off), goods cost 60.000, courier 8.000, fee 700
	q.SetMoney(&CompletedTransactionSums{Count: 2, GrossSales: 100000, DeliveryFees: 10000, Paid: 95000, DeliveryCosts: 8000, PaymentFees: 700}, 60000)
	if q.Discounts != 15000 || q.Revenue != 95000 || q.GrossProfit != 40000 || q.NetProfit != 26300 || q.CompletedOrders != 2 {
		t.Fatalf("%+v", q)
	}
	var total StatisticFigures
	total.Add(&q)
	total.Add(&q)
	if total.NetProfit != 52600 || total.CompletedOrders != 4 {
		t.Fatalf("add %+v", total)
	}
}
