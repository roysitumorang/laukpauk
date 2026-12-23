package config

import (
	"os"
	"time"

	"github.com/roysitumorang/laukpauk/externals"
)

func NewTelegramClient(timeout time.Duration) *externals.TelegramClient {
	return externals.NewTelegramClient(
		os.Getenv("TELEGRAM_BASE_URL"),
		os.Getenv("TELEGRAM_BOT_TOKEN"),
		os.Getenv("TELEGRAM_BOT_USERNAME"),
		os.Getenv("TELEGRAM_WEBHOOK_SECRET_TOKEN"),
		timeout,
	)
}
