package services

import (
	"cmp"
	"context"
	"errors"
	"log/slog"
	"slices"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/roysitumorang/laukpauk/externals"
	"github.com/roysitumorang/laukpauk/helper"
	"github.com/roysitumorang/laukpauk/models"
	"github.com/roysitumorang/laukpauk/repositories"
)

// ProductEmbeddingService embeds products with the self-hosted model and keeps each product's most similar products,
// for the buyer product detail's "Produk Serupa". Without a model (EMBEDDING_API_ENDPOINT unset) it does nothing, and
// the product detail lists products of the same category.
type ProductEmbeddingService interface {
	// EmbedProducts embeds the active products whose text changed (or never embedded), then, when any was,
	// refreshes the similarities; it answers how many were embedded (every minute)
	EmbedProducts(ctx context.Context) (int, error)
	// RefreshSimilarities recomputes every active product's similar products (daily, and after embedding)
	RefreshSimilarities(ctx context.Context) error
	// ResetProductEmbeddings marks every product to embed again, after EMBEDDING_MODEL changed
	ResetProductEmbeddings(ctx context.Context) (int64, error)
}

type productEmbeddingService struct {
	embeddingClient            *externals.EmbeddingClient
	productRepository          repositories.ProductRepository
	productEmbeddingRepository repositories.ProductEmbeddingRepository
}

var ErrNoEmbeddingModel = errors.New("embedding: EMBEDDING_API_ENDPOINT is not set")

// maxEmbeddingBatches caps the batches of one EmbedProducts, so a large backlog spreads over several runs
const maxEmbeddingBatches = 50

func NewProductEmbeddingService(
	embeddingClient *externals.EmbeddingClient,
	productRepository repositories.ProductRepository,
	productEmbeddingRepository repositories.ProductEmbeddingRepository,
) ProductEmbeddingService {
	return &productEmbeddingService{
		embeddingClient:            embeddingClient,
		productRepository:          productRepository,
		productEmbeddingRepository: productEmbeddingRepository,
	}
}

func (q *productEmbeddingService) EmbedProducts(ctx context.Context) (int, error) {
	ctxt := "ProductEmbeddingService-EmbedProducts"
	if q.embeddingClient == nil {
		return 0, nil
	}
	var embedded int
	for range maxEmbeddingBatches {
		products, err := q.productRepository.FindProductsToEmbed(ctx, models.ProductEmbeddingBatchSize)
		if err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindProductsToEmbed")
			return embedded, err
		}
		if len(products) == 0 {
			break
		}
		if err = q.embedBatch(ctx, products); err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrEmbedBatch")
			return embedded, err
		}
		embedded += len(products)
		if len(products) < models.ProductEmbeddingBatchSize {
			break
		}
	}
	if embedded > 0 {
		if err := q.RefreshSimilarities(ctx); err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrRefreshSimilarities")
			return embedded, err
		}
	}
	return embedded, nil
}

// embedBatch embeds products in one call to the model, then saves the embeddings and marks the texts embedded in
// one transaction: a product edited meanwhile keeps a different hash, so it is embedded again
func (q *productEmbeddingService) embedBatch(ctx context.Context, products []*models.Product) (err error) {
	ctxt := "ProductEmbeddingService-embedBatch"
	texts := make([]string, len(products))
	for i, product := range products {
		texts[i] = models.ProductEmbeddingText(product)
	}
	embeddings, err := q.embeddingClient.Embed(ctx, texts, models.ProductEmbeddingDimensions)
	// a batch too slow for the timeout (a CPU, long descriptions) goes again as two halves, down to one product
	if errors.Is(err, externals.ErrEmbeddingTimeout) && len(products) > 1 {
		half := len(products) / 2
		helper.Log(ctx, slog.LevelWarn, helper.Sprintf("embedding %d products timed out: trying %d and %d", len(products), half, len(products)-half), ctxt, "ErrEmbed")
		if err = q.embedBatch(ctx, products[:half]); err != nil {
			return err
		}
		return q.embedBatch(ctx, products[half:])
	}
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrEmbed")
		return err
	}
	tx, err := repositories.BeginTx(ctx)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrBeginTx")
		return err
	}
	defer func() {
		if errRollback := tx.Rollback(ctx); errRollback != nil && !errors.Is(errRollback, pgx.ErrTxClosed) {
			helper.Log(ctx, slog.LevelError, errRollback.Error(), ctxt, "ErrRollback")
		}
	}()
	now := models.NanoTime{Time: time.Now()}
	for i, product := range products {
		if err = q.productEmbeddingRepository.SaveProductEmbedding(ctx, tx, product.ID, embeddings[i], q.embeddingClient.Model(), now); err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrSaveProductEmbedding")
			return err
		}
		if err = q.productRepository.MarkProductEmbedded(ctx, tx, product.ID, product.EmbeddingTextHash); err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrMarkProductEmbedded")
			return err
		}
	}
	if err = tx.Commit(ctx); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCommit")
		return err
	}
	return nil
}

