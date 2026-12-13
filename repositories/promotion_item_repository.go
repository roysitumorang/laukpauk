package repositories

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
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

// PromotionItemRepository does CRUD on promotion_items.
type PromotionItemRepository interface {
	FindPromotionItems(
		ctx context.Context,
		request *models.PromotionItemFilter,
	) ([]*models.PromotionItem, int64, int64, error)
	FindPromotionItem(
		ctx context.Context,
		request *models.PromotionItemFilter,
	) (*models.PromotionItem, error)
	// LockPromotionItems reads the matching items in tx and locks them for an update.
	LockPromotionItems(
		ctx context.Context,
		tx pgx.Tx,
		request *models.PromotionItemFilter,
	) ([]*models.PromotionItem, error)
	CreatePromotionItem(
		ctx context.Context,
		tx pgx.Tx,
		request *models.PromotionItem,
	) (*models.PromotionItem, error)
	UpdatePromotionItem(
		ctx context.Context,
		tx pgx.Tx,
		request *models.PromotionItem,
	) (*models.PromotionItem, error)
	// AddSoldQuantity adds n (negative to give units back) to sold_quantity, in the database, never past
	// total_quantity nor below 0: ErrPromotionItemSoldOut otherwise.
	AddSoldQuantity(
		ctx context.Context,
		tx pgx.Tx,
		promotionItemID uuid.UUID,
		n int64,
	) error
	ReplaceProductPhoto(
		ctx context.Context,
		tx pgx.Tx,
		oldProductPhoto,
		newProductPhoto string,
	) error
}

type promotionItemRepository struct {
	dbRead,
	dbWrite *pgxpool.Pool
}

func NewPromotionItemRepository(
	dbRead,
	dbWrite *pgxpool.Pool,
) PromotionItemRepository {
	return &promotionItemRepository{
		dbRead:  dbRead,
		dbWrite: dbWrite,
	}
}

const promotionItemColumns = `id
	, record_status
	, promotion_id
	, product_category_id
	, product_category_name
	, product_id
	, product_name
	, product_photo
	, product_ready_stock
	, product_variant_id
	, stock_unit
	, weight_in_grams
	, base_price
	, selling_price
	, discount_type
	, discount_rate
	, discount_minimum_quantity
	, discount_amount
	, sale_price
	, promotion_discount
	, promo_price
	, description
	, max_quantity_per_buyer
	, total_quantity
	, sold_quantity
	, effective_start_date
	, effective_end_date
	, created_by
	, created_at
	, updated_by
	, updated_at
	, deleted_by
	, deleted_at
	, deletion_reason`

func scanPromotionItem(row pgx.Row, item *models.PromotionItem) error {
	return row.Scan(
		&item.ID,
		&item.RecordStatus,
		&item.PromotionID,
		&item.ProductCategoryID,
		&item.ProductCategoryName,
		&item.ProductID,
		&item.ProductName,
		&item.ProductPhoto,
		&item.ProductReadyStock,
		&item.ProductVariantID,
		&item.StockUnit,
		&item.WeightInGrams,
		&item.BasePrice,
		&item.SellingPrice,
		&item.DiscountType,
		&item.DiscountRate,
		&item.DiscountMinimumQuantity,
		&item.DiscountAmount,
		&item.SalePrice,
		&item.PromotionDiscount,
		&item.PromoPrice,
		&item.Description,
		&item.MaxQuantityPerBuyer,
		&item.TotalQuantity,
		&item.SoldQuantity,
		&item.EffectiveStartDate,
		&item.EffectiveEndDate,
		&item.CreatedBy,
		&item.CreatedAt,
		&item.UpdatedBy,
		&item.UpdatedAt,
		&item.DeletedBy,
		&item.DeletedAt,
		&item.DeletionReason,
	)
}

// promotionItemError turns the table's constraint violations into the model's errors.
func promotionItemError(err error) error {
	if pgxErr, ok := errors.AsType[*pgconn.PgError](err); ok {
		switch {
		case pgxErr.Code == pgerrcode.ExclusionViolation && pgxErr.ConstraintName == "promotion_items_no_overlap":
			return models.ErrPromotionItemOverlap
		case pgxErr.Code == pgerrcode.CheckViolation && strings.Contains(pgxErr.ConstraintName, "promo_price"):
			return models.ErrPromotionItemDiscountTooHigh
		}
	}
	return err
}

