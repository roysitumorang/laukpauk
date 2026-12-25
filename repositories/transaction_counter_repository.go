package repositories

import (
	"context"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/roysitumorang/laukpauk/helper"
	"github.com/roysitumorang/laukpauk/models"
)

type TransactionCounterRepository interface {
	SaveTransactionCounter(
		ctx context.Context,
		request *models.TransactionCounter,
	) (*models.TransactionCounter, error)
}

type transactionCounterRepository struct {
	dbRead,
	dbWrite *pgxpool.Pool
}

func NewTransactionCounterRepository(
	dbRead,
	dbWrite *pgxpool.Pool,
) TransactionCounterRepository {
	return &transactionCounterRepository{
		dbRead:  dbRead,
		dbWrite: dbWrite,
	}
}

func (q *transactionCounterRepository) SaveTransactionCounter(
	ctx context.Context,
	request *models.TransactionCounter,
) (*models.TransactionCounter, error) {
	ctxt := "TransactionCounterRepository-SaveTransactionCounter"
	var response models.TransactionCounter
	rows, err := q.dbWrite.Query(
		ctx,
		`INSERT INTO transaction_counters (
			transaction_window
			, hits
			, created_at
			, updated_at
		) VALUES ($1, 1, $2, $3)
		ON CONFLICT (transaction_window) DO UPDATE SET
			hits = transaction_counters.hits + 1
			, updated_at = $3
		RETURNING id
			, transaction_window
			, hits
			, created_at
			, updated_at`,
		request.TransactionWindow,
		request.CreatedAt,
		request.UpdatedAt,
	)
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrQuery")
		return nil, helper.Unexpected(err)
	}
	response, err = pgx.CollectOneRow(rows, pgx.RowToStructByName[models.TransactionCounter])
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrCollectOneRow")
		return nil, helper.Unexpected(err)
	}
	return &response, nil
}
