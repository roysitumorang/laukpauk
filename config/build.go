package config

import (
	"time"
)

var (
	Version = "1.0.0"
	AppName,
	Commit,
	Build string
	Now = time.Now()
)
