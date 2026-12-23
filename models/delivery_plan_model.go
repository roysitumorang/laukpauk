package models

import (
	"errors"
	"net/url"
	"strings"
	"time"
	"uuid"

	"github.com/roysitumorang/laukpauk/helper"
)

var ErrDeliveryPlanNotFound = errors.New("delivery plan not found")
var ErrUniqueDeliveryPlanTransactionWindowViolation = errors.New("transaction time frame already exists")

var DeliveryWeekdays = []DeliveryWeekday{
	DeliveryWeekdaySunday,
	DeliveryWeekdayWeekdays,
	DeliveryWeekdayFriday,
	DeliveryWeekdaySaturday,
}
var MapDeliveryWeekdays = map[DeliveryWeekday]struct{}{
	DeliveryWeekdaySunday:   {},
	DeliveryWeekdayWeekdays: {},
	DeliveryWeekdayFriday:   {},
	DeliveryWeekdaySaturday: {},
}
var MapDeliveryPlanSortings = map[string]struct{}{
	SortingFieldID:   {},
	SortingFieldName: {},
}

const DeliveryWeekdaySunday DeliveryWeekday = DeliveryWeekday(time.Sunday)
const DeliveryWeekdayWeekdays DeliveryWeekday = DeliveryWeekday(time.Sunday + 1)
const DeliveryWeekdayFriday DeliveryWeekday = DeliveryWeekday(time.Friday)
const DeliveryWeekdaySaturday DeliveryWeekday = DeliveryWeekday(time.Saturday)

type DeliveryWeekday int

type DeliveryPlan struct {
	RowNo int64 `db:"-" json:"-"`
	// id (uuid v7: sorts by creation time)
	ID uuid.UUID `json:"id" example:"01a28efa-0d98-7e84-b68f-9db74be11c82"`
	// 0 active, 1 deleted (soft deletion: deleted rows leave every list)
	RecordStatus RecordStatus `json:"record_status"`
	// the plan's name
	Name string `json:"name" example:"Jadwal biasa"`
	// 0 Sunday … 6 Saturday
	Weekday DeliveryWeekday `json:"weekday" example:"1"`
	// orders are taken from, minutes after midnight
	TransactionWindowMin NanoTime `json:"transaction_window_min" example:"0"`
	// orders are taken until, minutes after midnight
	TransactionWindowMax NanoTime `json:"transaction_window_max" example:"1380"`
	// the length of one delivery window
	DeliveryTimeInterval Duration `json:"delivery_time_interval" example:"2h0m0s"`
	// orders can be delivered the same day
	SameDay bool `json:"same_day" example:"true"`
	// first same-day window start, minutes after midnight
	SameDayWindowMin *NanoTime `json:"same_day_window_min" example:"600"`
	// last same-day window start, minutes after midnight
	SameDayWindowMax *NanoTime `json:"same_day_window_max" example:"1020"`
	// the next day
	NextDay          bool      `json:"next_day" example:"true"`
	NextDayWindowMin *NanoTime `json:"next_day_window_min" example:"480"`
	NextDayWindowMax *NanoTime `json:"next_day_window_max" example:"1020"`
	// the day after next
	NextTwoDay          bool      `json:"next_two_day" example:"false"`
	NextTwoDayWindowMin *NanoTime `json:"next_two_day_window_min" example:"480"`
	NextTwoDayWindowMax *NanoTime `json:"next_two_day_window_max" example:"1020"`
	// the windows an order placed now can be delivered in (buyer endpoint)
	DeliveryTimes    []NanoTime         `db:"-" json:"delivery_times"`
	MapDeliveryTimes map[int64]struct{} `db:"-" json:"-"`
	// the seller who created it
	CreatedBy uuid.UUID `json:"created_by" example:"01a28efa-e842-722b-b2f9-ddc3edab080d"`
	// when it was created
	CreatedAt NanoTime `json:"created_at" example:"2026-12-19T03:15:00Z"`
	// the seller who last changed it
	UpdatedBy uuid.UUID `json:"updated_by" example:"01a28efa-e842-722b-b2f9-ddc3edab080d"`
	// when it last changed
	UpdatedAt NanoTime `json:"updated_at" example:"2026-12-19T03:15:00Z"`
	// the seller who deleted it
	DeletedBy *uuid.UUID `json:"deleted_by"`
	// when it was deleted; null while active
	DeletedAt *NanoTime `json:"deleted_at"`
	// why it was deleted
	DeletionReason *string `json:"deletion_reason"`
}

