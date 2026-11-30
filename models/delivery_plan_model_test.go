package models

import (
	"testing"
	"time"
)

func TestDeliveryPlanValidateRequiresAnInterval(t *testing.T) {
	now := time.Now()
	for name, c := range map[string]struct {
		interval time.Duration
		ok       bool
	}{
		"missing":   {0, false},
		"negative":  {-time.Hour, false},
		"seconds":   {30 * time.Second, false},
		"two hours": {2 * time.Hour, true},
	} {
		q := DeliveryPlan{
			Name:                 "Pagi",
			Weekday:              DeliveryWeekdayWeekdays,
			TransactionWindowMin: NanoTime{Time: time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.Local)},
			TransactionWindowMax: NanoTime{Time: time.Date(now.Year(), now.Month(), now.Day(), 9, 59, 0, 0, time.Local)},
			DeliveryTimeInterval: Duration(c.interval),
		}
		if err := q.Validate(); (err == nil) != c.ok {
			t.Errorf("%s: %v", name, err)
		}
	}
}
