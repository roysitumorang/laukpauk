package migrations

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/roysitumorang/laukpauk/helper"
)

func TestPgProbe(t *testing.T) {
	helper.NewLogger()
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, os.Getenv("DB_WRITE_URL"))
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	var version string
	if err = pool.QueryRow(ctx, "SHOW server_version").Scan(&version); err != nil {
		t.Fatal(err)
	}
	t.Logf("server_version %s", version)
	m := NewMigrator(pool)
	if err = m.Migrate(ctx); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	if err = NewMigrator(pool).Migrate(ctx); err != nil {
		t.Fatalf("second Migrate: %v", err)
	}
	var tables, applied int
	_ = pool.QueryRow(ctx, "SELECT count(*) FROM information_schema.tables WHERE table_schema = 'public'").Scan(&tables)
	_ = pool.QueryRow(ctx, "SELECT count(*) FROM migrations").Scan(&applied)
	t.Logf("tables %d, migrations applied %d", tables, applied)
	if applied == 0 {
		t.Fatal("no migrations applied")
	}
	checks := []struct{ name, sql string }{
		{"uuidv7", "SELECT uuidv7() IS NOT NULL"},
		{"case_insensitive equality", `SELECT 'Bigben' = 'BIGBEN' COLLATE "case_insensitive"`},
		{"case_insensitive natural sort", `SELECT 'Item 2' < 'item 10' COLLATE "case_insensitive"`},
		{"LIKE on case_insensitive column", `SELECT count(*) >= 0 FROM users WHERE username LIKE '%BEN%' OR mobile_phone LIKE '%628%'`},
		{"LIKE matches across case", `SELECT EXISTS (SELECT 1 FROM users WHERE username LIKE '%BIGB%')`},
		{"case-insensitive unique lookup", `SELECT EXISTS (SELECT 1 FROM users WHERE email = 'BENNI.SURBAKTI@GMAIL.COM')`},
		{"int8range bounds", `SELECT upper(transaction_window) - 1 > lower(transaction_window) FROM delivery_plans LIMIT 1`},
		{"int8range containment", `SELECT count(*) >= 0 FROM delivery_plans WHERE transaction_window @> 1::bigint`},
		{"setting window", `SELECT upper(transaction_auto_withdrawal_window) - 1 > lower(transaction_auto_withdrawal_window) FROM setting`},
	}
	for _, c := range checks {
		var ok bool
		if err = pool.QueryRow(ctx, c.sql).Scan(&ok); err != nil {
			t.Errorf("%s: %v", c.name, err)
			continue
		}
		if !ok {
			t.Errorf("%s: false", c.name)
		}
	}
	// unique constraint ignores case: a second user whose username differs only by case is rejected
	_, err = pool.Exec(ctx, `INSERT INTO users (role, status, name, mobile_phone, username, email, encrypted_password, photo, user_level, created_at, updated_at)
		SELECT role, status, name, '+628000000001', upper(username), 'other@example.com', encrypted_password, photo, user_level, created_at, updated_at
		FROM users WHERE username = 'bigben'`)
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != "23505" {
		t.Errorf("case-insensitive unique username: want 23505, got %v", err)
	}
	// EXCLUDE on int8range still rejects an overlapping delivery plan
	_, err = pool.Exec(ctx, `INSERT INTO delivery_plans (record_status, name, weekday, transaction_window, delivery_time_interval, same_day, same_day_window, next_day, next_day_window, next_two_day, next_two_day_window, created_by, created_at, updated_by, updated_at)
		SELECT record_status, name, weekday, transaction_window, delivery_time_interval, same_day, same_day_window, next_day, next_day_window, next_two_day, next_two_day_window, created_by, created_at, updated_by, updated_at
		FROM delivery_plans LIMIT 1`)
	if !errors.As(err, &pgErr) || pgErr.Code != "23P01" {
		t.Errorf("int8range exclusion: want 23P01, got %v", err)
	}
}
