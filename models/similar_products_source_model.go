package models

import (
	"cmp"
	"slices"
	"strings"
	"unicode"
	"uuid"
)

// Where "Produk Serupa" (the buyer product detail's similar products) comes from, by env SIMILAR_PRODUCTS_SOURCE
// (switched with a restart):
//   - SimilarProductsSourceEmbedding (the default): the closest products by embedding (a model such as Ollama's
//     embeddinggemma, EMBEDDING_API_ENDPOINT), topped up with products of the same category;
//   - SimilarProductsSourcePostgres: PostgreSQL alone, no model: products whose names are alike (pg_trgm), whose
//     words match the name (full-text search), of the same category, and often bought with it;
//   - SimilarProductsSourceCategory: products of the same category only.
//
// Only the embedding source embeds products (every minute) and refreshes their similarities (daily).
const (
	SimilarProductsSourceEmbedding = "embedding"
	SimilarProductsSourcePostgres  = "postgres"
	SimilarProductsSourceCategory  = "category"
)

const (
	// SimilarProductsCandidates is how many products the PostgreSQL source scores by their words
	SimilarProductsCandidates = 30
	// SimilarProductsCategoryBonus is what being of the same category adds to a candidate's score
	SimilarProductsCategoryBonus = 0.3
	// SimilarProductsBoughtTogetherWeight weighs the share of orders a product shares with it ("Sering dibeli
	// bersamaan", 0 to 1) in a candidate's score
	SimilarProductsBoughtTogetherWeight = 0.5
)

// ValidSimilarProductsSource tells whether source is a SIMILAR_PRODUCTS_SOURCE value
func ValidSimilarProductsSource(source string) bool {
	switch source {
	case SimilarProductsSourceEmbedding, SimilarProductsSourcePostgres, SimilarProductsSourceCategory:
		return true
	}
	return false
}

// ScoredProductID is a candidate of the PostgreSQL source with its score by words and category
type ScoredProductID struct {
	ProductID uuid.UUID
	Score     float64
}

// SimilarProductsTsQuery is a full-text query (tsquery, indonesian) matching any word of a product name: its words of
// letters and digits, at least 2 characters long, lowercased, without repeats, joined by "|". Empty without such a
// word.
func SimilarProductsTsQuery(name string) string {
	seen := map[string]struct{}{}
	var words []string
	for _, word := range strings.FieldsFunc(strings.ToLower(name), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	}) {
		if len([]rune(word)) < 2 {
			continue
		}
		if _, ok := seen[word]; ok {
			continue
		}
		seen[word] = struct{}{}
		words = append(words, word)
	}
	return strings.Join(words, " | ")
}

// RankSimilarProducts orders the PostgreSQL source's candidates by score: by words and category (byWords), plus
// SimilarProductsBoughtTogetherWeight times the share of orders shared with the product (pairs, of the product), the
// best first; a product only bought with it is a candidate too. productID itself is left out.
func RankSimilarProducts(productID uuid.UUID, byWords []*ScoredProductID, pairs []*ProductPair) []uuid.UUID {
	scores := map[uuid.UUID]float64{}
	for _, candidate := range byWords {
		scores[candidate.ProductID] += candidate.Score
	}
	for _, pair := range pairs {
		if pair.ProductID == productID {
			scores[pair.PairedProductID] += SimilarProductsBoughtTogetherWeight * pair.Score
		}
	}
	delete(scores, productID)
	response := make([]uuid.UUID, 0, len(scores))
	for candidateID := range scores {
		response = append(response, candidateID)
	}
	slices.SortFunc(response, func(a, b uuid.UUID) int {
		if c := cmp.Compare(scores[b], scores[a]); c != 0 {
			return c
		}
		return a.Compare(b)
	})
	return response
}
