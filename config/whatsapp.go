package config

import (
	"os"
	"time"

	"github.com/roysitumorang/laukpauk/externals"
)

func NewWhatsappClient(timeout time.Duration) *externals.WhatsappClient {
	return externals.NewWhatsappClient(
		os.Getenv("WHATSAPP_BASE_URL"),
		os.Getenv("WHATSAPP_API_VERSION"),
		os.Getenv("WHATSAPP_PHONE_NUMBER_ID"),
		os.Getenv("WHATSAPP_ACCESS_TOKEN"),
		os.Getenv("WHATSAPP_APP_SECRET"),
		os.Getenv("WHATSAPP_WEBHOOK_VERIFY_TOKEN"),
		timeout,
	)
}
