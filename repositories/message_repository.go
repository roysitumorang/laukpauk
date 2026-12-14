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

type MessageRepository interface {
	// DeleteUserMessages deletes every WhatsApp message to or from the users; answers how many.
	DeleteUserMessages(ctx context.Context, userIDs ...uuid.UUID) (int64, error)
	FindMessages(
		ctx context.Context,
		request *models.MessageFilter,
	) ([]*models.Message, int64, int64, error)
	FindMessage(
		ctx context.Context,
		request *models.MessageFilter,
	) (*models.Message, error)
	CreateMessage(
		ctx context.Context,
		tx pgx.Tx,
		request *models.Message,
	) (*models.Message, error)
	UpdateMessage(
		ctx context.Context,
		tx pgx.Tx,
		request *models.Message,
	) (*models.Message, error)
	DeleteMessage(
		ctx context.Context,
		tx pgx.Tx,
		messageID uuid.UUID,
	) (int64, error)
	UpdateDeliveryStatus(
		ctx context.Context,
		tx pgx.Tx,
		providerMessageID,
		deliveryStatus string,
		updatedAt models.NanoTime,
	) (int64, error)
}

type messageRepository struct {
	dbRead,
	dbWrite *pgxpool.Pool
}

func NewMessageRepository(
	dbRead,
	dbWrite *pgxpool.Pool,
) MessageRepository {
	return &messageRepository{
		dbRead:  dbRead,
		dbWrite: dbWrite,
	}
}

func (q *messageRepository) FindMessages(
	ctx context.Context,
	request *models.MessageFilter,
) ([]*models.Message, int64, int64, error) {
	ctxt := "MessageRepository-FindMessages"
	sb := pools.BuilderPool.Get()
	defer func() {
		sb.Reset()
		pools.BuilderPool.Put(sb)
	}()
	sb.Reset()
	condition, params := q.buildCondition(request, sb)
	sb.Reset()
	_, _ = fmt.Fprintf(sb, "SELECT COUNT(1) FROM messages %s", condition)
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
			, user_id
			, mobile_phone
			, message_type
			, body
			, delivery_status
			, provider_message_id
			, channel
			, created_by
			, created_at
			, updated_at
			, sent_at
		FROM messages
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
	var response []*models.Message
	for rows.Next() {
		var message models.Message
		if err = rows.Scan(
			&message.ID,
			&message.UserID,
			&message.MobilePhone,
			&message.MessageType,
			&message.Body,
			&message.DeliveryStatus,
			&message.ProviderMessageID,
			&message.Channel,
			&message.CreatedBy,
			&message.CreatedAt,
			&message.UpdatedAt,
			&message.SentAt,
		); err != nil {
			helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
			return nil, 0, 0, err
		}
		offset++
		message.RowNo = offset
		response = append(response, &message)
	}
	if err = rows.Err(); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrErr")
		return nil, 0, 0, err
	}
	return response, total, pages, nil
}

