package models

import (
	"bytes"
	"database/sql"
	"database/sql/driver"
	"encoding/gob"
	"math"
	"strconv"
	"testing"
	"time"

	"github.com/goccy/go-json/v2"
)

type nanoTimeHolder struct {
	At       NanoTime  `json:"at"`
	Optional *NanoTime `json:"optional"`
}

func TestNanoTimeJSON(t *testing.T) {
	at := time.Date(2026, 11, 29, 0, 31, 0, 123_456_789, time.UTC)
	payload, err := json.Marshal(nanoTimeHolder{At: NewNanoTime(at)})
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"at":"2026-11-29T00:31:00.123456789Z","optional":null}`; string(payload) != want {
		t.Fatalf("Marshal = %s, want %s", payload, want)
	}
	var decoded nanoTimeHolder
	if err = json.Unmarshal([]byte(`{"at":"2026-11-29T07:31:00.123456789+07:00","optional":"2026-11-30T00:00:00Z"}`), &decoded); err != nil {
		t.Fatal(err)
	}
	if !decoded.At.Time().Equal(at) {
		t.Fatalf("At = %v, want %v", decoded.At.Time(), at)
	}
	if decoded.Optional == nil || !decoded.Optional.Time().Equal(time.Date(2026, 11, 30, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("Optional = %v", decoded.Optional)
	}
	if err = json.Unmarshal([]byte(`{"at":null,"optional":null}`), &decoded); err != nil {
		t.Fatal(err)
	}
	if !decoded.At.IsZero() || decoded.Optional != nil {
		t.Fatalf("null: At = %v, Optional = %v", decoded.At.Time(), decoded.Optional)
	}
	if err = json.Unmarshal([]byte(`{"at":"yesterday"}`), &decoded); err == nil {
		t.Fatal("invalid time: no error")
	}
}

func TestNanoTimeGob(t *testing.T) {
	at := NewNanoTime(time.Date(2026, 11, 29, 0, 31, 0, 1, time.UTC))
	var buffer bytes.Buffer
	if err := gob.NewEncoder(&buffer).Encode(nanoTimeHolder{At: at, Optional: at.Pointer()}); err != nil {
		t.Fatal(err)
	}
	var decoded nanoTimeHolder
	if err := gob.NewDecoder(&buffer).Decode(&decoded); err != nil {
		t.Fatal(err)
	}
	if !decoded.At.Equal(at) || decoded.Optional == nil || !decoded.Optional.Equal(at) {
		t.Fatalf("decoded = %v %v", decoded.At.Time(), decoded.Optional)
	}
}

// TestNanoTimeSQL covers what the MariaDB driver hands to Scan: int64 (prepared statements),
// []byte (text protocol), uint64, string and NULL.
func TestNanoTimeSQL(t *testing.T) {
	at := NewNanoTime(time.Date(2026, 11, 29, 0, 31, 0, 1, time.UTC))
	nanos := at.Time().UnixNano()
	value, err := at.Value()
	if err != nil || value != nanos {
		t.Fatalf("Value = %v, %v; want %d", value, err, nanos)
	}
	if value, err = (NanoTime{}).Value(); err != nil || value != nil {
		t.Fatalf("zero Value = %v, %v; want NULL", value, err)
	}
	for _, src := range []any{nanos, uint64(nanos), []byte(strconv.FormatInt(nanos, 10)), strconv.FormatInt(nanos, 10)} {
		var scanned NanoTime
		if err = scanned.Scan(src); err != nil || !scanned.Equal(at) {
			t.Fatalf("Scan(%T) = %v, %v", src, scanned.Time(), err)
		}
	}
	scanned := NewNanoTime(time.Now())
	if err = scanned.Scan(nil); err != nil || !scanned.IsZero() {
		t.Fatalf("Scan(nil) = %v, %v", scanned.Time(), err)
	}
	for _, src := range []any{[]byte("yesterday"), 1.5, uint64(math.MaxUint64)} {
		if err = scanned.Scan(src); err == nil {
			t.Fatalf("Scan(%T %v): no error", src, src)
		}
	}
	// database/sql converts pointer arguments through Value, nil pointers to NULL
	var _ driver.Valuer = at
	var _ sql.Scanner = &scanned
	if converted, err := driver.DefaultParameterConverter.ConvertValue(at.Pointer()); err != nil || converted != nanos {
		t.Fatalf("pointer = %v, %v", converted, err)
	}
}
