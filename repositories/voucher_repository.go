package repositories

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"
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

type VoucherRepository interface {
	FindVouchers(
		ctx context.Context,
		request *models.VoucherFilter,
	) ([]*models.Voucher, int64, int64, error)
	FindVoucher(
		ctx context.Context,
		request *models.VoucherFilter,
	) (*models.Voucher, error)
	CreateVoucher(
		ctx context.Context,
		tx pgx.Tx,
		request *models.Voucher,
	) (*models.Voucher, error)
	UpdateVoucher(
		ctx context.Context,
		tx pgx.Tx,
		request *models.Voucher,
	) (*models.Voucher, error)
	ReplacePhoto(
		ctx context.Context,
		tx pgx.Tx,
		oldPhoto,
		newPhoto string,
	) error
}

type voucherRepository struct {
	dbRead,
	dbWrite *pgxpool.Pool
}

func NewVoucherRepository(
	dbRead,
	dbWrite *pgxpool.Pool,
) VoucherRepository {
	return &voucherRepository{
		dbRead:  dbRead,
		dbWrite: dbWrite,
	}
}

func (q *voucherRepository) FindVouchers(
	ctx context.Context,
	request *models.VoucherFilter,
) ([]*models.Voucher, int64, int64, error) {
	ctxt := "VoucherRepository-FindVouchers"
	sb := pools.BuilderPool.Get()
	defer func() {
		sb.Reset()
		pools.BuilderPool.Put(sb)
	}()
	sb.Reset()
	condition, params := q.buildCondition(request, sb)
	sb.Reset()
	_, _ = fmt.Fprintf(sb, "SELECT COUNT(1) FROM vouchers %s", condition)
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
			, voucher_type
			, target_audience
			, code
			, deleted_code
			, photo
			, name
			, discount
			, minimum_purchase
			, quota_per_buyer
			, excluded_products_count
			, effective_start_time
			, effective_end_time
			, effective_start_date
			, effective_end_date
			, description
			, created_by
			, created_at
			, updated_by
			, updated_at
			, deleted_by
			, deleted_at
			, deletion_reason
		FROM vouchers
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
	var response []*models.Voucher
	params = []any{}
	sb.Reset()
	_, _ = sb.WriteString("SELECT voucher_id, user_id FROM vouchers_users WHERE voucher_id IN (")
	var n int
	mapVoucherIDs := map[uuid.UUID]int{}
	for rows.Next() {
		var voucher models.Voucher
		if err = rows.Scan(
			&voucher.ID,
			&voucher.RecordStatus,
			&voucher.VoucherType,
			&voucher.TargetAudience,
			&voucher.Code,
			&voucher.DeletedCode,
			&voucher.Photo,
			&voucher.Name,
			&voucher.Discount,
			&voucher.MinimumPurchase,
			&voucher.QuotaPerBuyer,
			&voucher.ExcludedProductsCount,
			&voucher.EffectiveStartTime,
			&voucher.EffectiveEndTime,
			&voucher.EffectiveStartDate,
			&voucher.EffectiveEndDate,
			&voucher.Description,
			&voucher.CreatedBy,
			&voucher.CreatedAt,
			&voucher.UpdatedBy,
			&voucher.UpdatedAt,
			&voucher.DeletedBy,
			&voucher.DeletedAt,
			&voucher.DeletionReason,
		); err != nil {
			helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
			return nil, 0, 0, err
		}
		offset++
		voucher.RowNo = offset
		response = append(response, (&voucher).Populate())
		mapVoucherIDs[voucher.ID] = len(response) - 1
		params = append(params, voucher.ID)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, "$%d", n)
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
	var (
		voucherID,
		buyerID uuid.UUID
		i int
	)
	for rows.Next() {
		if err = rows.Scan(
			&voucherID,
			&buyerID,
		); err != nil {
			helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
			return nil, 0, 0, err
		}
		i = mapVoucherIDs[voucherID]
		voucher := response[i]
		voucher.UserIDs = append(voucher.UserIDs, buyerID)
		response[i] = voucher
	}
	if err = rows.Err(); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrErr")
		return nil, 0, 0, err
	}
	return response, total, pages, nil
}

