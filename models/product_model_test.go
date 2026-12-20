package models

import (
	"regexp"
	"strings"
	"testing"
)

func TestProductKeywordWordStarts(t *testing.T) {
	got := ProductKeywordWordStarts([]string{"ayam", "c++"})
	if len(got) != 2 || got[0] != `\mayam` || got[1] != `\mc\+\+` {
		t.Fatalf("ProductKeywordWordStarts = %q", got)
	}
}

// One typo away, the first letter kept; a word of fewer than 4 letters has none.
func TestProductKeywordTypoPatterns(t *testing.T) {
	patterns := ProductKeywordTypoPatterns("bayam ab")
	if len(patterns) != 1 {
		t.Fatalf("patterns = %q, want one (\"ab\" is too short)", patterns)
	}
	// PostgreSQL's \m \M are word boundaries: \b in Go
	re := regexp.MustCompile(strings.NewReplacer(`\m`, `\b`, `\M`, `\b`).Replace(patterns[0]))
	for name, want := range map[string]bool{
		"bayem":       true,  // changed
		"byam merah":  true,  // missing
		"bayamm":      true,  // added
		"byaam":       true,  // swapped
		"bayam hijau": true,  // exact
		"ayam goreng": false, // the first letter
		"bayam":       true,
		"sayam":       false,
		"bayamku":     false, // two letters more
		"paha ayam":   false,
	} {
		if got := re.MatchString(name); got != want {
			t.Errorf("%q matches %v, want %v", name, got, want)
		}
	}
	if ProductKeywordTypoPatterns("ab cd") != nil {
		t.Error("short words got patterns")
	}
}
