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
	"github.com/roysitumorang/laukpauk/helper"
	"github.com/roysitumorang/laukpauk/models"
	"github.com/roysitumorang/laukpauk/repositories"
)

type ProductService interface {
	RecordProductView(
		ctx context.Context,
		userID,
		productID uuid.UUID,
	) error
	FindViewedProducts(
		ctx context.Context,
		userID uuid.UUID,
		limit int64,
	) ([]*models.Product, error)
	FindPurchasedProducts(
		ctx context.Context,
		userID uuid.UUID,
		limit int64,
	) ([]*models.Product, error)
	ClearProductViews(
		ctx context.Context,
		userID uuid.UUID,
	) error
	CleanUpProductViews(ctx context.Context) (int64, error)
	RefreshPopularity(ctx context.Context) (int, error)
	RefreshProductPairs(ctx context.Context) (int, error)
	FindBoughtTogether(
		ctx context.Context,
		productIDs ...uuid.UUID,
	) ([]*models.Product, error)
	FindForYou(
		ctx context.Context,
		userID uuid.UUID,
		limit int64,
	) ([]*models.Product, error)
	Personalize(
		ctx context.Context,
		request *models.ProductFilter,
		userID uuid.UUID,
	) error
	FindSimilarProducts(
		ctx context.Context,
		product *models.Product,
	) ([]*models.Product, error)
	FindProducts(
		ctx context.Context,
		request *models.ProductFilter,
	) ([]*models.Product, *models.Pagination, error)
	InfiniteScrollProducts(
		ctx context.Context,
		request *models.ProductFilter,
	) (*models.InfiniteScroll, error)
	FindProduct(
		ctx context.Context,
		request *models.ProductFilter,
	) (*models.Product, error)
	CreateProduct(
		ctx context.Context,
		tx pgx.Tx,
		request *models.Product,
	) (*models.Product, error)
	UpdateProduct(
		ctx context.Context,
		tx pgx.Tx,
		request *models.Product,
	) (*models.Product, error)
	SaveProduct(
		ctx context.Context,
		tx pgx.Tx,
		request *models.Product,
	) (*models.Product, error)
	ReplacePhoto(
		ctx context.Context,
		tx pgx.Tx,
		oldPhoto,
		newPhoto string,
	) error
}

type productService struct {
	productRepository          repositories.ProductRepository
	searchSynonymRepository    repositories.SearchSynonymRepository
	productEmbeddingRepository repositories.ProductEmbeddingRepository
	productHistoryRepository   repositories.ProductHistoryRepository
	transactionRepository      repositories.TransactionRepository
	productPairRepository      repositories.ProductPairRepository
	// env SIMILAR_PRODUCTS_SOURCE: where "Produk Serupa" comes from (models.SimilarProductsSourceEmbedding...)
	similarProductsSource string
}

func NewProductService(
	productRepository repositories.ProductRepository,
	searchSynonymRepository repositories.SearchSynonymRepository,
	productEmbeddingRepository repositories.ProductEmbeddingRepository,
	productHistoryRepository repositories.ProductHistoryRepository,
	transactionRepository repositories.TransactionRepository,
	productPairRepository repositories.ProductPairRepository,
	similarProductsSource string,
) ProductService {
	return &productService{
		similarProductsSource:      similarProductsSource,
		productRepository:          productRepository,
		searchSynonymRepository:    searchSynonymRepository,
		productEmbeddingRepository: productEmbeddingRepository,
		productHistoryRepository:   productHistoryRepository,
		transactionRepository:      transactionRepository,
		productPairRepository:      productPairRepository,
	}
}

// RefreshProductPairs recomputes "Sering dibeli bersamaan" from the orders completed in the last
// models.ProductPairWindowDays (daily); it answers how many products have pairs
func (q *productService) RefreshProductPairs(ctx context.Context) (int, error) {
	ctxt := "ProductService-RefreshProductPairs"
	since := models.NanoTime{Time: time.Now().AddDate(0, 0, -models.ProductPairWindowDays)}
	counts, err := q.transactionRepository.CountProductPairs(ctx, since, models.MinProductPairOrders)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCountProductPairs")
		return 0, err
	}
	orders, err := q.transactionRepository.CountProductOrders(ctx, since)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCountProductOrders")
		return 0, err
	}
	pairs := models.RankProductPairs(counts, orders)
	tx, err := repositories.BeginTx(ctx)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrBeginTx")
		return 0, err
	}
	defer func() {
		if errRollback := tx.Rollback(ctx); errRollback != nil && !errors.Is(errRollback, pgx.ErrTxClosed) {
			helper.Log(ctx, slog.LevelError, errRollback.Error(), ctxt, "ErrRollback")
		}
	}()
	if err = q.productPairRepository.ReplaceProductPairs(ctx, tx, pairs); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrReplaceProductPairs")
		return 0, err
	}
	if err = tx.Commit(ctx); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCommit")
		return 0, err
	}
	return len(pairs), nil
}

