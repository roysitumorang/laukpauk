package models

import (
	"errors"
	"fmt"
	"net/mail"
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
var ErrUniqueUserEmailViolation = errors.New("email: already exists")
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
	RowNo                         int64      `json:"-"`
	ID                            uuid.UUID  `json:"id"`
	Role                          string     `json:"role"`
	Status                        string     `json:"status"`
	Name                          string     `json:"name"`
	MobilePhoneConfirmationSentAt *NanoTime  `json:"-"`
	MobilePhoneConfirmationToken  *string    `json:"-"`
	MobilePhoneConfirmedAt        *NanoTime  `json:"mobile_phone_confirmed_at"`
	MobilePhone                   string     `json:"mobile_phone"`
	Username                      *string    `json:"username"`
	EmailConfirmationSentAt       *NanoTime  `json:"-"`
	EmailConfirmationToken        *string    `json:"-"`
	EmailConfirmedAt              *NanoTime  `json:"email_confirmed_at"`
	Email                         *string    `json:"email"`
	EncryptedPassword             *string    `json:"-"`
	PasswordResetSentAt           *NanoTime  `json:"-"`
	PasswordResetToken            *string    `json:"-"`
	PasswordChangedAt             *NanoTime  `json:"password_changed_at"`
	SignInCount                   int        `json:"sign_in_count"`
	CurrentSignInAt               *NanoTime  `json:"current_sign_in_at"`
	LastSignInAt                  *NanoTime  `json:"last_sign_in_at"`
	CurrentSignInIP               *string    `json:"current_sign_in_ip"`
	LastSignInIP                  *string    `json:"last_sign_in_ip"`
	FailedAttempts                int        `json:"failed_attempts"`
	UnlockToken                   *string    `json:"-"`
	LockedAt                      *NanoTime  `json:"locked_at"`
	OtpSecret                     *string    `json:"-"`
	OtpExpiredAt                  *NanoTime  `json:"-"`
	Photo                         string     `json:"photo"`
	UserLevel                     string     `json:"user_level"`
	ReferralCode                  *string    `json:"referral_code"`
	ReferrerID                    *uuid.UUID `json:"referrer_id"`
	ReferralPoints                *int64     `json:"referral_points"`
	RewardPoints                  *int64     `json:"reward_points"`
	Wallet                        *int64     `json:"wallet"`
	CreatedBy                     *uuid.UUID `json:"-"`
	CreatedAt                     NanoTime   `json:"created_at"`
	UpdatedBy                     *uuid.UUID `json:"-"`
	UpdatedAt                     NanoTime   `json:"-"`
	DeactivatedBy                 *uuid.UUID `json:"-"`
	DeactivatedAt                 *NanoTime  `json:"-"`
	DeactivationReason            *string    `json:"-"`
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
	q.MobilePhone = phonenumbers.Format(mobilePhone, phonenumbers.E164)
	if q.Email != nil {
		if _, err = mail.ParseAddress(*q.Email); err != nil {
			return fmt.Errorf("email: %w", err)
		}
		*q.Email = strings.ToLower(*q.Email)
	}
	if q.Role == RoleBuyer {
		q.UserLevel = UserLevelBuyer
	} else if q.UserLevel = strings.TrimSpace(q.UserLevel); q.UserLevel == "" {
		return errors.New("user_level: is required")
	} else if q.UserLevel != UserLevelSellerOwner &&
		q.UserLevel != UserLevelSellerStaff {
		return errors.New("user_level: not found")
	}
	if q.ReferralCode != nil {
		if *q.ReferralCode = strings.TrimSpace(*q.ReferralCode); *q.ReferralCode == "" {
			q.ReferralCode = nil
		} else {
			*q.ReferralCode = strings.ToUpper(*q.ReferralCode)
		}
	}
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
	Email,
	MobilePhone,
	PasswordResetToken,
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

func (q *UserFilter) WithEmail(email string) *UserFilter {
	q.Email = email
	return q
}

func (q *UserFilter) WithMobilePhone(mobilePhone string) *UserFilter {
	q.MobilePhone = mobilePhone
	return q
}

func (q *UserFilter) WithPasswordResetToken(passwordResetToken string) *UserFilter {
	q.PasswordResetToken = passwordResetToken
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
	Name           string `json:"name"`
	Username       string `json:"username"`
	MobilePhone    string `json:"mobile_phone"`
	Base64Password string `json:"password"`
	Password       string `json:"-"`
	ReferralCode   string `json:"referral_code"`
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
	Login          string `json:"login"`
	Base64Password string `json:"password"`
	Password       string `json:"-"`
	// Base64Otp is the code sent over WhatsApp when setting otp_required_for_login is on; empty asks for one
	Base64Otp string `json:"otp"`
	Otp       string `json:"-"`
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
	if q.Base64Otp = strings.TrimSpace(q.Base64Otp); q.Base64Otp != "" {
		if q.Otp, err = helper.Base64Decode(q.Base64Otp); err != nil {
			return fmt.Errorf("otp: %s", err.Error())
		}
	}
	return nil
}

type UnlockRequest struct {
	Login       string `json:"login"`
	Base64Token string `json:"token"`
	Token       string `json:"-"`
}

func (q *UnlockRequest) Validate() error {
	if q.Login = strings.TrimSpace(q.Login); q.Login == "" {
		return errors.New("login: is required")
	}
	if q.Base64Token = strings.TrimSpace(q.Base64Token); q.Base64Token == "" {
		return errors.New("token: is required")
	}
	token, err := helper.Base64Decode(q.Base64Token)
	if err != nil {
		return fmt.Errorf("token: %s", err.Error())
	}
	q.Token = token
	return nil
}

// PasswordResetRequest asks for a password reset code for login.
type PasswordResetRequest struct {
	Login string `json:"login"`
}

func (q *PasswordResetRequest) Validate() error {
	if q.Login = strings.TrimSpace(q.Login); q.Login == "" {
		return errors.New("login: is required")
	}
	return nil
}

// PasswordReset sets a new password with the reset code; token and password are base64 like sign-in's.
type PasswordReset struct {
	Login          string `json:"login"`
	Base64Token    string `json:"token"`
	Token          string `json:"-"`
	Base64Password string `json:"password"`
	Password       string `json:"-"`
}

func (q *PasswordReset) Validate() (err error) {
	if q.Login = strings.TrimSpace(q.Login); q.Login == "" {
		return errors.New("login: is required")
	}
	if q.Base64Token = strings.TrimSpace(q.Base64Token); q.Base64Token == "" {
		return errors.New("token: is required")
	}
	if q.Token, err = helper.Base64Decode(q.Base64Token); err != nil {
		return fmt.Errorf("token: %s", err.Error())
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
	IDToken   string   `json:"id_token"`
	ExpiredAt NanoTime `json:"expired_at"`
	User      *User    `json:"user"`
}

// UserAccount is the request body a seller sends to create or update an
// account: a staff seller (owner only) or a buyer. Address and referrer only
// apply to buyers.
type UserAccount struct {
	Name           string     `json:"name"`
	Username       string     `json:"username"`
	MobilePhone    string     `json:"mobile_phone"`
	Email          *string    `json:"email"`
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
	q.MobilePhone = phonenumbers.Format(mobilePhone, phonenumbers.E164)
	if q.Email != nil {
		if *q.Email = strings.ToLower(strings.TrimSpace(*q.Email)); *q.Email == "" {
			q.Email = nil
		} else if _, err = mail.ParseAddress(*q.Email); err != nil {
			return fmt.Errorf("email: %w", err)
		}
	}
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

type MobilePhoneConfirmation struct {
	Base64Token string `json:"token"`
	Token       string `json:"-"`
}

func (q *MobilePhoneConfirmation) Validate() error {
	if q.Base64Token = strings.TrimSpace(q.Base64Token); q.Base64Token == "" {
		return errors.New("token: is required")
	}
	token, err := helper.Base64Decode(q.Base64Token)
	if err != nil {
		return fmt.Errorf("token: %s", err.Error())
	}
	q.Token = token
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
	Name           string  `json:"name"`
	Username       string  `json:"username"`
	MobilePhone    string  `json:"mobile_phone"`
	Email          *string `json:"email"`
	UserLevel      string  `json:"user_level"`
	Photo          string  `json:"photo"`
	Base64Password string  `json:"password"`
	Password       string  `json:"-"`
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
	q.MobilePhone = phonenumbers.Format(mobilePhone, phonenumbers.E164)
	if q.Email != nil {
		if *q.Email = strings.ToLower(strings.TrimSpace(*q.Email)); *q.Email == "" {
			q.Email = nil
		} else if _, err = mail.ParseAddress(*q.Email); err != nil {
			return fmt.Errorf("email: %w", err)
		}
	}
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
	Base64CurrentPassword string `json:"current_password"`
	CurrentPassword       string `json:"-"`
	Base64NewPassword     string `json:"new_password"`
	NewPassword           string `json:"-"`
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

// Deactivation is a request to deactivate an account.
type Deactivation struct {
	Reason string `json:"reason"`
}

func (q *Deactivation) Validate() error {
	if q.Reason = strings.TrimSpace(q.Reason); q.Reason == "" {
		return errors.New("reason: is required")
	}
	return nil
}
