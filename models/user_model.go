package models

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
	"unicode/utf8"
	"uuid"

	"github.com/nyaruka/phonenumbers"
	"github.com/roysitumorang/laukpauk/helper"
)

var ErrUserNotFound = errors.New("user not found")
var ErrUniqueUserUsernameViolation = errors.New("username: already exists")
var ErrUniqueUserMobilePhoneViolation = errors.New("mobile_phone: already exists")
var ErrUserSelfDeletingProhibited = errors.New("self deleting prohibited")
var ErrUserLocked = errors.New("your account has been locked due to too many failed attempts")
var ErrUserSignInLastAttempt = errors.New("you have one more attempt before your account is locked")
var ErrUnlockFailed = errors.New("unlock failed")
var ErrPasswordResetFailed = errors.New("password reset failed")

const CurrentUser = "current_user"
const UserID = "user_id"

const RoleSeller = "seller"
const RoleBuyer = "buyer"

var Roles = []string{RoleSeller, RoleBuyer}
var MapRoles = map[string]struct{}{RoleSeller: {}, RoleBuyer: {}}

const UserStatusActive = "active"
const UserStatusDeactivated = "deactivated"

// UserStatusDeleted is a buyer account its owner deleted: anonymized (no name, number, username, password or photo of
// theirs), kept because its orders, wallet and points history and payouts are records.
const UserStatusDeleted = "deleted"

var (
	// account deletion is refused while the buyer has an order not yet completed or cancelled,
	ErrAccountDeletionOpenTransactions = errors.New("transactions: an order is still open")
	// a payout waiting for the seller,
	ErrAccountDeletionPendingPayout = errors.New("payouts: a payout is still pending")
	// or money in the wallet (to be paid out first)
	ErrAccountDeletionWalletNotEmpty = errors.New("wallet: not empty, request a payout first")
	// a banned buyer can't sign in to request a payout: the seller settles the wallet
	ErrAccountDeletionWalletNotEmptyDeactivated = errors.New("wallet: not empty, contact the seller")
	// a deleted account's number can't sign up again, or become an account's number, for a while
	ErrMobilePhoneBlockedAfterDeletion = errors.New("mobile_phone: blocked after account deletion")
)

const UserLevelSellerOwner = "owner"
const UserLevelSellerStaff = "staff"
const UserLevelBuyer = "buyer"

var UserLevels = []string{
	UserLevelSellerOwner,
	UserLevelSellerStaff,
	UserLevelBuyer,
}
var MapUserLevels = map[string]struct{}{
	UserLevelSellerOwner: {},
	UserLevelSellerStaff: {},
	UserLevelBuyer:       {},
}

