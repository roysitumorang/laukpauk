package models

import (
	"errors"
)

const CurrentJsonWebToken = "current_jwt"

var ErrLoginFailed = errors.New("login failed")

// ErrLoginOtpFailed answers a sign-in poll whose challenge isn't the account's current one.
var ErrLoginOtpFailed = errors.New("login otp failed")

// ErrOtpExpired answers a poll once its code expired without coming from the account's WhatsApp.
var ErrOtpExpired = errors.New("code expired")

// MessageOtpStarted answers a code the user is to send from the account's WhatsApp.
const MessageOtpStarted = "send the code from the account's whatsapp"

// MessageOtpWaiting answers a poll while the code hasn't come from the account's WhatsApp.
const MessageOtpWaiting = "waiting for the code from whatsapp"

// MessageLoginOtpRequired answers a right password when a sign-in code is also required.
const MessageLoginOtpRequired = "otp required"
