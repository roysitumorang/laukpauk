package repositories

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/roysitumorang/laukpauk/helper"
	"github.com/roysitumorang/laukpauk/models"
)

// ProductEmbeddingRepository keeps product_embeddings and product_similarities
type ProductEmbeddingRepository interface {
	SaveProductEmbedding(
		ctx context.Context,
		tx pgx.Tx,
		productID uuid.UUID,
		embedding []float32,
		model string,
		updatedAt models.NanoTime,
	) error
	// FindEmbeddedProductIDs answers the products with an embedding
	FindEmbeddedProductIDs(
		ctx context.Context,
	) ([]uuid.UUID, error)
	// FindNearestProducts answers up to limit products nearest to productID by embedding (cosine), nearest first;
	// none when productID has no embedding
	FindNearestProducts(
		ctx context.Context,
		productID uuid.UUID,
		limit int64,
	) ([]*models.ProductNeighbour, error)
	// ReplaceProductSimilarities replaces the similar products of productID
	ReplaceProductSimilarities(
		ctx context.Context,
		tx pgx.Tx,
		productID uuid.UUID,
		similarities []*models.ProductSimilarity,
	) error
	// FindProductSimilarities answers the similar products of productIDs, by product then rank
	FindProductSimilarities(
		ctx context.Context,
		productIDs ...uuid.UUID,
	) ([]*models.ProductSimilarity, error)
	// FindSimilarProductIDs answers the similar products of productID, best first
	FindSimilarProductIDs(
		ctx context.Context,
		productID uuid.UUID,
	) ([]uuid.UUID, error)
}

type productEmbeddingRepository struct {
	dbRead,
	dbWrite *pgxpool.Pool
}

func NewProductEmbeddingRepository(
	dbRead,
	dbWrite *pgxpool.Pool,
) ProductEmbeddingRepository {
	return &productEmbeddingRepository{
		dbRead:  dbRead,
		dbWrite: dbWrite,
	}
}

func (q *productEmbeddingRepository) SaveProductEmbedding(
	ctx context.Context,
	tx pgx.Tx,
	productID uuid.UUID,
	embedding []float32,
	model string,
	updatedAt models.NanoTime,
) error {
	ctxt := "ProductEmbeddingRepository-SaveProductEmbedding"
	if _, err := tx.Exec(
		ctx,
		`INSERT INTO product_embeddings (
			product_id
			, embedding
			, model
			, updated_at
		) VALUES ($1, $2::text::vector, $3, $4)
		ON CONFLICT (product_id) DO UPDATE SET
			embedding = EXCLUDED.embedding
			, model = EXCLUDED.model
			, updated_at = EXCLUDED.updated_at`,
		productID,
		models.VectorLiteral(embedding),
		model,
		updatedAt,
	); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
		return helper.Unexpected(err)
	}
	return nil
}

func (q *productEmbeddingRepository) FindEmbeddedProductIDs(
	ctx context.Context,
) ([]uuid.UUID, error) {
	ctxt := "ProductEmbeddingRepository-FindEmbeddedProductIDs"
	rows, err := q.dbRead.Query(ctx, "SELECT product_id FROM product_embeddings ORDER BY product_id")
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

func (q *productEmbeddingRepository) FindNearestProducts(
	ctx context.Context,
	productID uuid.UUID,
	limit int64,
) ([]*models.ProductNeighbour, error) {
	ctxt := "ProductEmbeddingRepository-FindNearestProducts"
	// the embedding first, then a search by a constant vector, which the HNSW index serves
	var embedding string
	err := q.dbRead.QueryRow(
		ctx,
		"SELECT embedding::text FROM product_embeddings WHERE product_id = $1",
		productID,
	).Scan(&embedding)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
		return nil, helper.Unexpected(err)
	}
	rows, err := q.dbRead.Query(
		ctx,
		`SELECT
			product_id
			, 1 - (embedding <=> $1::text::vector)
		FROM product_embeddings
		WHERE product_id <> $2
		ORDER BY embedding <=> $1::text::vector
		LIMIT $3`,
		embedding,
		productID,
		limit,
	)
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrQuery")
		return nil, helper.Unexpected(err)
	}
	defer rows.Close()
	var response []*models.ProductNeighbour
	for rows.Next() {
		var neighbour models.ProductNeighbour
		if err = rows.Scan(&neighbour.ProductID, &neighbour.Similarity); err != nil {
			helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
			return nil, helper.Unexpected(err)
		}
		response = append(response, &neighbour)
	}
	if err = rows.Err(); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrErr")
		return nil, helper.Unexpected(err)
	}
	return response, nil
}