type User struct {
	RowNo int64 `json:"-"`
	// id (uuid v7: sorts by creation time)
	ID uuid.UUID `json:"id" example:"01a28efa-0d98-7e84-b68f-9db74be11c82"`
	// buyer or seller
	Role string `json:"role" example:"buyer"`
	// active, deactivated or deleted
	Status string `json:"status" example:"active"`
	Name   string `json:"name" example:"Rina Wulandari"`
	// the new number of a waiting mobile phone change (otp_purpose mobile_phone_change), not confirmed yet: the code
	// must come from it, and it becomes mobile_phone once it did
	UnconfirmedMobilePhone *string `json:"-"`
	// null until confirmed with a code
	MobilePhoneConfirmedAt *NanoTime `json:"mobile_phone_confirmed_at" example:"2026-12-19T03:15:00Z"`
	// E.164
	MobilePhone string `json:"mobile_phone" example:"+6281234567890"`
	// unique, lowercased
	Username          string    `json:"username" example:"rina"`
	EncryptedPassword *string   `json:"-"`
	PasswordChangedAt *NanoTime `json:"password_changed_at"`
	SignInCount       int       `json:"sign_in_count" example:"12"`
	CurrentSignInAt   *NanoTime `json:"current_sign_in_at" example:"2026-12-19T03:15:00Z"`
	LastSignInAt      *NanoTime `json:"last_sign_in_at" example:"2026-12-19T03:15:00Z"`
	CurrentSignInIP   *string   `json:"current_sign_in_ip" example:"203.0.113.7"`
	LastSignInIP      *string   `json:"last_sign_in_ip" example:"203.0.113.7"`
	// wrong passwords since the last sign-in
	FailedAttempts int `json:"failed_attempts" example:"0"`
	// set while locked after failed sign-ins
	LockedAt     *NanoTime `json:"locked_at"`
	OtpSecret    *string   `json:"-"`
	OtpExpiredAt *NanoTime `json:"-"`
	// a code the user sends from the account's WhatsApp: what it is for, the HMAC of the challenge the app polls
	// with, and when the webhook received it
	OtpPurpose     *OtpPurpose `json:"-"`
	OtpChallenge   *string     `json:"-"`
	OtpConfirmedAt *NanoTime   `json:"-"`
	// photo file name; photo_url is its full URL
	Photo string `json:"photo" example:"buyer-default.png"`
	// owner or staff (sellers); buyer
	UserLevel string `json:"user_level" example:"buyer"`
	// to share (buyers)
	ReferralCode string `json:"referral_code" example:"R0000001"`
	// the buyer who invited them
	ReferrerID *uuid.UUID `json:"referrer_id"`
	// point balance (buyers)
	Points *int64 `json:"points" example:"120"`
	// wallet balance, rupiah (buyers)
	Wallet *int64 `json:"wallet" example:"15000"`
	// notifications queued to the user and not read yet, kept in step with them (the badge)
	UnreadNotifications int64      `json:"unread_notifications" example:"3"`
	CreatedBy           *uuid.UUID `json:"-"`
	// when it was created
	CreatedAt          NanoTime   `json:"created_at" example:"2026-12-19T03:15:00Z"`
	UpdatedBy          *uuid.UUID `json:"-"`
	UpdatedAt          NanoTime   `json:"-"`
	DeactivatedBy      *uuid.UUID `json:"-"`
	DeactivatedAt      *NanoTime  `json:"-"`
	DeactivationReason *string    `json:"-"`
}

func (q *User) Validate() error {
	if q.Role = strings.TrimSpace(q.Role); q.Role == "" {
		return errors.New("role: is required")
	}
	_, ok := MapRoles[q.Role]
	if !ok {
		return errors.New("role: not found")
	}
	if q.Name = strings.TrimSpace(q.Name); q.Name == "" {
		return errors.New("name: is required")
	}
	if q.MobilePhone = strings.TrimSpace(q.MobilePhone); q.MobilePhone == "" {
		return errors.New("mobile_phone: is required")
	}
	mobilePhone, err := phonenumbers.Parse(q.MobilePhone, "ID")
	if err != nil {
		return fmt.Errorf("mobile_phone: %w", err)
	}
	if !phonenumbers.IsValidNumber(mobilePhone) {
		return errors.New("mobile_phone: is invalid")
	}
	q.MobilePhone = phonenumbers.Format(mobilePhone, phonenumbers.E164)
	if q.Role == RoleBuyer {
		q.UserLevel = UserLevelBuyer
	} else if q.UserLevel = strings.TrimSpace(q.UserLevel); q.UserLevel == "" {
		return errors.New("user_level: is required")
	} else if q.UserLevel != UserLevelSellerOwner &&
		q.UserLevel != UserLevelSellerStaff {
		return errors.New("user_level: not found")
	}
	q.ReferralCode = strings.ToUpper(strings.TrimSpace(q.ReferralCode))
	if q.ReferrerID != nil && q.ReferrerID.Compare(uuid.Nil()) == 0 {
		q.ReferrerID = nil
	}
	return nil
}

func (q *User) New() bool {
	return q.ID.Compare(uuid.Nil()) == 0
}

func (q *User) SetPhoto(photo string) *User {
	q.Photo = photo
	return q
}

func (q *User) PhotoPath(baseURLs ...string) string {
	return helper.PhotoPath(q.Photo, baseURLs...)
}

func (q *User) SellerOwner() bool {
	return q.UserLevel == UserLevelSellerOwner
}

