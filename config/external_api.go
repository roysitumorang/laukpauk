package config

import (
	"os"
	"time"
)

// NewExternalApiCallTimeout reads EXTERNAL_API_CALL_TIMEOUT_DURATION, how long a call to an external API may take
func NewExternalApiCallTimeout() (time.Duration, error) {
	return time.ParseDuration(os.Getenv("EXTERNAL_API_CALL_TIMEOUT_DURATION"))
}