func (q *productEmbeddingRepository) ReplaceProductSimilarities(
	ctx context.Context,
	tx pgx.Tx,
	productID uuid.UUID,
	similarities []*models.ProductSimilarity,
) error {
	ctxt := "ProductEmbeddingRepository-ReplaceProductSimilarities"
	if _, err := tx.Exec(ctx, "DELETE FROM product_similarities WHERE product_id = $1", productID); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
		return helper.Unexpected(err)
	}
	if len(similarities) == 0 {
		return nil
	}
	var sb strings.Builder
	_, _ = sb.WriteString("INSERT INTO product_similarities (product_id, similar_product_id, rank, score) VALUES ")
	params := make([]any, 0, len(similarities)*4)
	for i, similarity := range similarities {
		if i > 0 {
			_, _ = sb.WriteString(", ")
		}
		n := len(params)
		_, _ = fmt.Fprintf(&sb, "($%d, $%d, $%d, $%d)", n+1, n+2, n+3, n+4)
		params = append(params, similarity.ProductID, similarity.SimilarProductID, similarity.Rank, similarity.Score)
	}
	if _, err := tx.Exec(ctx, sb.String(), params...); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
		return helper.Unexpected(err)
	}
	return nil
}

func (q *productEmbeddingRepository) FindSimilarProductIDs(
	ctx context.Context,
	productID uuid.UUID,
) ([]uuid.UUID, error) {
	ctxt := "ProductEmbeddingRepository-FindSimilarProductIDs"
	rows, err := q.dbRead.Query(
		ctx,
		"SELECT similar_product_id FROM product_similarities WHERE product_id = $1 ORDER BY rank",
		productID,
	)
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrQuery")
		return nil, helper.Unexpected(err)
	}
	defer rows.Close()
	var response []uuid.UUID
	for rows.Next() {
		var similarProductID uuid.UUID
		if err = rows.Scan(&similarProductID); err != nil {
			helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
			return nil, helper.Unexpected(err)
		}
		response = append(response, similarProductID)
	}
	if err = rows.Err(); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrErr")
		return nil, helper.Unexpected(err)
	}
	return response, nil
}

func (q *productEmbeddingRepository) FindProductSimilarities(
	ctx context.Context,
	productIDs ...uuid.UUID,
) ([]*models.ProductSimilarity, error) {
	ctxt := "ProductEmbeddingRepository-FindProductSimilarities"
	if len(productIDs) == 0 {
		return nil, nil
	}
	rows, err := q.dbRead.Query(
		ctx,
		"SELECT product_id, similar_product_id, rank, score FROM product_similarities WHERE product_id = ANY($1) ORDER BY product_id, rank",
		productIDs,
	)
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrQuery")
		return nil, helper.Unexpected(err)
	}
	defer rows.Close()
	var response []*models.ProductSimilarity
	for rows.Next() {
		var similarity models.ProductSimilarity
		if err = rows.Scan(&similarity.ProductID, &similarity.SimilarProductID, &similarity.Rank, &similarity.Score); err != nil {
			helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
			return nil, helper.Unexpected(err)
		}
		response = append(response, &similarity)
	}
	if err = rows.Err(); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrErr")
		return nil, helper.Unexpected(err)
	}
	return response, nil
}
