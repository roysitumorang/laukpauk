package models

import (
	"slices"
	"testing"
)

func TestProductKeywordVariants(t *testing.T) {
	groups := []*SearchSynonym{
		{Words: []string{"cabai", "cabe", "lombok"}},
		{Words: []string{"daging sapi", "has"}},
	}
	for _, tc := range []struct {
		keyword string
		want    []string
	}{
		{"cabe", []string{"cabai", "lombok"}},
		{"cabe rawit", []string{"cabai rawit", "lombok rawit"}},
		{"daging sapi giling", []string{"has giling"}},
		{"has", []string{"daging sapi"}},
		{"bayam", nil},
	} {
		if got := ProductKeywordVariants(tc.keyword, groups); !slices.Equal(got, tc.want) {
			t.Errorf("ProductKeywordVariants(%q) = %q, want %q", tc.keyword, got, tc.want)
		}
	}
}

func TestProductKeywordPhrases(t *testing.T) {
	got := ProductKeywordPhrases("daging sapi giling halus")
	want := []string{
		"daging sapi giling", "sapi giling halus",
		"daging sapi", "sapi giling", "giling halus",
		"daging", "sapi", "giling", "halus",
	}
	if !slices.Equal(got, want) {
		t.Errorf("ProductKeywordPhrases = %q, want %q", got, want)
	}
}

func TestSearchSynonymValidate(t *testing.T) {
	q := SearchSynonym{Words: []string{" Cabai ", "CABE", "cabe", ""}}
	if err := q.Validate(); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(q.Words, []string{"cabai", "cabe"}) {
		t.Errorf("words = %q", q.Words)
	}
	if err := (&SearchSynonym{Words: []string{"cabai", "Cabai"}}).Validate(); err == nil {
		t.Error("one word accepted")
	}
	if err := (&SearchSynonym{Words: []string{"a b c d", "e"}}).Validate(); err == nil {
		t.Error("a 4-word entry accepted")
	}
}

func TestVectorLiteral(t *testing.T) {
	if got := VectorLiteral([]float32{0.5, -1, 0.125}); got != "[0.5,-1,0.125]" {
		t.Errorf("VectorLiteral = %s", got)
	}
}

func TestProductEmbeddingText(t *testing.T) {
	got := ProductEmbeddingText(&Product{Name: "Bayam", ProductCategoryName: "Sayuran", Description: "Segar"})
	if got != "title: Bayam | text: Sayuran. Segar" {
		t.Errorf("ProductEmbeddingText = %s", got)
	}
}
