package models

import (
	"errors"
	"strings"
	"time"
	"uuid"

	"github.com/coregx/coregex"
	"github.com/goccy/go-json/jsontext"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/roysitumorang/laukpauk/helper"
)

type Topic string

func (q Topic) String() string {
	return string(q)
}

type TopicEvent string

type TopicPayload struct {
	Topic Topic      `json:"topic"`
	Event TopicEvent `json:"event"`
	ID    uuid.UUID  `json:"id"`
	// the job's row in the table jobs, which tells whether it still has to run
	JobID uuid.UUID `json:"job_id,omitzero"`
	// the failed attempts so far and the last error
	Attempts int    `json:"attempts,omitempty"`
	Error    string `json:"error,omitempty"`
}

var SliceTopics = []string{
	TopicMessage.String(),
	TopicNotification.String(),
}
var MapTopics = map[Topic]struct{}{
	TopicMessage:      {},
	TopicNotification: {},
}

type Map map[string]any

func NewMap() Map {
	return Map{}
}

func (q Map) Push(args ...any) Map {
	n := len(args)
	for i := 0; i < len(args); i += 2 {
		if i+1 >= n {
			break
		}
		if key, ok := args[i].(string); ok {
			q[key] = args[i+1]
		}
	}
	return q
}

func (q Map) Delete(key string) Map {
	delete(q, key)
	return q
}

func (q Map) Size() int {
	return len(q)
}

func (q Map) Contains(key string) bool {
	_, ok := q[key]
	return ok
}

func (q Map) Clear() {
	clear(q)
}

type RecordStatus uint8

const (
	RecordStatusActive RecordStatus = iota
	RecordStatusDeleted
)

func (q RecordStatus) String() string {
	if q == RecordStatusDeleted {
		return "deleted"
	}
	return "active"
}

type DiscountType uint8

const (
	DiscountTypeFixedAmount DiscountType = iota
	DiscountTypePercentage
)

func (q DiscountType) Int() uint8 {
	return uint8(q)
}

func (q DiscountType) String() string {
	if q == DiscountTypePercentage {
		return "persentase"
	}
	return "cash"
}

func (q DiscountType) Equal(v DiscountType) bool {
	return q.Int() == v.Int()
}

var DiscountTypes = []DiscountType{
	DiscountTypeFixedAmount,
	DiscountTypePercentage,
}
var MapDiscountTypes = map[DiscountType]struct{}{
	DiscountTypeFixedAmount: {},
	DiscountTypePercentage:  {},
}

type SortingDirection string

const SortingDirectionAsc SortingDirection = "ASC"
const SortingDirectionDesc SortingDirection = "DESC"

func (q SortingDirection) String() string {
	return string(q)
}

func (q SortingDirection) Equal(v string) bool {
	return strings.EqualFold(q.String(), v)
}

type Sorting struct {
	Field     string
	Direction SortingDirection
	Label     string
}

func (q Sorting) String() string {
	return helper.Sprintf("%s:%s", q.Field, strings.ToLower(q.Direction.String()))
}

const SortingFieldID = "id"
const SortingFieldName = "name"

var DefaultSortBy = Sorting{
	Field:     SortingFieldID,
	Direction: SortingDirectionDesc,
}
var DefaultAscendingSortBy = Sorting{
	Field:     SortingFieldID,
	Direction: SortingDirectionAsc,
}

var ErrAccessDenied = errors.New("access denied")

// ErrMobilePhoneNotConfirmed refuses a seller whose mobile phone isn't confirmed (a new account, or a number the
// owner changed) anything but confirming it.
var ErrMobilePhoneNotConfirmed = errors.New("mobile phone not confirmed")

// DefaultLimit is the page size when the limit query parameter is missing; MaxLimit is the largest allowed.
const (
	DefaultLimit int64 = 10
	MaxLimit     int64 = 100
)

var ErrInvalidLimit = errors.New("limit: must be a whole number from 1 to 100")

// ParseLimit reads the limit query parameter: DefaultLimit when it is missing, otherwise digits only, from 1 to
// MaxLimit.
func ParseLimit(value string) (int64, error) {
	if value == "" {
		return DefaultLimit, nil
	}
	if len(value) > 3 {
		return 0, ErrInvalidLimit
	}
	var limit int64
	for i := 0; i < len(value); i++ {
		if value[i] < '0' || value[i] > '9' {
			return 0, ErrInvalidLimit
		}
		limit = limit*10 + int64(value[i]-'0')
	}
	if limit < 1 || limit > MaxLimit {
		return 0, ErrInvalidLimit
	}
	return limit, nil
}

var PhoneNumberRegex = coregex.MustCompile(`^\+[1-9]\d{1,14}$`)
var UsernameRegex = coregex.MustCompile("[^a-z0-9]+")
var SlugRegex = coregex.MustCompile("^[a-z0-9-]+$")

type Duration time.Duration

func (d Duration) MarshalJSONTo(encoder *jsontext.Encoder) error {
	return encoder.WriteToken(jsontext.String(time.Duration(d).String()))
}

func (d *Duration) UnmarshalJSONFrom(decoder *jsontext.Decoder) error {
	token, err := decoder.ReadToken()
	if err != nil {
		return err
	}
	parsed, err := time.ParseDuration(token.String())
	if err != nil {
		return err
	}
	*d = Duration(parsed)
	return nil
}

type NanoTime struct {
	time.Time
}

func ParseNanoTime(layout, value string) (NanoTime, error) {
	t, err := time.Parse(layout, value)
	if err != nil {
		return NanoTime{}, err
	}
	return NanoTime{t}, nil
}

// ScanInt64 implements pgtype.Int64Scanner, which pgx uses to scan int8 (bigint) columns.
func (nt *NanoTime) ScanInt64(v pgtype.Int8) error {
	if !v.Valid {
		*nt = NanoTime{}
		return nil
	}
	*nt = NanoTime{time.Unix(0, v.Int64)}
	return nil
}

// Int64Value implements pgtype.Int64Valuer, which pgx uses to encode int8 (bigint) parameters.
func (nt NanoTime) Int64Value() (pgtype.Int8, error) {
	if nt.IsZero() {
		return pgtype.Int8{Valid: false}, nil
	}
	return pgtype.Int8{
		Int64: nt.UnixNano(),
		Valid: true,
	}, nil
}

// MarshalJSONTo writes an RFC 3339 string, as time.Time does.
func (nt NanoTime) MarshalJSONTo(encoder *jsontext.Encoder) error {
	return encoder.WriteToken(jsontext.String(nt.Format(time.RFC3339Nano)))
}

// UnmarshalJSONFrom reads an RFC 3339 string; null leaves the zero time.
func (nt *NanoTime) UnmarshalJSONFrom(decoder *jsontext.Decoder) error {
	token, err := decoder.ReadToken()
	if err != nil {
		return err
	}
	if token.Kind() == 'n' {
		*nt = NanoTime{}
		return nil
	}
	parsed, err := time.Parse(time.RFC3339, token.String())
	if err != nil {
		return err
	}
	*nt = NanoTime{parsed}
	return nil
}
