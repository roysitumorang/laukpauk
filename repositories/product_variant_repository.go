package repositories

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"github.com/govalues/decimal"
	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/roysitumorang/laukpauk/helper"
	"github.com/roysitumorang/laukpauk/models"
	"github.com/roysitumorang/laukpauk/pools"
)

type ProductVariantRepository interface {
	FindProductVariants(
		ctx context.Context,
		request *models.ProductVariantFilter,
	) ([]*models.ProductVariant, int64, int64, error)
	FindProductVariant(
		ctx context.Context,
		request *models.ProductVariantFilter,
	) (*models.ProductVariant, error)
	CreateProductVariant(
		ctx context.Context,
		tx pgx.Tx,
		request *models.ProductVariant,
	) (*models.ProductVariant, error)
	UpdateProductVariant(
		ctx context.Context,
		tx pgx.Tx,
		request *models.ProductVariant,
	) (*models.ProductVariant, error)
	ReplaceProductPhoto(
		ctx context.Context,
		tx pgx.Tx,
		oldProductPhoto,
		newProductPhoto string,
	) error
}

type productVariantRepository struct {
	dbRead,
	dbWrite *pgxpool.Pool
}

func NewProductVariantRepository(
	dbRead,
	dbWrite *pgxpool.Pool,
) ProductVariantRepository {
	return &productVariantRepository{
		dbRead:  dbRead,
		dbWrite: dbWrite,
	}
}

func (q *productVariantRepository) FindProductVariants(
	ctx context.Context,
	request *models.ProductVariantFilter,
) ([]*models.ProductVariant, int64, int64, error) {
	ctxt := "ProductVariantRepository-FindProductVariants"
	sb := pools.BuilderPool.Get()
	defer func() {
		sb.Reset()
		pools.BuilderPool.Put(sb)
	}()
	sb.Reset()
	condition, params := q.buildCondition(request, sb)
	sb.Reset()
	_, _ = fmt.Fprintf(sb, "SELECT COUNT(1) FROM product_variants %s", condition)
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
	sortBy := request.Sortings
	if len(sortBy) == 0 {
		sortBy = append(sortBy, models.DefaultSortBy)
	}
	_, _ = sb.WriteString("ORDER BY")
	for i, item := range sortBy {
		if i > 0 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " %s %s", item.Field, item.Direction)
	}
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
			, product_id
			, product_name
			, product_photo
			, product_ready_stock
			, stock_unit
			, weight_in_grams
			, base_price
			, selling_price
			, discount_type
			, discount_rate
			, discount_minimum_quantity
			, discount_amount
			, sale_price
			, description
			, created_by
			, created_at
			, updated_by
			, updated_at
			, deleted_by
			, deleted_at
			, deletion_reason
		FROM product_variants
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
	var response []*models.ProductVariant
	for rows.Next() {
		var productVariant models.ProductVariant
		if err = rows.Scan(
			&productVariant.ID,
			&productVariant.RecordStatus,
			&productVariant.ProductCategoryID,
			&productVariant.ProductCategoryName,
			&productVariant.ProductID,
			&productVariant.ProductName,
			&productVariant.ProductPhoto,
			&productVariant.ProductReadyStock,
			&productVariant.StockUnit,
			&productVariant.WeightInGrams,
			&productVariant.BasePrice,
			&productVariant.SellingPrice,
			&productVariant.DiscountType,
			&productVariant.DiscountRate,
			&productVariant.DiscountMinimumQuantity,
			&productVariant.DiscountAmount,
			&productVariant.SalePrice,
			&productVariant.Description,
			&productVariant.CreatedBy,
			&productVariant.CreatedAt,
			&productVariant.UpdatedBy,
			&productVariant.UpdatedAt,
			&productVariant.DeletedBy,
			&productVariant.DeletedAt,
			&productVariant.DeletionReason,
		); err != nil {
			helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
			return nil, 0, 0, err
		}
		offset++
		productVariant.RowNo = offset
		response = append(response, (&productVariant).Populate())
	}
	if err = rows.Err(); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrErr")
		return nil, 0, 0, err
	}
	return response, total, pages, nil
}

