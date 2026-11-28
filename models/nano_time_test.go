package models

import (
	"bytes"
	"encoding/gob"
	"testing"
	"time"

	"github.com/goccy/go-json/v2"
	"github.com/jackc/pgx/v5/pgtype"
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

// TestNanoTimePgx encodes and scans through pgx's own plans, as a query does.
func TestNanoTimePgx(t *testing.T) {
	m := pgtype.NewMap()
	at := NewNanoTime(time.Date(2026, 11, 29, 0, 31, 0, 1, time.UTC))
	for _, format := range []int16{pgtype.BinaryFormatCode, pgtype.TextFormatCode} {
		buf, err := m.Encode(pgtype.Int8OID, format, at, nil)
		if err != nil {
			t.Fatalf("format %d: Encode: %v", format, err)
		}
		var scanned NanoTime
		if err = m.Scan(pgtype.Int8OID, format, buf, &scanned); err != nil || !scanned.Equal(at) {
			t.Fatalf("format %d: Scan = %v, %v", format, scanned.Time(), err)
		}
		var nanos int64
		if err = m.Scan(pgtype.Int8OID, format, buf, &nanos); err != nil || nanos != at.Time().UnixNano() {
			t.Fatalf("format %d: stored %d, %v", format, nanos, err)
		}
		// pointer fields: set, nil and NULL
		if buf, err = m.Encode(pgtype.Int8OID, format, at.Pointer(), nil); err != nil {
			t.Fatalf("format %d: Encode pointer: %v", format, err)
		}
		var pointer *NanoTime
		if err = m.Scan(pgtype.Int8OID, format, buf, &pointer); err != nil || pointer == nil || !pointer.Equal(at) {
			t.Fatalf("format %d: Scan pointer = %v, %v", format, pointer, err)
		}
		if buf, err = m.Encode(pgtype.Int8OID, format, (*NanoTime)(nil), nil); err != nil || buf != nil {
			t.Fatalf("format %d: nil pointer = %v, %v", format, buf, err)
		}
		if err = m.Scan(pgtype.Int8OID, format, nil, &pointer); err != nil || pointer != nil {
			t.Fatalf("format %d: Scan NULL = %v, %v", format, pointer, err)
		}
	}
}

func TestNanoTimeZero(t *testing.T) {
	if value, err := (NanoTime{}).Int64Value(); err != nil || value.Valid {
		t.Fatalf("zero time = %v, %v; want NULL", value, err)
	}
	scanned := NewNanoTime(time.Now())
	if err := scanned.ScanInt64(pgtype.Int8{}); err != nil || !scanned.IsZero() {
		t.Fatalf("NULL = %v, %v", scanned.Time(), err)
	}
}