type UserFilter struct {
	UserIDs,
	ExcludedUserIDs []uuid.UUID
	Roles,
	Statuses,
	ReferralCodes []string
	Login,
	Keyword,
	Username,
	MobilePhone,
	// OtpChallenge: the HMAC of a waiting code's challenge (helper.ComputeHMAC), as stored
	OtpChallenge,
	PaginationURL string
	Locked      bool
	Sortings    []Sorting
	MapSortings Map
	Limit,
	Page int64
	UrlValues url.Values
}

func NewUserFilter() *UserFilter {
	return &UserFilter{
		MapSortings: NewMap(),
		UrlValues:   url.Values{},
	}
}

func (q *UserFilter) WithUserIDs(userIDs ...uuid.UUID) *UserFilter {
	q.UserIDs = userIDs
	return q
}

func (q *UserFilter) WithExcludedUserIDs(excludedUserIDs ...uuid.UUID) *UserFilter {
	q.ExcludedUserIDs = excludedUserIDs
	return q
}

func (q *UserFilter) WithRoles(roles ...string) *UserFilter {
	q.Roles = roles
	return q
}

func (q *UserFilter) WithStatuses(statuses ...string) *UserFilter {
	q.Statuses = statuses
	return q
}

func (q *UserFilter) WithReferralCodes(referralCodes ...string) *UserFilter {
	q.ReferralCodes = referralCodes
	return q
}

func (q *UserFilter) WithLocked() *UserFilter {
	q.Locked = true
	return q
}

func (q *UserFilter) WithLogin(login string) *UserFilter {
	q.Login = login
	return q
}

func (q *UserFilter) WithKeyword(keyword string) *UserFilter {
	q.Keyword = keyword
	return q
}

func (q *UserFilter) WithUsername(username string) *UserFilter {
	q.Username = username
	return q
}

func (q *UserFilter) WithMobilePhone(mobilePhone string) *UserFilter {
	q.MobilePhone = mobilePhone
	return q
}

// WithOtpChallenge finds the account whose code has this challenge HMAC (helper.ComputeHMAC of the challenge)
func (q *UserFilter) WithOtpChallenge(otpChallenge string) *UserFilter {
	q.OtpChallenge = otpChallenge
	return q
}

func (q *UserFilter) WithPaginationURL(paginationURL string) *UserFilter {
	q.PaginationURL = paginationURL
	return q
}

func (q *UserFilter) WithSortings(sortings ...Sorting) *UserFilter {
	q.Sortings = sortings
	q.MapSortings.Clear()
	for _, sorting := range sortings {
		q.MapSortings.Push(strings.ToLower(helper.Sprintf("%s:%s", sorting.Field, sorting.Direction)), struct{}{})
	}
	return q
}

func (q *UserFilter) WithLimit(limit int64) *UserFilter {
	q.Limit = limit
	return q
}

func (q *UserFilter) WithPage(page int64) *UserFilter {
	q.Page = page
	return q
}

func (q *UserFilter) WithUrlValues(urlValues url.Values) *UserFilter {
	q.UrlValues = urlValues
	return q
}

type SignUp struct {
	// full name
	Name string `json:"name" example:"Rina Wulandari"`
	// unique, lowercased
	Username string `json:"username" example:"rina"`
	// any Indonesian format; stored as E.164
	MobilePhone string `json:"mobile_phone" example:"081234567890"`
	// base64 of the password
	Base64Password string `json:"password" example:"cmFoYXNpYTEyMw=="`
	Password       string `json:"-"`
	// optional: the code of the buyer who invited them
	ReferralCode string `json:"referral_code" example:"R0000001"`
}

func (q *SignUp) Validate() error {
	if q.Name = strings.TrimSpace(q.Name); q.Name == "" {
		return errors.New("name: is required")
	}
	if q.Username = strings.TrimSpace(strings.ToLower(q.Username)); q.Username == "" {
		return errors.New("username: is required")
	}
	if q.MobilePhone = strings.TrimSpace(q.MobilePhone); q.MobilePhone == "" {
		return errors.New("mobile_phone: is required")
	}
	mobilePhone, err := phonenumbers.Parse(q.MobilePhone, "ID")
	if err != nil {
		return fmt.Errorf("mobile_phone: %w", err)
	}
	if !phonenumbers.IsValidNumber(mobilePhone) {
		return errors.New("mobile_phone: is invalid")
	}
	q.MobilePhone = phonenumbers.Format(mobilePhone, phonenumbers.E164)
	if q.Base64Password = strings.TrimSpace(q.Base64Password); q.Base64Password == "" {
		return errors.New("password: is required")
	}
	password, err := helper.Base64Decode(q.Base64Password)
	if err != nil {
		return fmt.Errorf("password: %s", err.Error())
	}
	q.Password = password
	q.ReferralCode = strings.TrimSpace(q.ReferralCode)
	return nil
}

