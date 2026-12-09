package models

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"
	"uuid"

	"github.com/govalues/decimal"
	"github.com/nyaruka/phonenumbers"
)

var ErrSettingNotFound = errors.New("setting not found")

type Setting struct {
	ID                                   uuid.UUID       `json:"-"`
	VacationMode                         bool            `json:"vacation_mode"`
	VacationEndDate                      *NanoTime       `json:"vacation_end_date"`
	VoucherEnabled                       bool            `json:"voucher_enabled"`
	ReferralPointsEnabled                bool            `json:"referral_points_enabled"`
	ReferralPointsMinimumShoppingCost    int64           `json:"referral_points_minimum_shopping_cost"`
	ReferrerPointsAmount                 int64           `json:"referrer_points_amount"`
	ReferrerPointsSlots                  []int64         `json:"referrer_points_slots"`
	RefereePoints                        int64           `json:"referee_points"`
	RewardPointsAccumulationWindowInDays int16           `json:"reward_points_accumulation_window_in_days"`
	DeliveryOriginLongitude              decimal.Decimal `json:"delivery_origin_longitude"`
	DeliveryOriginLatitude               decimal.Decimal `json:"delivery_origin_latitude"`
	DeliveryCostPerKM                    int64           `json:"delivery_cost_per_km"`
	DeliveryMaxDistanceKM                int64           `json:"delivery_max_distance_km"`
	WhatsappPhoneNumber                  string          `json:"whatsapp_phone_number"`
	BankAccountNumber                    string          `json:"bank_account_number"`
	BankAccountHolder                    string          `json:"bank_account_holder"`
	PrivacyPolicyURL                     string          `json:"privacy_policy_url"`
	PaymentTerms                         Duration        `json:"payment_terms"`
	MaximumDeliveryTime                  Duration        `json:"maximum_delivery_time"`
	TransactionAutoWithdrawalEnabled     bool            `json:"transaction_auto_withdrawal_enabled"`
	TransactionAutoWithdrawalWindowMin   *NanoTime       `json:"transaction_auto_withdrawal_window_min"`
	TransactionAutoWithdrawalWindowMax   *NanoTime       `json:"transaction_auto_withdrawal_window_max"`
	OtpRequiredForLogin                  bool            `json:"otp_required_for_login"`
	SellerDefaultPhoto                   string          `json:"seller_default_photo"`
	BuyerDefaultPhoto                    string          `json:"buyer_default_photo"`
	BannerDefaultPhoto                   string          `json:"banner_default_photo"`
	ProductCategoryDefaultPhoto          string          `json:"product_category_default_photo"`
	ProductDefaultPhoto                  string          `json:"product_default_photo"`
	VoucherDefaultPhoto                  string          `json:"voucher_default_photo"`
	RecipeDefaultPhoto                   string          `json:"recipe_default_photo"`
	CreatedBy                            uuid.UUID       `json:"-"`
	CreatedAt                            NanoTime        `json:"-"`
	UpdatedBy                            uuid.UUID       `json:"-"`
	UpdatedAt                            NanoTime        `json:"-"`
}