type DeliveryPlanFilter struct {
	DeliveryPlanIDs,
	ExcludedDeliveryPlanIDs []uuid.UUID
	RecordStatuses      []RecordStatus
	Name                string
	DeliveryWeekdays    []DeliveryWeekday
	TransactionDatetime NanoTime
	TransactionWindow   *DeliveryPlanTransactionWindow
	Keyword,
	PaginationURL string
	Sortings    []Sorting
	MapSortings Map
	Limit,
	Page int64
	UrlValues url.Values
}

type DeliveryPlanTransactionWindow struct {
	Min,
	Max NanoTime
}

func NewDeliveryPlanFilter() *DeliveryPlanFilter {
	return &DeliveryPlanFilter{
		MapSortings: NewMap(),
		UrlValues:   url.Values{},
	}
}

func (q *DeliveryPlanFilter) WithDeliveryPlanIDs(deliveryPlanIDs ...uuid.UUID) *DeliveryPlanFilter {
	q.DeliveryPlanIDs = deliveryPlanIDs
	return q
}

func (q *DeliveryPlanFilter) WithExcludedDeliveryPlanIDs(excludedDeliveryPlanIDs ...uuid.UUID) *DeliveryPlanFilter {
	q.ExcludedDeliveryPlanIDs = excludedDeliveryPlanIDs
	return q
}

func (q *DeliveryPlanFilter) WithRecordStatuses(recordStatuses ...RecordStatus) *DeliveryPlanFilter {
	q.RecordStatuses = recordStatuses
	return q
}

func (q *DeliveryPlanFilter) WithName(name string) *DeliveryPlanFilter {
	q.Name = name
	return q
}

func (q *DeliveryPlanFilter) WithDeliveryWeekdays(deliveryWeekdays ...DeliveryWeekday) *DeliveryPlanFilter {
	q.DeliveryWeekdays = deliveryWeekdays
	return q
}

func (q *DeliveryPlanFilter) WithTransactionDatetime(transactionDatetime time.Time) *DeliveryPlanFilter {
	q.TransactionDatetime = NanoTime{Time: transactionDatetime}
	return q
}

func (q *DeliveryPlanFilter) WithTransactionWindow(min, max time.Time) *DeliveryPlanFilter {
	q.TransactionWindow = &DeliveryPlanTransactionWindow{
		Min: NanoTime{Time: min},
		Max: NanoTime{Time: max},
	}
	return q
}

func (q *DeliveryPlanFilter) WithKeyword(keyword string) *DeliveryPlanFilter {
	q.Keyword = keyword
	return q
}

func (q *DeliveryPlanFilter) WithPaginationURL(paginationURL string) *DeliveryPlanFilter {
	q.PaginationURL = paginationURL
	return q
}

func (q *DeliveryPlanFilter) WithSortings(sortings ...Sorting) *DeliveryPlanFilter {
	q.Sortings = sortings
	q.MapSortings.Clear()
	for _, sorting := range sortings {
		q.MapSortings.Push(strings.ToLower(helper.Sprintf("%s:%s", sorting.Field, sorting.Direction)), struct{}{})
	}
	return q
}

func (q *DeliveryPlanFilter) WithLimit(limit int64) *DeliveryPlanFilter {
	q.Limit = limit
	return q
}

func (q *DeliveryPlanFilter) WithPage(page int64) *DeliveryPlanFilter {
	q.Page = page
	return q
}

func (q *DeliveryPlanFilter) WithUrlValues(urlValues url.Values) *DeliveryPlanFilter {
	q.UrlValues = urlValues
	return q
}

