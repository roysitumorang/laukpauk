package models

import (
	"errors"
)

const CurrentJsonWebToken = "current_jwt"

var ErrLoginFailed = errors.New("login failed")

// ErrLoginOtpFailed answers a sign-in whose password is right but whose otp is wrong, used or expired.
var ErrLoginOtpFailed = errors.New("login otp failed")

// MessageLoginOtpRequired answers a right password when a sign-in code is also required.
const MessageLoginOtpRequired = "otp required"
