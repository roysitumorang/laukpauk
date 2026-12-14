package repositories

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"uuid"

	"github.com/govalues/decimal"
	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/roysitumorang/laukpauk/helper"
	"github.com/roysitumorang/laukpauk/models"
	"github.com/roysitumorang/laukpauk/pools"
)

// likeEscaper escapes the wildcards of a LIKE pattern (the default escape character is \)
var likeEscaper = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

type ProductRepository interface {
	// FindProductsSimilarByWords answers up to limit active, ready products other than the product, scored by how
	// alike their names are (pg_trgm similarity), how well their words match the name's (full-text rank, 0 to 1) and
	// models.SimilarProductsCategoryBonus for the same category; the best first (the PostgreSQL source of similar
	// products)
	FindProductsSimilarByWords(
		ctx context.Context,
		product *models.Product,
		limit int,
	) ([]*models.ScoredProductID, error)
	// FindProductsToEmbed answers up to limit active products whose text changed since they were last embedded (or
	// never were), with their EmbeddingTextHash
	FindProductsToEmbed(
		ctx context.Context,
		limit int64,
	) ([]*models.Product, error)
	// MarkProductEmbedded records that the text of hash embeddingTextHash was embedded
	MarkProductEmbedded(
		ctx context.Context,
		tx pgx.Tx,
		productID uuid.UUID,
		embeddingTextHash string,
	) error
	// ResetProductEmbeddings marks every product to embed again (another model)
	ResetProductEmbeddings(
		ctx context.Context,
	) (int64, error)
	// SetProductsPopularity sets Orders30Days of the products in orders (product → orders) and 0 of every other
	SetProductsPopularity(
		ctx context.Context,
		tx pgx.Tx,
		orders map[uuid.UUID]int64,
	) error
	// FindActiveProductCategoryIDs answers the category of every active product
	FindActiveProductCategoryIDs(
		ctx context.Context,
	) (map[uuid.UUID]uuid.UUID, error)
	FindProducts(
		ctx context.Context,
		request *models.ProductFilter,
	) ([]*models.Product, int64, int64, error)
	InfiniteScrollProducts(
		ctx context.Context,
		request *models.ProductFilter,
	) ([]*models.Product, int64, error)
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

type productRepository struct {
	dbRead,
	dbWrite *pgxpool.Pool
}

func NewProductRepository(
	dbRead,
	dbWrite *pgxpool.Pool,
) ProductRepository {
	return &productRepository{
		dbRead:  dbRead,
		dbWrite: dbWrite,
	}
}

func (q *productRepository) FindProducts(
	ctx context.Context,
	request *models.ProductFilter,
) ([]*models.Product, int64, int64, error) {
	ctxt := "ProductRepository-FindProducts"
	sb := pools.BuilderPool.Get()
	defer func() {
		sb.Reset()
		pools.BuilderPool.Put(sb)
	}()
	sb.Reset()
	condition, rank, params := q.buildCondition(request, sb)
	sb.Reset()
	_, _ = fmt.Fprintf(sb, "SELECT COUNT(1) FROM products %s", condition)
	query := sb.String()
	var total int64
	err := q.dbRead.QueryRow(ctx, query, params...).Scan(&total)
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
		return nil, 0, 0, err
	}
	if total == 0 {
		return nil, 0, 0, nil
	}
	query = strings.ReplaceAll(
		query,
		"COUNT(1)",
		"id",
	)
	sb.Reset()
	_, _ = sb.WriteString("ORDER BY")
	q.writeSortings(request.Sortings, rank, personalBoost(request), sb)
	orderBy := sb.String()
	sb.Reset()
	_, _ = fmt.Fprintf(sb, "%s %s", query, orderBy)
	pages := int64(1)
	var offset int64
	if request.Limit > 0 {
		totalDecimal, err := decimal.New(total, 0)
		if err != nil {
			helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrNew")
			return nil, 0, 0, err
		}
		perPageDecimal, err := decimal.New(request.Limit, 0)
		if err != nil {
			helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrNew")
			return nil, 0, 0, err
		}
		pagesDecimal, err := totalDecimal.Quo(perPageDecimal)
		if err != nil {
			helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrQuo")
			return nil, 0, 0, err
		}
		pages, _, _ = pagesDecimal.Ceil(0).Int64(0)
		offset = request.Page * request.Limit
		_, _ = fmt.Fprintf(sb, " LIMIT %d OFFSET %d", request.Limit, offset)
	}
	query = sb.String()
	sb.Reset()
	_, _ = fmt.Fprintf(
		sb,
		`SELECT
			id
			, record_status
			, product_category_id
			, product_category_name
			, name
			, photo
			, description
			, ready_stock
			, pinned
			, hits
			, lowest_selling_price
			, orders_30_days
			, created_by
			, created_at
			, updated_by
			, updated_at
			, deleted_by
			, deleted_at
			, deletion_reason
		FROM products
		JOIN (%s) USING (id) %s`,
		query,
		orderBy,
	)
	rows, err := q.dbRead.Query(ctx, sb.String(), params...)
	if errors.Is(err, pgx.ErrNoRows) {
		err = nil
	}
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrQuery")
		return nil, 0, 0, err
	}
	defer rows.Close()
	var response []*models.Product
	for rows.Next() {
		var product models.Product
		if err = rows.Scan(
			&product.ID,
			&product.RecordStatus,
			&product.ProductCategoryID,
			&product.ProductCategoryName,
			&product.Name,
			&product.Photo,
			&product.Description,
			&product.ReadyStock,
			&product.Pinned,
			&product.Hits,
			&product.LowestSellingPrice,
			&product.Orders30Days,
			&product.CreatedBy,
			&product.CreatedAt,
			&product.UpdatedBy,
			&product.UpdatedAt,
			&product.DeletedBy,
			&product.DeletedAt,
			&product.DeletionReason,
		); err != nil {
			helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
			return nil, 0, 0, err
		}
		offset++
		product.RowNo = offset
		response = append(response, (&product).Populate())
	}
	if err = rows.Err(); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrErr")
		return nil, 0, 0, err
	}
	return response, total, pages, nil
}