func (q *messageRepository) FindMessage(
	ctx context.Context,
	request *models.MessageFilter,
) (*models.Message, error) {
	ctxt := "MessageRepository-FindMessage"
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
			, mobile_phone
			, message_type
			, body
			, delivery_status
			, provider_message_id
			, channel
			, created_by
			, created_at
			, updated_at
			, sent_at
		FROM messages %s`,
		condition,
	)
	var response models.Message
	err := q.dbRead.QueryRow(ctx, sb.String(), params...).Scan(
		&response.ID,
		&response.UserID,
		&response.MobilePhone,
		&response.MessageType,
		&response.Body,
		&response.DeliveryStatus,
		&response.ProviderMessageID,
		&response.Channel,
		&response.CreatedBy,
		&response.CreatedAt,
		&response.UpdatedAt,
		&response.SentAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, models.ErrMessageNotFound
	}
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
		return nil, err
	}
	return &response, nil
}

func (q *messageRepository) CreateMessage(
	ctx context.Context,
	tx pgx.Tx,
	request *models.Message,
) (*models.Message, error) {
	ctxt := "MessageRepository-CreateMessage"
	var response models.Message
	if err := tx.QueryRow(
		ctx,
		`INSERT INTO messages (
			user_id
			, mobile_phone
			, message_type
			, body
			, created_by
			, created_at
			, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id
			, user_id
			, mobile_phone
			, message_type
			, body
			, delivery_status
			, provider_message_id
			, channel
			, created_by
			, created_at
			, updated_at
			, sent_at`,
		request.UserID,
		request.MobilePhone,
		request.MessageType,
		request.Body,
		request.CreatedBy,
		request.CreatedAt,
		request.UpdatedAt,
	).Scan(
		&response.ID,
		&response.UserID,
		&response.MobilePhone,
		&response.MessageType,
		&response.Body,
		&response.DeliveryStatus,
		&response.ProviderMessageID,
		&response.Channel,
		&response.CreatedBy,
		&response.CreatedAt,
		&response.UpdatedAt,
		&response.SentAt,
	); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
		return nil, err
	}
	return &response, nil
}

func (q *messageRepository) UpdateMessage(
	ctx context.Context,
	tx pgx.Tx,
	request *models.Message,
) (*models.Message, error) {
	ctxt := "MessageRepository-UpdateMessage"
	var response models.Message
	err := tx.QueryRow(
		ctx,
		`SELECT
			id
			, user_id
			, mobile_phone
			, message_type
			, body
			, delivery_status
			, provider_message_id
			, channel
			, created_by
			, created_at
			, updated_at
			, sent_at
		FROM messages
		WHERE id = $1
		FOR NO KEY UPDATE`,
		request.ID,
	).Scan(
		&response.ID,
		&response.UserID,
		&response.MobilePhone,
		&response.MessageType,
		&response.Body,
		&response.DeliveryStatus,
		&response.ProviderMessageID,
		&response.Channel,
		&response.CreatedBy,
		&response.CreatedAt,
		&response.UpdatedAt,
		&response.SentAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, models.ErrMessageNotFound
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
	_, _ = sb.WriteString("UPDATE messages SET")
	if (response.DeliveryStatus == nil && request.DeliveryStatus != nil) ||
		(response.DeliveryStatus != nil && request.DeliveryStatus == nil) ||
		(response.DeliveryStatus != nil && request.DeliveryStatus != nil &&
			*response.DeliveryStatus != *request.DeliveryStatus) {
		params = append(params, request.DeliveryStatus)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " delivery_status = $%d", n)
	}
	if (response.ProviderMessageID == nil && request.ProviderMessageID != nil) ||
		(response.ProviderMessageID != nil && request.ProviderMessageID == nil) ||
		(response.ProviderMessageID != nil && request.ProviderMessageID != nil &&
			*response.ProviderMessageID != *request.ProviderMessageID) {
		params = append(params, request.ProviderMessageID)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " provider_message_id = $%d", n)
	}
	if (response.Channel == nil) != (request.Channel == nil) ||
		(response.Channel != nil && request.Channel != nil && *response.Channel != *request.Channel) {
		params = append(params, request.Channel)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " channel = $%d", n)
	}
	if !response.UpdatedAt.Equal(request.UpdatedAt.Time) {
		params = append(params, request.UpdatedAt)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " updated_at = $%d", n)
	}
	if (response.SentAt == nil && request.SentAt != nil) ||
		(response.SentAt != nil && request.SentAt == nil) ||
		(response.SentAt != nil && request.SentAt != nil &&
			!response.SentAt.Equal(request.SentAt.Time)) {
		params = append(params, request.SentAt)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " sent_at = $%d", n)
	}
	if len(params) == 0 {
		return &response, nil
	}
	params = append(params, request.ID)
	_, _ = fmt.Fprintf(
		sb,
		` WHERE id = $%d
		RETURNING id
			, user_id
			, mobile_phone
			, message_type
			, body
			, delivery_status
			, provider_message_id
			, channel
			, created_by
			, created_at
			, updated_at
			, sent_at`,
		len(params),
	)
	if err = tx.QueryRow(ctx, sb.String(), params...).Scan(
		&response.ID,
		&response.UserID,
		&response.MobilePhone,
		&response.MessageType,
		&response.Body,
		&response.DeliveryStatus,
		&response.ProviderMessageID,
		&response.Channel,
		&response.CreatedBy,
		&response.CreatedAt,
		&response.UpdatedAt,
		&response.SentAt,
	); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
		return nil, err
	}
	return &response, nil
}

func (q *messageRepository) DeleteMessage(
	ctx context.Context,
	tx pgx.Tx,
	messageID uuid.UUID,
) (int64, error) {
	ctxt := "MessageRepository-DeleteMessage"
	result, err := tx.Exec(
		ctx,
		`DELETE FROM messages WHERE id = $1`,
		messageID,
	)
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
	}
	return result.RowsAffected(), nil
}

// UpdateDeliveryStatus sets the delivery status of the message sent as providerMessageID, but only forward:
// accepted, sent, delivered, read, then failed, which always applies. Webhooks can arrive out of order, and the
// single UPDATE keeps two of them from undoing each other. It answers how many messages changed.
func (q *messageRepository) UpdateDeliveryStatus(
	ctx context.Context,
	tx pgx.Tx,
	providerMessageID,
	deliveryStatus string,
	updatedAt models.NanoTime,
) (int64, error) {
	ctxt := "MessageRepository-UpdateDeliveryStatus"
	result, err := tx.Exec(
		ctx,
		`UPDATE messages SET
			delivery_status = $2
			, updated_at = $3
		WHERE provider_message_id = $1
			AND array_position(ARRAY['accepted', 'sent', 'delivered', 'read', 'failed'], $2::text)
				> COALESCE(array_position(ARRAY['accepted', 'sent', 'delivered', 'read', 'failed'], delivery_status), 0)`,
		providerMessageID,
		deliveryStatus,
		updatedAt,
	)
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
		return 0, err
	}
	return result.RowsAffected(), nil
}

func (q *messageRepository) buildCondition(request *models.MessageFilter, sb *strings.Builder) (condition string, params []any) {
	var conds []string
	if len(request.MessageIDs) > 0 {
		sb.Reset()
		_, _ = sb.WriteString("id IN (")
		for i, messageID := range request.MessageIDs {
			params = append(params, messageID)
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
	if len(request.MessageTypes) > 0 {
		sb.Reset()
		_, _ = sb.WriteString("message_type IN (")
		for i, messageType := range request.MessageTypes {
			params = append(params, messageType)
			if i > 0 {
				_, _ = sb.WriteString(",")
			}
			_, _ = fmt.Fprintf(sb, "$%d", len(params))
		}
		_, _ = sb.WriteString(")")
		conds = append(conds, sb.String())
	}
	if request.DeliveryStatusBlank {
		conds = append(conds, "delivery_status IS NULL")
	}
	if len(request.DeliveryStatuses) > 0 {
		sb.Reset()
		_, _ = sb.WriteString("delivery_status IN (")
		for i, deliveryStatus := range request.DeliveryStatuses {
			params = append(params, deliveryStatus)
			if i > 0 {
				_, _ = sb.WriteString(",")
			}
			_, _ = fmt.Fprintf(sb, "$%d", len(params))
		}
		_, _ = sb.WriteString(")")
		conds = append(conds, sb.String())
	}
	if len(request.ProviderMessageIDs) > 0 {
		sb.Reset()
		_, _ = sb.WriteString("provider_message_id IN (")
		for i, providerMessageID := range request.ProviderMessageIDs {
			params = append(params, providerMessageID)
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
		n := len(params)
		sb.Reset()
		_, _ = fmt.Fprintf(
			sb,
			`EXISTS(
				SELECT 1
				FROM users
				WHERE users.id = messages.user_id
					AND (
						users.name LIKE $%d
						OR users.username LIKE $%d
						OR users.mobile_phone LIKE $%d
					)
			)`,
			n, n, n,
		)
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

func (q *messageRepository) DeleteUserMessages(ctx context.Context, userIDs ...uuid.UUID) (int64, error) {
	ctxt := "MessageRepository-DeleteUserMessages"
	if len(userIDs) == 0 {
		return 0, nil
	}
	result, err := q.dbWrite.Exec(ctx, `DELETE FROM messages WHERE user_id = ANY($1)`, userIDs)
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
		return 0, err
	}
	return result.RowsAffected(), nil
}