type SignInRequest struct {
	// username or mobile phone
	Login string `json:"login" example:"rina"`
	// base64 of the password
	Base64Password string `json:"password" example:"cmFoYXNpYTEyMw=="`
	Password       string `json:"-"`
}

func (q *SignInRequest) Validate() error {
	if q.Login = strings.TrimSpace(q.Login); q.Login == "" {
		return errors.New("login: is required")
	}
	if q.Base64Password = strings.TrimSpace(q.Base64Password); q.Base64Password == "" {
		return errors.New("password: is required")
	}
	password, err := helper.Base64Decode(q.Base64Password)
	if err != nil {
		return fmt.Errorf("password: %s", err.Error())
	}
	q.Password = password
	return nil
}

// OtpPurpose says what a code the user sends from the account's WhatsApp is for.
type OtpPurpose string

const (
	OtpPurposeLogin                   OtpPurpose = "login"
	OtpPurposeUnlock                  OtpPurpose = "unlock"
	OtpPurposePasswordReset           OtpPurpose = "password_reset"
	OtpPurposeMobilePhoneConfirmation OtpPurpose = "mobile_phone_confirmation"
	OtpPurposeMobilePhoneChange       OtpPurpose = "mobile_phone_change"
	// a buyer deleting their account on the web page (/hapus-akun)
	OtpPurposeAccountDeletion OtpPurpose = "account_deletion"
)

// OtpState is where a code the user sends from the account's WhatsApp stands, for a poll with its challenge.
type OtpState int

const (
	// OtpStateMismatch: no code for that purpose and challenge (none asked, replaced by a newer one, or another's)
	OtpStateMismatch OtpState = iota
	OtpStateExpired
	OtpStateWaiting
	OtpStateConfirmed
)

// WhatsappCode is what the app needs while it waits for the user to send code from the account's WhatsApp: the
// code, a wa.me link that opens WhatsApp with a message holding it, and the challenge to poll with until
// expired_at.
//
// Channel is where the code goes (MessagingChannelWhatsapp or MessagingChannelTelegram, env MESSAGING_CHANNEL) and
// Link opens it with the code: a wa.me link with a message holding it, or the bot's t.me link starting with it.
// Whatsapp is Link too, for the apps from before Channel.
type WhatsappCode struct {
	// the 6-digit code the user sends
	Code string `json:"code" example:"483920"`
	// secret to poll with until expired_at
	Challenge string `json:"challenge" example:"b1946ac92492d2347c6235b4d2611184"`
	// whatsapp or telegram
	Channel string `json:"channel" example:"whatsapp"`
	// opens the chat with the code typed in
	Link string `json:"link" example:"https://wa.me/6281100000000?text=483920"`
	// the same as link, for older apps
	Whatsapp string `json:"whatsapp" example:"https://wa.me/6281100000000?text=483920"`
	// when the code stops working
	ExpiredAt NanoTime `json:"expired_at" example:"2026-12-20T03:10:00Z"`
}

// WhatsappCodeRequest asks for a code to send from the account's WhatsApp, for login.
type WhatsappCodeRequest struct {
	// username or mobile phone
	Login string `json:"login" example:"rina"`
}

func (q *WhatsappCodeRequest) Validate() error {
	if q.Login = strings.TrimSpace(q.Login); q.Login == "" {
		return errors.New("login: is required")
	}
	return nil
}

// WhatsappCodePoll asks whether the code of challenge arrived from the WhatsApp of login.
type WhatsappCodePoll struct {
	// username or mobile phone
	Login string `json:"login" example:"rina"`
	// from the code request
	Challenge string `json:"challenge" example:"b1946ac92492d2347c6235b4d2611184"`
}

