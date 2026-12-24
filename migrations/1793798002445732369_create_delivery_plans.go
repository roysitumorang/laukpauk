package migrations

import (
	"context"
	"log/slog"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/roysitumorang/laukpauk/helper"
	"github.com/roysitumorang/laukpauk/models"
)

func init() {
	Migrations = append(Migrations, Migration{
		Version:     1793798002445732369,
		Description: "create delivery plans",
		Up: func(ctx context.Context, tx pgx.Tx) (err error) {
			ctxt := "Migration-Up"
			// delivery_plans
			if _, err = tx.Exec(
				ctx,
				`CREATE TABLE delivery_plans (
					id UUID NOT NULL PRIMARY KEY DEFAULT uuidv7()
					, record_status smallint NOT NULL
					, name text COLLATE "case_insensitive"
					, weekday bigint NOT NULL
					, transaction_window int8range NOT NULL
					, delivery_time_interval bigint NOT NULL
					, same_day BOOLEAN NOT NULL
					, same_day_window int8range NOT NULL
					, next_day BOOLEAN NOT NULL
					, next_day_window int8range NOT NULL
					, next_two_day BOOLEAN NOT NULL
					, next_two_day_window int8range NOT NULL
					, created_by UUID NOT NULL REFERENCES users (id) ON UPDATE CASCADE ON DELETE RESTRICT
					, created_at bigint NOT NULL
					, updated_by UUID NOT NULL REFERENCES users (id) ON UPDATE CASCADE ON DELETE RESTRICT
					, updated_at bigint NOT NULL
					, deleted_by UUID REFERENCES users (id) ON UPDATE CASCADE ON DELETE RESTRICT
					, deleted_at bigint
					, deletion_reason text
					, CONSTRAINT delivery_plans_no_overlapping_transaction_window EXCLUDE USING gist (
						weekday WITH =,
						transaction_window WITH &&
					) WHERE (record_status = 0)
				);`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
				return
			}
			if _, err = tx.Exec(
				ctx,
				`CREATE INDEX delivery_plans_record_status_idx ON delivery_plans (record_status);`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
				return
			}
			if _, err = tx.Exec(
				ctx,
				`CREATE INDEX delivery_plans_name_idx ON delivery_plans (name);`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
				return
			}
			if _, err = tx.Exec(
				ctx,
				`CREATE INDEX delivery_plans_weekday_idx ON delivery_plans (weekday);`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
				return
			}
			if _, err = tx.Exec(
				ctx,
				`CREATE INDEX delivery_plans_created_by_idx ON delivery_plans (created_by);`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
				return
			}
			if _, err = tx.Exec(
				ctx,
				`CREATE INDEX delivery_plans_updated_by_idx ON delivery_plans (updated_by);`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
				return
			}
			if _, err = tx.Exec(
				ctx,
				`CREATE INDEX delivery_plans_deleted_by_idx ON delivery_plans (deleted_by);`,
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
			deliveryTimeInterval := 2 * time.Hour
			today000000 := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.Local).UnixNano()
			today095959 := time.Date(now.Year(), now.Month(), now.Day(), 9, 59, 59, 999_999_999, time.Local).UnixNano()
			today100000 := time.Date(now.Year(), now.Month(), now.Day(), 10, 0, 0, 0, time.Local).UnixNano()
			today120000 := time.Date(now.Year(), now.Month(), now.Day(), 12, 0, 0, 0, time.Local).UnixNano()
			today215959 := time.Date(now.Year(), now.Month(), now.Day(), 21, 59, 59, 999_999_999, time.Local).UnixNano()
			today220000 := time.Date(now.Year(), now.Month(), now.Day(), 22, 0, 0, 0, time.Local).UnixNano()
			today235959 := time.Date(now.Year(), now.Month(), now.Day(), 23, 59, 59, 999_999_999, time.Local).UnixNano()
			nextDay080000 := time.Date(now.Year(), now.Month(), now.Day()+1, 8, 0, 0, 0, time.Local).UnixNano()
			nextDay100000 := time.Date(now.Year(), now.Month(), now.Day()+1, 10, 0, 0, 0, time.Local).UnixNano()
			nextDay120000 := time.Date(now.Year(), now.Month(), now.Day()+1, 12, 0, 0, 0, time.Local).UnixNano()
			nextTwoDay080000 := time.Date(now.Year(), now.Month(), now.Day()+2, 8, 0, 0, 0, time.Local).UnixNano()
			nextTwoDay120000 := time.Date(now.Year(), now.Month(), now.Day()+2, 12, 0, 0, 0, time.Local).UnixNano()
			deliveryPlans := [][]any{
				// weekdays
				{
					models.RecordStatusActive,
					"Estimasi pengantaran untuk transaksi sebelum jam 10:00",
					models.DeliveryWeekdayWeekdays,
					today000000,
					today095959,
					deliveryTimeInterval,
					true,
					today100000,
					today120000,
					true,
					nextDay080000,
					nextDay120000,
					true,
					nextTwoDay080000,
					nextTwoDay120000,
					sellerID,
					nowNano,
					sellerID,
					nowNano,
				}, {
					models.RecordStatusActive,
					"Estimasi pengantaran untuk transaksi jam 10:00 - 21:59",
					models.DeliveryWeekdayWeekdays,
					today100000,
					today215959,
					deliveryTimeInterval,
					false,
					nil,
					nil,
					true,
					nextDay080000,
					nextDay120000,
					true,
					nextTwoDay080000,
					nextTwoDay120000,
					sellerID,
					nowNano,
					sellerID,
					nowNano,
				}, {
					models.RecordStatusActive,
					"Estimasi pengantaran untuk transaksi mulai jam 22:00",
					models.DeliveryWeekdayWeekdays,
					today220000,
					today235959,
					deliveryTimeInterval,
					false,
					nil,
					nil,
					true,
					nextDay100000,
					nextDay120000,
					true,
					nextTwoDay080000,
					nextTwoDay120000,
					sellerID,
					nowNano,
					sellerID,
					nowNano,
				},
				// friday
				{
					models.RecordStatusActive,
					"Estimasi pengantaran untuk transaksi sebelum jam 10:00",
					models.DeliveryWeekdayFriday,
					today000000,
					today095959,
					deliveryTimeInterval,
					true,
					today100000,
					today120000,
					true,
					nextDay080000,
					nextDay120000,
					false,
					nil,
					nil,
					sellerID,
					nowNano,
					sellerID,
					nowNano,
				}, {
					models.RecordStatusActive,
					"Estimasi pengantaran untuk transaksi jam 10:00 - 21:59",
					models.DeliveryWeekdayFriday,
					today100000,
					today215959,
					deliveryTimeInterval,
					false,
					nil,
					nil,
					true,
					nextDay080000,
					nextDay120000,
					false,
					nil,
					nil,
					sellerID,
					nowNano,
					sellerID,
					nowNano,
				}, {
					models.RecordStatusActive,
					"Estimasi pengantaran untuk transaksi mulai jam 22:00",
					models.DeliveryWeekdayFriday,
					today220000,
					today235959,
					deliveryTimeInterval,
					false,
					nil,
					nil,
					true,
					nextDay080000,
					nextDay120000,
					false,
					nil,
					nil,
					sellerID,
					nowNano,
					sellerID,
					nowNano,
				},
				// saturday
				{
					models.RecordStatusActive,
					"Estimasi pengantaran untuk transaksi sebelum jam 10:00",
					models.DeliveryWeekdaySaturday,
					today000000,
					today095959,
					deliveryTimeInterval,
					true,
					today100000,
					today120000,
					false,
					nil,
					nil,
					true,
					nextTwoDay080000,
					nextTwoDay120000,
					sellerID,
					nowNano,
					sellerID,
					nowNano,
				}, {
					models.RecordStatusActive,
					"Estimasi pengantaran untuk transaksi jam 10:00 - 21:59",
					models.DeliveryWeekdaySaturday,
					today100000,
					today215959,
					deliveryTimeInterval,
					false,
					nil,
					nil,
					false,
					nil,
					nil,
					true,
					nextTwoDay080000,
					nextTwoDay120000,
					sellerID,
					nowNano,
					sellerID,
					nowNano,
				}, {
					models.RecordStatusActive,
					"Estimasi pengantaran untuk transaksi mulai jam 22:00",
					models.DeliveryWeekdaySaturday,
					today220000,
					today235959,
					deliveryTimeInterval,
					false,
					nil,
					nil,
					false,
					nil,
					nil,
					true,
					nextTwoDay080000,
					nextTwoDay120000,
					sellerID,
					nowNano,
					sellerID,
					nowNano,
				},
				// sunday
				{
					models.RecordStatusActive,
					"Estimasi pengantaran untuk transaksi sebelum jam 22:00",
					models.DeliveryWeekdaySunday,
					today000000,
					today215959,
					deliveryTimeInterval,
					false,
					nil,
					nil,
					true,
					nextDay080000,
					nextDay120000,
					true,
					nextTwoDay080000,
					nextTwoDay120000,
					sellerID,
					nowNano,
					sellerID,
					nowNano,
				}, {
					models.RecordStatusActive,
					"Estimasi pengantaran untuk transaksi mulai jam 22:00",
					models.DeliveryWeekdaySunday,
					today220000,
					today235959,
					deliveryTimeInterval,
					false,
					nil,
					nil,
					true,
					nextDay100000,
					nextDay120000,
					true,
					nextTwoDay080000,
					nextTwoDay120000,
					sellerID,
					nowNano,
					sellerID,
					nowNano,
				},
			}
			for i := range deliveryPlans {
				if _, err = tx.Exec(
					ctx,
					`INSERT INTO delivery_plans (
						record_status
						, name
						, weekday
						, transaction_window
						, delivery_time_interval
						, same_day
						, same_day_window
						, next_day
						, next_day_window
						, next_two_day
						, next_two_day_window
						, created_by
						, created_at
						, updated_by
						, updated_at
					) VALUES (
						$1
						, $2
						, $3
						, int8range($4, $5, '[]')
						, $6
						, $7
						, int8range($8, $9, '[]')
						, $10
						, int8range($11, $12, '[]')
						, $13
						, int8range($14, $15, '[]')
						, $16
						, $17
						, $18
						, $19
					)`,
					deliveryPlans[i]...,
				); err != nil {
					helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
					return
				}
			}
			return
		},
		Down: func(ctx context.Context, tx pgx.Tx) (err error) {
			ctxt := "Migration-Down"
			if _, err = tx.Exec(
				ctx,
				"DROP TABLE delivery_plans",
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
			}
			return
		},
	})
}
