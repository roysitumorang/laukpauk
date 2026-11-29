package migrations

import (
	"context"
	"database/sql"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/govalues/decimal"
	"github.com/roysitumorang/laukpauk/helper"
	"github.com/roysitumorang/laukpauk/models"
)

func init() {
	Migrations[1793797813258545236] = Migration{
		Version: 1793797813258545236,
		Up: func(ctx context.Context, tx *sql.Tx) (err error) {
			ctxt := "Migration-Up"
			// setting
			if _, err = tx.ExecContext(
				ctx,
				`CREATE TABLE setting (
					id bigint UNSIGNED NOT NULL PRIMARY KEY DEFAULT 1 CHECK (id = 1)
					, vacation_mode BOOLEAN NOT NULL
					, vacation_end_date BIGINT UNSIGNED
					, voucher_enabled BOOLEAN NOT NULL
					, referral_points_enabled BOOLEAN NOT NULL
					, referral_points_minimum_shopping_cost bigint UNSIGNED NOT NULL
					, referral_points_amount bigint UNSIGNED NOT NULL
					, referral_points_slots JSON NOT NULL
					, referral_points_expense bigint UNSIGNED NOT NULL
					, reward_points_accumulation_window_in_days smallint UNSIGNED NOT NULL
					, delivery_origin_longitude TEXT NOT NULL
					, delivery_origin_latitude TEXT NOT NULL
					, delivery_cost_per_km bigint UNSIGNED NOT NULL
					, delivery_max_distance_km bigint UNSIGNED NOT NULL
					, whatsapp_phone_number VARCHAR(255) NOT NULL
					, payment_terms bigint UNSIGNED NOT NULL
					, maximum_delivery_time bigint UNSIGNED NOT NULL
					, transaction_auto_withdrawal_enabled BOOLEAN NOT NULL
					, transaction_auto_withdrawal_window_min BIGINT UNSIGNED
					, transaction_auto_withdrawal_window_max BIGINT UNSIGNED
					, otp_required_for_login BOOLEAN NOT NULL
					, created_by UUID NOT NULL
					, created_at BIGINT UNSIGNED NOT NULL
					, updated_by UUID NOT NULL
					, updated_at BIGINT UNSIGNED NOT NULL
					, CONSTRAINT setting_unique_whatsapp_phone_number UNIQUE (whatsapp_phone_number)
					, CONSTRAINT setting_created_by_fkey FOREIGN KEY (created_by) REFERENCES users (id) ON UPDATE CASCADE ON DELETE RESTRICT
					, CONSTRAINT setting_updated_by_fkey FOREIGN KEY (updated_by) REFERENCES users (id) ON UPDATE CASCADE ON DELETE RESTRICT
				) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_as_ci;`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExecContext")
				return
			}
			if _, err = tx.ExecContext(
				ctx,
				`CREATE INDEX setting_updated_by_idx ON setting (updated_by);`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExecContext")
				return
			}
			var sellerID uuid.UUID
			if err = tx.QueryRowContext(
				ctx,
				`SELECT id
				FROM users
				WHERE email = ?`,
				"benni.surbakti@gmail.com",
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
			setting := models.Setting{
				VoucherEnabled:                       true,
				ReferralPointsEnabled:                true,
				ReferralPointsMinimumShoppingCost:    60_000,
				ReferralPointsAmount:                 25_000,
				ReferralPointsSlots:                  []int64{10_000, 15_000},
				RewardPointsAccumulationWindowInDays: 30,
				DeliveryOriginLongitude:              longitude,
				DeliveryOriginLatitude:               latitude,
				DeliveryCostPerKM:                    3_000,
				DeliveryMaxDistanceKM:                15,
				WhatsappPhoneNumber:                  "+628116099887",
				PaymentTerms:                         models.Duration(24 * time.Hour),
				MaximumDeliveryTime:                  models.Duration(4 * time.Hour),
				TransactionAutoWithdrawalEnabled:     true,
				TransactionAutoWithdrawalWindowMin: new(models.NanoTime{Time: time.Date(
					now.Year(),
					now.Month(),
					now.Day(),
					10,
					0,
					0,
					0,
					now.Location(),
				)}),
				TransactionAutoWithdrawalWindowMax: new(models.NanoTime{Time: time.Date(
					now.Year(),
					now.Month(),
					now.Day(),
					21,
					59,
					59,
					0,
					now.Location(),
				)}),
				CreatedAt: models.NanoTime{Time: time.Date(
					2021,
					12,
					16,
					17,
					26,
					51,
					0,
					now.Location(),
				)},
				UpdatedAt: models.NanoTime{Time: time.Date(
					2021,
					12,
					16,
					17,
					26,
					51,
					0,
					now.Location(),
				)},
			}
			if _, err = tx.ExecContext(
				ctx,
				`INSERT INTO setting (
					vacation_mode
					, vacation_end_date
					, voucher_enabled
					, referral_points_enabled
					, referral_points_minimum_shopping_cost
					, referral_points_amount
					, referral_points_slots
					, referral_points_expense
					, reward_points_accumulation_window_in_days
					, delivery_origin_longitude
					, delivery_origin_latitude
					, delivery_cost_per_km
					, delivery_max_distance_km
					, whatsapp_phone_number
					, payment_terms
					, maximum_delivery_time
					, transaction_auto_withdrawal_enabled
					, transaction_auto_withdrawal_window_min
					, transaction_auto_withdrawal_window_max
					, otp_required_for_login
					, created_by
					, created_at
					, updated_by
					, updated_at
				) VALUES (
					?, ?, ?, ?, ?, ?, ?, ?, ?, ?
					, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?
					, ?, ?, ?, ?
				);`,
				setting.VacationMode,
				setting.VacationEndDate,
				setting.VoucherEnabled,
				setting.ReferralPointsEnabled,
				setting.ReferralPointsMinimumShoppingCost,
				setting.ReferralPointsAmount,
				setting.ReferralPointsSlots,
				setting.ReferralPointsExpense,
				setting.RewardPointsAccumulationWindowInDays,
				setting.DeliveryOriginLongitude,
				setting.DeliveryOriginLatitude,
				setting.DeliveryCostPerKM,
				setting.DeliveryMaxDistanceKM,
				setting.WhatsappPhoneNumber,
				setting.PaymentTerms,
				setting.MaximumDeliveryTime,
				setting.TransactionAutoWithdrawalEnabled,
				setting.TransactionAutoWithdrawalWindowMin,
				setting.TransactionAutoWithdrawalWindowMax,
				setting.OtpRequiredForLogin,
				sellerID,
				nowNano,
				sellerID,
				nowNano,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExecContext")
			}
			return
		},
		Down: func(ctx context.Context, tx *sql.Tx) (err error) {
			ctxt := "Migration-Down"
			if _, err = tx.ExecContext(
				ctx,
				"DROP TABLE setting",
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExecContext")
			}
			return
		},
	}
}