// FindForYou answers up to limit active, ready-stock products for the signed-in buyer's "Untuk Anda" (see
// models.ForYouSeedLimit): paired with or similar to what they bought and viewed, then the most bought lately; never
// a product among their seeds
func (q *productService) FindForYou(
	ctx context.Context,
	userID uuid.UUID,
	limit int64,
) ([]*models.Product, error) {
	ctxt := "ProductService-FindForYou"
	purchased, err := q.productHistoryRepository.FindPurchasedProductIDs(ctx, userID, models.ForYouSeedLimit)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindPurchasedProductIDs")
		return nil, err
	}
	viewed, err := q.productHistoryRepository.FindViewedProductIDs(ctx, userID, models.ForYouSeedLimit)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindViewedProductIDs")
		return nil, err
	}
	seeds := slices.Clone(purchased)
	for _, productID := range viewed {
		if !slices.Contains(seeds, productID) {
			seeds = append(seeds, productID)
		}
	}
	scores := map[uuid.UUID]float64{}
	var order []uuid.UUID
	add := func(productID uuid.UUID, score float64) {
		if slices.Contains(seeds, productID) {
			return
		}
		if _, ok := scores[productID]; !ok {
			order = append(order, productID)
		}
		scores[productID] += score
	}
	pairs, err := q.productPairRepository.FindProductPairs(ctx, purchased...)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindProductPairs")
		return nil, err
	}
	for _, pair := range pairs {
		add(pair.PairedProductID, models.ForYouPairWeight*pair.Score)
	}
	similarities, err := q.productEmbeddingRepository.FindProductSimilarities(ctx, seeds...)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindProductSimilarities")
		return nil, err
	}
	for _, similarity := range similarities {
		add(similarity.SimilarProductID, models.ForYouSimilarWeight*(1-float64(similarity.Rank-1)/models.MaxProductSimilarities))
	}
	slices.SortStableFunc(order, func(a, b uuid.UUID) int {
		return cmp.Compare(scores[b], scores[a])
	})
	var response []*models.Product
	if len(order) > 0 {
		products, _, _, err := q.productRepository.FindProducts(
			ctx,
			models.NewProductFilter().
				WithRecordStatuses(models.RecordStatusActive).
				WithReadyStock(new(true)).
				WithProductIDs(order...),
		)
		if err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindProducts")
			return nil, err
		}
		byID := make(map[uuid.UUID]*models.Product, len(products))
		for _, product := range products {
			byID[product.ID] = product
		}
		for _, productID := range order {
			if product, ok := byID[productID]; ok && int64(len(response)) < limit {
				response = append(response, product)
			}
		}
	}
	if int64(len(response)) < limit {
		// the most bought lately (then the newest) fill the rest
		excludedIDs := slices.Clone(seeds)
		for _, product := range response {
			excludedIDs = append(excludedIDs, product.ID)
		}
		filter := models.NewProductFilter().
			WithRecordStatuses(models.RecordStatusActive).
			WithReadyStock(new(true)).
			WithSortings(models.Sorting{Field: models.SortingFieldOrders30Days, Direction: models.SortingDirectionDesc}).
			WithLimit(limit - int64(len(response)))
		if len(excludedIDs) > 0 {
			filter.WithExcludedProductIDs(excludedIDs...)
		}
		popular, _, _, err := q.productRepository.FindProducts(ctx, filter)
		if err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindProducts")
			return nil, err
		}
		response = append(response, popular...)
	}
	return response, nil
}

