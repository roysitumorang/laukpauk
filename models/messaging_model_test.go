package models

import "testing"

func TestNormalizeTelegramContactPhone(t *testing.T) {
	for in, want := range map[string]string{
		"6281234567890":     "+6281234567890",
		"+6281234567890":    "+6281234567890",
		"+62 812-3456-7890": "+6281234567890",
		"447911123456":      "+447911123456",
		"123":               "",
		"":                  "",
	} {
		if got := NormalizeTelegramContactPhone(in); got != want {
			t.Errorf("%q: %q, want %q", in, got, want)
		}
	}
}

func TestValidMessagingChannel(t *testing.T) {
	if !ValidMessagingChannel("whatsapp") || !ValidMessagingChannel("telegram") || ValidMessagingChannel("sms") || ValidMessagingChannel("") {
		t.Error("channels")
	}
}
