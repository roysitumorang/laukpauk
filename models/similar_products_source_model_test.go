package models

import (
	"testing"
	"uuid"
)

func TestSimilarProductsTsQuery(t *testing.T) {
	for name, want := range map[string]string{
		"Bayam Hijau Segar":          "bayam | hijau | segar",
		"Cabai Rawit (1/4 kg) rawit": "cabai | rawit | kg",
		"Telur & Tahu":               "telur | tahu",
		"  ":                         "",
		"a b":                        "",
	} {
		if got := SimilarProductsTsQuery(name); got != want {
			t.Errorf("SimilarProductsTsQuery(%q) = %q, want %q", name, got, want)
		}
	}
}

// Words and category first; being often bought with the product adds to it, and a product only bought with it counts.
func TestRankSimilarProducts(t *testing.T) {
	product, a, b, c, d := uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New()
	got := RankSimilarProducts(product,
		[]*ScoredProductID{{ProductID: a, Score: 0.9}, {ProductID: b, Score: 0.6}, {ProductID: product, Score: 2}},
		[]*ProductPair{
			{ProductID: product, PairedProductID: b, Score: 0.8}, // 0.6 + 0.4 = 1.0
			{ProductID: product, PairedProductID: c, Score: 0.4}, // 0.2
			{ProductID: d, PairedProductID: a, Score: 1},         // another product's pair: ignored
		})
	want := []uuid.UUID{b, a, c}
	if len(got) != len(want) {
		t.Fatalf("got %d products, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("rank %d: got %s, want %s", i, got[i], want[i])
		}
	}
}

func TestValidSimilarProductsSource(t *testing.T) {
	for _, source := range []string{"embedding", "postgres", "category"} {
		if !ValidSimilarProductsSource(source) {
			t.Errorf("%s refused", source)
		}
	}
	if ValidSimilarProductsSource("ollama") || ValidSimilarProductsSource("") {
		t.Error("an unknown source passed")
	}
}