// FindBoughtTogether answers up to models.BoughtTogetherLimit active, ready-stock products often bought with
// productIDs (the product detail: one; the cart: its products), best first: the scores of a product paired with
// several of them add up, and productIDs themselves are left out
func (q *productService) FindBoughtTogether(
	ctx context.Context,
	productIDs ...uuid.UUID,
) ([]*models.Product, error) {
	ctxt := "ProductService-FindBoughtTogether"
	pairs, err := q.productPairRepository.FindProductPairs(ctx, productIDs...)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindProductPairs")
		return nil, err
	}
	scores := map[uuid.UUID]float64{}
	var order []uuid.UUID
	for _, pair := range pairs {
		if slices.Contains(productIDs, pair.PairedProductID) {
			continue
		}
		if _, ok := scores[pair.PairedProductID]; !ok {
			order = append(order, pair.PairedProductID)
		}
		scores[pair.PairedProductID] += pair.Score
	}
	if len(order) == 0 {
		return nil, nil
	}
	slices.SortStableFunc(order, func(a, b uuid.UUID) int {
		return cmp.Compare(scores[b], scores[a])
	})
	products, _, _, err := q.productRepository.FindProducts(
		ctx,
		models.NewProductFilter().
			WithRecordStatuses(models.RecordStatusActive).
			WithReadyStock(new(true)).
			WithProductIDs(order...),
	)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindProducts")
		return nil, err
	}
	byID := make(map[uuid.UUID]*models.Product, len(products))
	for _, product := range products {
		byID[product.ID] = product
	}
	var response []*models.Product
	for _, productID := range order {
		if product, ok := byID[productID]; ok && len(response) < models.BoughtTogetherLimit {
			response = append(response, product)
		}
	}
	return response, nil
}

// RefreshPopularity sets every product's Orders30Days: the transactions completed in the last
// models.PopularityWindowDays holding it (daily); it answers how many products have any
func (q *productService) RefreshPopularity(ctx context.Context) (int, error) {
	ctxt := "ProductService-RefreshPopularity"
	orders, err := q.transactionRepository.CountProductOrders(
		ctx,
		models.NanoTime{Time: time.Now().AddDate(0, 0, -models.PopularityWindowDays)},
	)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCountProductOrders")
		return 0, err
	}
	tx, err := repositories.BeginTx(ctx)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrBeginTx")
		return 0, err
	}
	defer func() {
		if errRollback := tx.Rollback(ctx); errRollback != nil && !errors.Is(errRollback, pgx.ErrTxClosed) {
			helper.Log(ctx, slog.LevelError, errRollback.Error(), ctxt, "ErrRollback")
		}
	}()
	if err = q.productRepository.SetProductsPopularity(ctx, tx, orders); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrSetProductsPopularity")
		return 0, err
	}
	if err = tx.Commit(ctx); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCommit")
		return 0, err
	}
	return len(orders), nil
}

func (q *productService) RecordProductView(
	ctx context.Context,
	userID,
	productID uuid.UUID,
) error {
	ctxt := "ProductService-RecordProductView"
	err := q.productHistoryRepository.RecordProductView(ctx, userID, productID, models.NanoTime{Time: time.Now()})
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrRecordProductView")
	}
	return err
}

// FindViewedProducts answers the active products userID viewed, last viewed first ("Terakhir dilihat")
func (q *productService) FindViewedProducts(
	ctx context.Context,
	userID uuid.UUID,
	limit int64,
) ([]*models.Product, error) {
	ctxt := "ProductService-FindViewedProducts"
	productIDs, err := q.productHistoryRepository.FindViewedProductIDs(ctx, userID, limit)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindViewedProductIDs")
		return nil, err
	}
	return q.activeProductsInOrder(ctx, productIDs)
}

// FindPurchasedProducts answers the active products userID bought in completed orders, last bought first ("Beli lagi")
func (q *productService) FindPurchasedProducts(
	ctx context.Context,
	userID uuid.UUID,
	limit int64,
) ([]*models.Product, error) {
	ctxt := "ProductService-FindPurchasedProducts"
	productIDs, err := q.productHistoryRepository.FindPurchasedProductIDs(ctx, userID, limit)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindPurchasedProductIDs")
		return nil, err
	}
	return q.activeProductsInOrder(ctx, productIDs)
}

// Personalize lifts the signed-in buyer's familiar products in request's order: the last bought and viewed products
// (models.PersonalizationHistoryLimit of each) and their categories
func (q *productService) Personalize(
	ctx context.Context,
	request *models.ProductFilter,
	userID uuid.UUID,
) error {
	ctxt := "ProductService-Personalize"
	purchased, err := q.productHistoryRepository.FindPurchasedProductIDs(ctx, userID, models.PersonalizationHistoryLimit)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindPurchasedProductIDs")
		return err
	}
	viewed, err := q.productHistoryRepository.FindViewedProductIDs(ctx, userID, models.PersonalizationHistoryLimit)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindViewedProductIDs")
		return err
	}
	if len(purchased) == 0 && len(viewed) == 0 {
		return nil
	}
	familiar, _, _, err := q.productRepository.FindProducts(
		ctx,
		models.NewProductFilter().
			WithRecordStatuses(models.RecordStatusActive).
			WithProductIDs(append(slices.Clone(purchased), viewed...)...),
	)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindProducts")
		return err
	}
	var categoryIDs []uuid.UUID
	for _, product := range familiar {
		if !slices.Contains(categoryIDs, product.ProductCategoryID) {
			categoryIDs = append(categoryIDs, product.ProductCategoryID)
		}
	}
	request.WithPersonalization(purchased, viewed, categoryIDs)
	return nil
}