func (q *promotionItemRepository) FindPromotionItems(
	ctx context.Context,
	request *models.PromotionItemFilter,
) ([]*models.PromotionItem, int64, int64, error) {
	ctxt := "PromotionItemRepository-FindPromotionItems"
	sb := pools.BuilderPool.Get()
	defer func() {
		sb.Reset()
		pools.BuilderPool.Put(sb)
	}()
	sb.Reset()
	condition, params := q.buildCondition(request, sb)
	sb.Reset()
	_, _ = fmt.Fprintf(sb, "SELECT COUNT(1) FROM promotion_items %s", condition)
	var total int64
	if err := q.dbRead.QueryRow(ctx, sb.String(), params...).Scan(&total); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
		return nil, 0, 0, err
	}
	if total == 0 {
		return nil, 0, 0, nil
	}
	sb.Reset()
	_, _ = sb.WriteString("ORDER BY")
	sortBy := request.Sortings
	if len(sortBy) == 0 {
		sortBy = append(sortBy, models.DefaultSortBy)
	}
	for i, item := range sortBy {
		if i > 0 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " %s %s", item.Field, item.Direction)
	}
	orderBy := sb.String()
	sb.Reset()
	_, _ = fmt.Fprintf(sb, "SELECT id FROM promotion_items %s %s", condition, orderBy)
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
	// a deferred join: the page's ids first, then only their rows
	query := sb.String()
	sb.Reset()
	_, _ = fmt.Fprintf(sb, "SELECT %s FROM promotion_items JOIN (%s) USING (id) %s", promotionItemColumns, query, orderBy)
	rows, err := q.dbRead.Query(ctx, sb.String(), params...)
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrQuery")
		return nil, 0, 0, err
	}
	defer rows.Close()
	var response []*models.PromotionItem
	for rows.Next() {
		var item models.PromotionItem
		if err = scanPromotionItem(rows, &item); err != nil {
			helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
			return nil, 0, 0, err
		}
		offset++
		item.RowNo = offset
		response = append(response, &item)
	}
	if err = rows.Err(); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrErr")
		return nil, 0, 0, err
	}
	return response, total, pages, nil
}

func (q *promotionItemRepository) FindPromotionItem(
	ctx context.Context,
	request *models.PromotionItemFilter,
) (*models.PromotionItem, error) {
	ctxt := "PromotionItemRepository-FindPromotionItem"
	sb := pools.BuilderPool.Get()
	defer func() {
		sb.Reset()
		pools.BuilderPool.Put(sb)
	}()
	sb.Reset()
	condition, params := q.buildCondition(request, sb)
	sb.Reset()
	_, _ = fmt.Fprintf(sb, "SELECT %s FROM promotion_items %s LIMIT 1", promotionItemColumns, condition)
	var response models.PromotionItem
	err := scanPromotionItem(q.dbRead.QueryRow(ctx, sb.String(), params...), &response)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, models.ErrPromotionItemNotFound
	}
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
		return nil, err
	}
	return &response, nil
}

func (q *promotionItemRepository) LockPromotionItems(
	ctx context.Context,
	tx pgx.Tx,
	request *models.PromotionItemFilter,
) ([]*models.PromotionItem, error) {
	ctxt := "PromotionItemRepository-LockPromotionItems"
	sb := pools.BuilderPool.Get()
	defer func() {
		sb.Reset()
		pools.BuilderPool.Put(sb)
	}()
	sb.Reset()
	condition, params := q.buildCondition(request, sb)
	sb.Reset()
	_, _ = fmt.Fprintf(sb, "SELECT %s FROM promotion_items %s ORDER BY id FOR NO KEY UPDATE", promotionItemColumns, condition)
	rows, err := tx.Query(ctx, sb.String(), params...)
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrQuery")
		return nil, err
	}
	defer rows.Close()
	var response []*models.PromotionItem
	for rows.Next() {
		var item models.PromotionItem
		if err = scanPromotionItem(rows, &item); err != nil {
			helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
			return nil, err
		}
		response = append(response, &item)
	}
	if err = rows.Err(); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrErr")
		return nil, err
	}
	return response, nil
}