func (q *WhatsappCodePoll) Validate() error {
	if q.Login = strings.TrimSpace(q.Login); q.Login == "" {
		return errors.New("login: is required")
	}
	if q.Challenge = strings.TrimSpace(q.Challenge); q.Challenge == "" {
		return errors.New("challenge: is required")
	}
	return nil
}

// PasswordReset sets a new password once the code of challenge arrived; password is base64 like sign-in's.
type PasswordReset struct {
	// username or mobile phone
	Login string `json:"login" example:"rina"`
	// from password_reset
	Challenge string `json:"challenge" example:"b1946ac92492d2347c6235b4d2611184"`
	// base64 of the new password, at least 8 characters
	Base64Password string `json:"password" example:"YmFydTEyMzQ1Ng=="`
	Password       string `json:"-"`
}

func (q *PasswordReset) Validate() (err error) {
	if q.Login = strings.TrimSpace(q.Login); q.Login == "" {
		return errors.New("login: is required")
	}
	if q.Challenge = strings.TrimSpace(q.Challenge); q.Challenge == "" {
		return errors.New("challenge: is required")
	}
	if q.Base64Password = strings.TrimSpace(q.Base64Password); q.Base64Password == "" {
		return errors.New("password: is required")
	}
	if q.Password, err = helper.Base64Decode(q.Base64Password); err != nil {
		return fmt.Errorf("password: %s", err.Error())
	}
	if utf8.RuneCountInString(q.Password) < MinPasswordLength {
		return fmt.Errorf("password: requires at least %d characters", MinPasswordLength)
	}
	return nil
}

type SignInResponse struct {
	// the JWT: send it as Authorization: Bearer <id_token>
	IDToken string `json:"id_token" example:"eyJhbGciOiJSUzI1NiIs..."`
	// when the token stops working
	ExpiredAt NanoTime `json:"expired_at" example:"2026-12-21T03:00:00Z"`
	// the signed-in user
	User *User `json:"user"`
}

// UserAccount is the request body a seller sends to create or update an
// account: a staff seller (owner only) or a buyer. Address and referrer only
// apply to buyers.
type UserAccount struct {
	Name           string     `json:"name"`
	Username       string     `json:"username"`
	MobilePhone    string     `json:"mobile_phone"`
	Address        *string    `json:"address"`
	ReferrerID     *uuid.UUID `json:"referrer_id"`
	Base64Password string     `json:"password"`
	Password       string     `json:"-"`
	Photo          string     `json:"-"`
}

func (q *UserAccount) Validate(passwordRequired, addressRequired bool) error {
	if q.Name = strings.TrimSpace(q.Name); q.Name == "" {
		return errors.New("name: is required")
	}
	if q.Username = strings.TrimSpace(strings.ToLower(q.Username)); q.Username == "" {
		return errors.New("username: is required")
	}
	if q.MobilePhone = strings.TrimSpace(q.MobilePhone); q.MobilePhone == "" {
		return errors.New("mobile_phone: is required")
	}
	mobilePhone, err := phonenumbers.Parse(q.MobilePhone, "ID")
	if err != nil {
		return fmt.Errorf("mobile_phone: %w", err)
	}
	if !phonenumbers.IsValidNumber(mobilePhone) {
		return errors.New("mobile_phone: is invalid")
	}
	q.MobilePhone = phonenumbers.Format(mobilePhone, phonenumbers.E164)
	if q.Address != nil {
		if *q.Address = strings.TrimSpace(*q.Address); *q.Address == "" {
			q.Address = nil
		}
	}
	if q.Address == nil && addressRequired {
		return errors.New("address: is required")
	}
	if q.ReferrerID != nil && q.ReferrerID.Compare(uuid.Nil()) == 0 {
		q.ReferrerID = nil
	}
	if q.Base64Password = strings.TrimSpace(q.Base64Password); q.Base64Password == "" {
		if passwordRequired {
			return errors.New("password: is required")
		}
		return nil
	}
	if q.Password, err = helper.Base64Decode(q.Base64Password); err != nil {
		return fmt.Errorf("password: %s", err.Error())
	}
	return nil
}

