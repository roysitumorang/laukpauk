package config

import (
	"cmp"
	"errors"
	"fmt"
	"os"

	"github.com/roysitumorang/laukpauk/models"
)

// NewMessagingChannel reads MESSAGING_CHANNEL: where users send their codes and get messages (whatsapp, the default;
// telegram, which needs its bot)
func NewMessagingChannel() (string, error) {
	messagingChannel := cmp.Or(os.Getenv("MESSAGING_CHANNEL"), models.MessagingChannelWhatsapp)
	if !models.ValidMessagingChannel(messagingChannel) {
		return "", errors.New("env MESSAGING_CHANNEL must be whatsapp or telegram")
	}
	if messagingChannel == models.MessagingChannelTelegram {
		for _, key := range []string{"TELEGRAM_BOT_TOKEN", "TELEGRAM_BOT_USERNAME", "TELEGRAM_WEBHOOK_SECRET_TOKEN"} {
			if os.Getenv(key) == "" {
				return "", fmt.Errorf("env %s is required with MESSAGING_CHANNEL telegram", key)
			}
		}
	}
	return messagingChannel, nil
}
