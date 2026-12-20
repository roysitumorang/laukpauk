package models

import "testing"

func TestParseLimit(t *testing.T) {
	for value, want := range map[string]int64{"": DefaultLimit, "1": 1, "25": 25, "100": 100, "007": 7} {
		if got, err := ParseLimit(value); err != nil || got != want {
			t.Errorf("ParseLimit(%q) = %d, %v; want %d", value, got, err, want)
		}
	}
	for _, value := range []string{"0", "101", "1000", "-1", "+5", "abc", "1.5", " 10", "9999999999999999999999"} {
		if _, err := ParseLimit(value); err != ErrInvalidLimit {
			t.Errorf("ParseLimit(%q) = %v; want ErrInvalidLimit", value, err)
		}
	}
}
