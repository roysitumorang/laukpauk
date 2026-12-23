package repositories

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"uuid"

	"github.com/govalues/decimal"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/roysitumorang/laukpauk/helper"
	"github.com/roysitumorang/laukpauk/models"
	"github.com/roysitumorang/laukpauk/pools"
)

type CartRepository interface {
	FindCarts(
		ctx context.Context,
		request *models.CartFilter,
	) ([]*models.Cart, int64, int64, error)
	FindCart(
		ctx context.Context,
		request *models.CartFilter,
	) (*models.Cart, error)
	SaveCart(
		ctx context.Context,
		tx pgx.Tx,
		request *models.Cart,
	) (*models.Cart, error)
}

type cartRepository struct {
	dbRead,
	dbWrite *pgxpool.Pool
}

func NewCartRepository(
	dbRead,
	dbWrite *pgxpool.Pool,
) CartRepository {
	return &cartRepository{
		dbRead:  dbRead,
		dbWrite: dbWrite,
	}
}

func (q *cartRepository) FindCarts(
	ctx context.Context,
	request *models.CartFilter,
) ([]*models.Cart, int64, int64, error) {
	ctxt := "CartRepository-FindCarts"
	sb := pools.BuilderPool.Get()
	defer func() {
		sb.Reset()
		pools.BuilderPool.Put(sb)
	}()
	sb.Reset()
	condition, params := q.buildCondition(request, sb)
	sb.Reset()
	_, _ = fmt.Fprintf(sb, "SELECT COUNT(1) FROM carts %s", condition)
	query := sb.String()
	var total int64
	err := q.dbRead.QueryRow(ctx, query, params...).Scan(&total)
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
		return nil, 0, 0, helper.Unexpected(err)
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
			return nil, 0, 0, helper.Unexpected(err)
		}
		perPageDecimal, err := decimal.New(request.Limit, 0)
		if err != nil {
			helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrNew")
			return nil, 0, 0, helper.Unexpected(err)
		}
		pagesDecimal, err := totalDecimal.Quo(perPageDecimal)
		if err != nil {
			helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrQuo")
			return nil, 0, 0, helper.Unexpected(err)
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
			, user_id
			, deleted_user_id
			, gift_id
			, created_at
			, updated_at
		FROM carts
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
		return nil, 0, 0, helper.Unexpected(err)
	}
	defer rows.Close()
	var (
		response []*models.Cart
		cartIDs  []uuid.UUID
	)
	sb.Reset()
	_, _ = sb.WriteString(
		`SELECT
			id
			, cart_id
			, product_variant_id
			, product_category_id
			, product_category_name
			, product_id
			, product_name
			, product_photo
			, product_ready_stock
			, stock_unit
			, cost_price
			, selling_price
			, discount_type
			, discount_rate
			, discount_minimum_quantity
			, discount_amount
			, sale_price
			, description
			, quantity
			, note
			, created_at
			, updated_at
		FROM cart_items
		WHERE cart_id = ANY($1)
		ORDER BY id`,
	)
	mapCartIDs := map[uuid.UUID]int{}
	for rows.Next() {
		var cart models.Cart
		if err = rows.Scan(
			&cart.ID,
			&cart.UserID,
			&cart.DeletedUserID,
			&cart.GiftID,
			&cart.CreatedAt,
			&cart.UpdatedAt,
		); err != nil {
			helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
			return nil, 0, 0, helper.Unexpected(err)
		}
		offset++
		cart.RowNo = offset
		response = append(response, &cart)
		mapCartIDs[cart.ID] = len(response) - 1
		cartIDs = append(cartIDs, cart.ID)
	}
	if err = rows.Err(); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrErr")
		return nil, 0, 0, helper.Unexpected(err)
	}
	if len(cartIDs) == 0 {
		return response, total, pages, nil
	}
	rows, err = q.dbRead.Query(ctx, sb.String(), cartIDs)
	if errors.Is(err, pgx.ErrNoRows) {
		err = nil
	}
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrQuery")
		return nil, 0, 0, helper.Unexpected(err)
	}
	defer rows.Close()
	for rows.Next() {
		var cartItem models.CartItem
		if err = rows.Scan(
			&cartItem.ID,
			&cartItem.CartID,
			&cartItem.ProductVariantID,
			&cartItem.ProductCategoryID,
			&cartItem.ProductCategoryName,
			&cartItem.ProductID,
			&cartItem.ProductName,
			&cartItem.ProductPhoto,
			&cartItem.ProductReadyStock,
			&cartItem.StockUnit,
			&cartItem.CostPrice,
			&cartItem.SellingPrice,
			&cartItem.DiscountType,
			&cartItem.DiscountRate,
			&cartItem.DiscountMinimumQuantity,
			&cartItem.DiscountAmount,
			&cartItem.SalePrice,
			&cartItem.Description,
			&cartItem.Quantity,
			&cartItem.Note,
			&cartItem.CreatedAt,
			&cartItem.UpdatedAt,
		); err != nil {
			helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
			return nil, 0, 0, helper.Unexpected(err)
		}
		i := mapCartIDs[cartItem.CartID]
		cart := response[i]
		cart.Quantity += cartItem.Quantity
		cart.Items = append(cart.Items, &cartItem)
		response[i] = cart
	}
	if err = rows.Err(); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrErr")
		return nil, 0, 0, helper.Unexpected(err)
	}
	return response, total, pages, nil
}

