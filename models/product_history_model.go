package models

const (
	// ProductViewRetentionMonths is how long a buyer's product view is kept after its last view
	ProductViewRetentionMonths = 12
	// DefaultProductHistoryLimit and MaxProductHistoryLimit bound "Terakhir dilihat" and "Beli lagi"
	DefaultProductHistoryLimit = 10
	MaxProductHistoryLimit     = 50
)

// The boosts a signed-in buyer's history adds to a product's order in the buyer product list and search: a product
// bought before, a product viewed before, a product of a category bought or viewed from. They add up, and next to
// a search's relevance (about 0 to 4) they lift a product among similar matches without burying a better match.
const (
	PurchasedProductBoost = 0.5
	ViewedProductBoost    = 0.3
	FamiliarCategoryBoost = 0.2
	// PersonalizationHistoryLimit is how many of the last bought and of the last viewed products count
	PersonalizationHistoryLimit = 50
)

// "Untuk Anda": products a signed-in buyer hasn't bought or viewed lately, found from the last
// ForYouSeedLimit bought and viewed products (the seeds). A product scores the "Sering dibeli bersamaan" scores of
// the bought seeds pairing it (ForYouPairWeight each), plus ForYouSimilarWeight times (1 - (rank-1)/
// MaxProductSimilarities) for each seed it is similar to; the most bought lately fill what's left.
const (
	ForYouSeedLimit     = 20
	ForYouPairWeight    = 1.0
	ForYouSimilarWeight = 0.5
)
