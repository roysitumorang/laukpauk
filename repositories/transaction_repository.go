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

type TransactionRepository interface {
	// CountProductPairs answers, for every two products held by at least minOrders of the transactions completed
	// since completedSince, how many held both; each pair is listed in both directions (items out of stock or
	// revised to nothing left out)
	CountProductPairs(
		ctx context.Context,
		completedSince models.NanoTime,
		minOrders int64,
	) ([]*models.ProductPairCount, error)
	// CountProductOrders answers, by product, the transactions completed since completedSince holding it (an item
	// neither out of stock nor revised to nothing)
	CountProductOrders(
		ctx context.Context,
		completedSince models.NanoTime,
	) (map[uuid.UUID]int64, error)
	// AnonymizeUserTransactions clears a deleted buyer's orders of what identifies them (recipient, note, delivery
	// address and point, complaint, cancellation reason) and points them all to deliveryAddressID; amounts, items and
	// dates stay. Answers how many orders changed.
	AnonymizeUserTransactions(
		ctx context.Context,
		tx pgx.Tx,
		userID,
		deliveryAddressID uuid.UUID,
	) (int64, error)
	// FindDeliveryAddressIDs answers the delivery addresses the user's orders were sent to.
	FindDeliveryAddressIDs(
		ctx context.Context,
		tx pgx.Tx,
		userID uuid.UUID,
	) ([]uuid.UUID, error)
	FindTransactions(
		ctx context.Context,
		request *models.TransactionFilter,
	) ([]*models.Transaction, int64, int64, error)
	FindTransaction(
		ctx context.Context,
		request *models.TransactionFilter,
	) (*models.Transaction, error)
	// LockTransaction reads a transaction like FindTransaction and locks it until tx ends.
	LockTransaction(
		ctx context.Context,
		tx pgx.Tx,
		request *models.TransactionFilter,
	) (*models.Transaction, error)
	CreateTransaction(
		ctx context.Context,
		tx pgx.Tx,
		request *models.Transaction,
	) (*models.Transaction, error)
	UpdateTransaction(
		ctx context.Context,
		tx pgx.Tx,
		request *models.Transaction,
	) (*models.Transaction, error)
	FindVouchersUsages(
		ctx context.Context,
		userID uuid.UUID,
		voucherIDs ...uuid.UUID,
	) (map[uuid.UUID]int64, error)
	FindPromotionsUsages(
		ctx context.Context,
		userID uuid.UUID,
		promotionIDs ...uuid.UUID,
	) (map[uuid.UUID]int64, error)
	// the dashboard's statistics (StatisticService), each for a span of time [start, end)
	// FindBuyerOrderCounts answers each buyer's orders placed in the span
	FindBuyerOrderCounts(ctx context.Context, start, end models.NanoTime) (map[uuid.UUID]int64, error)
	// FindBuyersOrderedBefore answers which of the buyers had placed an order before
	FindBuyersOrderedBefore(ctx context.Context, userIDs []uuid.UUID, before models.NanoTime) (map[uuid.UUID]struct{}, error)
	// SumCompletedTransactions adds up the orders completed in the span
	SumCompletedTransactions(ctx context.Context, start, end models.NanoTime) (*models.CompletedTransactionSums, error)
	// CountCancelledTransactions counts the orders cancelled in the span
	CountCancelledTransactions(ctx context.Context, start, end models.NanoTime) (int64, error)
	// SumProductSales adds up each product's sales in the orders completed in the span
	SumProductSales(ctx context.Context, start, end models.NanoTime) ([]*models.ProductSales, error)
	// FindFirstTransactionTime answers when the first order was placed (nil without orders)
	FindFirstTransactionTime(ctx context.Context) (*models.NanoTime, error)
}

type transactionRepository struct {
	dbRead,
	dbWrite *pgxpool.Pool
}

func NewTransactionRepository(
	dbRead,
	dbWrite *pgxpool.Pool,
) TransactionRepository {
	return &transactionRepository{
		dbRead:  dbRead,
		dbWrite: dbWrite,
	}
}

func (q *transactionRepository) FindTransactions(
	ctx context.Context,
	request *models.TransactionFilter,
) ([]*models.Transaction, int64, int64, error) {
	ctxt := "TransactionRepository-FindTransactions"
	sb := pools.BuilderPool.Get()
	defer func() {
		sb.Reset()
		pools.BuilderPool.Put(sb)
	}()
	sb.Reset()
	condition, params := q.buildCondition(request, sb)
	sb.Reset()
	_, _ = fmt.Fprintf(sb, "SELECT COUNT(1) FROM transactions %s", condition)
	query := sb.String()
	var total int64
	err := q.dbRead.QueryRow(ctx, query, params...).Scan(&total)
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
		return nil, 0, 0, err
	}
	if total == 0 || request.ReturnCountOnly {
		return nil, total, 0, nil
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
			, parent_id
			, reordered
			, user_id
			, cart_id
			, reference_number
			, status
			, sub_status
			, recipient_name
			, recipient_mobile_phone
			, buyer_note
			, shopping_cost
			, referrer_id
			, referral_code
			, referrer_points
			, referee_points
			, voucher_id
			, voucher_type
			, voucher_discount
			, promotion_id
			, promotion_code
			, gift_id
			, gift_name
			, gift_description
			, gift_photo
			, promotion_discount
			, points_discounted
			, points_discount
			, wallet_discounted
			, wallet_amount
			, wallet_discount
			, discounted_shopping_cost
			, delivery_estimated_cost
			, discounted_delivery_estimated_cost
			, delivery_address_id
			, delivery_destination_longitude
			, delivery_destination_latitude
			, delivery_distance_km
			, delivery_street_address
			, delivery_street_address_note
			, delivery_instruction
			, delivery_datetime
			, payment_amount
			, payment_due_date
			, payment_channel_id
			, payment_channel_name
			, payment_gateway
			, payment_reference
			, payment_type
			, payment_code
			, payment_url
			, payment_instructions
			, created_at
			, updated_at
			, cancelled_at
			, payment_status
			, payment_failure_reason
			, payment_fee
			, payment_notification_id
			, payment_details
			, paid_at
			, cancellation_requested_at
			, cancellation_reason
			, cancelled_by
			, processed_by
			, processed_at
			, revised_shopping_cost
			, revised_discounted_shopping_cost
			, revised_payment_amount
			, revision_refund
			, cancellation_refund
			, points_refund
			, shipped_by
			, shipped_at
			, delivery_actual_cost
			, received_at
			, complaint
			, completed_by
			, completed_at
		FROM transactions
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
	var (
		response []*models.Transaction
		n        int
	)
	params = []any{}
	mapTransactionIDs := map[uuid.UUID]int{}
	sb.Reset()
	_, _ = sb.WriteString(
		`SELECT
			id
			, transaction_id
			, product_variant_id
			, product_id
			, product_name
			, product_photo
			, stock_unit
			, cost_price
			, selling_price
			, discount_minimum_quantity
			, discount_amount
			, quantity
			, subtotal
			, buyer_note
			, revised_quantity
			, revised_subtotal
			, revision_note
			, out_of_stock
			, promotion_item_id
			, promotion_discount
			, excluded_from_voucher
		FROM transaction_items
		WHERE transaction_id IN (`,
	)
	for rows.Next() {
		var transaction models.Transaction
		if err = rows.Scan(
			&transaction.ID,
			&transaction.ParentID,
			&transaction.Reordered,
			&transaction.UserID,
			&transaction.CartID,
			&transaction.ReferenceNumber,
			&transaction.Status,
			&transaction.SubStatus,
			&transaction.RecipientName,
			&transaction.RecipientMobilePhone,
			&transaction.BuyerNote,
			&transaction.ShoppingCost,
			&transaction.ReferrerID,
			&transaction.ReferralCode,
			&transaction.ReferrerPoints,
			&transaction.RefereePoints,
			&transaction.VoucherID,
			&transaction.VoucherType,
			&transaction.VoucherDiscount,
			&transaction.PromotionID,
			&transaction.PromotionCode,
			&transaction.GiftID,
			&transaction.GiftName,
			&transaction.GiftDescription,
			&transaction.GiftPhoto,
			&transaction.PromotionDiscount,
			&transaction.PointsDiscounted,
			&transaction.PointsDiscount,
			&transaction.WalletDiscounted,
			&transaction.WalletAmount,
			&transaction.WalletDiscount,
			&transaction.DiscountedShoppingCost,
			&transaction.DeliveryEstimatedCost,
			&transaction.DiscountedDeliveryEstimatedCost,
			&transaction.DeliveryAddressID,
			&transaction.DeliveryDestinationLongitude,
			&transaction.DeliveryDestinationLatitude,
			&transaction.DeliveryDistanceKM,
			&transaction.DeliveryStreetAddress,
			&transaction.DeliveryStreetAddressNote,
			&transaction.DeliveryInstruction,
			&transaction.DeliveryDatetime,
			&transaction.PaymentAmount,
			&transaction.PaymentDueDate,
			&transaction.PaymentChannelID,
			&transaction.PaymentChannelName,
			&transaction.PaymentGateway,
			&transaction.PaymentReference,
			&transaction.PaymentType,
			&transaction.PaymentCode,
			&transaction.PaymentURL,
			&transaction.PaymentInstructions,
			&transaction.CreatedAt,
			&transaction.UpdatedAt,
			&transaction.CancelledAt,
			&transaction.PaymentStatus,
			&transaction.PaymentFailureReason,
			&transaction.PaymentFee,
			&transaction.PaymentNotificationID,
			&transaction.PaymentDetails,
			&transaction.PaidAt,
			&transaction.CancellationRequestedAt,
			&transaction.CancellationReason,
			&transaction.CancelledBy,
			&transaction.ProcessedBy,
			&transaction.ProcessedAt,
			&transaction.RevisedShoppingCost,
			&transaction.RevisedDiscountedShoppingCost,
			&transaction.RevisedPaymentAmount,
			&transaction.RevisionRefund,
			&transaction.CancellationRefund,
			&transaction.PointsRefund,
			&transaction.ShippedBy,
			&transaction.ShippedAt,
			&transaction.DeliveryActualCost,
			&transaction.ReceivedAt,
			&transaction.Complaint,
			&transaction.CompletedBy,
			&transaction.CompletedAt,
		); err != nil {
			helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
			return nil, 0, 0, err
		}
		offset++
		transaction.RowNo = offset
		response = append(response, &transaction)
		params = append(params, transaction.ID)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, "$%d", n)
		mapTransactionIDs[transaction.ID] = n - 1
	}
	if err = rows.Err(); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrErr")
		return nil, 0, 0, err
	}
	_, _ = sb.WriteString(") ORDER BY id")
	if len(params) == 0 {
		return response, total, pages, nil
	}
	rows, err = q.dbRead.Query(ctx, sb.String(), params...)
	if errors.Is(err, pgx.ErrNoRows) {
		err = nil
	}
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrQuery")
		return nil, 0, 0, err
	}
	defer rows.Close()
	var i int
	for rows.Next() {
		var transactionItem models.TransactionItem
		if err = rows.Scan(
			&transactionItem.ID,
			&transactionItem.TransactionID,
			&transactionItem.ProductVariantID,
			&transactionItem.ProductID,
			&transactionItem.ProductName,
			&transactionItem.ProductPhoto,
			&transactionItem.StockUnit,
			&transactionItem.CostPrice,
			&transactionItem.SellingPrice,
			&transactionItem.DiscountMinimumQuantity,
			&transactionItem.DiscountAmount,
			&transactionItem.Quantity,
			&transactionItem.Subtotal,
			&transactionItem.BuyerNote,
			&transactionItem.RevisedQuantity,
			&transactionItem.RevisedSubtotal,
			&transactionItem.RevisionNote,
			&transactionItem.OutOfStock,
			&transactionItem.PromotionItemID,
			&transactionItem.PromotionDiscount,
			&transactionItem.ExcludedFromVoucher,
		); err != nil {
			helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
			return nil, 0, 0, err
		}
		i = mapTransactionIDs[transactionItem.TransactionID]
		transactionItem.RowNo = int64(len(response[i].Items) + 1)
		response[i].Items = append(response[i].Items, &transactionItem)
	}
	if err = rows.Err(); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrErr")
		return nil, 0, 0, err
	}
	return response, total, pages, nil
}