// activeProductsInOrder answers the active ones of productIDs, in their order
func (q *productService) activeProductsInOrder(
	ctx context.Context,
	productIDs []uuid.UUID,
) ([]*models.Product, error) {
	ctxt := "ProductService-activeProductsInOrder"
	if len(productIDs) == 0 {
		return nil, nil
	}
	products, _, _, err := q.productRepository.FindProducts(
		ctx,
		models.NewProductFilter().
			WithRecordStatuses(models.RecordStatusActive).
			WithProductIDs(productIDs...),
	)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindProducts")
		return nil, err
	}
	byID := make(map[uuid.UUID]*models.Product, len(products))
	for _, product := range products {
		byID[product.ID] = product
	}
	response := make([]*models.Product, 0, len(products))
	for _, productID := range productIDs {
		if product, ok := byID[productID]; ok {
			response = append(response, product)
		}
	}
	return response, nil
}

func (q *productService) ClearProductViews(
	ctx context.Context,
	userID uuid.UUID,
) error {
	ctxt := "ProductService-ClearProductViews"
	if _, err := q.productHistoryRepository.DeleteUserProductViews(ctx, nil, userID); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrDeleteUserProductViews")
		return err
	}
	return nil
}

// CleanUpProductViews deletes the views not repeated for models.ProductViewRetentionMonths (daily)
func (q *productService) CleanUpProductViews(ctx context.Context) (int64, error) {
	ctxt := "ProductService-CleanUpProductViews"
	count, err := q.productHistoryRepository.DeleteProductViewsBefore(
		ctx,
		models.NanoTime{Time: time.Now().AddDate(0, -models.ProductViewRetentionMonths, 0)},
	)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrDeleteProductViewsBefore")
	}
	return count, err
}

// FindSimilarProducts answers up to models.SimilarProductsLimit active, ready-stock products for the detail of
// product ("Produk Serupa"): its similar products (product_similarities) in their order, then, when fewer, the newest
// of its category
func (q *productService) FindSimilarProducts(
	ctx context.Context,
	product *models.Product,
) ([]*models.Product, error) {
	ctxt := "ProductService-FindSimilarProducts"
	// by SIMILAR_PRODUCTS_SOURCE; the same category tops up what they find, and is all the category source shows
	var similarIDs []uuid.UUID
	switch q.similarProductsSource {
	case models.SimilarProductsSourcePostgres:
		byWords, err := q.productRepository.FindProductsSimilarByWords(ctx, product, models.SimilarProductsCandidates)
		if err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindProductsSimilarByWords")
			return nil, err
		}
		pairs, err := q.productPairRepository.FindProductPairs(ctx, product.ID)
		if err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindProductPairs")
			return nil, err
		}
		similarIDs = models.RankSimilarProducts(product.ID, byWords, pairs)
	case models.SimilarProductsSourceCategory:
	default:
		var err error
		if similarIDs, err = q.productEmbeddingRepository.FindSimilarProductIDs(ctx, product.ID); err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindSimilarProductIDs")
			return nil, err
		}
	}
	var response []*models.Product
	if len(similarIDs) > 0 {
		similar, _, _, err := q.productRepository.FindProducts(
			ctx,
			models.NewProductFilter().
				WithRecordStatuses(models.RecordStatusActive).
				WithReadyStock(new(true)).
				WithProductIDs(similarIDs...),
		)
		if err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindProducts")
			return nil, err
		}
		byID := make(map[uuid.UUID]*models.Product, len(similar))
		for _, item := range similar {
			byID[item.ID] = item
		}
		for _, similarID := range similarIDs {
			if item, ok := byID[similarID]; ok && len(response) < models.SimilarProductsLimit {
				response = append(response, item)
			}
		}
	}
	if len(response) < models.SimilarProductsLimit {
		excludedIDs := []uuid.UUID{product.ID}
		for _, item := range response {
			excludedIDs = append(excludedIDs, item.ID)
		}
		sameCategory, _, _, err := q.productRepository.FindProducts(
			ctx,
			models.NewProductFilter().
				WithRecordStatuses(models.RecordStatusActive).
				WithReadyStock(new(true)).
				WithProductCategoryIDs(product.ProductCategoryID).
				WithExcludedProductIDs(excludedIDs...).
				WithLimit(int64(models.SimilarProductsLimit-len(response))),
		)
		if err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindProducts")
			return nil, err
		}
		response = append(response, sameCategory...)
	}
	return response, nil
}

