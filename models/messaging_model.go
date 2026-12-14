package models

import (
	"strings"
	"uuid"

	"github.com/nyaruka/phonenumbers"
)

// The channel of the codes users send and of the messages they get, by env MESSAGING_CHANNEL (switched with a
// restart):
//   - MessagingChannelWhatsapp (the default): users send codes from the account's WhatsApp to the store's number
//     (setting whatsapp_phone_number), and messages go out through the WhatsApp Cloud API;
//   - MessagingChannelTelegram: users send codes to the store's Telegram bot (TELEGRAM_BOT_USERNAME) and share their
//     contact once, which proves the account's number (a TelegramChat); messages go to that chat.
const (
	MessagingChannelWhatsapp = "whatsapp"
	MessagingChannelTelegram = "telegram"
)

// ValidMessagingChannel tells whether channel is a MESSAGING_CHANNEL value
func ValidMessagingChannel(channel string) bool {
	return channel == MessagingChannelWhatsapp || channel == MessagingChannelTelegram
}

// TelegramChat is a Telegram chat with the store's bot and the mobile phone its user proved by sharing their own
// contact: a code sent there counts for that number, and messages to that number go there.
type TelegramChat struct {
	ID          uuid.UUID
	ChatID      int64
	MobilePhone string
	CreatedAt   NanoTime
	UpdatedAt   NanoTime
}

// The bot's replies (Indonesian, as the apps)
const (
	TelegramReplyShareContact   = "Untuk memastikan nomor HP akun Laukpauk kamu, tekan tombol \"Bagikan nomor HP\" di bawah."
	TelegramReplyShareOwnNumber = "Bagikan nomor HP kamu sendiri dengan tombol \"Bagikan nomor HP\"."
	TelegramReplyCodeAccepted   = "Kode diterima. Silakan kembali ke aplikasi Laukpauk."
	TelegramReplyCodeUnknown    = "Kode tidak dikenali atau sudah kedaluwarsa. Minta kode baru di aplikasi Laukpauk."
	TelegramReplyNumberSaved    = "Nomor HP tersimpan. Kirim kode dari aplikasi Laukpauk untuk melanjutkan."
	TelegramReplyHello          = "Halo! Kirim kode dari aplikasi Laukpauk ke sini."
	TelegramShareContactButton  = "Bagikan nomor HP"
	// TelegramAccountLockedText replaces the WhatsApp template of MessageTypeAccountLocked: Telegram has none
	TelegramAccountLockedText = "Akun Laukpauk kamu dikunci karena kata sandinya salah berkali-kali. Jika itu kamu, buka kunci akun dari aplikasi Laukpauk. Jika bukan, abaikan pesan ini dan jangan bagikan kode apa pun."
)

// NormalizeTelegramContactPhone turns the phone number of a shared Telegram contact ("6281234567890",
// "+62 812-3456-7890") into the E.164 form of users.mobile_phone; empty when it isn't a valid number
func NormalizeTelegramContactPhone(phone string) string {
	var digits strings.Builder
	for _, r := range phone {
		if r >= '0' && r <= '9' {
			_, _ = digits.WriteRune(r)
		}
	}
	if digits.Len() == 0 {
		return ""
	}
	parsed, err := phonenumbers.Parse("+"+digits.String(), "ID")
	if err != nil || !phonenumbers.IsValidNumber(parsed) {
		return ""
	}
	return phonenumbers.Format(parsed, phonenumbers.E164)
}
