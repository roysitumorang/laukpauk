package migrations

import (
	"context"
	"log/slog"
	"os"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/roysitumorang/laukpauk/helper"
	"github.com/roysitumorang/laukpauk/models"
)

func init() {
	Migrations = append(Migrations, Migration{
		Version:     1793760436810968353,
		Description: "create users",
		Up: func(ctx context.Context, tx pgx.Tx) (err error) {
			ctxt := "Migration-Up"
			// users
			if _, err = tx.Exec(
				ctx,
				`CREATE TABLE users (
					id UUID NOT NULL PRIMARY KEY DEFAULT uuidv7()
					, role text NOT NULL
					, status text NOT NULL
					, name text NOT NULL COLLATE "case_insensitive"
					, unconfirmed_mobile_phone text
					, mobile_phone_confirmed_at bigint
					, mobile_phone text NOT NULL COLLATE "case_insensitive" CONSTRAINT users_unique_mobile_phone UNIQUE
					-- '' only for a deleted account (users_username_required); unique when not blank (users_unique_username)
					, username text NOT NULL DEFAULT '' COLLATE "case_insensitive"
					, encrypted_password text
					, password_changed_at bigint
					, sign_in_count integer NOT NULL DEFAULT 0
					, current_sign_in_at bigint
					, last_sign_in_at bigint
					, current_sign_in_ip text
					, last_sign_in_ip text
					, failed_attempts integer NOT NULL DEFAULT 0
					, locked_at bigint
					, otp_secret text
					, otp_expired_at bigint
					, otp_purpose text
					, otp_challenge text
					, otp_confirmed_at bigint
					, photo text NOT NULL
					, user_level text NOT NULL
					-- a buyer's code; '' for sellers and deleted accounts; unique when not blank (users_unique_referral_code)
					, referral_code text NOT NULL DEFAULT '' COLLATE "case_insensitive"
					, referrer_id UUID REFERENCES users (id) ON UPDATE CASCADE ON DELETE RESTRICT
					, points bigint
					, wallet bigint
					, unread_notifications bigint NOT NULL DEFAULT 0
					, created_by UUID REFERENCES users (id) ON UPDATE CASCADE ON DELETE RESTRICT
					, created_at bigint NOT NULL
					, updated_by UUID REFERENCES users (id) ON UPDATE CASCADE ON DELETE RESTRICT
					, updated_at bigint NOT NULL
					, deactivated_by UUID REFERENCES users (id) ON UPDATE CASCADE ON DELETE RESTRICT
					, deactivated_at bigint
					, deactivation_reason text
					-- a deleted buyer account's mobile phone, kept only as a one-way hash (HMAC-SHA256 with the server
					-- secret): the number can't sign up again, or become a buyer's new number, for the setting's
					-- deleted_mobile_phone_block_in_days after deactivated_at (the deletion); '' otherwise
					, deleted_mobile_phone_hash text NOT NULL DEFAULT ''
					-- the number of an account deleted while the seller had deactivated it (banned) never signs up again
					, deleted_mobile_phone_blocked_permanently bool NOT NULL DEFAULT false
					-- what the seller app's user search matches: name, username and mobile phone, lowercased (the
					-- columns' collation is case-insensitive, which a trigram index can't serve); chr(31) keeps a
					-- keyword from matching across two of them
					, search_text text COLLATE "C" GENERATED ALWAYS AS (
						lower((name || chr(31) || username || chr(31) || mobile_phone) COLLATE "C")
					) STORED
					, CONSTRAINT users_username_required CHECK (username <> '' OR status = 'deleted')
				);`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
				return
			}
			if _, err = tx.Exec(
				ctx,
				`CREATE UNIQUE INDEX users_unique_username ON users (username) WHERE username <> '';`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
				return
			}
			if _, err = tx.Exec(
				ctx,
				`CREATE UNIQUE INDEX users_unique_referral_code ON users (referral_code) WHERE referral_code <> '';`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
				return
			}
			if _, err = tx.Exec(
				ctx,
				`CREATE INDEX users_deleted_mobile_phone_hash_idx ON users (deleted_mobile_phone_hash, deactivated_at) WHERE deleted_mobile_phone_hash <> '';`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
				return
			}
			if _, err = tx.Exec(
				ctx,
				`CREATE INDEX users_role_idx ON users (role);`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
				return
			}
			// the dashboard's statistics count each day's new buyers
			if _, err = tx.Exec(
				ctx,
				`CREATE INDEX users_role_created_at_idx ON users (role, created_at);`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
				return
			}
			// the seller app's user search (q): any part of the name, username or mobile phone
			if _, err = tx.Exec(
				ctx,
				`CREATE INDEX users_search_text_idx ON users USING GIN (search_text gin_trgm_ops);`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
				return
			}
			// a code sent from WhatsApp or Telegram finds its account by the code's HMAC
			if _, err = tx.Exec(
				ctx,
				`CREATE INDEX users_otp_secret_idx ON users (otp_secret) WHERE otp_secret IS NOT NULL;`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
				return
			}
			// the seller app's locked accounts filter and count
			if _, err = tx.Exec(
				ctx,
				`CREATE INDEX users_locked_at_idx ON users (locked_at) WHERE locked_at IS NOT NULL;`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
				return
			}
			// a code's event stream finds its account by the challenge's HMAC
			if _, err = tx.Exec(
				ctx,
				`CREATE INDEX users_otp_challenge_idx ON users (otp_challenge) WHERE otp_challenge IS NOT NULL;`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
				return
			}
			if _, err = tx.Exec(
				ctx,
				`CREATE INDEX users_status_idx ON users (status);`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
				return
			}
			if _, err = tx.Exec(
				ctx,
				`CREATE INDEX users_name_idx ON users (name);`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
				return
			}
			if _, err = tx.Exec(
				ctx,
				`CREATE INDEX users_photo_idx ON users (photo);`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
				return
			}
			if _, err = tx.Exec(
				ctx,
				`CREATE INDEX users_referrer_id_idx ON users (referrer_id);`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
				return
			}
			if _, err = tx.Exec(
				ctx,
				`CREATE INDEX users_created_by_idx ON users (created_by);`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
				return
			}
			if _, err = tx.Exec(
				ctx,
				`CREATE INDEX users_updated_by_idx ON users (updated_by);`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
				return
			}
			if _, err = tx.Exec(
				ctx,
				`CREATE INDEX users_deactivated_by_idx ON users (deactivated_by);`,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
				return
			}
			password, err := helper.Base64Decode(os.Getenv("DEFAULT_PASSWORD"))
			if err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrBase64Decode")
				return
			}
			encryptedPassword, err := helper.HashPassword(password)
			if err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrHashPassword")
				return
			}
			createdAt, err := models.ParseNanoTime(time.RFC3339, "2021-12-16T17:26:51+07:00")
			if err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrParseNanoTime")
				return
			}
			updatedAt, err := models.ParseNanoTime(time.RFC3339, "2024-12-11T07:41:55+07:00")
			if err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrParseNanoTime")
				return
			}
			if _, err = tx.Exec(
				ctx,
				`INSERT INTO users (
					role
					, status
					, name
					, mobile_phone_confirmed_at
					, mobile_phone
					, username
					, encrypted_password
					, photo
					, user_level
					, created_at
					, updated_at
				) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)`,
				models.RoleSeller,
				models.UserStatusActive,
				"Ben",
				updatedAt,
				"+6281265688889",
				"bigben",
				encryptedPassword,
				"seller-default.png",
				models.UserLevelSellerOwner,
				createdAt,
				updatedAt,
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
			}
			return
		},
		Down: func(ctx context.Context, tx pgx.Tx) (err error) {
			ctxt := "Migration-Down"
			if _, err = tx.Exec(
				ctx,
				"DROP TABLE users",
			); err != nil {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
			}
			return
		},
	})
}