// MobilePhoneChange asks to change the signed-in user's mobile phone to MobilePhone (normalized to E.164 like
// sign-up's), with the current password, base64 like sign-in's.
type MobilePhoneChange struct {
	// the new number, any Indonesian format
	MobilePhone string `json:"mobile_phone" example:"081298765432"`
	// base64 of the current password
	Base64CurrentPassword string `json:"current_password" example:"cmFoYXNpYTEyMw=="`
	CurrentPassword       string `json:"-"`
}

func (q *MobilePhoneChange) Validate() (err error) {
	if q.MobilePhone = strings.TrimSpace(q.MobilePhone); q.MobilePhone == "" {
		return errors.New("mobile_phone: is required")
	}
	mobilePhone, err := phonenumbers.Parse(q.MobilePhone, "ID")
	if err != nil {
		return fmt.Errorf("mobile_phone: %w", err)
	}
	if !phonenumbers.IsValidNumber(mobilePhone) {
		return errors.New("mobile_phone: is invalid")
	}
	q.MobilePhone = phonenumbers.Format(mobilePhone, phonenumbers.E164)
	if q.Base64CurrentPassword = strings.TrimSpace(q.Base64CurrentPassword); q.Base64CurrentPassword == "" {
		return errors.New("current_password: is required")
	}
	if q.CurrentPassword, err = helper.Base64Decode(q.Base64CurrentPassword); err != nil {
		return fmt.Errorf("current_password: %s", err.Error())
	}
	return nil
}

// MobilePhoneConfirmation asks whether the code of challenge arrived from the signed-in buyer's WhatsApp.
type MobilePhoneConfirmation struct {
	// from the code request
	Challenge string `json:"challenge" example:"b1946ac92492d2347c6235b4d2611184"`
}

func (q *MobilePhoneConfirmation) Validate() error {
	if q.Challenge = strings.TrimSpace(q.Challenge); q.Challenge == "" {
		return errors.New("challenge: is required")
	}
	return nil
}

// MapUserSortings are the fields a user list can be sorted by.
var MapUserSortings = map[string]struct{}{
	SortingFieldID:    {},
	"name":            {},
	"username":        {},
	"last_sign_in_at": {},
}

// MinPasswordLength applies to passwords set by a seller owner.
const MinPasswordLength = 8

// SellerAccount is a seller owner's request to create or edit a seller account.
type SellerAccount struct {
	// full name
	Name string `json:"name" example:"Budi Santoso"`
	// unique, lowercased
	Username string `json:"username" example:"budi"`
	// any Indonesian format
	MobilePhone string `json:"mobile_phone" example:"081311112222"`
	// owner or staff
	UserLevel string `json:"user_level" example:"staff"`
	// file name uploaded with POST /v1/seller/photos/users
	Photo string `json:"photo" example:"6f1c0b1e-9d1a-4c1e-9a43-3f1f1a0b2c3d.webp"`
	// base64 of the password (create only)
	Base64Password string `json:"password" example:"cmFoYXNpYTEyMw=="`
	Password       string `json:"-"`
}

// Validate checks the account; a password is required only when creating one.
func (q *SellerAccount) Validate(creating bool) error {
	if q.Name = strings.TrimSpace(q.Name); q.Name == "" {
		return errors.New("name: is required")
	}
	if q.Username = strings.ToLower(strings.TrimSpace(q.Username)); q.Username == "" {
		return errors.New("username: is required")
	}
	if strings.ContainsAny(q.Username, " \t@") {
		return errors.New("username: may not contain spaces or @")
	}
	if q.MobilePhone = strings.TrimSpace(q.MobilePhone); q.MobilePhone == "" {
		return errors.New("mobile_phone: is required")
	}
	mobilePhone, err := phonenumbers.Parse(q.MobilePhone, "ID")
	if err != nil {
		return fmt.Errorf("mobile_phone: %w", err)
	}
	if !phonenumbers.IsValidNumber(mobilePhone) {
		return errors.New("mobile_phone: is invalid")
	}
	q.MobilePhone = phonenumbers.Format(mobilePhone, phonenumbers.E164)
	if q.UserLevel = strings.TrimSpace(q.UserLevel); q.UserLevel != UserLevelSellerOwner && q.UserLevel != UserLevelSellerStaff {
		return errors.New("user_level: must be owner or staff")
	}
	if q.Photo = strings.TrimSpace(q.Photo); q.Photo == "" {
		return errors.New("photo: is required")
	}
	if q.Base64Password = strings.TrimSpace(q.Base64Password); q.Base64Password == "" {
		if creating {
			return errors.New("password: is required")
		}
		return nil
	}
	if q.Password, err = helper.Base64Decode(q.Base64Password); err != nil {
		return fmt.Errorf("password: %s", err.Error())
	}
	if utf8.RuneCountInString(q.Password) < MinPasswordLength {
		return fmt.Errorf("password: requires at least %d characters", MinPasswordLength)
	}
	return nil
}

