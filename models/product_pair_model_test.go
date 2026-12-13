package models

import (
	"testing"
	"uuid"
)

func TestRankProductPairs(t *testing.T) {
	bayam, tahu, tempe, garam := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	got := RankProductPairs([]*ProductPairCount{
		{ProductID: bayam, PairedProductID: tahu, Orders: 4},
		{ProductID: bayam, PairedProductID: tempe, Orders: 6},
		{ProductID: bayam, PairedProductID: garam, Orders: 1}, // chance: one order
		{ProductID: tempe, PairedProductID: bayam, Orders: 6},
	}, map[uuid.UUID]int64{bayam: 10, tempe: 6})
	if len(got[bayam]) != 2 || got[bayam][0].PairedProductID != tempe || got[bayam][0].Rank != 1 || got[bayam][1].PairedProductID != tahu {
		t.Fatalf("bayam pairs: %+v", got[bayam])
	}
	if got[bayam][0].Score != 0.6 || got[tempe][0].Score != 1 {
		t.Errorf("scores %v %v", got[bayam][0].Score, got[tempe][0].Score)
	}
	var counts []*ProductPairCount
	for range MaxProductPairs + 5 {
		counts = append(counts, &ProductPairCount{ProductID: garam, PairedProductID: uuid.New(), Orders: 3})
	}
	if got := RankProductPairs(counts, map[uuid.UUID]int64{garam: 9}); len(got[garam]) != MaxProductPairs {
		t.Errorf("%d pairs, want %d", len(got[garam]), MaxProductPairs)
	}
}