func (q *transactionRepository) FindTransaction(
	ctx context.Context,
	request *models.TransactionFilter,
) (*models.Transaction, error) {
	return q.findTransaction(ctx, q.dbRead, request, false)
}

func (q *transactionRepository) LockTransaction(
	ctx context.Context,
	tx pgx.Tx,
	request *models.TransactionFilter,
) (*models.Transaction, error) {
	return q.findTransaction(ctx, tx, request, true)
}

// querier is a pool or a transaction.
type querier interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

func (q *transactionRepository) findTransaction(
	ctx context.Context,
	db querier,
	request *models.TransactionFilter,
	forUpdate bool,
) (*models.Transaction, error) {
	ctxt := "TransactionRepository-FindTransaction"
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
			, parent_id
			, reordered
			, user_id
			, cart_id
			, reference_number
			, status
			, sub_status
			, recipient_name
			, recipient_mobile_phone
			, buyer_note
			, shopping_cost
			, referrer_id
			, referral_code
			, referrer_points
			, referee_points
			, voucher_id
			, voucher_type
			, voucher_discount
			, promotion_id
			, promotion_code
			, gift_id
			, gift_name
			, gift_description
			, gift_photo
			, promotion_discount
			, points_discounted
			, points_discount
			, wallet_discounted
			, wallet_amount
			, wallet_discount
			, discounted_shopping_cost
			, delivery_estimated_cost
			, discounted_delivery_estimated_cost
			, delivery_address_id
			, delivery_destination_longitude
			, delivery_destination_latitude
			, delivery_distance_km
			, delivery_street_address
			, delivery_street_address_note
			, delivery_instruction
			, delivery_datetime
			, payment_amount
			, payment_due_date
			, payment_channel_id
			, payment_channel_name
			, payment_gateway
			, payment_reference
			, payment_type
			, payment_code
			, payment_url
			, payment_instructions
			, created_at
			, updated_at
			, cancelled_at
			, payment_status
			, payment_failure_reason
			, payment_fee
			, payment_notification_id
			, payment_details
			, paid_at
			, cancellation_requested_at
			, cancellation_reason
			, cancelled_by
			, processed_by
			, processed_at
			, revised_shopping_cost
			, revised_discounted_shopping_cost
			, revised_payment_amount
			, revision_refund
			, cancellation_refund
			, points_refund
			, shipped_by
			, shipped_at
			, delivery_actual_cost
			, received_at
			, complaint
			, completed_by
			, completed_at
		FROM transactions %s`,
		condition,
	)
	if forUpdate {
		_, _ = sb.WriteString(" FOR UPDATE")
	}
	query := sb.String()
	var response models.Transaction
	err := db.QueryRow(ctx, query, params...).Scan(
		&response.ID,
		&response.ParentID,
		&response.Reordered,
		&response.UserID,
		&response.CartID,
		&response.ReferenceNumber,
		&response.Status,
		&response.SubStatus,
		&response.RecipientName,
		&response.RecipientMobilePhone,
		&response.BuyerNote,
		&response.ShoppingCost,
		&response.ReferrerID,
		&response.ReferralCode,
		&response.ReferrerPoints,
		&response.RefereePoints,
		&response.VoucherID,
		&response.VoucherType,
		&response.VoucherDiscount,
		&response.PromotionID,
		&response.PromotionCode,
		&response.GiftID,
		&response.GiftName,
		&response.GiftDescription,
		&response.GiftPhoto,
		&response.PromotionDiscount,
		&response.PointsDiscounted,
		&response.PointsDiscount,
		&response.WalletDiscounted,
		&response.WalletAmount,
		&response.WalletDiscount,
		&response.DiscountedShoppingCost,
		&response.DeliveryEstimatedCost,
		&response.DiscountedDeliveryEstimatedCost,
		&response.DeliveryAddressID,
		&response.DeliveryDestinationLongitude,
		&response.DeliveryDestinationLatitude,
		&response.DeliveryDistanceKM,
		&response.DeliveryStreetAddress,
		&response.DeliveryStreetAddressNote,
		&response.DeliveryInstruction,
		&response.DeliveryDatetime,
		&response.PaymentAmount,
		&response.PaymentDueDate,
		&response.PaymentChannelID,
		&response.PaymentChannelName,
		&response.PaymentGateway,
		&response.PaymentReference,
		&response.PaymentType,
		&response.PaymentCode,
		&response.PaymentURL,
		&response.PaymentInstructions,
		&response.CreatedAt,
		&response.UpdatedAt,
		&response.CancelledAt,
		&response.PaymentStatus,
		&response.PaymentFailureReason,
		&response.PaymentFee,
		&response.PaymentNotificationID,
		&response.PaymentDetails,
		&response.PaidAt,
		&response.CancellationRequestedAt,
		&response.CancellationReason,
		&response.CancelledBy,
		&response.ProcessedBy,
		&response.ProcessedAt,
		&response.RevisedShoppingCost,
		&response.RevisedDiscountedShoppingCost,
		&response.RevisedPaymentAmount,
		&response.RevisionRefund,
		&response.CancellationRefund,
		&response.PointsRefund,
		&response.ShippedBy,
		&response.ShippedAt,
		&response.DeliveryActualCost,
		&response.ReceivedAt,
		&response.Complaint,
		&response.CompletedBy,
		&response.CompletedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, models.ErrTransactionNotFound
	}
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
		return nil, err
	}
	rows, err := db.Query(
		ctx,
		`SELECT
			id
			, transaction_id
			, product_variant_id
			, product_id
			, product_name
			, product_photo
			, stock_unit
			, cost_price
			, selling_price
			, discount_minimum_quantity
			, discount_amount
			, quantity
			, subtotal
			, buyer_note
			, revised_quantity
			, revised_subtotal
			, revision_note
			, out_of_stock
			, promotion_item_id
			, promotion_discount
			, excluded_from_voucher
		FROM transaction_items
		WHERE transaction_id = $1
		ORDER BY id`,
		response.ID,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		err = nil
	}
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrQuery")
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var transactionItem models.TransactionItem
		if err = rows.Scan(
			&transactionItem.ID,
			&transactionItem.TransactionID,
			&transactionItem.ProductVariantID,
			&transactionItem.ProductID,
			&transactionItem.ProductName,
			&transactionItem.ProductPhoto,
			&transactionItem.StockUnit,
			&transactionItem.CostPrice,
			&transactionItem.SellingPrice,
			&transactionItem.DiscountMinimumQuantity,
			&transactionItem.DiscountAmount,
			&transactionItem.Quantity,
			&transactionItem.Subtotal,
			&transactionItem.BuyerNote,
			&transactionItem.RevisedQuantity,
			&transactionItem.RevisedSubtotal,
			&transactionItem.RevisionNote,
			&transactionItem.OutOfStock,
			&transactionItem.PromotionItemID,
			&transactionItem.PromotionDiscount,
			&transactionItem.ExcludedFromVoucher,
		); err != nil {
			helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
			return nil, err
		}
		transactionItem.RowNo = int64(len(response.Items) + 1)
		response.Items = append(response.Items, &transactionItem)
	}
	if err = rows.Err(); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrErr")
		return nil, err
	}
	return &response, nil
}

func (q *transactionRepository) CreateTransaction(
	ctx context.Context,
	tx pgx.Tx,
	request *models.Transaction,
) (*models.Transaction, error) {
	ctxt := "TransactionRepository-CreateTransaction"
	var response models.Transaction
	err := tx.QueryRow(
		ctx,
		`INSERT INTO transactions (
			parent_id
			, reordered
			, user_id
			, cart_id
			, reference_number
			, status
			, sub_status
			, recipient_name
			, recipient_mobile_phone
			, buyer_note
			, shopping_cost
			, referrer_id
			, referral_code
			, referrer_points
			, referee_points
			, voucher_id
			, voucher_type
			, voucher_discount
			, promotion_id
			, promotion_code
			, gift_id
			, gift_name
			, gift_description
			, gift_photo
			, promotion_discount
			, points_discounted
			, points_discount
			, wallet_discounted
			, wallet_amount
			, wallet_discount
			, discounted_shopping_cost
			, delivery_estimated_cost
			, discounted_delivery_estimated_cost
			, delivery_address_id
			, delivery_destination_longitude
			, delivery_destination_latitude
			, delivery_distance_km
			, delivery_street_address
			, delivery_street_address_note
			, delivery_instruction
			, delivery_datetime
			, payment_amount
			, created_at
			, updated_at
			, paid_at
			, revised_shopping_cost
			, revised_discounted_shopping_cost
			, revised_payment_amount
			, revision_refund
			, cancellation_refund
			, points_refund
			, delivery_actual_cost
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10
			, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20
			, $21, $22, $23, $24, $25, $26, $27, $28, $29, $30
			, $31, $32, $33, $34, $35, $36, $37, $38, $39, $40
			, $41, $42, $43, $44, $45, $46, $47, $48, $49, $50
			, $51, $52
		)
		RETURNING id
			, parent_id
			, reordered
			, user_id
			, cart_id
			, reference_number
			, status
			, sub_status
			, recipient_name
			, recipient_mobile_phone
			, buyer_note
			, shopping_cost
			, referrer_id
			, referral_code
			, referrer_points
			, referee_points
			, voucher_id
			, voucher_type
			, voucher_discount
			, promotion_id
			, promotion_code
			, gift_id
			, gift_name
			, gift_description
			, gift_photo
			, promotion_discount
			, points_discounted
			, points_discount
			, wallet_discounted
			, wallet_amount
			, wallet_discount
			, discounted_shopping_cost
			, delivery_estimated_cost
			, discounted_delivery_estimated_cost
			, delivery_address_id
			, delivery_destination_longitude
			, delivery_destination_latitude
			, delivery_distance_km
			, delivery_street_address
			, delivery_street_address_note
			, delivery_instruction
			, delivery_datetime
			, payment_amount
			, payment_due_date
			, payment_channel_id
			, payment_channel_name
			, payment_gateway
			, payment_reference
			, payment_type
			, payment_code
			, payment_url
			, payment_instructions
			, created_at
			, updated_at
			, cancelled_at
			, payment_status
			, payment_failure_reason
			, payment_fee
			, payment_notification_id
			, payment_details
			, paid_at
			, cancellation_requested_at
			, cancellation_reason
			, cancelled_by
			, processed_by
			, processed_at
			, revised_shopping_cost
			, revised_discounted_shopping_cost
			, revised_payment_amount
			, revision_refund
			, cancellation_refund
			, points_refund
			, shipped_by
			, shipped_at
			, delivery_actual_cost
			, received_at
			, complaint
			, completed_by
			, completed_at`,
		request.ParentID,
		request.Reordered,
		request.UserID,
		request.CartID,
		request.ReferenceNumber,
		request.Status,
		request.SubStatus,
		request.RecipientName,
		request.RecipientMobilePhone,
		request.BuyerNote,
		request.ShoppingCost,
		request.ReferrerID,
		request.ReferralCode,
		request.ReferrerPoints,
		request.RefereePoints,
		request.VoucherID,
		request.VoucherType,
		request.VoucherDiscount,
		request.PromotionID,
		request.PromotionCode,
		request.GiftID,
		request.GiftName,
		request.GiftDescription,
		request.GiftPhoto,
		request.PromotionDiscount,
		request.PointsDiscounted,
		request.PointsDiscount,
		request.WalletDiscounted,
		request.WalletAmount,
		request.WalletDiscount,
		request.DiscountedShoppingCost,
		request.DeliveryEstimatedCost,
		request.DiscountedDeliveryEstimatedCost,
		request.DeliveryAddressID,
		request.DeliveryDestinationLongitude,
		request.DeliveryDestinationLatitude,
		request.DeliveryDistanceKM,
		request.DeliveryStreetAddress,
		request.DeliveryStreetAddressNote,
		request.DeliveryInstruction,
		request.DeliveryDatetime,
		request.PaymentAmount,
		request.CreatedAt,
		request.UpdatedAt,
		request.PaidAt,
		request.RevisedShoppingCost,
		request.RevisedDiscountedShoppingCost,
		request.RevisedPaymentAmount,
		request.RevisionRefund,
		request.CancellationRefund,
		request.PointsRefund,
		request.DeliveryActualCost,
	).Scan(
		&response.ID,
		&response.ParentID,
		&response.Reordered,
		&response.UserID,
		&response.CartID,
		&response.ReferenceNumber,
		&response.Status,
		&response.SubStatus,
		&response.RecipientName,
		&response.RecipientMobilePhone,
		&response.BuyerNote,
		&response.ShoppingCost,
		&response.ReferrerID,
		&response.ReferralCode,
		&response.ReferrerPoints,
		&response.RefereePoints,
		&response.VoucherID,
		&response.VoucherType,
		&response.VoucherDiscount,
		&response.PromotionID,
		&response.PromotionCode,
		&response.GiftID,
		&response.GiftName,
		&response.GiftDescription,
		&response.GiftPhoto,
		&response.PromotionDiscount,
		&response.PointsDiscounted,
		&response.PointsDiscount,
		&response.WalletDiscounted,
		&response.WalletAmount,
		&response.WalletDiscount,
		&response.DiscountedShoppingCost,
		&response.DeliveryEstimatedCost,
		&response.DiscountedDeliveryEstimatedCost,
		&response.DeliveryAddressID,
		&response.DeliveryDestinationLongitude,
		&response.DeliveryDestinationLatitude,
		&response.DeliveryDistanceKM,
		&response.DeliveryStreetAddress,
		&response.DeliveryStreetAddressNote,
		&response.DeliveryInstruction,
		&response.DeliveryDatetime,
		&response.PaymentAmount,
		&response.PaymentDueDate,
		&response.PaymentChannelID,
		&response.PaymentChannelName,
		&response.PaymentGateway,
		&response.PaymentReference,
		&response.PaymentType,
		&response.PaymentCode,
		&response.PaymentURL,
		&response.PaymentInstructions,
		&response.CreatedAt,
		&response.UpdatedAt,
		&response.CancelledAt,
		&response.PaymentStatus,
		&response.PaymentFailureReason,
		&response.PaymentFee,
		&response.PaymentNotificationID,
		&response.PaymentDetails,
		&response.PaidAt,
		&response.CancellationRequestedAt,
		&response.CancellationReason,
		&response.CancelledBy,
		&response.ProcessedBy,
		&response.ProcessedAt,
		&response.RevisedShoppingCost,
		&response.RevisedDiscountedShoppingCost,
		&response.RevisedPaymentAmount,
		&response.RevisionRefund,
		&response.CancellationRefund,
		&response.PointsRefund,
		&response.ShippedBy,
		&response.ShippedAt,
		&response.DeliveryActualCost,
		&response.ReceivedAt,
		&response.Complaint,
		&response.CompletedBy,
		&response.CompletedAt,
	)
	if err != nil {
		if pgxErr, ok := errors.AsType[*pgconn.PgError](err); ok &&
			pgxErr.Code == pgerrcode.UniqueViolation {
			switch pgxErr.ConstraintName {
			case "transactions_unique_cart_id":
				err = models.ErrUniqueTransactionCartIdViolation
			case "transactions_unique_reference_number_idx":
				err = models.ErrUniqueTransactionReferenceNumberViolation
			}
		} else {
			helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
		}
		return nil, err
	}
	if len(request.Items) == 0 {
		return &response, nil
	}
	var params []any
	sb := pools.BuilderPool.Get()
	defer func() {
		sb.Reset()
		pools.BuilderPool.Put(sb)
	}()
	sb.Reset()
	_, _ = sb.WriteString(
		`INSERT INTO transaction_items (
			transaction_id
			, product_variant_id
			, product_id
			, product_name
			, product_photo
			, stock_unit
			, cost_price
			, selling_price
			, discount_minimum_quantity
			, discount_amount
			, quantity
			, subtotal
			, buyer_note
			, revised_quantity
			, revised_subtotal
			, revision_note
			, out_of_stock
			, promotion_item_id
			, promotion_discount
			, excluded_from_voucher
		) VALUES`,
	)
	var n int
	for _, requestItem := range request.Items {
		params = append(
			params,
			response.ID,
			&requestItem.ProductVariantID,
			&requestItem.ProductID,
			&requestItem.ProductName,
			&requestItem.ProductPhoto,
			&requestItem.StockUnit,
			&requestItem.CostPrice,
			&requestItem.SellingPrice,
			&requestItem.DiscountMinimumQuantity,
			&requestItem.DiscountAmount,
			&requestItem.Quantity,
			&requestItem.Subtotal,
			&requestItem.BuyerNote,
			&requestItem.RevisedQuantity,
			&requestItem.RevisedSubtotal,
			&requestItem.RevisionNote,
			&requestItem.OutOfStock,
			&requestItem.PromotionItemID,
			&requestItem.PromotionDiscount,
			&requestItem.ExcludedFromVoucher,
		)
		if n = len(params); n > 20 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(
			sb,
			" ($%d, $%d, $%d, $%d, $%d, $%d, $%d, $%d, $%d, $%d, $%d, $%d, $%d, $%d, $%d, $%d, $%d, $%d, $%d, $%d)",
			n-19, n-18, n-17, n-16, n-15, n-14, n-13, n-12, n-11, n-10, n-9, n-8, n-7, n-6, n-5, n-4, n-3, n-2, n-1, n,
		)
	}
	_, _ = sb.WriteString(
		` RETURNING id
			, transaction_id
			, product_variant_id
			, product_id
			, product_name
			, product_photo
			, stock_unit
			, cost_price
			, selling_price
			, discount_minimum_quantity
			, discount_amount
			, quantity
			, subtotal
			, buyer_note
			, revised_quantity
			, revised_subtotal
			, revision_note
			, out_of_stock
			, promotion_item_id
			, promotion_discount
			, excluded_from_voucher`,
	)
	rows, err := tx.Query(ctx, sb.String(), params...)
	if errors.Is(err, pgx.ErrNoRows) {
		err = nil
	}
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrQuery")
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var transactionItem models.TransactionItem
		if err = rows.Scan(
			&transactionItem.ID,
			&transactionItem.TransactionID,
			&transactionItem.ProductVariantID,
			&transactionItem.ProductID,
			&transactionItem.ProductName,
			&transactionItem.ProductPhoto,
			&transactionItem.StockUnit,
			&transactionItem.CostPrice,
			&transactionItem.SellingPrice,
			&transactionItem.DiscountMinimumQuantity,
			&transactionItem.DiscountAmount,
			&transactionItem.Quantity,
			&transactionItem.Subtotal,
			&transactionItem.BuyerNote,
			&transactionItem.RevisedQuantity,
			&transactionItem.RevisedSubtotal,
			&transactionItem.RevisionNote,
			&transactionItem.OutOfStock,
			&transactionItem.PromotionItemID,
			&transactionItem.PromotionDiscount,
			&transactionItem.ExcludedFromVoucher,
		); err != nil {
			if pgxErr, ok := errors.AsType[*pgconn.PgError](err); ok &&
				pgxErr.Code == pgerrcode.UniqueViolation &&
				pgxErr.ConstraintName == "transaction_items_unique_transaction_id_product_variant_id" {
				err = models.ErrUniqueTransactionProductVariantIdViolation
			} else {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
			}
			return nil, err
		}
		response.Items = append(response.Items, &transactionItem)
	}
	if err = rows.Err(); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrErr")
		return nil, err
	}
	return &response, nil
}

func (q *transactionRepository) UpdateTransaction(
	ctx context.Context,
	tx pgx.Tx,
	request *models.Transaction,
) (*models.Transaction, error) {
	ctxt := "TransactionRepository-UpdateTransaction"
	response := models.Transaction{
		Items: make([]*models.TransactionItem, len(request.Items)),
	}
	err := tx.QueryRow(
		ctx,
		`SELECT
			id
			, parent_id
			, reordered
			, user_id
			, cart_id
			, reference_number
			, status
			, sub_status
			, recipient_name
			, recipient_mobile_phone
			, buyer_note
			, shopping_cost
			, referrer_id
			, referral_code
			, referrer_points
			, referee_points
			, voucher_id
			, voucher_type
			, voucher_discount
			, promotion_id
			, promotion_code
			, gift_id
			, gift_name
			, gift_description
			, gift_photo
			, promotion_discount
			, points_discounted
			, points_discount
			, wallet_discounted
			, wallet_amount
			, wallet_discount
			, discounted_shopping_cost
			, delivery_estimated_cost
			, discounted_delivery_estimated_cost
			, delivery_address_id
			, delivery_destination_longitude
			, delivery_destination_latitude
			, delivery_distance_km
			, delivery_street_address
			, delivery_street_address_note
			, delivery_instruction
			, delivery_datetime
			, payment_amount
			, payment_due_date
			, payment_channel_id
			, payment_channel_name
			, payment_gateway
			, payment_reference
			, payment_type
			, payment_code
			, payment_url
			, payment_instructions
			, created_at
			, updated_at
			, cancelled_at
			, payment_status
			, payment_failure_reason
			, payment_fee
			, payment_notification_id
			, payment_details
			, paid_at
			, cancellation_requested_at
			, cancellation_reason
			, cancelled_by
			, processed_by
			, processed_at
			, revised_shopping_cost
			, revised_discounted_shopping_cost
			, revised_payment_amount
			, revision_refund
			, cancellation_refund
			, points_refund
			, shipped_by
			, shipped_at
			, delivery_actual_cost
			, received_at
			, complaint
			, completed_by
			, completed_at
		FROM transactions
		WHERE id = $1
		FOR UPDATE`,
		request.ID,
	).Scan(
		&response.ID,
		&response.ParentID,
		&response.Reordered,
		&response.UserID,
		&response.CartID,
		&response.ReferenceNumber,
		&response.Status,
		&response.SubStatus,
		&response.RecipientName,
		&response.RecipientMobilePhone,
		&response.BuyerNote,
		&response.ShoppingCost,
		&response.ReferrerID,
		&response.ReferralCode,
		&response.ReferrerPoints,
		&response.RefereePoints,
		&response.VoucherID,
		&response.VoucherType,
		&response.VoucherDiscount,
		&response.PromotionID,
		&response.PromotionCode,
		&response.GiftID,
		&response.GiftName,
		&response.GiftDescription,
		&response.GiftPhoto,
		&response.PromotionDiscount,
		&response.PointsDiscounted,
		&response.PointsDiscount,
		&response.WalletDiscounted,
		&response.WalletAmount,
		&response.WalletDiscount,
		&response.DiscountedShoppingCost,
		&response.DeliveryEstimatedCost,
		&response.DiscountedDeliveryEstimatedCost,
		&response.DeliveryAddressID,
		&response.DeliveryDestinationLongitude,
		&response.DeliveryDestinationLatitude,
		&response.DeliveryDistanceKM,
		&response.DeliveryStreetAddress,
		&response.DeliveryStreetAddressNote,
		&response.DeliveryInstruction,
		&response.DeliveryDatetime,
		&response.PaymentAmount,
		&response.PaymentDueDate,
		&response.PaymentChannelID,
		&response.PaymentChannelName,
		&response.PaymentGateway,
		&response.PaymentReference,
		&response.PaymentType,
		&response.PaymentCode,
		&response.PaymentURL,
		&response.PaymentInstructions,
		&response.CreatedAt,
		&response.UpdatedAt,
		&response.CancelledAt,
		&response.PaymentStatus,
		&response.PaymentFailureReason,
		&response.PaymentFee,
		&response.PaymentNotificationID,
		&response.PaymentDetails,
		&response.PaidAt,
		&response.CancellationRequestedAt,
		&response.CancellationReason,
		&response.CancelledBy,
		&response.ProcessedBy,
		&response.ProcessedAt,
		&response.RevisedShoppingCost,
		&response.RevisedDiscountedShoppingCost,
		&response.RevisedPaymentAmount,
		&response.RevisionRefund,
		&response.CancellationRefund,
		&response.PointsRefund,
		&response.ShippedBy,
		&response.ShippedAt,
		&response.DeliveryActualCost,
		&response.ReceivedAt,
		&response.Complaint,
		&response.CompletedBy,
		&response.CompletedAt,
	)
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
	_, _ = sb.WriteString("UPDATE transactions SET")
	if response.Status != request.Status {
		params = append(params, request.Status)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " status = $%d", n)
	}
	if response.SubStatus != request.SubStatus {
		params = append(params, request.SubStatus)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " sub_status = $%d", n)
	}
	if response.PaymentDueDate == nil && request.PaymentDueDate != nil {
		params = append(params, request.PaymentDueDate)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " payment_due_date = $%d", n)
	}
	if request.PaymentStatus != nil && (response.PaymentStatus == nil || *response.PaymentStatus != *request.PaymentStatus) {
		params = append(params, request.PaymentStatus)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " payment_status = $%d", n)
	}
	if response.PaymentFailureReason == nil && request.PaymentFailureReason != nil {
		params = append(params, request.PaymentFailureReason)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " payment_failure_reason = $%d", n)
	}
	if response.PaymentFee == nil && request.PaymentFee != nil {
		params = append(params, request.PaymentFee)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " payment_fee = $%d", n)
	}
	if response.PaymentChannelID == nil && request.PaymentChannelID != nil {
		params = append(params, request.PaymentChannelID)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " payment_channel_id = $%d", n)
	}
	if response.PaymentChannelName == nil && request.PaymentChannelName != nil {
		params = append(params, request.PaymentChannelName)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " payment_channel_name = $%d", n)
	}
	if response.PaymentGateway == nil && request.PaymentGateway != nil {
		params = append(params, request.PaymentGateway)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " payment_gateway = $%d", n)
	}
	if response.PaymentReference == nil && request.PaymentReference != nil {
		params = append(params, request.PaymentReference)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " payment_reference = $%d", n)
	}
	if response.PaymentType == nil && request.PaymentType != nil {
		params = append(params, request.PaymentType)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " payment_type = $%d", n)
	}
	if response.PaymentCode == nil && request.PaymentCode != nil {
		params = append(params, request.PaymentCode)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " payment_code = $%d", n)
	}
	if response.PaymentURL == nil && request.PaymentURL != nil {
		params = append(params, request.PaymentURL)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " payment_url = $%d", n)
	}
	if response.PaymentInstructions == nil && request.PaymentInstructions != nil {
		params = append(params, request.PaymentInstructions)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " payment_instructions = $%d", n)
	}
	if response.CancelledAt == nil && request.CancelledAt != nil {
		params = append(params, request.CancelledAt)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " cancelled_at = $%d", n)
	}
	if response.PaymentNotificationID == nil && request.PaymentNotificationID != nil {
		params = append(params, request.PaymentNotificationID)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " payment_notification_id = $%d", n)
	}
	if response.PaymentDetails == nil && request.PaymentDetails != nil {
		params = append(params, request.PaymentDetails)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " payment_details = $%d", n)
	}
	if response.PaidAt == nil && request.PaidAt != nil {
		params = append(params, request.PaidAt)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " paid_at = $%d", n)
	}
	if response.CancellationRequestedAt == nil && request.CancellationRequestedAt != nil {
		params = append(params, request.CancellationRequestedAt)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " cancellation_requested_at = $%d", n)
	}
	if response.CancellationReason == nil && request.CancellationReason != nil {
		params = append(params, request.CancellationReason)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " cancellation_reason = $%d", n)
	}
	if response.CancelledBy == nil && request.CancelledBy != nil {
		params = append(params, request.CancelledBy)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " cancelled_by = $%d", n)
	}
	if response.ProcessedBy == nil && request.ProcessedBy != nil {
		params = append(params, request.ProcessedBy)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " processed_by = $%d", n)
	}
	if response.ProcessedAt == nil && request.ProcessedAt != nil {
		params = append(params, request.ProcessedAt)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " processed_at = $%d", n)
	}
	if response.RevisedShoppingCost != request.RevisedShoppingCost {
		params = append(params, request.RevisedShoppingCost)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " revised_shopping_cost = $%d", n)
	}
	if response.RevisedDiscountedShoppingCost != request.RevisedDiscountedShoppingCost {
		params = append(params, request.RevisedDiscountedShoppingCost)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " revised_discounted_shopping_cost = $%d", n)
	}
	if response.RevisedPaymentAmount != request.RevisedPaymentAmount {
		params = append(params, request.RevisedPaymentAmount)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " revised_payment_amount = $%d", n)
	}
	if response.RevisionRefund != request.RevisionRefund {
		params = append(params, request.RevisionRefund)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " revision_refund = $%d", n)
	}
	if response.CancellationRefund != request.CancellationRefund {
		params = append(params, request.CancellationRefund)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " cancellation_refund = $%d", n)
	}
	if response.PointsRefund != request.PointsRefund {
		params = append(params, request.PointsRefund)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " points_refund = $%d", n)
	}
	if response.ShippedBy == nil && request.ShippedBy != nil {
		params = append(params, request.ShippedBy)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " shipped_by = $%d", n)
	}
	if response.ShippedAt == nil && request.ShippedAt != nil {
		params = append(params, request.ShippedAt)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " shipped_at = $%d", n)
	}
	if response.DeliveryActualCost != request.DeliveryActualCost {
		params = append(params, request.DeliveryActualCost)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " delivery_actual_cost = $%d", n)
	}
	if response.ReceivedAt == nil && request.ReceivedAt != nil {
		params = append(params, request.ReceivedAt)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " received_at = $%d", n)
	}
	if response.Complaint == nil && request.Complaint != nil {
		params = append(params, request.Complaint)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " complaint = $%d", n)
	}
	if response.CompletedBy == nil && request.CompletedBy != nil {
		params = append(params, request.CompletedBy)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " completed_by = $%d", n)
	}
	if response.CompletedAt == nil && request.CompletedAt != nil {
		params = append(params, request.CompletedAt)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " completed_at = $%d", n)
	}
	if len(params) > 0 {
		params = append(params, request.UpdatedAt, request.ID)
		n = len(params)
		_, _ = fmt.Fprintf(
			sb,
			`, updated_at = $%d
			WHERE id = $%d
			RETURNING id
				, parent_id
				, reordered
				, user_id
				, cart_id
				, reference_number
				, status
				, sub_status
				, recipient_name
				, recipient_mobile_phone
				, buyer_note
				, shopping_cost
				, referrer_id
				, referral_code
				, referrer_points
				, referee_points
				, voucher_id
				, voucher_type
				, voucher_discount
				, promotion_id
				, promotion_code
				, gift_id
				, gift_name
				, gift_description
				, gift_photo
				, promotion_discount
				, points_discounted
				, points_discount
				, wallet_discounted
				, wallet_amount
				, wallet_discount
				, discounted_shopping_cost
				, delivery_estimated_cost
				, discounted_delivery_estimated_cost
				, delivery_address_id
				, delivery_destination_longitude
				, delivery_destination_latitude
				, delivery_distance_km
				, delivery_street_address
				, delivery_street_address_note
				, delivery_instruction
				, delivery_datetime
				, payment_amount
				, payment_due_date
				, payment_channel_id
				, payment_channel_name
				, payment_gateway
				, payment_reference
				, payment_type
				, payment_code
				, payment_url
				, payment_instructions
				, created_at
				, updated_at
				, cancelled_at
				, payment_status
				, payment_failure_reason
				, payment_fee
				, payment_notification_id
				, payment_details
				, paid_at
				, cancellation_requested_at
				, cancellation_reason
				, cancelled_by
				, processed_by
				, processed_at
				, revised_shopping_cost
				, revised_discounted_shopping_cost
				, revised_payment_amount
				, revision_refund
				, cancellation_refund
				, points_refund
				, shipped_by
				, shipped_at
				, delivery_actual_cost
				, received_at
				, complaint
				, completed_by
				, completed_at`,
			n-1, n,
		)
		if err = tx.QueryRow(ctx, sb.String(), params...).Scan(
			&response.ID,
			&response.ParentID,
			&response.Reordered,
			&response.UserID,
			&response.CartID,
			&response.ReferenceNumber,
			&response.Status,
			&response.SubStatus,
			&response.RecipientName,
			&response.RecipientMobilePhone,
			&response.BuyerNote,
			&response.ShoppingCost,
			&response.ReferrerID,
			&response.ReferralCode,
			&response.ReferrerPoints,
			&response.RefereePoints,
			&response.VoucherID,
			&response.VoucherType,
			&response.VoucherDiscount,
			&response.PromotionID,
			&response.PromotionCode,
			&response.GiftID,
			&response.GiftName,
			&response.GiftDescription,
			&response.GiftPhoto,
			&response.PromotionDiscount,
			&response.PointsDiscounted,
			&response.PointsDiscount,
			&response.WalletDiscounted,
			&response.WalletAmount,
			&response.WalletDiscount,
			&response.DiscountedShoppingCost,
			&response.DeliveryEstimatedCost,
			&response.DiscountedDeliveryEstimatedCost,
			&response.DeliveryAddressID,
			&response.DeliveryDestinationLongitude,
			&response.DeliveryDestinationLatitude,
			&response.DeliveryDistanceKM,
			&response.DeliveryStreetAddress,
			&response.DeliveryStreetAddressNote,
			&response.DeliveryInstruction,
			&response.DeliveryDatetime,
			&response.PaymentAmount,
			&response.PaymentDueDate,
			&response.PaymentChannelID,
			&response.PaymentChannelName,
			&response.PaymentGateway,
			&response.PaymentReference,
			&response.PaymentType,
			&response.PaymentCode,
			&response.PaymentURL,
			&response.PaymentInstructions,
			&response.CreatedAt,
			&response.UpdatedAt,
			&response.CancelledAt,
			&response.PaymentStatus,
			&response.PaymentFailureReason,
			&response.PaymentFee,
			&response.PaymentNotificationID,
			&response.PaymentDetails,
			&response.PaidAt,
			&response.CancellationRequestedAt,
			&response.CancellationReason,
			&response.CancelledBy,
			&response.ProcessedBy,
			&response.ProcessedAt,
			&response.RevisedShoppingCost,
			&response.RevisedDiscountedShoppingCost,
			&response.RevisedPaymentAmount,
			&response.RevisionRefund,
			&response.CancellationRefund,
			&response.PointsRefund,
			&response.ShippedBy,
			&response.ShippedAt,
			&response.DeliveryActualCost,
			&response.ReceivedAt,
			&response.Complaint,
			&response.CompletedBy,
			&response.CompletedAt,
		); err != nil {
			helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
			return nil, err
		}
	}
	for i, itemRequest := range request.Items {
		var itemResponse models.TransactionItem
		if err = tx.QueryRow(
			ctx,
			`SELECT
				id
				, transaction_id
				, product_variant_id
				, product_id
				, product_name
				, product_photo
				, stock_unit
				, cost_price
				, selling_price
				, discount_minimum_quantity
				, discount_amount
				, quantity
				, subtotal
				, buyer_note
				, revised_quantity
				, revised_subtotal
				, revision_note
				, out_of_stock
				, promotion_item_id
				, promotion_discount
				, excluded_from_voucher
			FROM transaction_items
			WHERE transaction_id = $1
				AND id = $2
			FOR NO KEY UPDATE`,
			request.ID,
			itemRequest.ID,
		).Scan(
			&itemResponse.ID,
			&itemResponse.TransactionID,
			&itemResponse.ProductVariantID,
			&itemResponse.ProductID,
			&itemResponse.ProductName,
			&itemResponse.ProductPhoto,
			&itemResponse.StockUnit,
			&itemResponse.CostPrice,
			&itemResponse.SellingPrice,
			&itemResponse.DiscountMinimumQuantity,
			&itemResponse.DiscountAmount,
			&itemResponse.Quantity,
			&itemResponse.Subtotal,
			&itemResponse.BuyerNote,
			&itemResponse.RevisedQuantity,
			&itemResponse.RevisedSubtotal,
			&itemResponse.RevisionNote,
			&itemResponse.OutOfStock,
			&itemResponse.PromotionItemID,
			&itemResponse.PromotionDiscount,
			&itemResponse.ExcludedFromVoucher,
		); err != nil {
			helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
			return nil, err
		}
		params = params[:0]
		sb.Reset()
		_, _ = sb.WriteString("UPDATE transaction_items SET")
		if itemResponse.RevisedQuantity != itemRequest.RevisedQuantity {
			params = append(params, itemRequest.RevisedQuantity)
			if n = len(params); n > 1 {
				_, _ = sb.WriteString(",")
			}
			_, _ = fmt.Fprintf(sb, " revised_quantity = $%d", n)
		}
		if itemResponse.RevisedSubtotal != itemRequest.RevisedSubtotal {
			params = append(params, itemRequest.RevisedSubtotal)
			if n = len(params); n > 1 {
				_, _ = sb.WriteString(",")
			}
			_, _ = fmt.Fprintf(sb, " revised_subtotal = $%d", n)
		}
		if itemResponse.RevisionNote != itemRequest.RevisionNote {
			params = append(params, itemRequest.RevisionNote)
			if n = len(params); n > 1 {
				_, _ = sb.WriteString(",")
			}
			_, _ = fmt.Fprintf(sb, " revision_note = $%d", n)
		}
		if itemResponse.OutOfStock != itemRequest.OutOfStock {
			params = append(params, itemRequest.OutOfStock)
			if n = len(params); n > 1 {
				_, _ = sb.WriteString(",")
			}
			_, _ = fmt.Fprintf(sb, " out_of_stock = $%d", n)
		}
		if len(params) == 0 {
			response.Items[i] = &itemResponse
			continue
		}
		params = append(params, itemRequest.ID)
		_, _ = fmt.Fprintf(
			sb,
			` WHERE id = $%d
			RETURNING id
				, transaction_id
				, product_variant_id
				, product_id
				, product_name
				, product_photo
				, stock_unit
				, cost_price
				, selling_price
				, discount_minimum_quantity
				, discount_amount
				, quantity
				, subtotal
				, buyer_note
				, revised_quantity
				, revised_subtotal
				, revision_note
				, out_of_stock
				, promotion_item_id
				, promotion_discount
				, excluded_from_voucher`,
			len(params),
		)
		if err = tx.QueryRow(ctx, sb.String(), params...).Scan(
			&itemResponse.ID,
			&itemResponse.TransactionID,
			&itemResponse.ProductVariantID,
			&itemResponse.ProductID,
			&itemResponse.ProductName,
			&itemResponse.ProductPhoto,
			&itemResponse.StockUnit,
			&itemResponse.CostPrice,
			&itemResponse.SellingPrice,
			&itemResponse.DiscountMinimumQuantity,
			&itemResponse.DiscountAmount,
			&itemResponse.Quantity,
			&itemResponse.Subtotal,
			&itemResponse.BuyerNote,
			&itemResponse.RevisedQuantity,
			&itemResponse.RevisedSubtotal,
			&itemResponse.RevisionNote,
			&itemResponse.OutOfStock,
			&itemResponse.PromotionItemID,
			&itemResponse.PromotionDiscount,
			&itemResponse.ExcludedFromVoucher,
		); err != nil {
			helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
			return nil, err
		}
		response.Items[i] = &itemResponse
	}
	return &response, nil
}

func (q *transactionRepository) FindVouchersUsages(
	ctx context.Context,
	userID uuid.UUID,
	voucherIDs ...uuid.UUID,
) (map[uuid.UUID]int64, error) {
	ctxt := "TransactionRepository-FindVouchersUsages"
	response := map[uuid.UUID]int64{}
	var params []any
	var n int
	sb := pools.BuilderPool.Get()
	defer func() {
		sb.Reset()
		pools.BuilderPool.Put(sb)
	}()
	sb.Reset()
	params = append(
		params,
		userID,
		models.TransactionStatusCancelled,
	)
	n = len(params)
	_, _ = fmt.Fprintf(
		sb,
		`SELECT
			voucher_id
			, COUNT(1)
		FROM transactions
		WHERE user_id = $%d
			AND status != $%d`,
		n-1, n,
	)
	if len(voucherIDs) > 0 {
		_, _ = sb.WriteString(" AND voucher_id IN (")
		for i, voucherID := range voucherIDs {
			params = append(params, voucherID)
			if i > 0 {
				_, _ = sb.WriteString(",")
			}
			_, _ = fmt.Fprintf(sb, "$%d", len(params))
		}
		_, _ = sb.WriteString(")")
	}
	_, _ = sb.WriteString(" GROUP BY voucher_id HAVING COUNT(1) > 0")
	rows, err := q.dbRead.Query(ctx, sb.String(), params...)
	if errors.Is(err, pgx.ErrNoRows) {
		err = nil
	}
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrQuery")
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var voucherID uuid.UUID
		var usages int64
		if err = rows.Scan(
			&voucherID,
			&usages,
		); err != nil {
			helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
			return nil, err
		}
		response[voucherID] = usages
	}
	if err = rows.Err(); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrErr")
		return nil, err
	}
	return response, nil
}

func (q *transactionRepository) FindPromotionsUsages(
	ctx context.Context,
	userID uuid.UUID,
	promotionIDs ...uuid.UUID,
) (map[uuid.UUID]int64, error) {
	ctxt := "TransactionRepository-FindPromotionsUsages"
	response := map[uuid.UUID]int64{}
	var params []any
	var n int
	sb := pools.BuilderPool.Get()
	defer func() {
		sb.Reset()
		pools.BuilderPool.Put(sb)
	}()
	sb.Reset()
	params = append(
		params,
		userID,
		models.TransactionStatusCancelled,
	)
	n = len(params)
	_, _ = fmt.Fprintf(
		sb,
		`SELECT
			promotion_id
			, COUNT(1)
		FROM transactions
		WHERE user_id = $%d
			AND status != $%d`,
		n-1, n,
	)
	if len(promotionIDs) > 0 {
		_, _ = sb.WriteString(" AND promotion_id IN (")
		for i, promotionID := range promotionIDs {
			params = append(params, promotionID)
			if i > 0 {
				_, _ = sb.WriteString(",")
			}
			_, _ = fmt.Fprintf(sb, "$%d", len(params))
		}
		_, _ = sb.WriteString(")")
	}
	_, _ = sb.WriteString(" GROUP BY promotion_id HAVING COUNT(1) > 0")
	rows, err := q.dbRead.Query(ctx, sb.String(), params...)
	if errors.Is(err, pgx.ErrNoRows) {
		err = nil
	}
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrQuery")
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var promotionID uuid.UUID
		var usages int64
		if err = rows.Scan(
			&promotionID,
			&usages,
		); err != nil {
			helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
			return nil, err
		}
		response[promotionID] = usages
	}
	if err = rows.Err(); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrErr")
		return nil, err
	}
	return response, nil
}

func (q *transactionRepository) buildCondition(request *models.TransactionFilter, sb *strings.Builder) (condition string, params []any) {
	var conds []string
	if len(request.TransactionIDs) > 0 {
		sb.Reset()
		_, _ = sb.WriteString("id IN (")
		for i, transactionID := range request.TransactionIDs {
			params = append(params, transactionID)
			if i > 0 {
				_, _ = sb.WriteString(",")
			}
			_, _ = fmt.Fprintf(sb, "$%d", len(params))
		}
		_, _ = sb.WriteString(")")
		conds = append(conds, sb.String())
	}
	if len(request.ExcludedTransactionIDs) > 0 {
		sb.Reset()
		_, _ = sb.WriteString("id NOT IN (")
		for i, excludedTransactionID := range request.ExcludedTransactionIDs {
			params = append(params, excludedTransactionID)
			if i > 0 {
				_, _ = sb.WriteString(",")
			}
			_, _ = fmt.Fprintf(sb, "$%d", len(params))
		}
		_, _ = sb.WriteString(")")
		conds = append(conds, sb.String())
	}
	if len(request.UserIDs) > 0 {
		sb.Reset()
		_, _ = sb.WriteString("user_id IN (")
		for i, buyerID := range request.UserIDs {
			params = append(params, buyerID)
			if i > 0 {
				_, _ = sb.WriteString(",")
			}
			_, _ = fmt.Fprintf(sb, "$%d", len(params))
		}
		_, _ = sb.WriteString(")")
		conds = append(conds, sb.String())
	}
	if len(request.CartIDs) > 0 {
		sb.Reset()
		_, _ = sb.WriteString("cart_id IN (")
		for i, cartID := range request.CartIDs {
			params = append(params, cartID)
			if i > 0 {
				_, _ = sb.WriteString(",")
			}
			_, _ = fmt.Fprintf(sb, "$%d", len(params))
		}
		_, _ = sb.WriteString(")")
		conds = append(conds, sb.String())
	}
	if len(request.VoucherIDs) > 0 {
		sb.Reset()
		_, _ = sb.WriteString("voucher_id IN (")
		for i, voucherID := range request.VoucherIDs {
			params = append(params, voucherID)
			if i > 0 {
				_, _ = sb.WriteString(",")
			}
			_, _ = fmt.Fprintf(sb, "$%d", len(params))
		}
		_, _ = sb.WriteString(")")
		conds = append(conds, sb.String())
	}
	if len(request.PaymentReferences) > 0 {
		sb.Reset()
		_, _ = sb.WriteString("payment_reference IN (")
		for i, paymentReference := range request.PaymentReferences {
			params = append(params, paymentReference)
			if i > 0 {
				_, _ = sb.WriteString(",")
			}
			_, _ = fmt.Fprintf(sb, "$%d", len(params))
		}
		_, _ = sb.WriteString(")")
		conds = append(conds, sb.String())
	}
	if len(request.PaymentNotificationIDs) > 0 {
		sb.Reset()
		_, _ = sb.WriteString("payment_notification_id IN (")
		for i, paymentNotificationID := range request.PaymentNotificationIDs {
			params = append(params, paymentNotificationID)
			if i > 0 {
				_, _ = sb.WriteString(",")
			}
			_, _ = fmt.Fprintf(sb, "$%d", len(params))
		}
		_, _ = sb.WriteString(")")
		conds = append(conds, sb.String())
	}
	if !request.CreatedAtStart.IsZero() {
		params = append(params, request.CreatedAtStart)
		sb.Reset()
		_, _ = fmt.Fprintf(sb, "created_at >= $%d", len(params))
		conds = append(conds, sb.String())
	}
	if !request.CreatedAtEnd.IsZero() {
		params = append(params, request.CreatedAtEnd)
		sb.Reset()
		_, _ = fmt.Fprintf(sb, "created_at <= $%d", len(params))
		conds = append(conds, sb.String())
	}
	if !request.PaymentDueDate.IsZero() {
		params = append(params, request.PaymentDueDate)
		sb.Reset()
		_, _ = fmt.Fprintf(sb, "payment_due_date < $%d", len(params))
		conds = append(conds, sb.String())
	}
	if !request.ShippedAt.IsZero() {
		params = append(params, request.ShippedAt)
		sb.Reset()
		_, _ = fmt.Fprintf(sb, "shipped_at < $%d", len(params))
		conds = append(conds, sb.String())
	}
	if len(request.TransactionStatuses) > 0 {
		sb.Reset()
		_, _ = sb.WriteString("status IN (")
		for i, transactionStatus := range request.TransactionStatuses {
			params = append(params, transactionStatus)
			if i > 0 {
				_, _ = sb.WriteString(",")
			}
			_, _ = fmt.Fprintf(sb, "$%d", len(params))
		}
		_, _ = sb.WriteString(")")
		conds = append(conds, sb.String())
	}
	if len(request.ExcludedTransactionStatuses) > 0 {
		sb.Reset()
		_, _ = sb.WriteString("status NOT IN (")
		for i, excludedTransactionStatus := range request.ExcludedTransactionStatuses {
			params = append(params, excludedTransactionStatus)
			if i > 0 {
				_, _ = sb.WriteString(",")
			}
			_, _ = fmt.Fprintf(sb, "$%d", len(params))
		}
		_, _ = sb.WriteString(")")
		conds = append(conds, sb.String())
	}
	if len(request.TransactionSubStatuses) > 0 {
		sb.Reset()
		_, _ = sb.WriteString("sub_status IN (")
		for i, transactionSubStatus := range request.TransactionSubStatuses {
			params = append(params, transactionSubStatus)
			if i > 0 {
				_, _ = sb.WriteString(",")
			}
			_, _ = fmt.Fprintf(sb, "$%d", len(params))
		}
		_, _ = sb.WriteString(")")
		conds = append(conds, sb.String())
	}
	if len(request.ReferrerIDs) > 0 {
		sb.Reset()
		_, _ = sb.WriteString("referrer_id IN (")
		for i, referrerID := range request.ReferrerIDs {
			params = append(params, referrerID)
			if i > 0 {
				_, _ = sb.WriteString(",")
			}
			_, _ = fmt.Fprintf(sb, "$%d", len(params))
		}
		_, _ = sb.WriteString(")")
		conds = append(conds, sb.String())
	}
	if request.Keyword != "" {
		sb.Reset()
		_, _ = fmt.Fprintf(sb, "%%%s%%", request.Keyword)
		params = append(params, sb.String())
		sb.Reset()
		_, _ = fmt.Fprintf(sb, `reference_number LIKE $%d`, len(params))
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

func (q *transactionRepository) FindDeliveryAddressIDs(
	ctx context.Context,
	tx pgx.Tx,
	userID uuid.UUID,
) ([]uuid.UUID, error) {
	ctxt := "TransactionRepository-FindDeliveryAddressIDs"
	rows, err := tx.Query(ctx, `SELECT DISTINCT delivery_address_id FROM transactions WHERE user_id = $1`, userID)
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrQuery")
		return nil, err
	}
	defer rows.Close()
	var response []uuid.UUID
	for rows.Next() {
		var id uuid.UUID
		if err = rows.Scan(&id); err != nil {
			helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
			return nil, err
		}
		response = append(response, id)
	}
	if err = rows.Err(); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrRows")
		return nil, err
	}
	return response, nil
}

func (q *transactionRepository) AnonymizeUserTransactions(
	ctx context.Context,
	tx pgx.Tx,
	userID,
	deliveryAddressID uuid.UUID,
) (int64, error) {
	ctxt := "TransactionRepository-AnonymizeUserTransactions"
	result, err := tx.Exec(
		ctx,
		`UPDATE transactions SET
			recipient_name = ''
			, recipient_mobile_phone = ''
			, buyer_note = ''
			, delivery_address_id = $2
			, delivery_destination_latitude = '0'
			, delivery_destination_longitude = '0'
			, delivery_street_address = ''
			, delivery_street_address_note = ''
			, complaint = CASE WHEN complaint IS NULL THEN NULL ELSE '' END
			, cancellation_reason = CASE WHEN cancellation_reason IS NULL THEN NULL ELSE '' END
		WHERE user_id = $1
			AND (recipient_name <> '' OR delivery_address_id <> $2)`,
		userID,
		deliveryAddressID,
	)
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
		return 0, err
	}
	return result.RowsAffected(), nil
}

func (q *transactionRepository) CountProductOrders(
	ctx context.Context,
	completedSince models.NanoTime,
) (map[uuid.UUID]int64, error) {
	ctxt := "TransactionRepository-CountProductOrders"
	rows, err := q.dbRead.Query(
		ctx,
		`SELECT i.product_id, COUNT(DISTINCT i.transaction_id)
		FROM transaction_items i
		JOIN transactions t ON t.id = i.transaction_id
		WHERE t.status = $1
			AND t.completed_at >= $2
			AND NOT i.out_of_stock
			AND i.revised_quantity > 0
		GROUP BY i.product_id`,
		models.TransactionStatusCompleted,
		completedSince,
	)
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrQuery")
		return nil, err
	}
	defer rows.Close()
	response := map[uuid.UUID]int64{}
	for rows.Next() {
		var productID uuid.UUID
		var count int64
		if err = rows.Scan(&productID, &count); err != nil {
			helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
			return nil, err
		}
		response[productID] = count
	}
	if err = rows.Err(); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrErr")
		return nil, err
	}
	return response, nil
}

func (q *transactionRepository) CountProductPairs(
	ctx context.Context,
	completedSince models.NanoTime,
	minOrders int64,
) ([]*models.ProductPairCount, error) {
	ctxt := "TransactionRepository-CountProductPairs"
	rows, err := q.dbRead.Query(
		ctx,
		`SELECT a.product_id, b.product_id, COUNT(DISTINCT a.transaction_id)
		FROM transaction_items a
		JOIN transaction_items b ON b.transaction_id = a.transaction_id AND b.product_id <> a.product_id
		JOIN transactions t ON t.id = a.transaction_id
		WHERE t.status = $1
			AND t.completed_at >= $2
			AND NOT a.out_of_stock
			AND a.revised_quantity > 0
			AND NOT b.out_of_stock
			AND b.revised_quantity > 0
		GROUP BY a.product_id, b.product_id
		HAVING COUNT(DISTINCT a.transaction_id) >= $3`,
		models.TransactionStatusCompleted,
		completedSince,
		minOrders,
	)
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrQuery")
		return nil, err
	}
	defer rows.Close()
	var response []*models.ProductPairCount
	for rows.Next() {
		var count models.ProductPairCount
		if err = rows.Scan(&count.ProductID, &count.PairedProductID, &count.Orders); err != nil {
			helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
			return nil, err
		}
		response = append(response, &count)
	}
	if err = rows.Err(); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrErr")
		return nil, err
	}
	return response, nil
}

func (q *transactionRepository) FindBuyerOrderCounts(
	ctx context.Context,
	start,
	end models.NanoTime,
) (map[uuid.UUID]int64, error) {
	ctxt := "TransactionRepository-FindBuyerOrderCounts"
	rows, err := q.dbRead.Query(
		ctx,
		`SELECT user_id, COUNT(1)
		FROM transactions
		WHERE created_at >= $1
			AND created_at < $2
		GROUP BY user_id`,
		start,
		end,
	)
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrQuery")
		return nil, err
	}
	defer rows.Close()
	response := map[uuid.UUID]int64{}
	for rows.Next() {
		var userID uuid.UUID
		var count int64
		if err = rows.Scan(&userID, &count); err != nil {
			helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
			return nil, err
		}
		response[userID] = count
	}
	if err = rows.Err(); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrErr")
		return nil, err
	}
	return response, nil
}

func (q *transactionRepository) FindBuyersOrderedBefore(
	ctx context.Context,
	userIDs []uuid.UUID,
	before models.NanoTime,
) (map[uuid.UUID]struct{}, error) {
	ctxt := "TransactionRepository-FindBuyersOrderedBefore"
	response := map[uuid.UUID]struct{}{}
	if len(userIDs) == 0 {
		return response, nil
	}
	var sb strings.Builder
	params := make([]any, 0, len(userIDs)+1)
	params = append(params, before)
	_, _ = sb.WriteString("SELECT DISTINCT user_id FROM transactions WHERE created_at < $1 AND user_id IN (")
	for i, userID := range userIDs {
		if i > 0 {
			_, _ = sb.WriteString(", ")
		}
		params = append(params, userID)
		_, _ = fmt.Fprintf(&sb, "$%d", len(params))
	}
	_, _ = sb.WriteString(")")
	rows, err := q.dbRead.Query(ctx, sb.String(), params...)
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrQuery")
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var userID uuid.UUID
		if err = rows.Scan(&userID); err != nil {
			helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
			return nil, err
		}
		response[userID] = struct{}{}
	}
	if err = rows.Err(); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrErr")
		return nil, err
	}
	return response, nil
}

func (q *transactionRepository) SumCompletedTransactions(
	ctx context.Context,
	start,
	end models.NanoTime,
) (*models.CompletedTransactionSums, error) {
	ctxt := "TransactionRepository-SumCompletedTransactions"
	var response models.CompletedTransactionSums
	// paid: money and wallet, after the seller's revisions (revised_payment_amount is the money part)
	if err := q.dbRead.QueryRow(
		ctx,
		`SELECT
			COUNT(1)
			, COALESCE(SUM(revised_shopping_cost), 0)
			, COALESCE(SUM(delivery_estimated_cost), 0)
			, COALESCE(SUM(revised_payment_amount + wallet_discount), 0)
			, COALESCE(SUM(delivery_actual_cost), 0)
			, COALESCE(SUM(payment_fee), 0)
		FROM transactions
		WHERE status = $1
			AND completed_at >= $2
			AND completed_at < $3`,
		models.TransactionStatusCompleted,
		start,
		end,
	).Scan(
		&response.Count,
		&response.GrossSales,
		&response.DeliveryFees,
		&response.Paid,
		&response.DeliveryCosts,
		&response.PaymentFees,
	); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
		return nil, err
	}
	return &response, nil
}

func (q *transactionRepository) CountCancelledTransactions(
	ctx context.Context,
	start,
	end models.NanoTime,
) (int64, error) {
	ctxt := "TransactionRepository-CountCancelledTransactions"
	var response int64
	if err := q.dbRead.QueryRow(
		ctx,
		`SELECT COUNT(1)
		FROM transactions
		WHERE status = $1
			AND cancelled_at >= $2
			AND cancelled_at < $3`,
		models.TransactionStatusCancelled,
		start,
		end,
	).Scan(&response); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
		return 0, err
	}
	return response, nil
}

func (q *transactionRepository) SumProductSales(
	ctx context.Context,
	start,
	end models.NanoTime,
) ([]*models.ProductSales, error) {
	ctxt := "TransactionRepository-SumProductSales"
	// a product keeps the name of its latest line (MAX: one name per product in a day)
	rows, err := q.dbRead.Query(
		ctx,
		`SELECT
			i.product_id
			, MAX(i.product_name)
			, COUNT(DISTINCT i.transaction_id)
			, SUM(i.revised_quantity)
			, SUM(i.revised_subtotal)
			, SUM(i.cost_price * i.revised_quantity)
		FROM transaction_items i
		JOIN transactions t ON t.id = i.transaction_id
		WHERE t.status = $1
			AND t.completed_at >= $2
			AND t.completed_at < $3
			AND NOT i.out_of_stock
			AND i.revised_quantity > 0
		GROUP BY i.product_id`,
		models.TransactionStatusCompleted,
		start,
		end,
	)
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrQuery")
		return nil, err
	}
	defer rows.Close()
	var response []*models.ProductSales
	for rows.Next() {
		var productSales models.ProductSales
		if err = rows.Scan(
			&productSales.ProductID,
			&productSales.ProductName,
			&productSales.Orders,
			&productSales.Quantity,
			&productSales.Sales,
			&productSales.CostOfGoods,
		); err != nil {
			helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
			return nil, err
		}
		response = append(response, &productSales)
	}
	if err = rows.Err(); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrErr")
		return nil, err
	}
	return response, nil
}

func (q *transactionRepository) FindFirstTransactionTime(ctx context.Context) (*models.NanoTime, error) {
	ctxt := "TransactionRepository-FindFirstTransactionTime"
	var response *models.NanoTime
	if err := q.dbRead.QueryRow(ctx, "SELECT MIN(created_at) FROM transactions").Scan(&response); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
		return nil, err
	}
	return response, nil
}