func (q *productRepository) InfiniteScrollProducts(
	ctx context.Context,
	request *models.ProductFilter,
) ([]*models.Product, int64, error) {
	ctxt := "ProductRepository-InfiniteScrollProducts"
	sb := pools.BuilderPool.Get()
	defer func() {
		sb.Reset()
		pools.BuilderPool.Put(sb)
	}()
	sb.Reset()
	condition, rank, params := q.buildCondition(request, sb)
	sb.Reset()
	_, _ = fmt.Fprintf(sb, "SELECT COUNT(1) FROM products %s", condition)
	query := sb.String()
	var total int64
	err := q.dbRead.QueryRow(ctx, query, params...).Scan(&total)
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
		return nil, 0, err
	}
	if total == 0 ||
		(request.NextRowNo != nil &&
			(*request.NextRowNo < 0 || *request.NextRowNo > total)) {
		return nil, 0, err
	}
	sb.Reset()
	_, _ = sb.WriteString("WITH p AS (SELECT ROW_NUMBER() OVER (ORDER BY")
	q.writeSortings(request.Sortings, rank, personalBoost(request), sb)
	// a deferred join: the rows are numbered and the page taken over ids only, then only the page's rows are read
	_, _ = fmt.Fprintf(sb, ") AS rn, id FROM products %s), page AS (SELECT rn, id FROM p", condition)
	if request.NextRowNo != nil {
		params = append(params, request.NextRowNo)
		_, _ = fmt.Fprintf(sb, " WHERE rn >= $%d", len(params))
	}
	params = append(params, request.Limit)
	_, _ = fmt.Fprintf(sb, " ORDER BY rn FETCH FIRST $%d ROWS ONLY)", len(params))
	_, _ = sb.WriteString(`
		SELECT
			page.rn
			, id
			, record_status
			, product_category_id
			, product_category_name
			, name
			, photo
			, description
			, ready_stock
			, pinned
			, hits
			, lowest_selling_price
			, orders_30_days
			, created_by
			, created_at
			, updated_by
			, updated_at
			, deleted_by
			, deleted_at
			, deletion_reason
		FROM products
		JOIN page USING (id)
		ORDER BY page.rn`)
	rows, err := q.dbRead.Query(ctx, sb.String(), params...)
	if errors.Is(err, pgx.ErrNoRows) {
		err = nil
	}
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrQuery")
		return nil, 0, err
	}
	defer rows.Close()
	var response []*models.Product
	for rows.Next() {
		var product models.Product
		if err = rows.Scan(
			&product.RowNo,
			&product.ID,
			&product.RecordStatus,
			&product.ProductCategoryID,
			&product.ProductCategoryName,
			&product.Name,
			&product.Photo,
			&product.Description,
			&product.ReadyStock,
			&product.Pinned,
			&product.Hits,
			&product.LowestSellingPrice,
			&product.Orders30Days,
			&product.CreatedBy,
			&product.CreatedAt,
			&product.UpdatedBy,
			&product.UpdatedAt,
			&product.DeletedBy,
			&product.DeletedAt,
			&product.DeletionReason,
		); err != nil {
			helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
			return nil, 0, err
		}
		response = append(response, (&product).Populate())
	}
	if err = rows.Err(); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrErr")
		return nil, 0, err
	}
	var nextRowNo int64
	if request.Limit > 0 && len(response) == int(request.Limit) {
		nextRowNo = response[len(response)-1].RowNo + 1
	}
	return response, nextRowNo, nil
}

