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
	ID uuid.UUID `json:"-"`
	// the shop is closed: no orders
	VacationMode bool `json:"vacation_mode" example:"false"`
	// when it opens again
	VacationEndDate *NanoTime `json:"vacation_end_date"`
	// vouchers are on
	VoucherEnabled bool `json:"voucher_enabled" example:"true"`
	// GiftEnabled: a cart reaching a gift's minimum purchase gets the gift, which goes with the order
	GiftEnabled bool `json:"gift_enabled" example:"true"`
	// BestSellingProductsCount: how many best-selling products the seller dashboard lists (1 to 50)
	BestSellingProductsCount int16 `json:"best_selling_products_count" example:"10"`
	// referral points are on
	ReferralPointsEnabled bool `json:"referral_points_enabled" example:"true"`
	// the first order must reach this, rupiah
	ReferralPointsMinimumShoppingCost int64 `json:"referral_points_minimum_shopping_cost" example:"50000"`
	// points the inviting buyer gets
	ReferrerPointsAmount int64 `json:"referrer_points_amount" example:"20"`
	// how the points split over orders
	ReferrerPointsSlots []int64 `json:"referrer_points_slots"`
	// points a new buyer gets with a referral code, after the first completed order
	RefereePoints                  int64 `json:"referee_points" example:"20"`
	PointsAccumulationWindowInDays int16 `json:"points_accumulation_window_in_days" example:"30"`
	// a deleted account's number can't sign up again for this many days
	DeletedMobilePhoneBlockInDays int16 `json:"deleted_mobile_phone_block_in_days" example:"30"`
	// the shop
	DeliveryOriginLongitude decimal.Decimal `json:"delivery_origin_longitude" example:"98.6739"`
	// the shop
	DeliveryOriginLatitude decimal.Decimal `json:"delivery_origin_latitude" example:"3.5897"`
	// delivery cost = distance_km × this, rupiah
	DeliveryCostPerKM int64 `json:"delivery_cost_per_km" example:"2500"`
	// addresses farther away are refused
	DeliveryMaxDistanceKM int64 `json:"delivery_max_distance_km" example:"15"`
	// where users send their codes
	WhatsappPhoneNumber string `json:"whatsapp_phone_number" example:"+6281100000000"`
	// TelegramPhoneNumber: the store's Telegram number for "Hubungi Kami" in Telegram mode (E.164, or empty)
	TelegramPhoneNumber string `json:"telegram_phone_number" example:""`
	// MessagingChannel is env MESSAGING_CHANNEL (whatsapp or telegram), answered with the setting, never stored
	MessagingChannel  string `db:"-" json:"messaging_channel" example:"whatsapp"`
	BankAccountNumber string `json:"bank_account_number" example:"1234567890"`
	// the shop's bank account, shown for transfers
	BankAccountHolder string `json:"bank_account_holder" example:"Laukpauk"`
	PrivacyPolicyURL  string `json:"privacy_policy_url" example:"https://laukpauk.id/privasi"`
	// rupiah
	MinimumPayoutAmount int64 `json:"minimum_payout_amount" example:"50000"`
	// how long an order waits for payment
	PaymentTerms        Duration `json:"payment_terms" example:"1h0m0s"`
	MaximumDeliveryTime Duration `json:"maximum_delivery_time" example:"24h0m0s"`
	// unpaid orders are cancelled after payment_terms
	TransactionAutoCancellationEnabled   bool      `json:"transaction_auto_cancellation_enabled" example:"true"`
	TransactionAutoCancellationWindowMin *NanoTime `json:"transaction_auto_cancellation_window_min" example:"0"`
	TransactionAutoCancellationWindowMax *NanoTime `json:"transaction_auto_cancellation_window_max" example:"0"`
	// sign-in needs a code after the password
	OtpRequiredForLogin         bool      `json:"otp_required_for_login" example:"false"`
	SellerDefaultPhoto          string    `json:"seller_default_photo" example:"seller-default.png"`
	BuyerDefaultPhoto           string    `json:"buyer_default_photo" example:"buyer-default.png"`
	BannerDefaultPhoto          string    `json:"banner_default_photo" example:"banner-default.png"`
	ProductCategoryDefaultPhoto string    `json:"product_category_default_photo" example:"product-category-default.png"`
	ProductDefaultPhoto         string    `json:"product_default_photo" example:"product-default.png"`
	VoucherDefaultPhoto         string    `json:"voucher_default_photo" example:"voucher-default.png"`
	RecipeDefaultPhoto          string    `json:"recipe_default_photo" example:"recipe-default.png"`
	CreatedBy                   uuid.UUID `json:"-"`
	CreatedAt                   NanoTime  `json:"-"`
	UpdatedBy                   uuid.UUID `json:"-"`
	UpdatedAt                   NanoTime  `json:"-"`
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
