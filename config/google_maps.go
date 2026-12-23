package config

import (
	"os"
	"time"

	"github.com/roysitumorang/laukpauk/externals"
)

func NewGoogleMapsClient(timeout time.Duration) *externals.GoogleMapsClient {
	return externals.NewGoogleMapsClient(
		os.Getenv("GOOGLE_GEOCODING_API_ENDPOINT"),
		os.Getenv("GOOGLE_PLACES_API_ENDPOINT"),
		os.Getenv("GOOGLE_API_KEY"),
		timeout,
	)
}

func NewRoutesApiClient(timeout time.Duration) *externals.RoutesApiClient {
	return externals.NewRoutesApiClient(
		os.Getenv("ROUTES_API_ENDPOINT"),
		os.Getenv("GOOGLE_API_KEY"),
		timeout,
	)
}