func (q *productRepository) FindProduct(
	ctx context.Context,
	request *models.ProductFilter,
) (*models.Product, error) {
	ctxt := "ProductRepository-FindProduct"
	sb := pools.BuilderPool.Get()
	defer func() {
		sb.Reset()
		pools.BuilderPool.Put(sb)
	}()
	sb.Reset()
	condition, _, params := q.buildCondition(request, sb)
	sb.Reset()
	_, _ = fmt.Fprintf(
		sb,
		`SELECT
			id
			, record_status
			, product_category_id
			, product_category_name
			, name
			, photo
			, description
			, ready_stock
			, pinned
			, hits
			, lowest_selling_price
			, orders_30_days
			, created_by
			, created_at
			, updated_by
			, updated_at
			, deleted_by
			, deleted_at
			, deletion_reason
		FROM products %s`,
		condition,
	)
	var response models.Product
	err := q.dbRead.QueryRow(ctx, sb.String(), params...).Scan(
		&response.ID,
		&response.RecordStatus,
		&response.ProductCategoryID,
		&response.ProductCategoryName,
		&response.Name,
		&response.Photo,
		&response.Description,
		&response.ReadyStock,
		&response.Pinned,
		&response.Hits,
		&response.LowestSellingPrice,
		&response.Orders30Days,
		&response.CreatedBy,
		&response.CreatedAt,
		&response.UpdatedBy,
		&response.UpdatedAt,
		&response.DeletedBy,
		&response.DeletedAt,
		&response.DeletionReason,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, models.ErrProductNotFound
	}
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
		return nil, err
	}
	return (&response).Populate(), nil
}

func (q *productRepository) CreateProduct(
	ctx context.Context,
	tx pgx.Tx,
	request *models.Product,
) (*models.Product, error) {
	ctxt := "ProductRepository-CreateProduct"
	var response models.Product
	if err := tx.QueryRow(
		ctx,
		`INSERT INTO products (
			record_status
			, product_category_id
			, product_category_name
			, name
			, photo
			, description
			, ready_stock
			, pinned
			, hits
			, lowest_selling_price
			, created_by
			, created_at
			, updated_by
			, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
		RETURNING id
			, record_status
			, product_category_id
			, product_category_name
			, name
			, photo
			, description
			, ready_stock
			, pinned
			, hits
			, lowest_selling_price
			, orders_30_days
			, created_by
			, created_at
			, updated_by
			, updated_at
			, deleted_by
			, deleted_at
			, deletion_reason`,
		request.RecordStatus,
		request.ProductCategoryID,
		request.ProductCategoryName,
		request.Name,
		request.Photo,
		request.Description,
		request.ReadyStock,
		request.Pinned,
		request.Hits,
		request.LowestSellingPrice,
		request.CreatedBy,
		request.CreatedAt,
		request.UpdatedBy,
		request.UpdatedAt,
	).Scan(
		&response.ID,
		&response.RecordStatus,
		&response.ProductCategoryID,
		&response.ProductCategoryName,
		&response.Name,
		&response.Photo,
		&response.Description,
		&response.ReadyStock,
		&response.Pinned,
		&response.Hits,
		&response.LowestSellingPrice,
		&response.Orders30Days,
		&response.CreatedBy,
		&response.CreatedAt,
		&response.UpdatedBy,
		&response.UpdatedAt,
		&response.DeletedBy,
		&response.DeletedAt,
		&response.DeletionReason,
	); err != nil {
		if pgxErr, ok := errors.AsType[*pgconn.PgError](err); ok &&
			pgxErr.Code == pgerrcode.UniqueViolation &&
			pgxErr.ConstraintName == "products_unique_name_idx" {
			err = models.ErrUniqueProductNameViolation
		} else {
			helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
		}
		return nil, err
	}
	return (&response).Populate(), nil
}

