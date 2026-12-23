package repositories

import (
	"context"
	"errors"
	"log/slog"
	"uuid"

	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/roysitumorang/laukpauk/helper"
	"github.com/roysitumorang/laukpauk/models"
)

// PromotionItemBuyerRepository does CRUD on promotion_item_buyers: which buyer bought which promotion item, in
// which transaction (one per buyer and item).
type PromotionItemBuyerRepository interface {
	// FindBoughtPromotionItemIDs returns which of promotionItemIDs the user already bought.
	FindBoughtPromotionItemIDs(
		ctx context.Context,
		userID uuid.UUID,
		promotionItemIDs ...uuid.UUID,
	) (map[uuid.UUID]struct{}, error)
	// CreatePromotionItemBuyer records the purchase; ErrPromotionItemAlreadyBought when the user already has one.
	CreatePromotionItemBuyer(
		ctx context.Context,
		tx pgx.Tx,
		request *models.PromotionItemBuyer,
	) error
	// DeletePromotionItemBuyers removes a transaction's purchases (it was cancelled) and returns them, so their
	// units go back to the items.
	DeletePromotionItemBuyers(
		ctx context.Context,
		tx pgx.Tx,
		transactionID uuid.UUID,
	) ([]*models.PromotionItemBuyer, error)
}

type promotionItemBuyerRepository struct {
	dbRead,
	dbWrite *pgxpool.Pool
}

func NewPromotionItemBuyerRepository(
	dbRead,
	dbWrite *pgxpool.Pool,
) PromotionItemBuyerRepository {
	return &promotionItemBuyerRepository{
		dbRead:  dbRead,
		dbWrite: dbWrite,
	}
}

func (q *promotionItemBuyerRepository) FindBoughtPromotionItemIDs(
	ctx context.Context,
	userID uuid.UUID,
	promotionItemIDs ...uuid.UUID,
) (map[uuid.UUID]struct{}, error) {
	ctxt := "PromotionItemBuyerRepository-FindBoughtPromotionItemIDs"
	response := map[uuid.UUID]struct{}{}
	if len(promotionItemIDs) == 0 {
		return response, nil
	}
	rows, err := q.dbRead.Query(
		ctx,
		`SELECT promotion_item_id
		FROM promotion_item_buyers
		WHERE user_id = $1
			AND promotion_item_id = ANY($2)`,
		userID,
		promotionItemIDs,
	)
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrQuery")
		return nil, helper.Unexpected(err)
	}
	defer rows.Close()
	for rows.Next() {
		var promotionItemID uuid.UUID
		if err = rows.Scan(&promotionItemID); err != nil {
			helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
			return nil, helper.Unexpected(err)
		}
		response[promotionItemID] = struct{}{}
	}
	if err = rows.Err(); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrErr")
		return nil, helper.Unexpected(err)
	}
	return response, nil
}

func (q *promotionItemBuyerRepository) CreatePromotionItemBuyer(
	ctx context.Context,
	tx pgx.Tx,
	request *models.PromotionItemBuyer,
) error {
	ctxt := "PromotionItemBuyerRepository-CreatePromotionItemBuyer"
	if _, err := tx.Exec(
		ctx,
		`INSERT INTO promotion_item_buyers (promotion_item_id, user_id, transaction_id, quantity, created_at)
		VALUES ($1, $2, $3, $4, $5)`,
		request.PromotionItemID,
		request.UserID,
		request.TransactionID,
		request.Quantity,
		request.CreatedAt,
	); err != nil {
		if pgxErr, ok := errors.AsType[*pgconn.PgError](err); ok &&
			pgxErr.Code == pgerrcode.UniqueViolation &&
			pgxErr.ConstraintName == "promotion_item_buyers_unique_promotion_item_user" {
			return models.ErrPromotionItemAlreadyBought
		}
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
		return helper.Unexpected(err)
	}
	return nil
}

func (q *promotionItemBuyerRepository) DeletePromotionItemBuyers(
	ctx context.Context,
	tx pgx.Tx,
	transactionID uuid.UUID,
) ([]*models.PromotionItemBuyer, error) {
	ctxt := "PromotionItemBuyerRepository-DeletePromotionItemBuyers"
	rows, err := tx.Query(
		ctx,
		`DELETE FROM promotion_item_buyers
		WHERE transaction_id = $1
		RETURNING id, promotion_item_id, user_id, transaction_id, quantity, created_at`,
		transactionID,
	)
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrQuery")
		return nil, helper.Unexpected(err)
	}
	defer rows.Close()
	var response []*models.PromotionItemBuyer
	for rows.Next() {
		var row models.PromotionItemBuyer
		if err = rows.Scan(&row.ID, &row.PromotionItemID, &row.UserID, &row.TransactionID, &row.Quantity, &row.CreatedAt); err != nil {
			helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
			return nil, helper.Unexpected(err)
		}
		response = append(response, &row)
	}
	if err = rows.Err(); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrErr")
		return nil, helper.Unexpected(err)
	}
	return response, nil
}
