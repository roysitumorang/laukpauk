package config

import (
	"os"
	"time"

	"github.com/roysitumorang/laukpauk/externals"
)

func NewFcmClient(timeout time.Duration) *externals.FcmClient {
	return externals.NewFcmClient(os.Getenv("FIREBASE_PROJECT_ID"), os.Getenv("GOOGLE_APPLICATION_CREDENTIALS"), timeout)
}