func (q *productVariantRepository) FindProductVariant(
	ctx context.Context,
	request *models.ProductVariantFilter,
) (*models.ProductVariant, error) {
	ctxt := "ProductVariantRepository-FindProductVariant"
	sb := pools.BuilderPool.Get()
	defer func() {
		sb.Reset()
		pools.BuilderPool.Put(sb)
	}()
	sb.Reset()
	condition, params := q.buildCondition(request, sb)
	sb.Reset()
	_, _ = fmt.Fprintf(
		sb,
		`SELECT
			id
			, record_status
			, product_category_id
			, product_category_name
			, product_id
			, product_name
			, product_photo
			, product_ready_stock
			, stock_unit
			, weight_in_grams
			, base_price
			, selling_price
			, discount_type
			, discount_rate
			, discount_minimum_quantity
			, discount_amount
			, sale_price
			, description
			, created_by
			, created_at
			, updated_by
			, updated_at
			, deleted_by
			, deleted_at
			, deletion_reason
		FROM product_variants %s`,
		condition,
	)
	var response models.ProductVariant
	err := q.dbRead.QueryRow(ctx, sb.String(), params...).Scan(
		&response.ID,
		&response.RecordStatus,
		&response.ProductCategoryID,
		&response.ProductCategoryName,
		&response.ProductID,
		&response.ProductName,
		&response.ProductPhoto,
		&response.ProductReadyStock,
		&response.StockUnit,
		&response.WeightInGrams,
		&response.BasePrice,
		&response.SellingPrice,
		&response.DiscountType,
		&response.DiscountRate,
		&response.DiscountMinimumQuantity,
		&response.DiscountAmount,
		&response.SalePrice,
		&response.Description,
		&response.CreatedBy,
		&response.CreatedAt,
		&response.UpdatedBy,
		&response.UpdatedAt,
		&response.DeletedBy,
		&response.DeletedAt,
		&response.DeletionReason,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, models.ErrProductVariantNotFound
	}
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
		return nil, err
	}
	return (&response).Populate(), nil
}