func (q *voucherRepository) FindVoucher(
	ctx context.Context,
	request *models.VoucherFilter,
) (*models.Voucher, error) {
	ctxt := "VoucherRepository-FindVoucher"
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
			, voucher_type
			, target_audience
			, code
			, deleted_code
			, photo
			, name
			, discount
			, minimum_purchase
			, quota_per_buyer
			, excluded_products_count
			, effective_start_time
			, effective_end_time
			, effective_start_date
			, effective_end_date
			, description
			, created_by
			, created_at
			, updated_by
			, updated_at
			, deleted_by
			, deleted_at
			, deletion_reason
		FROM vouchers %s`,
		condition,
	)
	query := sb.String()
	var response models.Voucher
	err := q.dbRead.QueryRow(ctx, query, params...).Scan(
		&response.ID,
		&response.RecordStatus,
		&response.VoucherType,
		&response.TargetAudience,
		&response.Code,
		&response.DeletedCode,
		&response.Photo,
		&response.Name,
		&response.Discount,
		&response.MinimumPurchase,
		&response.QuotaPerBuyer,
		&response.ExcludedProductsCount,
		&response.EffectiveStartTime,
		&response.EffectiveEndTime,
		&response.EffectiveStartDate,
		&response.EffectiveEndDate,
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
		return nil, models.ErrVoucherNotFound
	}
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
		return nil, err
	}
	rows, err := q.dbRead.Query(
		ctx,
		`SELECT user_id
		FROM vouchers_users
		WHERE voucher_id = $1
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
	var buyerID uuid.UUID
	for rows.Next() {
		if err = rows.Scan(&buyerID); err != nil {
			helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
			return nil, err
		}
		response.UserIDs = append(response.UserIDs, buyerID)
	}
	if err = rows.Err(); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrErr")
		return nil, err
	}
	return (&response).Populate(), nil
}

func (q *voucherRepository) CreateVoucher(
	ctx context.Context,
	tx pgx.Tx,
	request *models.Voucher,
) (*models.Voucher, error) {
	ctxt := "VoucherRepository-CreateVoucher"
	var response models.Voucher
	if err := tx.QueryRow(
		ctx,
		`INSERT INTO vouchers (
			record_status
			, voucher_type
			, target_audience
			, code
			, photo
			, name
			, discount
			, minimum_purchase
			, quota_per_buyer
			, excluded_products_count
			, effective_start_time
			, effective_end_time
			, effective_start_date
			, effective_end_date
			, description
			, created_by
			, created_at
			, updated_by
			, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9,
			$10, $11, $12, $13, $14, $15, $16, $17, $18, $19
		)
		RETURNING id
			, record_status
			, voucher_type
			, target_audience
			, code
			, deleted_code
			, photo
			, name
			, discount
			, minimum_purchase
			, quota_per_buyer
			, excluded_products_count
			, effective_start_time
			, effective_end_time
			, effective_start_date
			, effective_end_date
			, description
			, created_by
			, created_at
			, updated_by
			, updated_at
			, deleted_by
			, deleted_at
			, deletion_reason`,
		request.RecordStatus,
		request.VoucherType,
		request.TargetAudience,
		request.Code,
		request.Photo,
		request.Name,
		request.Discount,
		request.MinimumPurchase,
		request.QuotaPerBuyer,
		request.ExcludedProductsCount,
		request.EffectiveStartTime,
		request.EffectiveEndTime,
		request.EffectiveStartDate,
		request.EffectiveEndDate,
		request.Description,
		request.CreatedBy,
		request.CreatedAt,
		request.UpdatedBy,
		request.UpdatedAt,
	).Scan(
		&response.ID,
		&response.RecordStatus,
		&response.VoucherType,
		&response.TargetAudience,
		&response.Code,
		&response.DeletedCode,
		&response.Photo,
		&response.Name,
		&response.Discount,
		&response.MinimumPurchase,
		&response.QuotaPerBuyer,
		&response.ExcludedProductsCount,
		&response.EffectiveStartTime,
		&response.EffectiveEndTime,
		&response.EffectiveStartDate,
		&response.EffectiveEndDate,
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
			pgxErr.ConstraintName == "vouchers_unique_code_idx" {
			err = models.ErrUniqueVoucherCodeViolation
		} else {
			helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
		}
		return nil, err
	}
	return (&response).Populate(), nil
}

