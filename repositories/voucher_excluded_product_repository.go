package repositories

import (
	"context"
	"log/slog"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/roysitumorang/laukpauk/helper"
	"github.com/roysitumorang/laukpauk/models"
)

// VoucherExcludedProductRepository keeps vouchers_excluded_products: the products a voucher doesn't apply to
type VoucherExcludedProductRepository interface {
	// FindExcludedProductIDs answers the products excluded from each voucher, in the order they were added; with
	// productIDs, only those among them
	FindExcludedProductIDs(
		ctx context.Context,
		voucherIDs []uuid.UUID,
		productIDs ...uuid.UUID,
	) (map[uuid.UUID][]uuid.UUID, error)
	// ReplaceExcludedProducts makes productIDs the voucher's excluded products
	ReplaceExcludedProducts(
		ctx context.Context,
		tx pgx.Tx,
		voucherID uuid.UUID,
		productIDs []uuid.UUID,
		now models.NanoTime,
	) error
}

type voucherExcludedProductRepository struct {
	dbRead,
	dbWrite *pgxpool.Pool
}

func NewVoucherExcludedProductRepository(
	dbRead,
	dbWrite *pgxpool.Pool,
) VoucherExcludedProductRepository {
	return &voucherExcludedProductRepository{
		dbRead:  dbRead,
		dbWrite: dbWrite,
	}
}

func (q *voucherExcludedProductRepository) FindExcludedProductIDs(
	ctx context.Context,
	voucherIDs []uuid.UUID,
	productIDs ...uuid.UUID,
) (map[uuid.UUID][]uuid.UUID, error) {
	ctxt := "VoucherExcludedProductRepository-FindExcludedProductIDs"
	response := make(map[uuid.UUID][]uuid.UUID, len(voucherIDs))
	if len(voucherIDs) == 0 {
		return response, nil
	}
	query := `SELECT voucher_id, product_id
		FROM vouchers_excluded_products
		WHERE voucher_id = ANY($1)
		ORDER BY voucher_id, created_at, product_id`
	params := []any{voucherIDs}
	if len(productIDs) > 0 {
		query = `SELECT voucher_id, product_id
			FROM vouchers_excluded_products
			WHERE voucher_id = ANY($1)
				AND product_id = ANY($2)
			ORDER BY voucher_id, created_at, product_id`
		params = append(params, productIDs)
	}
	rows, err := q.dbRead.Query(ctx, query, params...)
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrQuery")
		return nil, helper.Unexpected(err)
	}
	defer rows.Close()
	for rows.Next() {
		var voucherID, productID uuid.UUID
		if err = rows.Scan(&voucherID, &productID); err != nil {
			helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
			return nil, helper.Unexpected(err)
		}
		response[voucherID] = append(response[voucherID], productID)
	}
	if err = rows.Err(); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrRows")
		return nil, helper.Unexpected(err)
	}
	return response, nil
}

func (q *voucherExcludedProductRepository) ReplaceExcludedProducts(
	ctx context.Context,
	tx pgx.Tx,
	voucherID uuid.UUID,
	productIDs []uuid.UUID,
	now models.NanoTime,
) error {
	ctxt := "VoucherExcludedProductRepository-ReplaceExcludedProducts"
	// an empty array, not NULL: NOT (product_id = ANY(NULL)) would delete nothing
	if productIDs == nil {
		productIDs = []uuid.UUID{}
	}
	// the products no longer excluded go; the ones still excluded keep their created_at
	if _, err := tx.Exec(
		ctx,
		"DELETE FROM vouchers_excluded_products WHERE voucher_id = $1 AND NOT (product_id = ANY($2))",
		voucherID,
		productIDs,
	); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
		return helper.Unexpected(err)
	}
	if len(productIDs) == 0 {
		return nil
	}
	if _, err := tx.Exec(
		ctx,
		`INSERT INTO vouchers_excluded_products (voucher_id, product_id, created_at)
		SELECT $1, product_id, $3
		FROM UNNEST($2::uuid[]) AS t (product_id)
		ON CONFLICT (voucher_id, product_id) DO NOTHING`,
		voucherID,
		productIDs,
		now,
	); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
		return helper.Unexpected(err)
	}
	return nil
}