func (q *Setting) Validate() error {
	if q.WhatsappPhoneNumber = strings.TrimSpace(q.WhatsappPhoneNumber); q.WhatsappPhoneNumber == "" {
		return errors.New("whatsapp_phone_number: is required")
	}
	whatsappPhoneNumber, err := phonenumbers.Parse(q.WhatsappPhoneNumber, "ID")
	if err != nil {
		return fmt.Errorf("whatsapp_phone_number: %w", err)
	}
	if !phonenumbers.IsValidNumber(whatsappPhoneNumber) {
		return errors.New("whatsapp_phone_number: is invalid")
	}
	q.WhatsappPhoneNumber = phonenumbers.Format(whatsappPhoneNumber, phonenumbers.E164)
	if q.BankAccountNumber = strings.TrimSpace(q.BankAccountNumber); q.BankAccountNumber == "" {
		return errors.New("bank_account_number: is required")
	}
	if q.BankAccountHolder = strings.TrimSpace(q.BankAccountHolder); q.BankAccountHolder == "" {
		return errors.New("bank_account_holder: is required")
	}
	if q.PrivacyPolicyURL = strings.TrimSpace(q.PrivacyPolicyURL); q.PrivacyPolicyURL == "" {
		return errors.New("privacy_policy_url: is required")
	}
	if privacyPolicyURL, err := url.ParseRequestURI(q.PrivacyPolicyURL); err != nil ||
		(privacyPolicyURL.Scheme != "http" && privacyPolicyURL.Scheme != "https") ||
		privacyPolicyURL.Host == "" {
		return errors.New("privacy_policy_url: is invalid")
	}
	now := time.Now().In(time.Local)
	if q.VacationMode {
		if q.VacationEndDate == nil {
			return errors.New("vacation_end_date: is required")
		}
		if !q.VacationEndDate.After(now) {
			return errors.New("vacation_end_date: should equal or exceed current date")
		}
	} else {
		q.VacationEndDate = nil
	}
	if q.ReferralPointsEnabled {
		if q.ReferrerPointsAmount > 0 && len(q.ReferrerPointsSlots) == 0 {
			return errors.New("referrer_points_slots: is required")
		}
		var referrerPointsSlots int64
		for i, referrerPointsSlot := range q.ReferrerPointsSlots {
			if referrerPointsSlot < 1 {
				return fmt.Errorf("referrer_points_slots[%d]: should exceed 0", i)
			}
			referrerPointsSlots += referrerPointsSlot
		}
		if q.ReferrerPointsAmount != referrerPointsSlots {
			return errors.New("referrer_points_slots: should match referrer_points_amount")
		}
		if q.RefereePoints < 0 {
			return errors.New("referee_points: should not be negative")
		}
	}
	if q.PaymentTerms < 1 {
		return errors.New("payment_terms: should exceed 0")
	}
	if q.MaximumDeliveryTime < 1 {
		return errors.New("maximum_delivery_time: should exceed 0")
	}
	if q.TransactionAutoWithdrawalEnabled {
		if q.TransactionAutoWithdrawalWindowMin == nil {
			return errors.New("transaction_auto_withdrawal_window_min: is required")
		}
		transactionAutoWithdrawalWindowMin := q.TransactionAutoWithdrawalWindowMin.Time
		q.TransactionAutoWithdrawalWindowMin = &NanoTime{Time: time.Date(
			transactionAutoWithdrawalWindowMin.Year(),
			transactionAutoWithdrawalWindowMin.Month(),
			transactionAutoWithdrawalWindowMin.Day(),
			transactionAutoWithdrawalWindowMin.Hour(),
			transactionAutoWithdrawalWindowMin.Minute(),
			0,
			0,
			transactionAutoWithdrawalWindowMin.Location(),
		)}
		if q.TransactionAutoWithdrawalWindowMax == nil {
			return errors.New("transaction_auto_withdrawal_window_max: is required")
		}
		transactionAutoWithdrawalWindowMax := q.TransactionAutoWithdrawalWindowMax.Time
		q.TransactionAutoWithdrawalWindowMax = &NanoTime{Time: time.Date(
			transactionAutoWithdrawalWindowMax.Year(),
			transactionAutoWithdrawalWindowMax.Month(),
			transactionAutoWithdrawalWindowMax.Day(),
			transactionAutoWithdrawalWindowMax.Hour(),
			transactionAutoWithdrawalWindowMax.Minute(),
			59,
			999_999_999,
			transactionAutoWithdrawalWindowMax.Location(),
		)}
		if !q.TransactionAutoWithdrawalWindowMax.After(q.TransactionAutoWithdrawalWindowMin.Time) {
			return errors.New("transaction_auto_withdrawal_window_max: should exceed transaction_auto_withdrawal_window_min")
		}
	} else {
		q.TransactionAutoWithdrawalWindowMin = nil
		q.TransactionAutoWithdrawalWindowMax = nil
	}
	return nil
}

func (q *Setting) Populate() *Setting {
	return q
}
