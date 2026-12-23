package repositories

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/roysitumorang/laukpauk/helper"
	"github.com/roysitumorang/laukpauk/models"
)

// ProductHistoryRepository keeps what a buyer viewed (product_views) and bought (product_purchases)
type ProductHistoryRepository interface {
	// RecordProductView counts a view of productID by userID, in its own statement
	RecordProductView(
		ctx context.Context,
		userID,
		productID uuid.UUID,
		viewedAt models.NanoTime,
	) error
	// RecordProductPurchases counts one purchase of each of productIDs (distinct) by userID
	RecordProductPurchases(
		ctx context.Context,
		tx pgx.Tx,
		userID uuid.UUID,
		productIDs []uuid.UUID,
		purchasedAt models.NanoTime,
	) error
	// FindViewedProductIDs answers the products userID viewed, last viewed first
	FindViewedProductIDs(
		ctx context.Context,
		userID uuid.UUID,
		limit int64,
	) ([]uuid.UUID, error)
	// FindPurchasedProductIDs answers the products userID bought, last bought first
	FindPurchasedProductIDs(
		ctx context.Context,
		userID uuid.UUID,
		limit int64,
	) ([]uuid.UUID, error)
	// DeleteUserProductViews deletes the views of userID; tx may be nil (its own statement)
	DeleteUserProductViews(
		ctx context.Context,
		tx pgx.Tx,
		userID uuid.UUID,
	) (int64, error)
	DeleteUserProductPurchases(
		ctx context.Context,
		tx pgx.Tx,
		userID uuid.UUID,
	) (int64, error)
	// DeleteProductViewsBefore deletes the views last viewed before lastViewedAt
	DeleteProductViewsBefore(
		ctx context.Context,
		lastViewedAt models.NanoTime,
	) (int64, error)
}

type productHistoryRepository struct {
	dbRead,
	dbWrite *pgxpool.Pool
}

func NewProductHistoryRepository(
	dbRead,
	dbWrite *pgxpool.Pool,
) ProductHistoryRepository {
	return &productHistoryRepository{
		dbRead:  dbRead,
		dbWrite: dbWrite,
	}
}

func (q *productHistoryRepository) RecordProductView(
	ctx context.Context,
	userID,
	productID uuid.UUID,
	viewedAt models.NanoTime,
) error {
	ctxt := "ProductHistoryRepository-RecordProductView"
	if _, err := q.dbWrite.Exec(
		ctx,
		`INSERT INTO product_views (
			user_id
			, product_id
			, views
			, first_viewed_at
			, last_viewed_at
		) VALUES ($1, $2, 1, $3, $3)
		ON CONFLICT (user_id, product_id) DO UPDATE SET
			views = product_views.views + 1
			, last_viewed_at = EXCLUDED.last_viewed_at`,
		userID,
		productID,
		viewedAt,
	); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
		return helper.Unexpected(err)
	}
	return nil
}

func (q *productHistoryRepository) RecordProductPurchases(
	ctx context.Context,
	tx pgx.Tx,
	userID uuid.UUID,
	productIDs []uuid.UUID,
	purchasedAt models.NanoTime,
) error {
	ctxt := "ProductHistoryRepository-RecordProductPurchases"
	if len(productIDs) == 0 {
		return nil
	}
	var sb strings.Builder
	_, _ = sb.WriteString(`INSERT INTO product_purchases (
		user_id
		, product_id
		, purchases
		, first_purchased_at
		, last_purchased_at
	) VALUES `)
	params := []any{userID, purchasedAt}
	seen := make(map[uuid.UUID]struct{}, len(productIDs))
	for _, productID := range productIDs {
		if _, ok := seen[productID]; ok {
			continue
		}
		seen[productID] = struct{}{}
		if len(params) > 2 {
			_, _ = sb.WriteString(", ")
		}
		params = append(params, productID)
		_, _ = fmt.Fprintf(&sb, "($1, $%d, 1, $2, $2)", len(params))
	}
	_, _ = sb.WriteString(` ON CONFLICT (user_id, product_id) DO UPDATE SET
		purchases = product_purchases.purchases + 1
		, last_purchased_at = GREATEST(product_purchases.last_purchased_at, EXCLUDED.last_purchased_at)`)
	if _, err := tx.Exec(ctx, sb.String(), params...); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
		return helper.Unexpected(err)
	}
	return nil
}

func (q *productHistoryRepository) FindViewedProductIDs(
	ctx context.Context,
	userID uuid.UUID,
	limit int64,
) ([]uuid.UUID, error) {
	return q.findProductIDs(
		ctx,
		"ProductHistoryRepository-FindViewedProductIDs",
		"SELECT product_id FROM product_views WHERE user_id = $1 ORDER BY last_viewed_at DESC LIMIT $2",
		userID,
		limit,
	)
}

func (q *productHistoryRepository) FindPurchasedProductIDs(
	ctx context.Context,
	userID uuid.UUID,
	limit int64,
) ([]uuid.UUID, error) {
	return q.findProductIDs(
		ctx,
		"ProductHistoryRepository-FindPurchasedProductIDs",
		"SELECT product_id FROM product_purchases WHERE user_id = $1 ORDER BY last_purchased_at DESC LIMIT $2",
		userID,
		limit,
	)
}

func (q *productHistoryRepository) findProductIDs(
	ctx context.Context,
	ctxt,
	query string,
	userID uuid.UUID,
	limit int64,
) ([]uuid.UUID, error) {
	rows, err := q.dbRead.Query(ctx, query, userID, limit)
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrQuery")
		return nil, helper.Unexpected(err)
	}
	defer rows.Close()
	var response []uuid.UUID
	for rows.Next() {
		var productID uuid.UUID
		if err = rows.Scan(&productID); err != nil {
			helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
			return nil, helper.Unexpected(err)
		}
		response = append(response, productID)
	}
	if err = rows.Err(); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrErr")
		return nil, helper.Unexpected(err)
	}
	return response, nil
}

func (q *productHistoryRepository) DeleteUserProductViews(
	ctx context.Context,
	tx pgx.Tx,
	userID uuid.UUID,
) (int64, error) {
	return q.exec(ctx, tx, "ProductHistoryRepository-DeleteUserProductViews", "DELETE FROM product_views WHERE user_id = $1", userID)
}

func (q *productHistoryRepository) DeleteUserProductPurchases(
	ctx context.Context,
	tx pgx.Tx,
	userID uuid.UUID,
) (int64, error) {
	return q.exec(ctx, tx, "ProductHistoryRepository-DeleteUserProductPurchases", "DELETE FROM product_purchases WHERE user_id = $1", userID)
}

func (q *productHistoryRepository) DeleteProductViewsBefore(
	ctx context.Context,
	lastViewedAt models.NanoTime,
) (int64, error) {
	return q.exec(ctx, nil, "ProductHistoryRepository-DeleteProductViewsBefore", "DELETE FROM product_views WHERE last_viewed_at < $1", lastViewedAt)
}

func (q *productHistoryRepository) exec(ctx context.Context, tx pgx.Tx, ctxt, query string, param any) (int64, error) {
	var err error
	var rowsAffected int64
	if tx != nil {
		tag, errExec := tx.Exec(ctx, query, param)
		err, rowsAffected = errExec, tag.RowsAffected()
	} else {
		tag, errExec := q.dbWrite.Exec(ctx, query, param)
		err, rowsAffected = errExec, tag.RowsAffected()
	}
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
		return 0, helper.Unexpected(err)
	}
	return rowsAffected, nil
}
