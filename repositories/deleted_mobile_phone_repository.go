package repositories

import (
	"context"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/roysitumorang/laukpauk/helper"
	"github.com/roysitumorang/laukpauk/models"
)

// DeletedMobilePhoneRepository keeps the one-way hashes of deleted buyer accounts' mobile phones.
type DeletedMobilePhoneRepository interface {
	CreateDeletedMobilePhone(
		ctx context.Context,
		tx pgx.Tx,
		mobilePhoneHash string,
		deletedAt models.NanoTime,
	) error
	// DeletedMobilePhoneExists answers whether an account with this number's hash was deleted at or after since.
	DeletedMobilePhoneExists(
		ctx context.Context,
		mobilePhoneHash string,
		since models.NanoTime,
	) (bool, error)
}

type deletedMobilePhoneRepository struct {
	dbRead,
	dbWrite *pgxpool.Pool
}

func NewDeletedMobilePhoneRepository(
	dbRead,
	dbWrite *pgxpool.Pool,
) DeletedMobilePhoneRepository {
	return &deletedMobilePhoneRepository{
		dbRead:  dbRead,
		dbWrite: dbWrite,
	}
}

func (q *deletedMobilePhoneRepository) CreateDeletedMobilePhone(
	ctx context.Context,
	tx pgx.Tx,
	mobilePhoneHash string,
	deletedAt models.NanoTime,
) error {
	ctxt := "DeletedMobilePhoneRepository-CreateDeletedMobilePhone"
	if _, err := tx.Exec(
		ctx,
		`INSERT INTO deleted_mobile_phones (mobile_phone_hash, deleted_at) VALUES ($1, $2)`,
		mobilePhoneHash,
		deletedAt,
	); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
		return err
	}
	return nil
}

func (q *deletedMobilePhoneRepository) DeletedMobilePhoneExists(
	ctx context.Context,
	mobilePhoneHash string,
	since models.NanoTime,
) (bool, error) {
	ctxt := "DeletedMobilePhoneRepository-DeletedMobilePhoneExists"
	var exists bool
	if err := q.dbRead.QueryRow(
		ctx,
		`SELECT EXISTS (
			SELECT 1
			FROM deleted_mobile_phones
			WHERE mobile_phone_hash = $1
				AND deleted_at >= $2
		)`,
		mobilePhoneHash,
		since,
	).Scan(&exists); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
		return false, err
	}
	return exists, nil
}