func (q *voucherRepository) UpdateVoucher(
	ctx context.Context,
	tx pgx.Tx,
	request *models.Voucher,
) (*models.Voucher, error) {
	ctxt := "VoucherRepository-UpdateVoucher"
	var response models.Voucher
	err := tx.QueryRow(
		ctx,
		`SELECT
			id
			, record_status
			, voucher_type
			, target_audience
			, code
			, deleted_code
			, photo
			, name
			, discount
			, minimum_purchase
			, quota_per_buyer
			, excluded_products_count
			, effective_start_time
			, effective_end_time
			, effective_start_date
			, effective_end_date
			, description
			, created_by
			, created_at
			, updated_by
			, updated_at
			, deleted_by
			, deleted_at
			, deletion_reason
		FROM vouchers
		WHERE id = $1
		FOR UPDATE`,
		request.ID,
	).Scan(
		&response.ID,
		&response.RecordStatus,
		&response.VoucherType,
		&response.TargetAudience,
		&response.Code,
		&response.DeletedCode,
		&response.Photo,
		&response.Name,
		&response.Discount,
		&response.MinimumPurchase,
		&response.QuotaPerBuyer,
		&response.ExcludedProductsCount,
		&response.EffectiveStartTime,
		&response.EffectiveEndTime,
		&response.EffectiveStartDate,
		&response.EffectiveEndDate,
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
		return nil, models.ErrVoucherNotFound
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
	_, _ = sb.WriteString("UPDATE vouchers SET")
	if response.RecordStatus != request.RecordStatus {
		params = append(params, request.RecordStatus)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " record_status = $%d", n)
	}
	if response.VoucherType != request.VoucherType {
		params = append(params, request.VoucherType)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " voucher_type = $%d", n)
	}
	if response.TargetAudience != request.TargetAudience {
		params = append(params, request.TargetAudience)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " target_audience = $%d", n)
	}
	if (response.Code == nil && request.Code != nil) ||
		(response.Code != nil && request.Code == nil) ||
		(response.Code != nil && request.Code != nil &&
			*response.Code != *request.Code) {
		params = append(params, request.Code)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " code = $%d", n)
	}
	if (response.DeletedCode == nil && request.DeletedCode != nil) ||
		(response.DeletedCode != nil && request.DeletedCode == nil) ||
		(response.DeletedCode != nil && request.DeletedCode != nil &&
			*response.DeletedCode != *request.DeletedCode) {
		params = append(params, request.DeletedCode)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " deleted_code = $%d", n)
	}
	if response.Photo != request.Photo {
		params = append(params, request.Photo)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " photo = $%d", n)
	}
	if response.Name != request.Name {
		params = append(params, request.Name)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " name = $%d", n)
	}
	if response.Discount != request.Discount {
		params = append(params, request.Discount)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " discount = $%d", n)
	}
	if response.MinimumPurchase != request.MinimumPurchase {
		params = append(params, request.MinimumPurchase)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " minimum_purchase = $%d", n)
	}
	if response.QuotaPerBuyer != request.QuotaPerBuyer {
		params = append(params, request.QuotaPerBuyer)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " quota_per_buyer = $%d", n)
	}
	if response.ExcludedProductsCount != request.ExcludedProductsCount {
		params = append(params, request.ExcludedProductsCount)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " excluded_products_count = $%d", n)
	}
	if !response.EffectiveStartTime.Equal(request.EffectiveStartTime.Time) {
		params = append(params, request.EffectiveStartTime)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " effective_start_time = $%d", n)
	}
	if !response.EffectiveEndTime.Equal(request.EffectiveEndTime.Time) {
		params = append(params, request.EffectiveEndTime)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " effective_end_time = $%d", n)
	}
	if !response.EffectiveStartDate.Equal(request.EffectiveStartDate.Time) {
		params = append(params, request.EffectiveStartDate)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " effective_start_date = $%d", n)
	}
	if !response.EffectiveEndDate.Equal(request.EffectiveEndDate.Time) {
		params = append(params, request.EffectiveEndDate)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " effective_end_date = $%d", n)
	}
	if response.Description != request.Description {
		params = append(params, request.Description)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " description = $%d", n)
	}
	if len(params) > 0 {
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
				, voucher_type
				, target_audience
				, code
				, deleted_code
				, photo
				, name
				, discount
				, minimum_purchase
				, quota_per_buyer
				, excluded_products_count
				, effective_start_time
				, effective_end_time
				, effective_start_date
				, effective_end_date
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
			&response.VoucherType,
			&response.TargetAudience,
			&response.Code,
			&response.DeletedCode,
			&response.Photo,
			&response.Name,
			&response.Discount,
			&response.MinimumPurchase,
			&response.QuotaPerBuyer,
			&response.ExcludedProductsCount,
			&response.EffectiveStartTime,
			&response.EffectiveEndTime,
			&response.EffectiveStartDate,
			&response.EffectiveEndDate,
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
				pgxErr.ConstraintName == "vouchers_unique_code_idx" {
				err = models.ErrUniqueVoucherCodeViolation
			} else {
				helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
			}
			return nil, err
		}
	}
	rows, err := tx.Query(
		ctx,
		`SELECT user_id
		FROM vouchers_users
		WHERE voucher_id = $1
		ORDER BY id`,
		request.ID,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		err = nil
	}
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrQuery")
		return nil, err
	}
	defer rows.Close()
	mapBuyerIDs := map[uuid.UUID]struct{}{}
	var buyerID uuid.UUID
	for rows.Next() {
		if err = rows.Scan(&buyerID); err != nil {
			helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
			return nil, err
		}
		mapBuyerIDs[buyerID] = struct{}{}
	}
	if err = rows.Err(); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrErr")
		return nil, err
	}
	params = params[:0]
	params = append(params, request.ID)
	sb.Reset()
	_, _ = fmt.Fprintf(sb, "DELETE FROM vouchers_users WHERE voucher_id = $%d", len(params))
	if len(request.UserIDs) > 0 {
		_, _ = sb.WriteString(" AND user_id NOT IN (")
	}
	for _, buyerID := range request.UserIDs {
		params = append(params, buyerID)
		if n = len(params); n > 2 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " $%d", n)
		if _, ok := mapBuyerIDs[buyerID]; ok {
			continue
		}
		if _, err = tx.Exec(
			ctx,
			`INSERT INTO vouchers_users (
				voucher_id
				, user_id
				, created_at
			) VALUES ($1, $2, $3)`,
			request.ID,
			buyerID,
			request.UpdatedAt,
		); err != nil {
			helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
			return nil, err
		}
	}
	if len(request.UserIDs) > 0 {
		_, _ = sb.WriteString(")")
	}
	if _, err = tx.Exec(ctx, sb.String(), params...); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
		return nil, err
	}
	return (&response).Populate(), nil
}