// PasswordChange is a seller owner's request to set a seller's password.
type PasswordChange struct {
	// base64 of the current password (own password only)
	Base64CurrentPassword string `json:"current_password" example:"cmFoYXNpYTEyMw=="`
	CurrentPassword       string `json:"-"`
	// base64 of the new password
	Base64NewPassword string `json:"new_password" example:"YmFydTEyMzQ1Ng=="`
	NewPassword       string `json:"-"`
}

func (q *PasswordChange) Validate(includeCurrentPassword bool) (err error) {
	if includeCurrentPassword {
		if q.Base64CurrentPassword = strings.TrimSpace(q.Base64CurrentPassword); q.Base64CurrentPassword == "" {
			return errors.New("current_password: is required")
		}
		if q.CurrentPassword, err = helper.Base64Decode(q.Base64CurrentPassword); err != nil {
			return fmt.Errorf("current_password: %s", err.Error())
		}
	}
	if q.Base64NewPassword = strings.TrimSpace(q.Base64NewPassword); q.Base64NewPassword == "" {
		return errors.New("new_password: is required")
	}
	if q.NewPassword, err = helper.Base64Decode(q.Base64NewPassword); err != nil {
		return fmt.Errorf("new_password: %s", err.Error())
	}
	if utf8.RuneCountInString(q.NewPassword) < MinPasswordLength {
		return fmt.Errorf("new_password: requires at least %d characters", MinPasswordLength)
	}
	return nil
}

// AccountDeletion is a signed-in buyer's request to delete their account, confirmed with their password (base64).
type AccountDeletion struct {
	// base64 of the password
	Base64Password string `json:"password" example:"cmFoYXNpYTEyMw=="`
	Password       string `json:"-"`
}

func (q *AccountDeletion) Validate() (err error) {
	if q.Base64Password = strings.TrimSpace(q.Base64Password); q.Base64Password == "" {
		return errors.New("password: is required")
	}
	if q.Password, err = helper.Base64Decode(q.Base64Password); err != nil {
		return fmt.Errorf("password: %s", err.Error())
	}
	return nil
}

// Deactivation is a request to deactivate an account.
type Deactivation struct {
	// why the account is deactivated
	Reason string `json:"reason" example:"Penipuan pembayaran"`
}

func (q *Deactivation) Validate() error {
	if q.Reason = strings.TrimSpace(q.Reason); q.Reason == "" {
		return errors.New("reason: is required")
	}
	return nil
}

// UserProfile is what a signed-in seller or buyer edits of their own account (PUT .../users/me): the mobile phone
// and the password have endpoints of their own. An empty photo keeps the current one.
type UserProfile struct {
	// full name
	Name string `json:"name" example:"Rina Wulandari"`
	// unique, lowercased
	Username string `json:"username" example:"rina"`
	// file name uploaded with POST .../photos/users
	Photo string `json:"photo" example:"6f1c0b1e-9d1a-4c1e-9a43-3f1f1a0b2c3d.webp"`
}

func (q *UserProfile) Validate() error {
	if q.Name = strings.TrimSpace(q.Name); q.Name == "" {
		return errors.New("name: is required")
	}
	if q.Username = strings.ToLower(strings.TrimSpace(q.Username)); q.Username == "" {
		return errors.New("username: is required")
	}
	if strings.ContainsAny(q.Username, " \t@") {
		return errors.New("username: may not contain spaces or @")
	}
	q.Photo = strings.TrimSpace(q.Photo)
	return nil
}
