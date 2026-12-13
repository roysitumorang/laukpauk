package services

import (
	"testing"
	"uuid"

	"github.com/roysitumorang/laukpauk/models"
)

func TestProductSimilarities(t *testing.T) {
	product, sameCategory, otherCategory, inactive := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	vegetables, fruits := uuid.New(), uuid.New()
	categories := map[uuid.UUID]uuid.UUID{
		product:       vegetables,
		sameCategory:  vegetables,
		otherCategory: fruits,
	}
	got := ProductSimilarities(product, []*models.ProductNeighbour{
		{ProductID: otherCategory, Similarity: 0.82},
		{ProductID: inactive, Similarity: 0.95},
		{ProductID: sameCategory, Similarity: 0.80},
	}, categories)
	if len(got) != 2 {
		t.Fatalf("%d similarities, want 2 (the inactive product skipped)", len(got))
	}
	// 0.80 + the same-category boost beats 0.82
	if got[0].SimilarProductID != sameCategory || got[0].Rank != 1 || got[1].SimilarProductID != otherCategory || got[1].Rank != 2 {
		t.Errorf("order: %+v %+v", *got[0], *got[1])
	}
	if got[0].ProductID != product {
		t.Error("product id not set")
	}
}

func TestProductSimilaritiesCap(t *testing.T) {
	product, category := uuid.New(), uuid.New()
	categories := map[uuid.UUID]uuid.UUID{product: category}
	var neighbours []*models.ProductNeighbour
	for i := range models.ProductSimilarityCandidates {
		id := uuid.New()
		categories[id] = category
		neighbours = append(neighbours, &models.ProductNeighbour{ProductID: id, Similarity: 1 - float64(i)/100})
	}
	if got := ProductSimilarities(product, neighbours, categories); len(got) != models.MaxProductSimilarities {
		t.Errorf("%d similarities, want %d", len(got), models.MaxProductSimilarities)
	}
}