func (q *productRepository) UpdateProduct(
	ctx context.Context,
	tx pgx.Tx,
	request *models.Product,
) (*models.Product, error) {
	ctxt := "ProductRepository-UpdateProduct"
	var response models.Product
	err := tx.QueryRow(
		ctx,
		`SELECT
			id
			, record_status
			, product_category_id
			, product_category_name
			, name
			, photo
			, description
			, ready_stock
			, pinned
			, hits
			, lowest_selling_price
			, orders_30_days
			, created_by
			, created_at
			, updated_by
			, updated_at
			, deleted_by
			, deleted_at
			, deletion_reason
		FROM products
		WHERE id = $1
		FOR UPDATE`,
		request.ID,
	).Scan(
		&response.ID,
		&response.RecordStatus,
		&response.ProductCategoryID,
		&response.ProductCategoryName,
		&response.Name,
		&response.Photo,
		&response.Description,
		&response.ReadyStock,
		&response.Pinned,
		&response.Hits,
		&response.LowestSellingPrice,
		&response.Orders30Days,
		&response.CreatedBy,
		&response.CreatedAt,
		&response.UpdatedBy,
		&response.UpdatedAt,
		&response.DeletedBy,
		&response.DeletedAt,
		&response.DeletionReason,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, models.ErrProductNotFound
	}
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
		return nil, err
	}
	var params []any
	var n int
	sb := pools.BuilderPool.Get()
	defer func() {
		sb.Reset()
		pools.BuilderPool.Put(sb)
	}()
	sb.Reset()
	_, _ = sb.WriteString("UPDATE products SET")
	if response.RecordStatus != request.RecordStatus {
		params = append(params, request.RecordStatus)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " record_status = $%d", n)
	}
	if response.ProductCategoryID.Compare(request.ProductCategoryID) != 0 {
		params = append(params, request.ProductCategoryID)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " product_category_id = $%d", n)
	}
	if response.ProductCategoryName != request.ProductCategoryName {
		params = append(params, request.ProductCategoryName)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " product_category_name = $%d", n)
	}
	if response.Name != request.Name {
		params = append(params, request.Name)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " name = $%d", n)
	}
	if response.Photo != request.Photo {
		params = append(params, request.Photo)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " photo = $%d", n)
	}
	if response.Description != request.Description {
		params = append(params, request.Description)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " description = $%d", n)
	}
	if response.ReadyStock != request.ReadyStock {
		params = append(params, request.ReadyStock)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " ready_stock = $%d", n)
	}
	if response.Pinned != request.Pinned {
		params = append(params, request.Pinned)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " pinned = $%d", n)
	}
	if response.Hits != request.Hits {
		params = append(params, request.Hits)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " hits = $%d", n)
	}
	if response.LowestSellingPrice != request.LowestSellingPrice {
		params = append(params, request.LowestSellingPrice)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " lowest_selling_price = $%d", n)
	}
	if len(params) == 0 {
		return &response, nil
	}
	if response.UpdatedBy.Compare(request.UpdatedBy) != 0 {
		params = append(params, request.UpdatedBy)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " updated_by = $%d", n)
	}
	if !response.UpdatedAt.Equal(request.UpdatedAt.Time) {
		params = append(params, request.UpdatedAt)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " updated_at = $%d", n)
	}
	if (response.DeletedBy == nil && request.DeletedBy != nil) ||
		(response.DeletedBy != nil && request.DeletedBy == nil) ||
		(response.DeletedBy != nil && request.DeletedBy != nil &&
			response.DeletedBy.Compare(*request.DeletedBy) != 0) {
		params = append(params, request.DeletedBy)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " deleted_by = $%d", n)
	}
	if (response.DeletedAt == nil && request.DeletedAt != nil) ||
		(response.DeletedAt != nil && request.DeletedAt == nil) ||
		(response.DeletedAt != nil && request.DeletedAt != nil &&
			!response.DeletedAt.Equal(request.DeletedAt.Time)) {
		params = append(params, request.DeletedAt)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " deleted_at = $%d", n)
	}
	if (response.DeletionReason == nil && request.DeletionReason != nil) ||
		(response.DeletionReason != nil && request.DeletionReason == nil) ||
		(response.DeletionReason != nil && request.DeletionReason != nil &&
			*response.DeletionReason != *request.DeletionReason) {
		params = append(params, request.DeletionReason)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " deletion_reason = $%d", n)
	}
	params = append(params, request.ID)
	_, _ = fmt.Fprintf(
		sb,
		` WHERE id = $%d
		RETURNING id
			, record_status
			, product_category_id
			, product_category_name
			, name
			, photo
			, description
			, ready_stock
			, pinned
			, hits
			, lowest_selling_price
			, orders_30_days
			, created_by
			, created_at
			, updated_by
			, updated_at
			, deleted_by
			, deleted_at
			, deletion_reason`,
		len(params),
	)
	if err = tx.QueryRow(ctx, sb.String(), params...).Scan(
		&response.ID,
		&response.RecordStatus,
		&response.ProductCategoryID,
		&response.ProductCategoryName,
		&response.Name,
		&response.Photo,
		&response.Description,
		&response.ReadyStock,
		&response.Pinned,
		&response.Hits,
		&response.LowestSellingPrice,
		&response.Orders30Days,
		&response.CreatedBy,
		&response.CreatedAt,
		&response.UpdatedBy,
		&response.UpdatedAt,
		&response.DeletedBy,
		&response.DeletedAt,
		&response.DeletionReason,
	); err != nil {
		if pgxErr, ok := errors.AsType[*pgconn.PgError](err); ok &&
			pgxErr.Code == pgerrcode.UniqueViolation &&
			pgxErr.ConstraintName == "products_unique_name_idx" {
			err = models.ErrUniqueProductNameViolation
		} else {
			helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
		}
		return nil, err
	}
	return (&response).Populate(), nil
}