func (q *voucherRepository) ReplacePhoto(
	ctx context.Context,
	tx pgx.Tx,
	oldPhoto,
	newPhoto string,
) error {
	ctxt := "VoucherRepository-ReplacePhoto"
	if oldPhoto == newPhoto {
		return nil
	}
	_, err := tx.Exec(
		ctx,
		`UPDATE vouchers SET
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

func (q *voucherRepository) buildCondition(request *models.VoucherFilter, sb *strings.Builder) (condition string, params []any) {
	var conds []string
	if len(request.VoucherIDs) > 0 {
		sb.Reset()
		_, _ = sb.WriteString("id IN (")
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
	if len(request.ExcludedVoucherIDs) > 0 {
		sb.Reset()
		_, _ = sb.WriteString("id NOT IN (")
		for i, excludedVoucherID := range request.ExcludedVoucherIDs {
			params = append(params, excludedVoucherID)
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
	if len(request.VoucherTypes) > 0 {
		sb.Reset()
		_, _ = sb.WriteString("voucher_type IN (")
		for i, voucherType := range request.VoucherTypes {
			params = append(params, voucherType)
			if i > 0 {
				_, _ = sb.WriteString(",")
			}
			_, _ = fmt.Fprintf(sb, "$%d", len(params))
		}
		_, _ = sb.WriteString(")")
		conds = append(conds, sb.String())
	}
	if len(request.TargetAudiences) > 0 {
		sb.Reset()
		_, _ = sb.WriteString("target_audience IN (")
		for i, targetAudience := range request.TargetAudiences {
			params = append(params, targetAudience)
			if i > 0 {
				_, _ = sb.WriteString(",")
			}
			_, _ = fmt.Fprintf(sb, "$%d", len(params))
		}
		_, _ = sb.WriteString(")")
		conds = append(conds, sb.String())
	}
	if len(request.Codes) > 0 {
		sb.Reset()
		_, _ = sb.WriteString("code IN (")
		for i, name := range request.Codes {
			params = append(params, name)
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
		_, _ = fmt.Fprintf(sb, "(code LIKE $%d OR name LIKE $%d)", n, n)
		conds = append(conds, sb.String())
	}
	if len(request.UserIDs) > 0 {
		params = append(params, models.VoucherTargetAudienceAllBuyers)
		sb.Reset()
		_, _ = fmt.Fprintf(
			sb,
			`(target_audience = $%d OR EXISTS(
				SELECT 1
				FROM vouchers_users
				WHERE vouchers_users.voucher_id = vouchers.id
					AND vouchers_users.user_id IN (`,
			len(params),
		)
		for i, buyerID := range request.UserIDs {
			params = append(params, buyerID)
			if i > 0 {
				_, _ = sb.WriteString(",")
			}
			_, _ = fmt.Fprintf(sb, "$%d", len(params))
		}
		_, _ = sb.WriteString(")))")
		conds = append(conds, sb.String())
	}
	if !request.TransactionDatetime.IsZero() {
		t := time.Date(
			1970,
			1,
			1,
			request.TransactionDatetime.Hour(),
			request.TransactionDatetime.Minute(),
			request.TransactionDatetime.Second(),
			request.TransactionDatetime.Nanosecond(),
			request.TransactionDatetime.Location(),
		)
		params = append(params, request.TransactionDatetime, models.NanoTime{Time: t})
		n := len(params)
		sb.Reset()
		_, _ = fmt.Fprintf(
			sb,
			`($%d BETWEEN effective_start_date AND effective_end_date
			AND $%d BETWEEN effective_start_time AND effective_end_time)`,
			n-1, n,
		)
		conds = append(conds, sb.String())
	}
	if request.Purchase > 0 {
		params = append(params, request.Purchase)
		sb.Reset()
		_, _ = fmt.Fprintf(
			sb,
			"minimum_purchase <= $%d",
			len(params),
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
