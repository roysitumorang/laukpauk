package models

import (
	"errors"
	"net/url"
	"strings"
	"time"

	"github.com/google/uuid"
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

type DeliveryWeekday uint

type DeliveryPlan struct {
	RowNo                int64              `json:"-"`
	ID                   uuid.UUID          `json:"id"`
	RecordStatus         RecordStatus       `json:"record_status"`
	Name                 string             `json:"name"`
	Weekday              DeliveryWeekday    `json:"weekday"`
	TransactionWindowMin NanoTime           `json:"transaction_window_min"`
	TransactionWindowMax NanoTime           `json:"transaction_window_max"`
	DeliveryTimeInterval Duration           `json:"delivery_time_interval"`
	SameDay              bool               `json:"same_day"`
	SameDayWindowMin     *NanoTime          `json:"same_day_window_min"`
	SameDayWindowMax     *NanoTime          `json:"same_day_window_max"`
	NextDay              bool               `json:"next_day"`
	NextDayWindowMin     *NanoTime          `json:"next_day_window_min"`
	NextDayWindowMax     *NanoTime          `json:"next_day_window_max"`
	NextTwoDay           bool               `json:"next_two_day"`
	NextTwoDayWindowMin  *NanoTime          `json:"next_two_day_window_min"`
	NextTwoDayWindowMax  *NanoTime          `json:"next_two_day_window_max"`
	DeliveryTimes        []NanoTime         `json:"delivery_times"`
	MapDeliveryTimes     map[int64]struct{} `json:"-"`
	CreatedBy            uuid.UUID          `json:"created_by"`
	CreatedAt            NanoTime           `json:"created_at"`
	UpdatedBy            uuid.UUID          `json:"updated_by"`
	UpdatedAt            NanoTime           `json:"updated_at"`
	DeletedBy            *uuid.UUID         `json:"deleted_by"`
	DeletedAt            *NanoTime          `json:"deleted_at"`
	DeletionReason       *string            `json:"deletion_reason"`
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
	q.TransactionDatetime = NewNanoTime(transactionDatetime)
	return q
}

func (q *DeliveryPlanFilter) WithTransactionWindow(min, max time.Time) *DeliveryPlanFilter {
	q.TransactionWindow = &DeliveryPlanTransactionWindow{
		Min: NewNanoTime(min),
		Max: NewNanoTime(max),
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
	transactionWindowMin := q.TransactionWindowMin.Time()
	q.TransactionWindowMin = NewNanoTime(time.Date(
		now.Year(),
		now.Month(),
		now.Day(),
		transactionWindowMin.Hour(),
		transactionWindowMin.Minute(),
		transactionWindowMin.Second(),
		transactionWindowMin.Nanosecond(),
		transactionWindowMin.Location(),
	))
	transactionWindowMax := q.TransactionWindowMax.Time()
	q.TransactionWindowMax = NewNanoTime(time.Date(
		now.Year(),
		now.Month(),
		now.Day(),
		transactionWindowMax.Hour(),
		transactionWindowMax.Minute(),
		transactionWindowMax.Second(),
		transactionWindowMax.Nanosecond(),
		transactionWindowMax.Location(),
	))
	if !q.TransactionWindowMax.After(q.TransactionWindowMin) {
		return errors.New("transaction_window_max: should exceed transaction_window_min")
	}
	if q.SameDay {
		if q.SameDayWindowMin == nil {
			return errors.New("same_day_window_min: is required")
		}
		sameDayWindowMin := q.SameDayWindowMin.Time()
		sameDayWindowMin = time.Date(
			now.Year(),
			now.Month(),
			now.Day(),
			sameDayWindowMin.Hour(),
			sameDayWindowMin.Minute(),
			sameDayWindowMin.Second(),
			sameDayWindowMin.Nanosecond(),
			sameDayWindowMin.Location(),
		)
		if q.SameDayWindowMax == nil {
			return errors.New("same_day_window_max: is required")
		}
		sameDayWindowMax := q.SameDayWindowMax.Time()
		sameDayWindowMax = time.Date(
			now.Year(),
			now.Month(),
			now.Day(),
			sameDayWindowMax.Hour(),
			sameDayWindowMax.Minute(),
			sameDayWindowMax.Second(),
			sameDayWindowMax.Nanosecond(),
			sameDayWindowMax.Location(),
		)
		if !sameDayWindowMax.After(sameDayWindowMin) {
			return errors.New("same_day_window_max: should exceed same_day_window_min")
		}
		q.SameDayWindowMin = NewNanoTime(sameDayWindowMin).Pointer()
		q.SameDayWindowMax = NewNanoTime(sameDayWindowMax).Pointer()
	} else {
		q.SameDayWindowMin = nil
		q.SameDayWindowMax = nil
	}
	if q.NextDay {
		if q.NextDayWindowMin == nil {
			return errors.New("next_day_window_min: is required")
		}
		nextDayWindowMin := q.NextDayWindowMin.Time()
		nextDayWindowMin = time.Date(
			now.Year(),
			now.Month(),
			now.Day()+1,
			nextDayWindowMin.Hour(),
			nextDayWindowMin.Minute(),
			nextDayWindowMin.Second(),
			nextDayWindowMin.Nanosecond(),
			nextDayWindowMin.Location(),
		)
		if q.NextDayWindowMax == nil {
			return errors.New("next_day_window_max: is required")
		}
		nextDayWindowMax := q.NextDayWindowMax.Time()
		nextDayWindowMax = time.Date(
			now.Year(),
			now.Month(),
			now.Day()+1,
			nextDayWindowMax.Hour(),
			nextDayWindowMax.Minute(),
			nextDayWindowMax.Second(),
			nextDayWindowMax.Nanosecond(),
			nextDayWindowMax.Location(),
		)
		if !nextDayWindowMax.After(nextDayWindowMin) {
			return errors.New("next_day_window_max: should exceed next_day_window_min")
		}
		q.NextDayWindowMin = NewNanoTime(nextDayWindowMin).Pointer()
		q.NextDayWindowMax = NewNanoTime(nextDayWindowMax).Pointer()
	} else {
		q.NextDayWindowMin = nil
		q.NextDayWindowMax = nil
	}
	if q.NextTwoDay {
		if q.NextTwoDayWindowMin == nil {
			return errors.New("next_two_day_window_min: is required")
		}
		nextTwoDayWindowMin := q.NextTwoDayWindowMin.Time()
		nextTwoDayWindowMin = time.Date(
			now.Year(),
			now.Month(),
			now.Day()+2,
			nextTwoDayWindowMin.Hour(),
			nextTwoDayWindowMin.Minute(),
			nextTwoDayWindowMin.Second(),
			nextTwoDayWindowMin.Nanosecond(),
			nextTwoDayWindowMin.Location(),
		)
		if q.NextTwoDayWindowMax == nil {
			return errors.New("next_two_day_window_max: is required")
		}
		nextTwoDayWindowMax := q.NextTwoDayWindowMax.Time()
		nextTwoDayWindowMax = time.Date(
			now.Year(),
			now.Month(),
			now.Day()+2,
			nextTwoDayWindowMax.Hour(),
			nextTwoDayWindowMax.Minute(),
			nextTwoDayWindowMax.Second(),
			nextTwoDayWindowMax.Nanosecond(),
			nextTwoDayWindowMax.Location(),
		)
		if !nextTwoDayWindowMax.After(nextTwoDayWindowMin) {
			return errors.New("next_two_day_window_max: should exceed next_two_day_window_min")
		}
		q.NextTwoDayWindowMin = NewNanoTime(nextTwoDayWindowMin).Pointer()
		q.NextTwoDayWindowMax = NewNanoTime(nextTwoDayWindowMax).Pointer()
	} else {
		q.NextTwoDayWindowMin = nil
		q.NextTwoDayWindowMax = nil
	}
	return nil
}

func (q *DeliveryPlan) New() bool {
	return q.ID == uuid.Nil
}

func (q *DeliveryPlan) Populate() *DeliveryPlan {
	deliveryTimeInterval := time.Duration(q.DeliveryTimeInterval)
	if q.SameDay && q.SameDayWindowMin != nil && q.SameDayWindowMax != nil {
		sameDayWindowMin := q.SameDayWindowMin.Time()
		sameDayWindowMax := q.SameDayWindowMax.Time()
		for !sameDayWindowMin.After(sameDayWindowMax) {
			q.DeliveryTimes = append(q.DeliveryTimes, NewNanoTime(sameDayWindowMin))
			sameDayWindowMin = sameDayWindowMin.Add(deliveryTimeInterval)
		}
	}
	if q.NextDay && q.NextDayWindowMin != nil && q.NextDayWindowMax != nil {
		nextDayWindowMin := q.NextDayWindowMin.Time()
		nextDayWindowMax := q.NextDayWindowMax.Time()
		for !nextDayWindowMin.After(nextDayWindowMax) {
			q.DeliveryTimes = append(q.DeliveryTimes, NewNanoTime(nextDayWindowMin))
			nextDayWindowMin = nextDayWindowMin.Add(deliveryTimeInterval)
		}
	}
	if q.NextTwoDay && q.NextTwoDayWindowMin != nil && q.NextTwoDayWindowMax != nil {
		nextTwoDayWindowMin := q.NextTwoDayWindowMin.Time()
		nextTwoDayWindowMax := q.NextTwoDayWindowMax.Time()
		for !nextTwoDayWindowMin.After(nextTwoDayWindowMax) {
			q.DeliveryTimes = append(q.DeliveryTimes, NewNanoTime(nextTwoDayWindowMin))
			nextTwoDayWindowMin = nextTwoDayWindowMin.Add(deliveryTimeInterval)
		}
	}
	q.MapDeliveryTimes = make(map[int64]struct{}, len(q.DeliveryTimes))
	for i := range q.DeliveryTimes {
		q.MapDeliveryTimes[q.DeliveryTimes[i].Time().UnixNano()] = struct{}{}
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
