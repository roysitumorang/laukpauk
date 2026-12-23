package repositories

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/govalues/decimal"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/roysitumorang/laukpauk/helper"
	"github.com/roysitumorang/laukpauk/models"
	"github.com/roysitumorang/laukpauk/pools"
)

type PaymentChannelRepository interface {
	FindPaymentChannels(
		ctx context.Context,
		request *models.PaymentChannelFilter,
	) ([]*models.PaymentChannel, int64, int64, error)
	FindPaymentChannel(
		ctx context.Context,
		request *models.PaymentChannelFilter,
	) (*models.PaymentChannel, error)
	// SyncPaymentChannels saves a gateway's channels as it lists them (new ones added, the others updated and
	// active) and turns off that gateway's channels it no longer lists; they stay for the orders paid through them.
	SyncPaymentChannels(
		ctx context.Context,
		gateway models.PaymentGateway,
		channels []*models.PaymentChannel,
	) error
}

type paymentChannelRepository struct {
	dbRead,
	dbWrite *pgxpool.Pool
}

func NewPaymentChannelRepository(
	dbRead,
	dbWrite *pgxpool.Pool,
) PaymentChannelRepository {
	return &paymentChannelRepository{
		dbRead:  dbRead,
		dbWrite: dbWrite,
	}
}

func (q *paymentChannelRepository) FindPaymentChannels(
	ctx context.Context,
	request *models.PaymentChannelFilter,
) ([]*models.PaymentChannel, int64, int64, error) {
	ctxt := "PaymentChannelRepository-FindPaymentChannels"
	sb := pools.BuilderPool.Get()
	defer func() {
		sb.Reset()
		pools.BuilderPool.Put(sb)
	}()
	sb.Reset()
	condition, params := q.buildCondition(request, sb)
	sb.Reset()
	_, _ = fmt.Fprintf(sb, "SELECT COUNT(1) FROM payment_channels %s", condition)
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
			, payment_gateway
			, name
			, channel_code
			, payment_type
			, minimum_amount
			, maximum_amount
			, active
			, created_at
		FROM payment_channels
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
	var response []*models.PaymentChannel
	for rows.Next() {
		var paymentChannel models.PaymentChannel
		if err = rows.Scan(
			&paymentChannel.ID,
			&paymentChannel.PaymentGateway,
			&paymentChannel.Name,
			&paymentChannel.ChannelCode,
			&paymentChannel.PaymentType,
			&paymentChannel.MinimumAmount,
			&paymentChannel.MaximumAmount,
			&paymentChannel.Active,
			&paymentChannel.CreatedAt,
		); err != nil {
			helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
			return nil, 0, 0, helper.Unexpected(err)
		}
		offset++
		paymentChannel.RowNo = offset
		response = append(response, &paymentChannel)
	}
	if err = rows.Err(); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrErr")
		return nil, 0, 0, helper.Unexpected(err)
	}
	return response, total, pages, nil
}

func (q *paymentChannelRepository) FindPaymentChannel(
	ctx context.Context,
	request *models.PaymentChannelFilter,
) (*models.PaymentChannel, error) {
	ctxt := "PaymentChannelRepository-FindPaymentChannel"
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
			, payment_gateway
			, name
			, channel_code
			, payment_type
			, minimum_amount
			, maximum_amount
			, active
			, created_at
		FROM payment_channels %s`,
		condition,
	)
	query := sb.String()
	var response models.PaymentChannel
	err := q.dbRead.QueryRow(ctx, query, params...).Scan(
		&response.ID,
		&response.PaymentGateway,
		&response.Name,
		&response.ChannelCode,
		&response.PaymentType,
		&response.MinimumAmount,
		&response.MaximumAmount,
		&response.Active,
		&response.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return &response, models.ErrPaymentChannelNotFound
	}
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
		return &response, helper.Unexpected(err)
	}
	return &response, nil
}

func (q *paymentChannelRepository) buildCondition(request *models.PaymentChannelFilter, sb *strings.Builder) (condition string, params []any) {
	var conds []string
	if len(request.PaymentChannelIDs) > 0 {
		sb.Reset()
		params = append(params, request.PaymentChannelIDs)
		_, _ = fmt.Fprintf(sb, "id = ANY($%d)", len(params))
		conds = append(conds, sb.String())
	}
	if len(request.PaymentGateways) > 0 {
		sb.Reset()
		paymentGateways := make([]int16, len(request.PaymentGateways))
		for i, paymentGateway := range request.PaymentGateways {
			paymentGateways[i] = int16(paymentGateway)
		}
		params = append(params, paymentGateways)
		_, _ = fmt.Fprintf(sb, "payment_gateway = ANY($%d)", len(params))
		conds = append(conds, sb.String())
	}
	if request.ActiveOnly {
		conds = append(conds, "active")
	}
	if request.Amount > 0 {
		params = append(params, request.Amount)
		sb.Reset()
		_, _ = fmt.Fprintf(sb, "($%d BETWEEN minimum_amount AND maximum_amount)", len(params))
		conds = append(conds, sb.String())
	}
	if request.Keyword != "" {
		sb.Reset()
		_, _ = fmt.Fprintf(sb, "%%%s%%", request.Keyword)
		params = append(params, sb.String())
		sb.Reset()
		_, _ = fmt.Fprintf(sb, "name LIKE $%d", len(params))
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

func (q *paymentChannelRepository) SyncPaymentChannels(
	ctx context.Context,
	gateway models.PaymentGateway,
	channels []*models.PaymentChannel,
) error {
	ctxt := "PaymentChannelRepository-SyncPaymentChannels"
	tx, err := q.dbWrite.Begin(ctx)
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrBegin")
		return helper.Unexpected(err)
	}
	defer func() {
		if err := tx.Rollback(ctx); err != nil && !errors.Is(err, pgx.ErrTxClosed) {
			helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrRollback")
		}
	}()
	now := time.Now().UnixNano()
	codes := make([]string, len(channels))
	for i, channel := range channels {
		codes[i] = channel.ChannelCode
		if _, err = tx.Exec(
			ctx,
			`INSERT INTO payment_channels (
				payment_gateway
				, name
				, channel_code
				, payment_type
				, minimum_amount
				, maximum_amount
				, active
				, created_at
			) VALUES ($1, $2, $3, $4, $5, $6, true, $7)
			ON CONFLICT (payment_gateway, channel_code) DO UPDATE SET
				name = EXCLUDED.name
				, payment_type = EXCLUDED.payment_type
				, minimum_amount = EXCLUDED.minimum_amount
				, maximum_amount = EXCLUDED.maximum_amount
				, active = true`,
			int16(gateway),
			channel.Name,
			channel.ChannelCode,
			int16(channel.PaymentType),
			channel.MinimumAmount,
			channel.MaximumAmount,
			now,
		); err != nil {
			helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrInsert")
			return helper.Unexpected(err)
		}
	}
	if _, err = tx.Exec(
		ctx,
		`UPDATE payment_channels SET active = false
		WHERE payment_gateway = $1 AND active AND NOT (channel_code = ANY($2))`,
		int16(gateway),
		codes,
	); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrUpdate")
		return helper.Unexpected(err)
	}
	if err = tx.Commit(ctx); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrCommit")
		return helper.Unexpected(err)
	}
	return nil
}
