package models

import (
	"cmp"
	"slices"
	"uuid"
)

const (
	// ProductPairWindowDays is the window of completed orders "Sering dibeli bersamaan" learns from
	ProductPairWindowDays = 180
	// MinProductPairOrders is how many orders must hold two products before they pair: one order is chance
	MinProductPairOrders = 2
	// MaxProductPairs is how many paired products a product keeps
	MaxProductPairs = 10
	// BoughtTogetherLimit is how many paired products the product detail and the cart show
	BoughtTogetherLimit = 10
	// MaxBoughtTogetherProductIDs caps the product_ids of the cart's request
	MaxBoughtTogetherProductIDs = 50
)

// ProductPairCount is how many completed orders held both products
type ProductPairCount struct {
	ProductID       uuid.UUID
	PairedProductID uuid.UUID
	Orders          int64
}

// ProductPair is a product often bought with another: Score is the share of the product's orders that held both
type ProductPair struct {
	ProductID       uuid.UUID
	PairedProductID uuid.UUID
	Rank            int16
	Orders          int64
	Score           float64
}

// RankProductPairs turns pair counts (each direction listed) into each product's pairs: at least
// MinProductPairOrders orders, by score (pair orders / the product's orders in productOrders), then pair orders,
// at most MaxProductPairs, ranked from 1
func RankProductPairs(counts []*ProductPairCount, productOrders map[uuid.UUID]int64) map[uuid.UUID][]*ProductPair {
	response := map[uuid.UUID][]*ProductPair{}
	for _, count := range counts {
		orders := productOrders[count.ProductID]
		if count.Orders < MinProductPairOrders || orders <= 0 || count.ProductID == count.PairedProductID {
			continue
		}
		response[count.ProductID] = append(response[count.ProductID], &ProductPair{
			ProductID:       count.ProductID,
			PairedProductID: count.PairedProductID,
			Orders:          count.Orders,
			Score:           float64(count.Orders) / float64(orders),
		})
	}
	for productID, pairs := range response {
		slices.SortStableFunc(pairs, func(a, b *ProductPair) int {
			if c := cmp.Compare(b.Score, a.Score); c != 0 {
				return c
			}
			if c := cmp.Compare(b.Orders, a.Orders); c != 0 {
				return c
			}
			return a.PairedProductID.Compare(b.PairedProductID)
		})
		if len(pairs) > MaxProductPairs {
			pairs = pairs[:MaxProductPairs]
		}
		for i := range pairs {
			pairs[i].Rank = int16(i + 1)
		}
		response[productID] = pairs
	}
	return response
}