func (q *promotionItemRepository) CreatePromotionItem(
	ctx context.Context,
	tx pgx.Tx,
	request *models.PromotionItem,
) (*models.PromotionItem, error) {
	ctxt := "PromotionItemRepository-CreatePromotionItem"
	var response models.PromotionItem
	err := scanPromotionItem(
		tx.QueryRow(
			ctx,
			`INSERT INTO promotion_items (
				record_status
				, promotion_id
				, product_category_id
				, product_category_name
				, product_id
				, product_name
				, product_photo
				, product_ready_stock
				, product_variant_id
				, stock_unit
				, weight_in_grams
				, base_price
				, selling_price
				, discount_type
				, discount_rate
				, discount_minimum_quantity
				, discount_amount
				, sale_price
				, promotion_discount
				, promo_price
				, description
				, max_quantity_per_buyer
				, total_quantity
				, sold_quantity
				, effective_start_date
				, effective_end_date
				, created_by
				, created_at
				, updated_by
				, updated_at
			) VALUES (
				$1, $2, $3, $4, $5, $6, $7, $8, $9, $10,
				$11, $12, $13, $14, $15, $16, $17, $18, $19, $20,
				$21, $22, $23, 0, $24, $25, $26, $27, $28, $29
			)
			RETURNING `+promotionItemColumns,
			request.RecordStatus,
			request.PromotionID,
			request.ProductCategoryID,
			request.ProductCategoryName,
			request.ProductID,
			request.ProductName,
			request.ProductPhoto,
			request.ProductReadyStock,
			request.ProductVariantID,
			request.StockUnit,
			request.WeightInGrams,
			request.BasePrice,
			request.SellingPrice,
			request.DiscountType,
			request.DiscountRate,
			request.DiscountMinimumQuantity,
			request.DiscountAmount,
			request.SalePrice,
			request.PromotionDiscount,
			request.PromoPrice,
			request.Description,
			request.MaxQuantityPerBuyer,
			request.TotalQuantity,
			request.EffectiveStartDate,
			request.EffectiveEndDate,
			request.CreatedBy,
			request.CreatedAt,
			request.UpdatedBy,
			request.UpdatedAt,
		),
		&response,
	)
	if err != nil {
		if err = promotionItemError(err); !errors.Is(err, models.ErrPromotionItemOverlap) &&
			!errors.Is(err, models.ErrPromotionItemDiscountTooHigh) {
			helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
		}
		return nil, err
	}
	return &response, nil
}

// UpdatePromotionItem saves every column the seller, the promotion or the variant can change (not sold_quantity,
// which only AddSoldQuantity changes).
func (q *promotionItemRepository) UpdatePromotionItem(
	ctx context.Context,
	tx pgx.Tx,
	request *models.PromotionItem,
) (*models.PromotionItem, error) {
	ctxt := "PromotionItemRepository-UpdatePromotionItem"
	var response models.PromotionItem
	err := scanPromotionItem(
		tx.QueryRow(
			ctx,
			`UPDATE promotion_items SET
				record_status = $1
				, product_category_id = $2
				, product_category_name = $3
				, product_id = $4
				, product_name = $5
				, product_photo = $6
				, product_ready_stock = $7
				, stock_unit = $8
				, weight_in_grams = $9
				, base_price = $10
				, selling_price = $11
				, discount_type = $12
				, discount_rate = $13
				, discount_minimum_quantity = $14
				, discount_amount = $15
				, sale_price = $16
				, promotion_discount = $17
				, promo_price = $18
				, description = $19
				, max_quantity_per_buyer = $20
				, total_quantity = $21
				, effective_start_date = $22
				, effective_end_date = $23
				, updated_by = $24
				, updated_at = $25
				, deleted_by = $26
				, deleted_at = $27
				, deletion_reason = $28
			WHERE id = $29
			RETURNING `+promotionItemColumns,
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
			request.PromotionDiscount,
			request.PromoPrice,
			request.Description,
			request.MaxQuantityPerBuyer,
			request.TotalQuantity,
			request.EffectiveStartDate,
			request.EffectiveEndDate,
			request.UpdatedBy,
			request.UpdatedAt,
			request.DeletedBy,
			request.DeletedAt,
			request.DeletionReason,
			request.ID,
		),
		&response,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, models.ErrPromotionItemNotFound
	}
	if err != nil {
		if err = promotionItemError(err); !errors.Is(err, models.ErrPromotionItemOverlap) &&
			!errors.Is(err, models.ErrPromotionItemDiscountTooHigh) {
			helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
		}
		return nil, err
	}
	return &response, nil
}