func (q *productRepository) SaveProduct(
	ctx context.Context,
	tx pgx.Tx,
	request *models.Product,
) (*models.Product, error) {
	if request.New() {
		return q.CreateProduct(ctx, tx, request)
	}
	return q.UpdateProduct(ctx, tx, request)
}

func (q *productRepository) ReplacePhoto(
	ctx context.Context,
	tx pgx.Tx,
	oldPhoto,
	newPhoto string,
) error {
	ctxt := "ProductRepository-ReplacePhoto"
	if oldPhoto == newPhoto {
		return nil
	}
	_, err := tx.Exec(
		ctx,
		`UPDATE products SET
			photo = $1
		WHERE photo = $2`,
		newPhoto,
		oldPhoto,
	)
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
	}
	return err
}

// writeSortings writes the ORDER BY items of sortBy (id desc when empty). relevance ranks a keyword's best matches
// first (rank), then products in stock, pinned, most bought lately and most viewed; a signed-in buyer's boost (see personalBoost) adds
// to rank, or orders by itself without a keyword. Without either, relevance is skipped.
func (q *productRepository) writeSortings(sortBy []models.Sorting, rank, boost string, sb *strings.Builder) {
	var n int
	for _, item := range sortBy {
		if item.Field == models.SortingFieldRelevance {
			if rank == "" && boost == "" {
				continue
			}
			if n > 0 {
				_, _ = sb.WriteString(",")
			}
			switch {
			case rank != "" && boost != "":
				_, _ = fmt.Fprintf(sb, " (%s + %s) DESC, ready_stock DESC, pinned DESC, orders_30_days DESC, hits DESC", rank, boost)
			case rank != "":
				_, _ = fmt.Fprintf(sb, " %s DESC, ready_stock DESC, pinned DESC, orders_30_days DESC, hits DESC", rank)
			default:
				_, _ = fmt.Fprintf(sb, " %s DESC", boost)
			}
			n++
			continue
		}
		if n > 0 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " %s %s", item.Field, item.Direction)
		n++
	}
	if n == 0 {
		_, _ = fmt.Fprintf(sb, " %s %s", models.DefaultSortBy.Field, models.DefaultSortBy.Direction)
	} else {
		// a stable order across pages when the sortings tie
		_, _ = fmt.Fprintf(sb, ", id %s", models.DefaultSortBy.Direction)
	}
}