func (q *productVariantRepository) CreateProductVariant(
	ctx context.Context,
	tx pgx.Tx,
	request *models.ProductVariant,
) (*models.ProductVariant, error) {
	ctxt := "ProductVariantRepository-CreateProductVariant"
	var response models.ProductVariant
	if err := tx.QueryRow(
		ctx,
		`INSERT INTO product_variants (
			record_status
			, product_category_id
			, product_category_name
			, product_id
			, product_name
			, product_photo
			, product_ready_stock
			, stock_unit
			, weight_in_grams
			, base_price
			, selling_price
			, discount_type
			, discount_rate
			, discount_minimum_quantity
			, discount_amount
			, sale_price
			, description
			, created_by
			, created_at
			, updated_by
			, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21)
		RETURNING id
			, record_status
			, product_category_id
			, product_category_name
			, product_id
			, product_name
			, product_photo
			, product_ready_stock
			, stock_unit
			, weight_in_grams
			, base_price
			, selling_price
			, discount_type
			, discount_rate
			, discount_minimum_quantity
			, discount_amount
			, sale_price
			, description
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
		request.ProductID,
		request.ProductName,
		request.ProductPhoto,
		request.ProductReadyStock,
		request.StockUnit,
		request.WeightInGrams,
		request.BasePrice,
		request.SellingPrice,
		request.DiscountType,
		request.DiscountRate,
		request.DiscountMinimumQuantity,
		request.DiscountAmount,
		request.SalePrice,
		request.Description,
		request.CreatedBy,
		request.CreatedAt,
		request.UpdatedBy,
		request.UpdatedAt,
	).Scan(
		&response.ID,
		&response.RecordStatus,
		&response.ProductCategoryID,
		&response.ProductCategoryName,
		&response.ProductID,
		&response.ProductName,
		&response.ProductPhoto,
		&response.ProductReadyStock,
		&response.StockUnit,
		&response.WeightInGrams,
		&response.BasePrice,
		&response.SellingPrice,
		&response.DiscountType,
		&response.DiscountRate,
		&response.DiscountMinimumQuantity,
		&response.DiscountAmount,
		&response.SalePrice,
		&response.Description,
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
			pgxErr.ConstraintName == "product_variants_unique_product_stock_unit_idx" {
			err = models.ErrUniqueProductVariantStockUnitViolation
		} else {
			helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
		}
		return nil, err
	}
	return (&response).Populate(), nil
}

func (q *productVariantRepository) UpdateProductVariant(
	ctx context.Context,
	tx pgx.Tx,
	request *models.ProductVariant,
) (*models.ProductVariant, error) {
	ctxt := "ProductVariantRepository-UpdateProductVariant"
	var response models.ProductVariant
	err := tx.QueryRow(
		ctx,
		`SELECT
			id
			, record_status
			, product_category_id
			, product_category_name
			, product_id
			, product_name
			, product_photo
			, product_ready_stock
			, stock_unit
			, weight_in_grams
			, base_price
			, selling_price
			, discount_type
			, discount_rate
			, discount_minimum_quantity
			, discount_amount
			, sale_price
			, description
			, created_by
			, created_at
			, updated_by
			, updated_at
			, deleted_by
			, deleted_at
			, deletion_reason
		FROM product_variants
		WHERE id = $1
		FOR UPDATE`,
		request.ID,
	).Scan(
		&response.ID,
		&response.RecordStatus,
		&response.ProductCategoryID,
		&response.ProductCategoryName,
		&response.ProductID,
		&response.ProductName,
		&response.ProductPhoto,
		&response.ProductReadyStock,
		&response.StockUnit,
		&response.WeightInGrams,
		&response.BasePrice,
		&response.SellingPrice,
		&response.DiscountType,
		&response.DiscountRate,
		&response.DiscountMinimumQuantity,
		&response.DiscountAmount,
		&response.SalePrice,
		&response.Description,
		&response.CreatedBy,
		&response.CreatedAt,
		&response.UpdatedBy,
		&response.UpdatedAt,
		&response.DeletedBy,
		&response.DeletedAt,
		&response.DeletionReason,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, models.ErrProductVariantNotFound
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
	_, _ = sb.WriteString("UPDATE product_variants SET")
	if response.RecordStatus != request.RecordStatus {
		params = append(params, request.RecordStatus)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " record_status = $%d", n)
	}
	if response.ProductCategoryID != request.ProductCategoryID {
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
	if response.ProductID != request.ProductID {
		params = append(params, request.ProductID)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " product_id = $%d", n)
	}
	if response.ProductName != request.ProductName {
		params = append(params, request.ProductName)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " product_name = $%d", n)
	}
	if response.ProductPhoto != request.ProductPhoto {
		params = append(params, request.ProductPhoto)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " product_photo = $%d", n)
	}
	if response.ProductReadyStock != request.ProductReadyStock {
		params = append(params, request.ProductReadyStock)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " product_ready_stock = $%d", n)
	}
	if response.StockUnit != request.StockUnit {
		params = append(params, request.StockUnit)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " stock_unit = $%d", n)
	}
	if response.WeightInGrams != request.WeightInGrams {
		params = append(params, request.WeightInGrams)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " weight_in_grams = $%d", n)
	}
	if response.BasePrice != request.BasePrice {
		params = append(params, request.BasePrice)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " base_price = $%d", n)
	}
	if response.SellingPrice != request.SellingPrice {
		params = append(params, request.SellingPrice)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " selling_price = $%d", n)
	}
	if response.DiscountType != request.DiscountType {
		params = append(params, request.DiscountType)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " discount_type = $%d", n)
	}
	if response.DiscountRate != request.DiscountRate {
		params = append(params, request.DiscountRate)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " discount_rate = $%d", n)
	}
	if response.DiscountMinimumQuantity != request.DiscountMinimumQuantity {
		params = append(params, request.DiscountMinimumQuantity)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " discount_minimum_quantity = $%d", n)
	}
	if response.DiscountAmount != request.DiscountAmount {
		params = append(params, request.DiscountAmount)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " discount_amount = $%d", n)
	}
	if response.SalePrice != request.SalePrice {
		params = append(params, request.SalePrice)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " sale_price = $%d", n)
	}
	if response.Description != request.Description {
		params = append(params, request.Description)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " description = $%d", n)
	}
	if len(params) == 0 {
		return (&response).Populate(), nil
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
			*response.DeletedBy != *request.DeletedBy) {
		params = append(params, request.DeletedBy)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " deleted_by = $%d", n)
	}
	if (response.DeletedAt == nil && request.DeletedAt != nil) ||
		(response.DeletedAt != nil && request.DeletedAt == nil) ||
		(response.DeletedAt != nil && request.DeletedAt != nil &&
			*response.DeletedAt != *request.DeletedAt) {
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
			, product_id
			, product_name
			, product_photo
			, product_ready_stock
			, stock_unit
			, weight_in_grams
			, base_price
			, selling_price
			, discount_type
			, discount_rate
			, discount_minimum_quantity
			, discount_amount
			, sale_price
			, description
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
		&response.ProductID,
		&response.ProductName,
		&response.ProductPhoto,
		&response.ProductReadyStock,
		&response.StockUnit,
		&response.WeightInGrams,
		&response.BasePrice,
		&response.SellingPrice,
		&response.DiscountType,
		&response.DiscountRate,
		&response.DiscountMinimumQuantity,
		&response.DiscountAmount,
		&response.SalePrice,
		&response.Description,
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
			pgxErr.ConstraintName == "product_variants_unique_product_stock_unit_idx" {
			err = models.ErrUniqueProductVariantStockUnitViolation
		} else {
			helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
		}
		return nil, err
	}
	return (&response).Populate(), nil
}

func (q *productVariantRepository) ReplaceProductPhoto(
	ctx context.Context,
	tx pgx.Tx,
	oldProductPhoto,
	newProductPhoto string,
) error {
	ctxt := "ProductVariantRepository-ReplaceProductPhoto"
	if oldProductPhoto == newProductPhoto {
		return nil
	}
	_, err := tx.Exec(
		ctx,
		`UPDATE product_variants SET
			product_photo = $1
		WHERE product_photo = $2`,
		newProductPhoto,
		oldProductPhoto,
	)
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
	}
	return err
}

func (q *productVariantRepository) buildCondition(request *models.ProductVariantFilter, sb *strings.Builder) (condition string, params []any) {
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
		_, _ = sb.WriteString("product_id IN (")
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
	if len(request.ProductVariantIDs) > 0 {
		sb.Reset()
		_, _ = sb.WriteString("id IN (")
		for i, productVariantID := range request.ProductVariantIDs {
			params = append(params, productVariantID)
			if i > 0 {
				_, _ = sb.WriteString(",")
			}
			_, _ = fmt.Fprintf(sb, "$%d", len(params))
		}
		_, _ = sb.WriteString(")")
		conds = append(conds, sb.String())
	}
	if len(request.ExcludedProductVariantIDs) > 0 {
		sb.Reset()
		_, _ = sb.WriteString("id NOT IN (")
		for i, excludedProductVariantID := range request.ExcludedProductVariantIDs {
			params = append(params, excludedProductVariantID)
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
	if len(request.StockUnits) > 0 {
		sb.Reset()
		for i, stockUnit := range request.StockUnits {
			params = append(params, stockUnit)
			if i > 0 {
				_, _ = sb.WriteString(",")
			}
			_, _ = fmt.Fprintf(sb, "$%d", len(params))
		}
		placeholders := sb.String()
		sb.Reset()
		_, _ = fmt.Fprintf(sb, "stock_unit IN (%s)", placeholders)
		conds = append(conds, sb.String())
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