func (q *DeliveryPlan) Validate() (err error) {
	now := time.Now().In(time.Local)
	if q.Name = strings.TrimSpace(q.Name); q.Name == "" {
		return errors.New("name: is required")
	}
	if _, ok := MapDeliveryWeekdays[q.Weekday]; !ok {
		return errors.New("weekday: not found")
	}
	// Populate steps through the delivery windows by this interval, so it must move forward
	if time.Duration(q.DeliveryTimeInterval) < time.Minute {
		return errors.New("delivery_time_interval: requires at least 1 minute")
	}
	transactionWindowMin := q.TransactionWindowMin.Time
	q.TransactionWindowMin = NanoTime{Time: time.Date(
		now.Year(),
		now.Month(),
		now.Day(),
		transactionWindowMin.Hour(),
		transactionWindowMin.Minute(),
		0,
		0,
		transactionWindowMin.Location(),
	)}
	transactionWindowMax := q.TransactionWindowMax.Time
	q.TransactionWindowMax = NanoTime{Time: time.Date(
		now.Year(),
		now.Month(),
		now.Day(),
		transactionWindowMax.Hour(),
		transactionWindowMax.Minute(),
		59,
		999_999_999,
		transactionWindowMax.Location(),
	)}
	if !q.TransactionWindowMax.After(q.TransactionWindowMin.Time) {
		return errors.New("transaction_window_max: should exceed transaction_window_min")
	}
	if q.SameDay {
		if q.SameDayWindowMin == nil {
			return errors.New("same_day_window_min: is required")
		}
		sameDayWindowMin := q.SameDayWindowMin.Time
		sameDayWindowMin = time.Date(
			now.Year(),
			now.Month(),
			now.Day(),
			sameDayWindowMin.Hour(),
			sameDayWindowMin.Minute(),
			0,
			0,
			sameDayWindowMin.Location(),
		)
		if q.SameDayWindowMax == nil {
			return errors.New("same_day_window_max: is required")
		}
		sameDayWindowMax := q.SameDayWindowMax.Time
		sameDayWindowMax = time.Date(
			now.Year(),
			now.Month(),
			now.Day(),
			sameDayWindowMax.Hour(),
			sameDayWindowMax.Minute(),
			59,
			999_999_999,
			sameDayWindowMax.Location(),
		)
		if !sameDayWindowMax.After(sameDayWindowMin) {
			return errors.New("same_day_window_max: should exceed same_day_window_min")
		}
		q.SameDayWindowMin = new(NanoTime{Time: sameDayWindowMin})
		q.SameDayWindowMax = new(NanoTime{Time: sameDayWindowMax})
	} else {
		q.SameDayWindowMin = nil
		q.SameDayWindowMax = nil
	}
	if q.NextDay {
		if q.NextDayWindowMin == nil {
			return errors.New("next_day_window_min: is required")
		}
		nextDayWindowMin := q.NextDayWindowMin.Time
		nextDayWindowMin = time.Date(
			now.Year(),
			now.Month(),
			now.Day()+1,
			nextDayWindowMin.Hour(),
			nextDayWindowMin.Minute(),
			0,
			0,
			nextDayWindowMin.Location(),
		)
		if q.NextDayWindowMax == nil {
			return errors.New("next_day_window_max: is required")
		}
		nextDayWindowMax := q.NextDayWindowMax.Time
		nextDayWindowMax = time.Date(
			now.Year(),
			now.Month(),
			now.Day()+1,
			nextDayWindowMax.Hour(),
			nextDayWindowMax.Minute(),
			59,
			999_999_999,
			nextDayWindowMax.Location(),
		)
		if !nextDayWindowMax.After(nextDayWindowMin) {
			return errors.New("next_day_window_max: should exceed next_day_window_min")
		}
		q.NextDayWindowMin = new(NanoTime{Time: nextDayWindowMin})
		q.NextDayWindowMax = new(NanoTime{Time: nextDayWindowMax})
	} else {
		q.NextDayWindowMin = nil
		q.NextDayWindowMax = nil
	}
	if q.NextTwoDay {
		if q.NextTwoDayWindowMin == nil {
			return errors.New("next_two_day_window_min: is required")
		}
		nextTwoDayWindowMin := q.NextTwoDayWindowMin.Time
		nextTwoDayWindowMin = time.Date(
			now.Year(),
			now.Month(),
			now.Day()+2,
			nextTwoDayWindowMin.Hour(),
			nextTwoDayWindowMin.Minute(),
			0,
			0,
			nextTwoDayWindowMin.Location(),
		)
		if q.NextTwoDayWindowMax == nil {
			return errors.New("next_two_day_window_max: is required")
		}
		nextTwoDayWindowMax := q.NextTwoDayWindowMax.Time
		nextTwoDayWindowMax = time.Date(
			now.Year(),
			now.Month(),
			now.Day()+2,
			nextTwoDayWindowMax.Hour(),
			nextTwoDayWindowMax.Minute(),
			59,
			999_999_999,
			nextTwoDayWindowMax.Location(),
		)
		if !nextTwoDayWindowMax.After(nextTwoDayWindowMin) {
			return errors.New("next_two_day_window_max: should exceed next_two_day_window_min")
		}
		q.NextTwoDayWindowMin = new(NanoTime{Time: nextTwoDayWindowMin})
		q.NextTwoDayWindowMax = new(NanoTime{Time: nextTwoDayWindowMax})
	} else {
		q.NextTwoDayWindowMin = nil
		q.NextTwoDayWindowMax = nil
	}
	return nil
}