// personalBoost is the expression lifting a signed-in buyer's familiar products (models.PurchasedProductBoost and
// the others), empty without any. The ids are written into the statement, not passed as params: the COUNT(1)
// query, which has no ORDER BY, shares the params.
func personalBoost(request *models.ProductFilter) string {
	var sb strings.Builder
	term := func(column string, ids []uuid.UUID, boost float64) {
		if len(ids) == 0 {
			return
		}
		if sb.Len() > 0 {
			_, _ = sb.WriteString(" + ")
		}
		_, _ = fmt.Fprintf(&sb, "CASE WHEN %s IN (", column)
		for i, id := range ids {
			if i > 0 {
				_, _ = sb.WriteString(",")
			}
			// a parsed uuid prints as hex and hyphens only
			_, _ = fmt.Fprintf(&sb, "'%s'::uuid", id.String())
		}
		_, _ = fmt.Fprintf(&sb, ") THEN %g ELSE 0 END", boost)
	}
	term("id", request.PurchasedProductIDs, models.PurchasedProductBoost)
	term("id", request.ViewedProductIDs, models.ViewedProductBoost)
	term("product_category_id", request.FamiliarCategoryIDs, models.FamiliarCategoryBoost)
	if sb.Len() == 0 {
		return ""
	}
	return "(" + sb.String() + ")"
}

