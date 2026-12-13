package models

const (
	// ProductViewRetentionMonths is how long a buyer's product view is kept after its last view
	ProductViewRetentionMonths = 12
	// DefaultProductHistoryLimit and MaxProductHistoryLimit bound "Terakhir dilihat" and "Beli lagi"
	DefaultProductHistoryLimit = 10
	MaxProductHistoryLimit     = 50
)
