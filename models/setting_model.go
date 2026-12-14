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
	ID              uuid.UUID `json:"-"`
	VacationMode    bool      `json:"vacation_mode"`
	VacationEndDate *NanoTime `json:"vacation_end_date"`
	VoucherEnabled  bool      `json:"voucher_enabled"`
	// GiftEnabled: a cart reaching a gift's minimum purchase gets the gift, which goes with the order
	GiftEnabled bool `json:"gift_enabled"`
	// BestSellingProductsCount: how many best-selling products the seller dashboard lists (1 to 50)
	BestSellingProductsCount          int16           `json:"best_selling_products_count"`
	ReferralPointsEnabled             bool            `json:"referral_points_enabled"`
	ReferralPointsMinimumShoppingCost int64           `json:"referral_points_minimum_shopping_cost"`
	ReferrerPointsAmount              int64           `json:"referrer_points_amount"`
	ReferrerPointsSlots               []int64         `json:"referrer_points_slots"`
	RefereePoints                     int64           `json:"referee_points"`
	PointsAccumulationWindowInDays    int16           `json:"points_accumulation_window_in_days"`
	DeletedMobilePhoneBlockInDays     int16           `json:"deleted_mobile_phone_block_in_days"`
	DeliveryOriginLongitude           decimal.Decimal `json:"delivery_origin_longitude"`
	DeliveryOriginLatitude            decimal.Decimal `json:"delivery_origin_latitude"`
	DeliveryCostPerKM                 int64           `json:"delivery_cost_per_km"`
	DeliveryMaxDistanceKM             int64           `json:"delivery_max_distance_km"`
	WhatsappPhoneNumber               string          `json:"whatsapp_phone_number"`
	// TelegramPhoneNumber: the store's Telegram number for "Hubungi Kami" in Telegram mode (E.164, or empty)
	TelegramPhoneNumber string `json:"telegram_phone_number"`
	// MessagingChannel is env MESSAGING_CHANNEL (whatsapp or telegram), answered with the setting, never stored
	MessagingChannel                     string    `json:"messaging_channel"`
	BankAccountNumber                    string    `json:"bank_account_number"`
	BankAccountHolder                    string    `json:"bank_account_holder"`
	PrivacyPolicyURL                     string    `json:"privacy_policy_url"`
	MinimumPayoutAmount                  int64     `json:"minimum_payout_amount"`
	PaymentTerms                         Duration  `json:"payment_terms"`
	MaximumDeliveryTime                  Duration  `json:"maximum_delivery_time"`
	TransactionAutoCancellationEnabled   bool      `json:"transaction_auto_cancellation_enabled"`
	TransactionAutoCancellationWindowMin *NanoTime `json:"transaction_auto_cancellation_window_min"`
	TransactionAutoCancellationWindowMax *NanoTime `json:"transaction_auto_cancellation_window_max"`
	OtpRequiredForLogin                  bool      `json:"otp_required_for_login"`
	SellerDefaultPhoto                   string    `json:"seller_default_photo"`
	BuyerDefaultPhoto                    string    `json:"buyer_default_photo"`
	BannerDefaultPhoto                   string    `json:"banner_default_photo"`
	ProductCategoryDefaultPhoto          string    `json:"product_category_default_photo"`
	ProductDefaultPhoto                  string    `json:"product_default_photo"`
	VoucherDefaultPhoto                  string    `json:"voucher_default_photo"`
	RecipeDefaultPhoto                   string    `json:"recipe_default_photo"`
	CreatedBy                            uuid.UUID `json:"-"`
	CreatedAt                            NanoTime  `json:"-"`
	UpdatedBy                            uuid.UUID `json:"-"`
	UpdatedAt                            NanoTime  `json:"-"`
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
	if q.TelegramPhoneNumber = strings.TrimSpace(q.TelegramPhoneNumber); q.TelegramPhoneNumber != "" {
		telegramPhoneNumber, err := phonenumbers.Parse(q.TelegramPhoneNumber, "ID")
		if err != nil {
			return fmt.Errorf("telegram_phone_number: %w", err)
		}
		if !phonenumbers.IsValidNumber(telegramPhoneNumber) {
			return errors.New("telegram_phone_number: is invalid")
		}
		q.TelegramPhoneNumber = phonenumbers.Format(telegramPhoneNumber, phonenumbers.E164)
	}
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
	if q.BestSellingProductsCount < 1 || q.BestSellingProductsCount > MaxBestSellingProductsCount {
		return errors.New("best_selling_products_count: must be between 1 and 50")
	}
	if q.DeletedMobilePhoneBlockInDays < 0 {
		return errors.New("deleted_mobile_phone_block_in_days: requires zero or a positive integer")
	}
	if q.MinimumPayoutAmount < 1 {
		return errors.New("minimum_payout_amount: requires a positive integer")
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
	if q.TransactionAutoCancellationEnabled {
		if q.TransactionAutoCancellationWindowMin == nil {
			return errors.New("transaction_auto_cancellation_window_min: is required")
		}
		transactionAutoCancellationWindowMin := q.TransactionAutoCancellationWindowMin.Time
		q.TransactionAutoCancellationWindowMin = &NanoTime{Time: time.Date(
			transactionAutoCancellationWindowMin.Year(),
			transactionAutoCancellationWindowMin.Month(),
			transactionAutoCancellationWindowMin.Day(),
			transactionAutoCancellationWindowMin.Hour(),
			transactionAutoCancellationWindowMin.Minute(),
			0,
			0,
			transactionAutoCancellationWindowMin.Location(),
		)}
		if q.TransactionAutoCancellationWindowMax == nil {
			return errors.New("transaction_auto_cancellation_window_max: is required")
		}
		transactionAutoCancellationWindowMax := q.TransactionAutoCancellationWindowMax.Time
		q.TransactionAutoCancellationWindowMax = &NanoTime{Time: time.Date(
			transactionAutoCancellationWindowMax.Year(),
			transactionAutoCancellationWindowMax.Month(),
			transactionAutoCancellationWindowMax.Day(),
			transactionAutoCancellationWindowMax.Hour(),
			transactionAutoCancellationWindowMax.Minute(),
			59,
			999_999_999,
			transactionAutoCancellationWindowMax.Location(),
		)}
		if !q.TransactionAutoCancellationWindowMax.After(q.TransactionAutoCancellationWindowMin.Time) {
			return errors.New("transaction_auto_cancellation_window_max: should exceed transaction_auto_cancellation_window_min")
		}
	} else {
		q.TransactionAutoCancellationWindowMin = nil
		q.TransactionAutoCancellationWindowMax = nil
	}
	return nil
}

func (q *Setting) Populate() *Setting {
	return q
}
