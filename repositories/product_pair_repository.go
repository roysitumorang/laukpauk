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

// ProductPairRepository keeps product_pairs ("Sering dibeli bersamaan")
type ProductPairRepository interface {
	// ReplaceProductPairs replaces every product's pairs with pairs
	ReplaceProductPairs(
		ctx context.Context,
		tx pgx.Tx,
		pairs map[uuid.UUID][]*models.ProductPair,
	) error
	// FindProductPairs answers the pairs of productIDs, by product then rank
	FindProductPairs(
		ctx context.Context,
		productIDs ...uuid.UUID,
	) ([]*models.ProductPair, error)
}

type productPairRepository struct {
	dbRead,
	dbWrite *pgxpool.Pool
}

func NewProductPairRepository(
	dbRead,
	dbWrite *pgxpool.Pool,
) ProductPairRepository {
	return &productPairRepository{
		dbRead:  dbRead,
		dbWrite: dbWrite,
	}
}

// productPairRowsPerInsert keeps an insert's params (5 a row) under Postgres's 65535
const productPairRowsPerInsert = 1000

func (q *productPairRepository) ReplaceProductPairs(
	ctx context.Context,
	tx pgx.Tx,
	pairs map[uuid.UUID][]*models.ProductPair,
) error {
	ctxt := "ProductPairRepository-ReplaceProductPairs"
	if _, err := tx.Exec(ctx, "DELETE FROM product_pairs"); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
		return err
	}
	var rows []*models.ProductPair
	for _, productPairs := range pairs {
		rows = append(rows, productPairs...)
	}
	for start := 0; start < len(rows); start += productPairRowsPerInsert {
		chunk := rows[start:min(start+productPairRowsPerInsert, len(rows))]
		var sb strings.Builder
		_, _ = sb.WriteString("INSERT INTO product_pairs (product_id, paired_product_id, rank, orders, score) VALUES ")
		params := make([]any, 0, len(chunk)*5)
		for i, pair := range chunk {
			if i > 0 {
				_, _ = sb.WriteString(", ")
			}
			n := len(params)
			_, _ = fmt.Fprintf(&sb, "($%d, $%d, $%d, $%d, $%d)", n+1, n+2, n+3, n+4, n+5)
			params = append(params, pair.ProductID, pair.PairedProductID, pair.Rank, pair.Orders, pair.Score)
		}
		if _, err := tx.Exec(ctx, sb.String(), params...); err != nil {
			helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
			return err
		}
	}
	return nil
}

func (q *productPairRepository) FindProductPairs(
	ctx context.Context,
	productIDs ...uuid.UUID,
) ([]*models.ProductPair, error) {
	ctxt := "ProductPairRepository-FindProductPairs"
	if len(productIDs) == 0 {
		return nil, nil
	}
	var sb strings.Builder
	_, _ = sb.WriteString(`SELECT product_id, paired_product_id, rank, orders, score
		FROM product_pairs
		WHERE product_id IN (`)
	params := make([]any, len(productIDs))
	for i, productID := range productIDs {
		if i > 0 {
			_, _ = sb.WriteString(",")
		}
		params[i] = productID
		_, _ = fmt.Fprintf(&sb, "$%d", i+1)
	}
	_, _ = sb.WriteString(") ORDER BY product_id, rank")
	rows, err := q.dbRead.Query(ctx, sb.String(), params...)
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrQuery")
		return nil, err
	}
	defer rows.Close()
	var response []*models.ProductPair
	for rows.Next() {
		var pair models.ProductPair
		if err = rows.Scan(&pair.ProductID, &pair.PairedProductID, &pair.Rank, &pair.Orders, &pair.Score); err != nil {
			helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
			return nil, err
		}
		response = append(response, &pair)
	}
	if err = rows.Err(); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrErr")
		return nil, err
	}
	return response, nil
}