func (q *DeliveryPlan) New() bool {
	return q.ID.Compare(uuid.Nil()) == 0
}

func (q *DeliveryPlan) Populate() *DeliveryPlan {
	deliveryTimeInterval := time.Duration(q.DeliveryTimeInterval)
	if q.SameDay && q.SameDayWindowMin != nil && q.SameDayWindowMax != nil {
		sameDayWindowMin := q.SameDayWindowMin.Time
		sameDayWindowMax := q.SameDayWindowMax.Time
		for !sameDayWindowMin.After(sameDayWindowMax) {
			q.DeliveryTimes = append(q.DeliveryTimes, NanoTime{Time: sameDayWindowMin})
			sameDayWindowMin = sameDayWindowMin.Add(deliveryTimeInterval)
		}
	}
	if q.NextDay && q.NextDayWindowMin != nil && q.NextDayWindowMax != nil {
		nextDayWindowMin := q.NextDayWindowMin.Time
		nextDayWindowMax := q.NextDayWindowMax.Time
		for !nextDayWindowMin.After(nextDayWindowMax) {
			q.DeliveryTimes = append(q.DeliveryTimes, NanoTime{Time: nextDayWindowMin})
			nextDayWindowMin = nextDayWindowMin.Add(deliveryTimeInterval)
		}
	}
	if q.NextTwoDay && q.NextTwoDayWindowMin != nil && q.NextTwoDayWindowMax != nil {
		nextTwoDayWindowMin := q.NextTwoDayWindowMin.Time
		nextTwoDayWindowMax := q.NextTwoDayWindowMax.Time
		for !nextTwoDayWindowMin.After(nextTwoDayWindowMax) {
			q.DeliveryTimes = append(q.DeliveryTimes, NanoTime{Time: nextTwoDayWindowMin})
			nextTwoDayWindowMin = nextTwoDayWindowMin.Add(deliveryTimeInterval)
		}
	}
	q.MapDeliveryTimes = make(map[int64]struct{}, len(q.DeliveryTimes))
	for i := range q.DeliveryTimes {
		q.MapDeliveryTimes[q.DeliveryTimes[i].UnixNano()] = struct{}{}
	}
	return q
}

func (q DeliveryWeekday) Int() int {
	return int(q)
}

func (q DeliveryWeekday) Equal(v DeliveryWeekday) bool {
	return q.Int() == v.Int()
}

func (q DeliveryWeekday) String() string {
	if q == DeliveryWeekdayWeekdays {
		return "Weekday"
	}
	if q == DeliveryWeekdayFriday {
		return "Jumat"
	}
	if q == DeliveryWeekdaySaturday {
		return "Sabtu"
	}
	return "Minggu"
}