func (q *promotionItemRepository) AddSoldQuantity(
	ctx context.Context,
	tx pgx.Tx,
	promotionItemID uuid.UUID,
	n int64,
) error {
	ctxt := "PromotionItemRepository-AddSoldQuantity"
	if n == 0 {
		return nil
	}
	tag, err := tx.Exec(
		ctx,
		`UPDATE promotion_items SET sold_quantity = sold_quantity + $1
		WHERE id = $2
			AND sold_quantity + $1 BETWEEN 0 AND total_quantity`,
		n,
		promotionItemID,
	)
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
		return err
	}
	if tag.RowsAffected() == 0 {
		return models.ErrPromotionItemSoldOut
	}
	return nil
}

func (q *promotionItemRepository) ReplaceProductPhoto(
	ctx context.Context,
	tx pgx.Tx,
	oldProductPhoto,
	newProductPhoto string,
) error {
	ctxt := "PromotionItemRepository-ReplaceProductPhoto"
	if _, err := tx.Exec(
		ctx,
		"UPDATE promotion_items SET product_photo = $1 WHERE product_photo = $2",
		newProductPhoto,
		oldProductPhoto,
	); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
		return err
	}
	return nil
}

func (q *promotionItemRepository) buildCondition(request *models.PromotionItemFilter, sb *strings.Builder) (condition string, params []any) {
	var conds []string
	in := func(column string, values []any) {
		sb.Reset()
		_, _ = fmt.Fprintf(sb, "%s IN (", column)
		for i, value := range values {
			if i > 0 {
				_, _ = sb.WriteString(",")
			}
			params = append(params, value)
			_, _ = fmt.Fprintf(sb, "$%d", len(params))
		}
		_, _ = sb.WriteString(")")
		conds = append(conds, sb.String())
	}
	toAny := func(ids []uuid.UUID) []any {
		values := make([]any, len(ids))
		for i := range ids {
			values[i] = ids[i]
		}
		return values
	}
	if len(request.PromotionItemIDs) > 0 {
		in("id", toAny(request.PromotionItemIDs))
	}
	if len(request.PromotionIDs) > 0 {
		in("promotion_id", toAny(request.PromotionIDs))
	}
	if len(request.ProductVariantIDs) > 0 {
		in("product_variant_id", toAny(request.ProductVariantIDs))
	}
	if len(request.RecordStatuses) > 0 {
		values := make([]any, len(request.RecordStatuses))
		for i := range request.RecordStatuses {
			values[i] = request.RecordStatuses[i]
		}
		in("record_status", values)
	}
	if !request.ActiveAt.IsZero() {
		params = append(params, request.ActiveAt)
		sb.Reset()
		_, _ = fmt.Fprintf(sb, "($%d BETWEEN effective_start_date AND effective_end_date)", len(params))
		conds = append(conds, sb.String())
	}
	if request.Available {
		conds = append(conds, "product_ready_stock AND sold_quantity < total_quantity")
	}
	if request.Keyword != "" {
		sb.Reset()
		_, _ = fmt.Fprintf(sb, "%%%s%%", request.Keyword)
		params = append(params, sb.String())
		sb.Reset()
		_, _ = fmt.Fprintf(sb, "product_name ILIKE $%d", len(params))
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
