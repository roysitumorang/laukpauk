package repositories

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"github.com/govalues/decimal"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/roysitumorang/laukpauk/helper"
	"github.com/roysitumorang/laukpauk/models"
	"github.com/roysitumorang/laukpauk/pools"
)

type BannerRepository interface {
	FindBanners(
		ctx context.Context,
		request *models.BannerFilter,
	) ([]*models.Banner, int64, int64, error)
	FindBanner(
		ctx context.Context,
		request *models.BannerFilter,
	) (*models.Banner, error)
	CreateBanner(
		ctx context.Context,
		tx pgx.Tx,
		request *models.Banner,
	) (*models.Banner, error)
	UpdateBanner(
		ctx context.Context,
		tx pgx.Tx,
		request *models.Banner,
	) (*models.Banner, error)
	ReplacePhoto(
		ctx context.Context,
		tx pgx.Tx,
		oldPhoto,
		newPhoto string,
	) error
}

type bannerRepository struct {
	dbRead,
	dbWrite *pgxpool.Pool
}

func NewBannerRepository(
	dbRead,
	dbWrite *pgxpool.Pool,
) BannerRepository {
	return &bannerRepository{
		dbRead:  dbRead,
		dbWrite: dbWrite,
	}
}

func (q *bannerRepository) FindBanners(
	ctx context.Context,
	request *models.BannerFilter,
) ([]*models.Banner, int64, int64, error) {
	ctxt := "BannerRepository-FindBanners"
	sb := pools.BuilderPool.Get()
	defer func() {
		sb.Reset()
		pools.BuilderPool.Put(sb)
	}()
	condition, params := q.buildCondition(request, sb)
	sb.Reset()
	_, _ = fmt.Fprintf(sb, "SELECT COUNT(1) FROM banners %s", condition)
	query := sb.String()
	rows, err := q.dbRead.Query(ctx, query, params...)
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrQuery")
		return nil, 0, 0, helper.Unexpected(err)
	}
	total, err := pgx.CollectOneRow(rows, pgx.RowTo[int64])
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrCollectOneRow")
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
			, record_status
			, name
			, description
			, photo
			, visible
			, created_by
			, created_at
			, updated_by
			, updated_at
			, deleted_by
			, deleted_at
			, deletion_reason
		FROM banners
		JOIN (%s) USING (id) %s`,
		query,
		orderBy,
	)
	rows, err = q.dbRead.Query(ctx, sb.String(), params...)
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrQuery")
		return nil, 0, 0, helper.Unexpected(err)
	}
	response, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[models.Banner])
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrCollectRows")
		return nil, 0, 0, helper.Unexpected(err)
	}
	for _, banner := range response {
		offset++
		banner.RowNo = offset
	}
	return response, total, pages, nil
}

func (q *bannerRepository) FindBanner(
	ctx context.Context,
	request *models.BannerFilter,
) (*models.Banner, error) {
	ctxt := "BannerRepository-FindBanner"
	sb := pools.BuilderPool.Get()
	defer func() {
		sb.Reset()
		pools.BuilderPool.Put(sb)
	}()
	condition, params := q.buildCondition(request, sb)
	sb.Reset()
	_, _ = fmt.Fprintf(
		sb,
		`SELECT
			id
			, record_status
			, name
			, description
			, photo
			, visible
			, created_by
			, created_at
			, updated_by
			, updated_at
			, deleted_by
			, deleted_at
			, deletion_reason
		FROM banners %s`,
		condition,
	)
	query := sb.String()
	var response models.Banner
	rows, err := q.dbRead.Query(ctx, query, params...)
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrQuery")
		return &response, helper.Unexpected(err)
	}
	response, err = pgx.CollectOneRow(rows, pgx.RowToStructByName[models.Banner])
	if errors.Is(err, pgx.ErrNoRows) {
		return &response, models.ErrBannerNotFound
	}
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrCollectOneRow")
		return &response, helper.Unexpected(err)
	}
	return &response, nil
}

func (q *bannerRepository) CreateBanner(
	ctx context.Context,
	tx pgx.Tx,
	request *models.Banner,
) (*models.Banner, error) {
	ctxt := "BannerRepository-CreateBanner"
	var response models.Banner
	rows, err := tx.Query(
		ctx,
		`INSERT INTO banners (
			record_status
			, name
			, description
			, photo
			, visible
			, created_by
			, created_at
			, updated_by
			, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING id
			, record_status
			, name
			, description
			, photo
			, visible
			, created_by
			, created_at
			, updated_by
			, updated_at
			, deleted_by
			, deleted_at
			, deletion_reason`,
		request.RecordStatus,
		request.Name,
		request.Description,
		request.Photo,
		request.Visible,
		request.CreatedBy,
		request.CreatedAt,
		request.UpdatedBy,
		request.UpdatedAt,
	)
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrQuery")
		return nil, helper.Unexpected(err)
	}
	response, err = pgx.CollectOneRow(rows, pgx.RowToStructByName[models.Banner])
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrCollectOneRow")
		return nil, helper.Unexpected(err)
	}
	return &response, nil
}

func (q *bannerRepository) UpdateBanner(
	ctx context.Context,
	tx pgx.Tx,
	request *models.Banner,
) (*models.Banner, error) {
	ctxt := "BannerRepository-UpdateBanner"
	var response models.Banner
	rows, err := tx.Query(
		ctx,
		`SELECT
			id
			, record_status
			, name
			, description
			, photo
			, visible
			, created_by
			, created_at
			, updated_by
			, updated_at
			, deleted_by
			, deleted_at
			, deletion_reason
		FROM banners
		WHERE id = $1
		FOR NO KEY UPDATE`,
		request.ID,
	)
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrQuery")
		return &response, helper.Unexpected(err)
	}
	response, err = pgx.CollectOneRow(rows, pgx.RowToStructByName[models.Banner])
	if errors.Is(err, pgx.ErrNoRows) {
		return &response, models.ErrBannerNotFound
	}
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrCollectOneRow")
		return &response, helper.Unexpected(err)
	}
	var params []any
	var n int
	sb := pools.BuilderPool.Get()
	defer func() {
		sb.Reset()
		pools.BuilderPool.Put(sb)
	}()
	_, _ = sb.WriteString("UPDATE banners SET")
	if response.RecordStatus != request.RecordStatus {
		params = append(params, request.RecordStatus)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " record_status = $%d", n)
	}
	if response.Name != request.Name {
		params = append(params, request.Name)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " name = $%d", n)
	}
	if response.Description != request.Description {
		params = append(params, request.Description)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " description = $%d", n)
	}
	if response.Photo != request.Photo {
		params = append(params, request.Photo)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " photo = $%d", n)
	}
	if response.Visible != request.Visible {
		params = append(params, request.Visible)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " visible = $%d", n)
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
	if response.DeletedBy == nil && request.DeletedBy != nil {
		params = append(params, request.DeletedBy)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " deleted_by = $%d", n)
	}
	if response.DeletedAt == nil && request.DeletedAt != nil {
		params = append(params, request.DeletedAt)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " deleted_at = $%d", n)
	}
	if response.DeletionReason == nil && request.DeletionReason != nil {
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
			, name
			, description
			, photo
			, visible
			, created_by
			, created_at
			, updated_by
			, updated_at
			, deleted_by
			, deleted_at
			, deletion_reason`,
		len(params),
	)
	rows, err = tx.Query(ctx, sb.String(), params...)
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrQuery")
		return &response, helper.Unexpected(err)
	}
	response, err = pgx.CollectOneRow(rows, pgx.RowToStructByName[models.Banner])
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrCollectOneRow")
		return &response, helper.Unexpected(err)
	}
	return &response, nil
}

