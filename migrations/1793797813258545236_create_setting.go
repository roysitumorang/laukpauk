package migrations

import (
	"context"
	"log/slog"
	"time"
	"uuid"

	"github.com/govalues/decimal"
	"github.com/jackc/pgx/v5"
	"github.com/roysitumorang/laukpauk/helper"
	"github.com/roysitumorang/laukpauk/models"
)

func init() {
	Migrations = append(Migrations, Migration{
		Version:     1793797813258545236,
		Description: "create setting",
		Up: func(ctx context.Context, tx pgx.Tx) (err error) {
			ctxt := "Migration-Up"
			// setting
			if _, err = tx.Exec(
				ctx,
				`CREATE TABLE setting (
					id UUID NOT NULL PRIMARY KEY DEFAULT uuidv7()
					, vacation_mode BOOLEAN NOT NULL
					, vacation_end_date bigint
					, voucher_enabled BOOLEAN NOT NULL
					, gift_enabled BOOLEAN NOT NULL DEFAULT false
					-- how many best-selling products the seller dashboard lists (legacy numberOfBestSellingProducts)
					, best_selling_products_count smallint NOT NULL DEFAULT 10
					, referral_points_enabled BOOLEAN NOT NULL
					, referral_points_minimum_shopping_cost bigint NOT NULL
					, referrer_points_amount bigint NOT NULL
					, referrer_points_slots bigint[] NOT NULL
					, referee_points bigint NOT NULL
					, points_accumulation_window_in_days smallint NOT NULL
					-- how long a deleted buyer's mobile phone can't sign up again (or be a changed number)
					, deleted_mobile_phone_block_in_days smallint NOT NULL DEFAULT 365
					, delivery_origin_longitude text NOT NULL
					, delivery_origin_latitude text NOT NULL
					, delivery_cost_per_km bigint NOT NULL
					, delivery_max_distance_km bigint NOT NULL
					, whatsapp_phone_number text NOT NULL COLLATE "case_insensitive" CONSTRAINT setting_unique_whatsapp_phone_number UNIQUE
					-- the store's Telegram number for "Hubungi Kami" when env MESSAGING_CHANNEL is telegram; empty without one
					, telegram_phone_number text NOT NULL DEFAULT ''
					, bank_account_number text NOT NULL
					, bank_account_holder text NOT NULL
					, privacy_policy_url text NOT NULL
					, minimum_payout_amount bigint NOT NULL
					, payment_terms bigint NOT NULL
					, maximum_delivery_time bigint NOT NULL
					, transaction_auto_cancellation_enabled boolean NOT NULL
					, transaction_auto_cancellation_window int8range NOT NULL
					, otp_required_for_login boolean NOT NULL
					, seller_default_photo text NOT NULL
					, buyer_default_photo text NOT NULL
					, banner_default_photo text NOT NULL
					, product_category_default_photo text NOT NULL
					, product_default_photo text NOT NULL
					, voucher_default_photo text NOT NULL
					, recipe_default_photo text NOT NULL
					, created_by UUID NOT NULL REFERENCES users (id) ON UPDATE CASCADE ON DELETE RESTRICT
					, created_at bigint NOT NULL
					, updated_by UUID NOT NULL REFERENCES users (id) ON UPDATE CASCADE ON DELETE RESTRICT
					, updated_at bigint NOT NULL
				);`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
				return
			}
			if _, err = tx.Exec(
				ctx,
				`CREATE UNIQUE INDEX setting_single_row_idx ON setting ((true));`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
				return
			}
			if _, err = tx.Exec(
				ctx,
				`CREATE INDEX setting_updated_by_idx ON setting (updated_by);`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
				return
			}
			var sellerID uuid.UUID
			if err = tx.QueryRow(
				ctx,
				`SELECT id
				FROM users
				WHERE username = $1`,
				"bigben",
			).Scan(&sellerID); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
				return
			}
			now := time.Now().In(time.Local)
			nowNano := now.UnixNano()
			longitude, err := decimal.Parse("98.64455685385735")
			if err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrParse")
				return
			}
			latitude, err := decimal.Parse("3.5394011973709434")
			if err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrParse")
				return
			}
			createdAt := models.NanoTime{
				Time: time.Date(
					2021,
					12,
					16,
					17,
					26,
					51,
					0,
					now.Location(),
				),
			}
			setting := models.Setting{
				VoucherEnabled:                     true,
				ReferralPointsEnabled:              true,
				ReferralPointsMinimumShoppingCost:  60_000,
				ReferrerPointsAmount:               25_000,
				ReferrerPointsSlots:                []int64{10_000, 15_000},
				PointsAccumulationWindowInDays:     30,
				DeliveryOriginLongitude:            longitude,
				DeliveryOriginLatitude:             latitude,
				DeliveryCostPerKM:                  3_000,
				DeliveryMaxDistanceKM:              15,
				WhatsappPhoneNumber:                "+6285869316689",
				PrivacyPolicyURL:                   "https://www.laukpauk.id/kebijakan-privasi",
				PaymentTerms:                       models.Duration(24 * time.Hour),
				MaximumDeliveryTime:                models.Duration(4 * time.Hour),
				MinimumPayoutAmount:                10_000,
				TransactionAutoCancellationEnabled: true,
				TransactionAutoCancellationWindowMin: new(models.NanoTime{Time: time.Date(
					now.Year(),
					now.Month(),
					now.Day(),
					10,
					0,
					0,
					0,
					now.Location(),
				)}),
				TransactionAutoCancellationWindowMax: new(models.NanoTime{Time: time.Date(
					now.Year(),
					now.Month(),
					now.Day(),
					21,
					59,
					59,
					999_999_999,
					now.Location(),
				)}),
				SellerDefaultPhoto:          "seller-default.png",
				BuyerDefaultPhoto:           "buyer-default.png",
				BannerDefaultPhoto:          "banner-default.png",
				ProductCategoryDefaultPhoto: "product-category-default.png",
				ProductDefaultPhoto:         "product-default.png",
				VoucherDefaultPhoto:         "voucher-default.png",
				RecipeDefaultPhoto:          "recipe-default.png",
				CreatedAt:                   createdAt,
				UpdatedAt:                   createdAt,
			}
			if _, err = tx.Exec(
				ctx,
				`INSERT INTO setting (
					vacation_mode
					, vacation_end_date
					, voucher_enabled
					, referral_points_enabled
					, referral_points_minimum_shopping_cost
					, referrer_points_amount
					, referrer_points_slots
					, referee_points
					, points_accumulation_window_in_days
					, delivery_origin_longitude
					, delivery_origin_latitude
					, delivery_cost_per_km
					, delivery_max_distance_km
					, whatsapp_phone_number
					, bank_account_number
					, bank_account_holder
					, privacy_policy_url
					, payment_terms
					, maximum_delivery_time
					, transaction_auto_cancellation_enabled
					, transaction_auto_cancellation_window
					, otp_required_for_login
					, seller_default_photo
					, buyer_default_photo
					, banner_default_photo
					, product_category_default_photo
					, product_default_photo
					, voucher_default_photo
					, recipe_default_photo
					, minimum_payout_amount
					, created_by
					, created_at
					, updated_by
					, updated_at
				) VALUES (
					$1, $2, $3, $4, $5, $6, $7, $8, $9, $10
					, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20
					, int8range($21, $22, '[]'), $23, $24, $25, $26, $27, $28, $29, $30
					, $31, $32, $33, $34, $35
				);`,
				setting.VacationMode,
				setting.VacationEndDate,
				setting.VoucherEnabled,
				setting.ReferralPointsEnabled,
				setting.ReferralPointsMinimumShoppingCost,
				setting.ReferrerPointsAmount,
				setting.ReferrerPointsSlots,
				setting.RefereePoints,
				setting.PointsAccumulationWindowInDays,
				setting.DeliveryOriginLongitude,
				setting.DeliveryOriginLatitude,
				setting.DeliveryCostPerKM,
				setting.DeliveryMaxDistanceKM,
				setting.WhatsappPhoneNumber,
				setting.BankAccountNumber,
				setting.BankAccountHolder,
				setting.PrivacyPolicyURL,
				setting.PaymentTerms,
				setting.MaximumDeliveryTime,
				setting.TransactionAutoCancellationEnabled,
				setting.TransactionAutoCancellationWindowMin,
				setting.TransactionAutoCancellationWindowMax,
				setting.OtpRequiredForLogin,
				setting.SellerDefaultPhoto,
				setting.BuyerDefaultPhoto,
				setting.BannerDefaultPhoto,
				setting.ProductCategoryDefaultPhoto,
				setting.ProductDefaultPhoto,
				setting.VoucherDefaultPhoto,
				setting.RecipeDefaultPhoto,
				setting.MinimumPayoutAmount,
				sellerID,
				nowNano,
				sellerID,
				nowNano,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
			}
			return
		},
		Down: func(ctx context.Context, tx pgx.Tx) (err error) {
			ctxt := "Migration-Down"
			if _, err = tx.Exec(
				ctx,
				"DROP TABLE setting",
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
			}
			return
		},
	})
}