// withKeywordVariants adds the synonyms of the request's keyword (see models.ProductKeywordVariants)
func (q *productService) withKeywordVariants(
	ctx context.Context,
	request *models.ProductFilter,
) error {
	ctxt := "ProductService-withKeywordVariants"
	keyword := models.NormalizeProductKeyword(request.Keyword)
	if keyword == "" {
		return nil
	}
	groups, _, _, err := q.searchSynonymRepository.FindSearchSynonyms(
		ctx,
		models.NewSearchSynonymFilter().
			WithWords(models.ProductKeywordPhrases(keyword)...),
	)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindSearchSynonyms")
		return err
	}
	request.WithKeywordVariants(models.ProductKeywordVariants(keyword, groups)...)
	return nil
}

func (q *productService) FindProducts(
	ctx context.Context,
	request *models.ProductFilter,
) ([]*models.Product, *models.Pagination, error) {
	ctxt := "ProductService-FindProducts"
	if err := q.withKeywordVariants(ctx, request); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrWithKeywordVariants")
		return nil, nil, err
	}
	products, total, pages, err := q.productRepository.FindProducts(ctx, request)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindProducts")
		return nil, nil, err
	}
	n := len(products)
	rows := make([]*models.Product, n)
	if n > 0 {
		copy(rows, products)
	}
	pagination, err := models.NewPagination(
		total,
		pages,
		request.Limit,
		request.Page,
		request.PaginationURL,
		request.UrlValues,
	)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrNewPagination")
		return nil, nil, err
	}
	return rows, pagination, nil
}

func (q *productService) InfiniteScrollProducts(
	ctx context.Context,
	request *models.ProductFilter,
) (*models.InfiniteScroll, error) {
	ctxt := "ProductService-InfiniteScrollProducts"
	if err := q.withKeywordVariants(ctx, request); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrWithKeywordVariants")
		return nil, err
	}
	products, nextRowNo, err := q.productRepository.InfiniteScrollProducts(ctx, request)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrInfiniteScrollProducts")
		return nil, err
	}
	rows := make([]any, len(products))
	for i := range products {
		rows[i] = products[i]
	}
	infiniteScroll, err := models.NewInfiniteScroll(
		request.Limit,
		nextRowNo,
		request.PaginationURL,
		request.UrlValues,
		rows,
	)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrNewInfiniteScroll")
		return nil, err
	}
	return infiniteScroll, nil
}

func (q *productService) FindProduct(
	ctx context.Context,
	request *models.ProductFilter,
) (*models.Product, error) {
	ctxt := "ProductService-FindProduct"
	response, err := q.productRepository.FindProduct(ctx, request)
	if err != nil && !errors.Is(err, models.ErrProductNotFound) {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindProduct")
	}
	return response, err
}

func (q *productService) CreateProduct(
	ctx context.Context,
	tx pgx.Tx,
	request *models.Product,
) (*models.Product, error) {
	ctxt := "ProductService-CreateProduct"
	response, err := q.productRepository.CreateProduct(ctx, tx, request)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCreateProduct")
	}
	return response, err
}

func (q *productService) UpdateProduct(
	ctx context.Context,
	tx pgx.Tx,
	request *models.Product,
) (*models.Product, error) {
	ctxt := "ProductService-UpdateProduct"
	response, err := q.productRepository.UpdateProduct(ctx, tx, request)
	if err != nil && !errors.Is(err, models.ErrProductNotFound) {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrUpdateProduct")
	}
	return response, err
}

func (q *productService) SaveProduct(
	ctx context.Context,
	tx pgx.Tx,
	request *models.Product,
) (*models.Product, error) {
	ctxt := "ProductService-SaveProduct"
	response, err := q.productRepository.SaveProduct(ctx, tx, request)
	if err != nil && !errors.Is(err, models.ErrProductNotFound) {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrSaveProduct")
	}
	return response, err
}

func (q *productService) ReplacePhoto(
	ctx context.Context,
	tx pgx.Tx,
	oldPhoto,
	newPhoto string,
) error {
	ctxt := "ProductService-ReplacePhoto"
	err := q.productRepository.ReplacePhoto(ctx, tx, oldPhoto, newPhoto)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrReplacePhoto")
	}
	return err
}
