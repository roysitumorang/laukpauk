package config

import (
	"os"

	"github.com/gofiber/storage/valkey"
)

// NewValkeyStorage connects to REDIS_URL
func NewValkeyStorage() *valkey.Storage {
	return valkey.New(valkey.Config{
		URL: os.Getenv("REDIS_URL"),
	})
}