func (q *bannerRepository) buildCondition(request *models.BannerFilter, sb *strings.Builder) (condition string, params []any) {
	var conds []string
	if len(request.BannerIDs) > 0 {
		sb.Reset()
		params = append(params, request.BannerIDs)
		_, _ = fmt.Fprintf(sb, "id = ANY($%d)", len(params))
		conds = append(conds, sb.String())
	}
	if len(request.RecordStatuses) > 0 {
		sb.Reset()
		params = append(params, request.RecordStatuses)
		_, _ = fmt.Fprintf(sb, "record_status = ANY($%d)", len(params))
		conds = append(conds, sb.String())
	}
	if request.Visible != nil {
		if *request.Visible {
			conds = append(conds, "visible")
		} else {
			conds = append(conds, "NOT visible")
		}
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

func (q *bannerRepository) ReplacePhoto(
	ctx context.Context,
	tx pgx.Tx,
	oldPhoto,
	newPhoto string,
) error {
	ctxt := "BannerRepository-ReplacePhoto"
	if oldPhoto == newPhoto {
		return nil
	}
	_, err := tx.Exec(
		ctx,
		`UPDATE banners SET
			photo = $1
		WHERE photo = $2`,
		newPhoto,
		oldPhoto,
	)
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
		err = helper.Unexpected(err)
	}
	return err
}