func (q *productEmbeddingService) RefreshSimilarities(ctx context.Context) error {
	ctxt := "ProductEmbeddingService-RefreshSimilarities"
	if q.embeddingClient == nil {
		return nil
	}
	categories, err := q.productRepository.FindActiveProductCategoryIDs(ctx)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindActiveProductCategoryIDs")
		return err
	}
	productIDs, err := q.productEmbeddingRepository.FindEmbeddedProductIDs(ctx)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindEmbeddedProductIDs")
		return err
	}
	for _, productID := range productIDs {
		if _, ok := categories[productID]; !ok {
			continue
		}
		neighbours, err := q.productEmbeddingRepository.FindNearestProducts(ctx, productID, models.ProductSimilarityCandidates)
		if err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindNearestProducts")
			return err
		}
		similarities := ProductSimilarities(productID, neighbours, categories)
		if err = q.replaceSimilarities(ctx, productID, similarities); err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrReplaceSimilarities")
			return err
		}
	}
	return nil
}

func (q *productEmbeddingService) replaceSimilarities(
	ctx context.Context,
	productID uuid.UUID,
	similarities []*models.ProductSimilarity,
) (err error) {
	ctxt := "ProductEmbeddingService-replaceSimilarities"
	tx, err := repositories.BeginTx(ctx)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrBeginTx")
		return err
	}
	defer func() {
		if errRollback := tx.Rollback(ctx); errRollback != nil && !errors.Is(errRollback, pgx.ErrTxClosed) {
			helper.Log(ctx, slog.LevelError, errRollback.Error(), ctxt, "ErrRollback")
		}
	}()
	if err = q.productEmbeddingRepository.ReplaceProductSimilarities(ctx, tx, productID, similarities); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrReplaceProductSimilarities")
		return err
	}
	if err = tx.Commit(ctx); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCommit")
		return err
	}
	return nil
}

func (q *productEmbeddingService) ResetProductEmbeddings(ctx context.Context) (int64, error) {
	ctxt := "ProductEmbeddingService-ResetProductEmbeddings"
	if q.embeddingClient == nil {
		return 0, ErrNoEmbeddingModel
	}
	count, err := q.productRepository.ResetProductEmbeddings(ctx)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrResetProductEmbeddings")
	}
	return count, err
}

// ProductSimilarities ranks the neighbours of productID that are active (in categories, product → category): its
// similarity, plus models.SameCategoryProductSimilarityBoost for its category, best first, at most
// models.MaxProductSimilarities
func ProductSimilarities(
	productID uuid.UUID,
	neighbours []*models.ProductNeighbour,
	categories map[uuid.UUID]uuid.UUID,
) []*models.ProductSimilarity {
	category := categories[productID]
	var response []*models.ProductSimilarity
	for _, neighbour := range neighbours {
		neighbourCategory, ok := categories[neighbour.ProductID]
		if !ok || neighbour.ProductID == productID {
			continue
		}
		score := neighbour.Similarity
		if neighbourCategory == category {
			score += models.SameCategoryProductSimilarityBoost
		}
		response = append(response, &models.ProductSimilarity{
			ProductID:        productID,
			SimilarProductID: neighbour.ProductID,
			Score:            score,
		})
	}
	slices.SortStableFunc(response, func(a, b *models.ProductSimilarity) int {
		return cmp.Compare(b.Score, a.Score)
	})
	if len(response) > models.MaxProductSimilarities {
		response = response[:models.MaxProductSimilarities]
	}
	for i := range response {
		response[i].Rank = int16(i + 1)
	}
	return response
}