func (q *cartRepository) FindCart(
	ctx context.Context,
	request *models.CartFilter,
) (*models.Cart, error) {
	ctxt := "CartRepository-FindCart"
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
			, user_id
			, deleted_user_id
			, gift_id
			, created_at
			, updated_at
		FROM carts %s`,
		condition,
	)
	var response models.Cart
	err := q.dbRead.QueryRow(ctx, sb.String(), params...).Scan(
		&response.ID,
		&response.UserID,
		&response.DeletedUserID,
		&response.GiftID,
		&response.CreatedAt,
		&response.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return &response, models.ErrCartNotFound
	}
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
		return &response, helper.Unexpected(err)
	}
	rows, err := q.dbRead.Query(
		ctx,
		`SELECT
			id
			, cart_id
			, product_variant_id
			, product_category_id
			, product_category_name
			, product_id
			, product_name
			, product_photo
			, product_ready_stock
			, stock_unit
			, cost_price
			, selling_price
			, discount_type
			, discount_rate
			, discount_minimum_quantity
			, discount_amount
			, sale_price
			, description
			, quantity
			, note
			, created_at
			, updated_at
		FROM cart_items
		WHERE cart_id = $1
		ORDER BY id`,
		response.ID,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		err = nil
	}
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrQuery")
		return &response, helper.Unexpected(err)
	}
	defer rows.Close()
	for rows.Next() {
		var cartItem models.CartItem
		if err = rows.Scan(
			&cartItem.ID,
			&cartItem.CartID,
			&cartItem.ProductVariantID,
			&cartItem.ProductCategoryID,
			&cartItem.ProductCategoryName,
			&cartItem.ProductID,
			&cartItem.ProductName,
			&cartItem.ProductPhoto,
			&cartItem.ProductReadyStock,
			&cartItem.StockUnit,
			&cartItem.CostPrice,
			&cartItem.SellingPrice,
			&cartItem.DiscountType,
			&cartItem.DiscountRate,
			&cartItem.DiscountMinimumQuantity,
			&cartItem.DiscountAmount,
			&cartItem.SalePrice,
			&cartItem.Description,
			&cartItem.Quantity,
			&cartItem.Note,
			&cartItem.CreatedAt,
			&cartItem.UpdatedAt,
		); err != nil {
			helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
			return &response, helper.Unexpected(err)
		}
		response.Items = append(response.Items, &cartItem)
		response.Quantity += cartItem.Quantity
	}
	if err = rows.Err(); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrErr")
		return &response, helper.Unexpected(err)
	}
	return &response, nil
}

func (q *cartRepository) SaveCart(
	ctx context.Context,
	tx pgx.Tx,
	request *models.Cart,
) (*models.Cart, error) {
	ctxt := "CartRepository-SaveCart"
	var (
		response models.Cart
		buyerID  uuid.UUID
	)
	if request.UserID != nil {
		buyerID = *request.UserID
	} else if request.DeletedUserID != nil {
		buyerID = *request.DeletedUserID
	}
	err := tx.QueryRow(
		ctx,
		`SELECT
			id
			, user_id
			, deleted_user_id
			, gift_id
			, created_at
			, updated_at
		FROM carts
		WHERE id = $1 AND user_id = $2
		FOR UPDATE`,
		request.ID,
		buyerID,
	).Scan(
		&response.ID,
		&response.UserID,
		&response.DeletedUserID,
		&response.GiftID,
		&response.CreatedAt,
		&response.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		err = nil
	}
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
		return &response, helper.Unexpected(err)
	}
	var row pgx.Row
	if response.ID.Compare(uuid.Nil()) == 0 {
		row = tx.QueryRow(
			ctx,
			`INSERT INTO carts (
				user_id
				, gift_id
				, created_at
				, updated_at
			) VALUES ($1, $2, $3, $4)
			ON CONFLICT (user_id) DO UPDATE SET
				user_id = EXCLUDED.user_id
				, gift_id = EXCLUDED.gift_id
			RETURNING id
				, user_id
				, deleted_user_id
				, gift_id
				, created_at
				, updated_at`,
			request.UserID,
			request.GiftID,
			request.CreatedAt,
			request.UpdatedAt,
		)
	} else {
		row = tx.QueryRow(
			ctx,
			`UPDATE carts SET
				user_id = $1
				, deleted_user_id = $2
				, gift_id = $3
				, updated_at = $4
			WHERE id = $5
			RETURNING id
				, user_id
				, deleted_user_id
				, gift_id
				, created_at
				, updated_at`,
			request.UserID,
			request.DeletedUserID,
			request.GiftID,
			request.UpdatedAt,
			request.ID,
		)
	}
	if err = row.Scan(
		&response.ID,
		&response.UserID,
		&response.DeletedUserID,
		&response.GiftID,
		&response.CreatedAt,
		&response.UpdatedAt,
	); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
		return &response, helper.Unexpected(err)
	}
	// not nil: a nil slice is sent as NULL, and NOT (id = ANY(NULL)) would keep every row
	cartItemIDs := []uuid.UUID{}
	sb := pools.BuilderPool.Get()
	defer func() {
		sb.Reset()
		pools.BuilderPool.Put(sb)
	}()
	sb.Reset()
	_, _ = sb.WriteString(
		`INSERT INTO cart_items (
			cart_id
			, product_variant_id
			, product_category_id
			, product_category_name
			, product_id
			, product_name
			, product_photo
			, product_ready_stock
			, stock_unit
			, cost_price
			, selling_price
			, discount_type
			, discount_rate
			, discount_minimum_quantity
			, discount_amount
			, sale_price
			, description
			, quantity
			, note
			, created_at
			, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10
			, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20
			, $21
		) ON CONFLICT (cart_id, product_variant_id) DO UPDATE SET
			product_category_id = $3
			, product_category_name = $4
			, product_id = $5
			, product_name = $6
			, product_photo = $7
			, product_ready_stock = $8
			, stock_unit = $9
			, cost_price = $10
			, selling_price = $11
			, discount_type = $12
			, discount_rate = $13
			, discount_minimum_quantity = $14
			, discount_amount = $15
			, sale_price = $16
			, description = $17
			, quantity = $18
			, note = $19
			, updated_at = $21
		RETURNING id
			, cart_id
			, product_variant_id
			, product_category_id
			, product_category_name
			, product_id
			, product_name
			, product_photo
			, product_ready_stock
			, stock_unit
			, cost_price
			, selling_price
			, discount_type
			, discount_rate
			, discount_minimum_quantity
			, discount_amount
			, sale_price
			, description
			, quantity
			, note
			, created_at
			, updated_at`,
	)
	for _, oldCartItem := range request.Items {
		if oldCartItem.Quantity < 1 {
			continue
		}
		var newCartItem models.CartItem
		if err = tx.QueryRow(
			ctx,
			sb.String(),
			response.ID,
			oldCartItem.ProductVariantID,
			oldCartItem.ProductCategoryID,
			oldCartItem.ProductCategoryName,
			oldCartItem.ProductID,
			oldCartItem.ProductName,
			oldCartItem.ProductPhoto,
			oldCartItem.ProductReadyStock,
			oldCartItem.StockUnit,
			oldCartItem.CostPrice,
			oldCartItem.SellingPrice,
			oldCartItem.DiscountType,
			oldCartItem.DiscountRate,
			oldCartItem.DiscountMinimumQuantity,
			oldCartItem.DiscountAmount,
			oldCartItem.SalePrice,
			oldCartItem.Description,
			oldCartItem.Quantity,
			oldCartItem.Note,
			oldCartItem.CreatedAt,
			oldCartItem.UpdatedAt,
		).Scan(
			&newCartItem.ID,
			&newCartItem.CartID,
			&newCartItem.ProductVariantID,
			&newCartItem.ProductCategoryID,
			&newCartItem.ProductCategoryName,
			&newCartItem.ProductID,
			&newCartItem.ProductName,
			&newCartItem.ProductPhoto,
			&newCartItem.ProductReadyStock,
			&newCartItem.StockUnit,
			&newCartItem.CostPrice,
			&newCartItem.SellingPrice,
			&newCartItem.DiscountType,
			&newCartItem.DiscountRate,
			&newCartItem.DiscountMinimumQuantity,
			&newCartItem.DiscountAmount,
			&newCartItem.SalePrice,
			&newCartItem.Description,
			&newCartItem.Quantity,
			&newCartItem.Note,
			&newCartItem.CreatedAt,
			&newCartItem.UpdatedAt,
		); err != nil {
			helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
			return &response, helper.Unexpected(err)
		}
		response.Items = append(response.Items, &newCartItem)
		response.Quantity += newCartItem.Quantity
		cartItemIDs = append(cartItemIDs, newCartItem.ID)
	}
	if _, err = tx.Exec(
		ctx,
		"DELETE FROM cart_items WHERE cart_id = $1 AND NOT (id = ANY($2))",
		response.ID,
		cartItemIDs,
	); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
		return &response, helper.Unexpected(err)
	}
	return &response, nil
}

func (q *cartRepository) buildCondition(request *models.CartFilter, sb *strings.Builder) (condition string, params []any) {
	var conds []string
	if len(request.UserIDs) > 0 {
		sb.Reset()
		params = append(params, request.UserIDs)
		_, _ = fmt.Fprintf(sb, "user_id = ANY($%d)", len(params))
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