// buildCondition returns the WHERE clause of request, its params and, for a keyword, the expression ranking the matches
// (see writeSortings)
func (q *productRepository) buildCondition(request *models.ProductFilter, sb *strings.Builder) (condition, rank string, params []any) {
	var conds []string
	if len(request.ProductCategoryIDs) > 0 {
		sb.Reset()
		_, _ = sb.WriteString("product_category_id IN (")
		for i, productCategoryID := range request.ProductCategoryIDs {
			params = append(params, productCategoryID)
			if i > 0 {
				_, _ = sb.WriteString(",")
			}
			_, _ = fmt.Fprintf(sb, "$%d", len(params))
		}
		_, _ = sb.WriteString(")")
		conds = append(conds, sb.String())
	}
	if len(request.ProductIDs) > 0 {
		sb.Reset()
		_, _ = sb.WriteString("id IN (")
		for i, productID := range request.ProductIDs {
			params = append(params, productID)
			if i > 0 {
				_, _ = sb.WriteString(",")
			}
			_, _ = fmt.Fprintf(sb, "$%d", len(params))
		}
		_, _ = sb.WriteString(")")
		conds = append(conds, sb.String())
	}
	if len(request.ExcludedProductIDs) > 0 {
		sb.Reset()
		_, _ = sb.WriteString("id NOT IN (")
		for i, excludedProductID := range request.ExcludedProductIDs {
			params = append(params, excludedProductID)
			if i > 0 {
				_, _ = sb.WriteString(",")
			}
			_, _ = fmt.Fprintf(sb, "$%d", len(params))
		}
		_, _ = sb.WriteString(")")
		conds = append(conds, sb.String())
	}
	if len(request.RecordStatuses) > 0 {
		sb.Reset()
		_, _ = sb.WriteString("record_status IN (")
		for i, recordStatus := range request.RecordStatuses {
			params = append(params, recordStatus)
			if i > 0 {
				_, _ = sb.WriteString(",")
			}
			_, _ = fmt.Fprintf(sb, "$%d", len(params))
		}
		_, _ = sb.WriteString(")")
		conds = append(conds, sb.String())
	}
	if len(request.Names) > 0 {
		sb.Reset()
		for i, name := range request.Names {
			params = append(params, name)
			if i > 0 {
				_, _ = sb.WriteString(",")
			}
			_, _ = fmt.Fprintf(sb, "$%d", len(params))
		}
		placeholders := sb.String()
		sb.Reset()
		_, _ = fmt.Fprintf(sb, "name IN (%s)", placeholders)
		conds = append(conds, sb.String())
	}
	if request.ReadyStock != nil {
		if *request.ReadyStock {
			conds = append(conds, "ready_stock")
		} else {
			conds = append(conds, "NOT ready_stock")
		}
	}
	if keyword := models.NormalizeProductKeyword(request.Keyword); keyword != "" {
		// a product matches by its words (name, category and description, stemmed for Indonesian), by a word of its
		// name starting with a keyword, or by a word one typo away (models.ProductKeywordTypoPatterns: "bayem" finds
		// "Bayam", "bayam" no longer finds "Ayam"); see the products search columns. The
		// keyword's variants (synonyms) match by words and parts of names too.
		keywords := []string{keyword}
		for _, variant := range request.KeywordVariants {
			if variant = models.NormalizeProductKeyword(variant); variant != "" && !slices.Contains(keywords, variant) {
				keywords = append(keywords, variant)
			}
		}
		prefixes := make([]string, len(keywords))
		for i, item := range keywords {
			prefixes[i] = likeEscaper.Replace(item) + "%"
		}
		// a word of the name starting with a keyword ("ayam" not inside "bayam"), and a word one typo away from the
		// typed keyword's (an empty array matches nothing)
		wordStarts := models.ProductKeywordWordStarts(keywords)
		typos := models.ProductKeywordTypoPatterns(keyword)
		if typos == nil {
			typos = []string{}
		}
		sb.Reset()
		for i, item := range keywords {
			params = append(params, item)
			if i > 0 {
				_, _ = sb.WriteString(" || ")
			}
			_, _ = fmt.Fprintf(sb, "websearch_to_tsquery('indonesian', $%d::text)", len(params))
		}
		tsquery := sb.String()
		k := len(params) - len(keywords) + 1
		params = append(params, keywords, prefixes, wordStarts, typos)
		n := len(params) - 1
		sb.Reset()
		_, _ = fmt.Fprintf(
			sb,
			// the exact and prefix arrays are redundant with the word starts here, but every param must appear in the
			// statement for its type (COUNT(1) runs this condition without the rank)
			`(search_vector @@ (%[1]s)
				OR search_name = ANY ($%[4]d::text[])
				OR search_name LIKE ANY ($%[5]d::text[])
				OR search_name ~ ANY ($%[2]d::text[])
				OR search_name ~ ANY ($%[3]d::text[]))`,
			tsquery,
			n,
			n+1,
			n-2,
			n-1,
		)
		conds = append(conds, sb.String())
		sb.Reset()
		// the name first (equal, then starting with, then with a word starting with a keyword), then the word matches
		// weighted name > category > description, then the closeness in spelling to the keyword typed
		_, _ = fmt.Fprintf(
			sb,
			`(CASE
				WHEN search_name = ANY ($%[1]d::text[]) THEN 3
				WHEN search_name LIKE ANY ($%[2]d::text[]) THEN 2
				WHEN search_name ~ ANY ($%[3]d::text[]) THEN 1
				ELSE 0
			END
			+ ts_rank(search_vector, %[4]s)
			+ word_similarity($%[5]d::text, search_name))`,
			n-2,
			n-1,
			n,
			tsquery,
			k,
		)
		rank = sb.String()
	}
	if len(conds) > 0 {
		sb.Reset()
		_, _ = sb.WriteString("WHERE")
		for i, cond := range conds {
			if i > 0 {
				_, _ = sb.WriteString(" AND")
			}
			_, _ = fmt.Fprintf(sb, " %s", cond)
		}
		condition = sb.String()
	}
	return
}

func (q *productRepository) FindProductsToEmbed(
	ctx context.Context,
	limit int64,
) ([]*models.Product, error) {
	ctxt := "ProductRepository-FindProductsToEmbed"
	rows, err := q.dbRead.Query(
		ctx,
		`SELECT
			id
			, product_category_id
			, product_category_name
			, name
			, description
			, embedding_text_hash
		FROM products
		WHERE embedded_text_hash <> embedding_text_hash
			AND record_status = $1
		ORDER BY id
		LIMIT $2`,
		models.RecordStatusActive,
		limit,
	)
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrQuery")
		return nil, err
	}
	defer rows.Close()
	var response []*models.Product
	for rows.Next() {
		var product models.Product
		if err = rows.Scan(
			&product.ID,
			&product.ProductCategoryID,
			&product.ProductCategoryName,
			&product.Name,
			&product.Description,
			&product.EmbeddingTextHash,
		); err != nil {
			helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
			return nil, err
		}
		response = append(response, &product)
	}
	if err = rows.Err(); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrErr")
		return nil, err
	}
	return response, nil
}

