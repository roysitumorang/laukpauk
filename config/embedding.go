package config

import (
	"cmp"
	"os"
	"time"

	"github.com/roysitumorang/laukpauk/externals"
)

// NewEmbeddingClient: the self-hosted embedding model for similar products; nil without EMBEDDING_API_ENDPOINT
func NewEmbeddingClient() *externals.EmbeddingClient {
	endpoint := os.Getenv("EMBEDDING_API_ENDPOINT")
	if endpoint == "" {
		return nil
	}
	// a batch on a CPU takes longer than other calls: EMBEDDING_TIMEOUT_DURATION, else a minute
	timeout, _ := time.ParseDuration(os.Getenv("EMBEDDING_TIMEOUT_DURATION"))
	return externals.NewEmbeddingClient(
		endpoint,
		cmp.Or(os.Getenv("EMBEDDING_MODEL"), "embeddinggemma"),
		os.Getenv("EMBEDDING_API_KEY"),
		cmp.Or(timeout, time.Minute),
	)
}
