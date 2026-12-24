package migrations

import (
	"context"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/roysitumorang/laukpauk/helper"
)

func init() {
	Migrations = append(Migrations, Migration{
		Version:     1793798928531125831,
		Description: "create payment channels",
		Up: func(ctx context.Context, tx pgx.Tx) (err error) {
			ctxt := "Migration-Up"
			// payment_channels: the ways to pay at each payment gateway (payment_gateway: 0 xendit, 1 kasera, 2 doku),
			// channel_code being that gateway's code; payment_type: 0 code to copy, 1 QR code, 2 page to open; active:
			// offered at checkout (`payment_channel sync` turns off the methods a gateway no longer has)
			if _, err = tx.Exec(
				ctx,
				`CREATE TABLE payment_channels (
					id UUID NOT NULL PRIMARY KEY DEFAULT uuidv7()
					, payment_gateway smallint NOT NULL
					, name text NOT NULL COLLATE "case_insensitive"
					, channel_code text NOT NULL COLLATE "case_insensitive"
					, payment_type smallint NOT NULL
					, minimum_amount bigint NOT NULL
					, maximum_amount bigint NOT NULL
					, active boolean NOT NULL DEFAULT true
					, created_at bigint NOT NULL
					, CONSTRAINT payment_channels_unique_gateway_channel_code UNIQUE (payment_gateway, channel_code)
				);`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
				return
			}
			if _, err = tx.Exec(
				ctx,
				"CREATE INDEX payment_channels_name_idx ON payment_channels (name);",
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
				return
			}
			if _, err = tx.Exec(
				ctx,
				"CREATE INDEX payment_channels_minimum_amount_idx ON payment_channels (minimum_amount);",
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
				return
			}
			if _, err = tx.Exec(
				ctx,
				"CREATE INDEX payment_channels_maximum_amount_idx ON payment_channels (maximum_amount);",
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
				return
			}
			now := time.Now().UnixNano()
			// Kasera's other methods (virtual accounts) come from `payment_channel sync` (GET /v1/payment_methods)
			params := [][]any{
				{0, "BCA Virtual Account", "BCA_VIRTUAL_ACCOUNT", 0, 10_000, 50_000_000_000, now},
				{0, "BNI Virtual Account", "BNI_VIRTUAL_ACCOUNT", 0, 1, 50_000_000_000, now},
				{0, "BRI Virtual Account", "BRI_VIRTUAL_ACCOUNT", 0, 1, 50_000_000_000, now},
				{0, "Mandiri Virtual Account", "MANDIRI_VIRTUAL_ACCOUNT", 0, 1, 50_000_000_000, now},
				{0, "QRIS", "QRIS", 1, 1, 10_000_000, now},
				{1, "QRIS", "qris", 1, 1, 10_000_000, now},
			}
			for i := range params {
				if _, err = tx.Exec(
					ctx,
					`INSERT INTO payment_channels (
						payment_gateway
						, name
						, channel_code
						, payment_type
						, minimum_amount
						, maximum_amount
						, created_at
					) VALUES ($1, $2, $3, $4, $5, $6, $7);`,
					params[i]...,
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
				"DROP TABLE payment_channels",
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
			}
			return
		},
	})
}