func (q *productRepository) MarkProductEmbedded(
	ctx context.Context,
	tx pgx.Tx,
	productID uuid.UUID,
	embeddingTextHash string,
) error {
	ctxt := "ProductRepository-MarkProductEmbedded"
	if _, err := tx.Exec(
		ctx,
		"UPDATE products SET embedded_text_hash = $1 WHERE id = $2",
		embeddingTextHash,
		productID,
	); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
		return err
	}
	return nil
}

func (q *productRepository) ResetProductEmbeddings(
	ctx context.Context,
) (int64, error) {
	ctxt := "ProductRepository-ResetProductEmbeddings"
	tag, err := q.dbWrite.Exec(ctx, "UPDATE products SET embedded_text_hash = '' WHERE embedded_text_hash <> ''")
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
		return 0, err
	}
	return tag.RowsAffected(), nil
}

func (q *productRepository) FindActiveProductCategoryIDs(
	ctx context.Context,
) (map[uuid.UUID]uuid.UUID, error) {
	ctxt := "ProductRepository-FindActiveProductCategoryIDs"
	rows, err := q.dbRead.Query(
		ctx,
		"SELECT id, product_category_id FROM products WHERE record_status = $1",
		models.RecordStatusActive,
	)
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrQuery")
		return nil, err
	}
	defer rows.Close()
	response := map[uuid.UUID]uuid.UUID{}
	for rows.Next() {
		var productID, productCategoryID uuid.UUID
		if err = rows.Scan(&productID, &productCategoryID); err != nil {
			helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
			return nil, err
		}
		response[productID] = productCategoryID
	}
	if err = rows.Err(); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrErr")
		return nil, err
	}
	return response, nil
}

func (q *productRepository) SetProductsPopularity(
	ctx context.Context,
	tx pgx.Tx,
	orders map[uuid.UUID]int64,
) error {
	ctxt := "ProductRepository-SetProductsPopularity"
	if _, err := tx.Exec(ctx, "UPDATE products SET orders_30_days = 0 WHERE orders_30_days <> 0"); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
		return err
	}
	if len(orders) == 0 {
		return nil
	}
	var sb strings.Builder
	_, _ = sb.WriteString("UPDATE products SET orders_30_days = v.orders FROM (VALUES ")
	params := make([]any, 0, len(orders)*2)
	for productID, count := range orders {
		if len(params) > 0 {
			_, _ = sb.WriteString(", ")
		}
		params = append(params, productID, count)
		_, _ = fmt.Fprintf(&sb, "($%d::uuid, $%d::bigint)", len(params)-1, len(params))
	}
	_, _ = sb.WriteString(") AS v (id, orders) WHERE products.id = v.id")
	if _, err := tx.Exec(ctx, sb.String(), params...); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
		return err
	}
	return nil
}

func (q *productRepository) FindProductsSimilarByWords(
	ctx context.Context,
	product *models.Product,
	limit int,
) ([]*models.ScoredProductID, error) {
	ctxt := "ProductRepository-FindProductsSimilarByWords"
	// $3: any word of the name; empty, nothing matches by words (to_tsquery('') matches nothing)
	rows, err := q.dbRead.Query(
		ctx,
		`SELECT
			id
			, similarity(search_name, lower($2::text COLLATE "C"))
				+ ts_rank(search_vector, to_tsquery('indonesian', $3), 32)
				+ CASE WHEN product_category_id = $4 THEN $5::float8 ELSE 0 END
		FROM products
		WHERE record_status = $6
			AND ready_stock
			AND id <> $1
			AND (
				search_name % lower($2::text COLLATE "C")
				OR search_vector @@ to_tsquery('indonesian', $3)
				OR product_category_id = $4
			)
		ORDER BY 2 DESC, id
		LIMIT $7`,
		product.ID,
		product.Name,
		models.SimilarProductsTsQuery(product.Name),
		product.ProductCategoryID,
		models.SimilarProductsCategoryBonus,
		models.RecordStatusActive,
		limit,
	)
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrQuery")
		return nil, err
	}
	defer rows.Close()
	var response []*models.ScoredProductID
	for rows.Next() {
		var candidate models.ScoredProductID
		if err = rows.Scan(&candidate.ProductID, &candidate.Score); err != nil {
			helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
			return nil, err
		}
		response = append(response, &candidate)
	}
	if err = rows.Err(); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrRows")
		return nil, err
	}
	return response, nil
}
