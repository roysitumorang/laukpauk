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

// ContentRepository does CRUD on contents.
type ContentRepository interface {
	FindContents(
		ctx context.Context,
		request *models.ContentFilter,
	) ([]*models.Content, int64, int64, error)
	FindContent(
		ctx context.Context,
		request *models.ContentFilter,
	) (*models.Content, error)
	CreateContent(
		ctx context.Context,
		tx pgx.Tx,
		request *models.Content,
	) (*models.Content, error)
	UpdateContent(
		ctx context.Context,
		tx pgx.Tx,
		request *models.Content,
	) (*models.Content, error)
}

type contentRepository struct {
	dbRead,
	dbWrite *pgxpool.Pool
}

func NewContentRepository(
	dbRead,
	dbWrite *pgxpool.Pool,
) ContentRepository {
	return &contentRepository{
		dbRead:  dbRead,
		dbWrite: dbWrite,
	}
}

const contentColumns = `id
	, record_status
	, screen
	, content_type
	, title
	, position
	, link
	, visible
	, created_by
	, created_at
	, updated_by
	, updated_at
	, deleted_by
	, deleted_at
	, deletion_reason`

func scanContent(row pgx.Row, content *models.Content) error {
	return row.Scan(
		&content.ID,
		&content.RecordStatus,
		&content.Screen,
		&content.ContentType,
		&content.Title,
		&content.Position,
		&content.Link,
		&content.Visible,
		&content.CreatedBy,
		&content.CreatedAt,
		&content.UpdatedBy,
		&content.UpdatedAt,
		&content.DeletedBy,
		&content.DeletedAt,
		&content.DeletionReason,
	)
}

func (q *contentRepository) FindContents(
	ctx context.Context,
	request *models.ContentFilter,
) ([]*models.Content, int64, int64, error) {
	ctxt := "ContentRepository-FindContents"
	sb := pools.BuilderPool.Get()
	defer func() {
		sb.Reset()
		pools.BuilderPool.Put(sb)
	}()
	sb.Reset()
	condition, params := q.buildCondition(request, sb)
	sb.Reset()
	_, _ = fmt.Fprintf(sb, "SELECT COUNT(1) FROM contents %s", condition)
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
		sortBy = []models.Sorting{{Field: "screen", Direction: models.SortingDirectionAsc}, {Field: "position", Direction: models.SortingDirectionAsc}}
	}
	for i, item := range sortBy {
		if i > 0 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " %s %s", item.Field, item.Direction)
	}
	orderBy := sb.String()
	sb.Reset()
	_, _ = fmt.Fprintf(sb, "SELECT id FROM contents %s %s", condition, orderBy)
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
	_, _ = fmt.Fprintf(sb, "SELECT %s FROM contents JOIN (%s) USING (id) %s", contentColumns, query, orderBy)
	rows, err := q.dbRead.Query(ctx, sb.String(), params...)
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrQuery")
		return nil, 0, 0, err
	}
	defer rows.Close()
	var response []*models.Content
	for rows.Next() {
		var content models.Content
		if err = scanContent(rows, &content); err != nil {
			helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
			return nil, 0, 0, err
		}
		offset++
		content.RowNo = offset
		response = append(response, &content)
	}
	if err = rows.Err(); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrErr")
		return nil, 0, 0, err
	}
	return response, total, pages, nil
}

func (q *contentRepository) FindContent(
	ctx context.Context,
	request *models.ContentFilter,
) (*models.Content, error) {
	ctxt := "ContentRepository-FindContent"
	sb := pools.BuilderPool.Get()
	defer func() {
		sb.Reset()
		pools.BuilderPool.Put(sb)
	}()
	sb.Reset()
	condition, params := q.buildCondition(request, sb)
	sb.Reset()
	_, _ = fmt.Fprintf(sb, "SELECT %s FROM contents %s LIMIT 1", contentColumns, condition)
	var response models.Content
	err := scanContent(q.dbRead.QueryRow(ctx, sb.String(), params...), &response)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, models.ErrContentNotFound
	}
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
		return nil, err
	}
	return &response, nil
}

func (q *contentRepository) CreateContent(
	ctx context.Context,
	tx pgx.Tx,
	request *models.Content,
) (*models.Content, error) {
	ctxt := "ContentRepository-CreateContent"
	var response models.Content
	if err := scanContent(
		tx.QueryRow(
			ctx,
			`INSERT INTO contents (
				record_status, screen, content_type, title, position, link, visible,
				created_by, created_at, updated_by, updated_at
			) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
			RETURNING `+contentColumns,
			request.RecordStatus,
			request.Screen,
			request.ContentType,
			request.Title,
			request.Position,
			request.Link,
			request.Visible,
			request.CreatedBy,
			request.CreatedAt,
			request.UpdatedBy,
			request.UpdatedAt,
		),
		&response,
	); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
		return nil, err
	}
	return &response, nil
}

// UpdateContent saves every column but its screen and content_type, which do not change.
func (q *contentRepository) UpdateContent(
	ctx context.Context,
	tx pgx.Tx,
	request *models.Content,
) (*models.Content, error) {
	ctxt := "ContentRepository-UpdateContent"
	var response models.Content
	err := scanContent(
		tx.QueryRow(
			ctx,
			`UPDATE contents SET
				record_status = $1
				, title = $2
				, position = $3
				, link = $4
				, visible = $5
				, updated_by = $6
				, updated_at = $7
				, deleted_by = $8
				, deleted_at = $9
				, deletion_reason = $10
			WHERE id = $11
			RETURNING `+contentColumns,
			request.RecordStatus,
			request.Title,
			request.Position,
			request.Link,
			request.Visible,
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
		return nil, models.ErrContentNotFound
	}
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
		return nil, err
	}
	return &response, nil
}

func (q *contentRepository) buildCondition(request *models.ContentFilter, sb *strings.Builder) (condition string, params []any) {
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
	if len(request.ContentIDs) > 0 {
		values := make([]any, len(request.ContentIDs))
		for i := range request.ContentIDs {
			values[i] = request.ContentIDs[i]
		}
		in("id", values)
	}
	if len(request.RecordStatuses) > 0 {
		values := make([]any, len(request.RecordStatuses))
		for i := range request.RecordStatuses {
			values[i] = request.RecordStatuses[i]
		}
		in("record_status", values)
	}
	if len(request.Screens) > 0 {
		values := make([]any, len(request.Screens))
		for i := range request.Screens {
			values[i] = request.Screens[i]
		}
		in("screen", values)
	}
	if request.Visible != nil {
		params = append(params, *request.Visible)
		sb.Reset()
		_, _ = fmt.Fprintf(sb, "visible = $%d", len(params))
		conds = append(conds, sb.String())
	}
	if request.Keyword != "" {
		sb.Reset()
		_, _ = fmt.Fprintf(sb, "%%%s%%", request.Keyword)
		params = append(params, sb.String())
		sb.Reset()
		_, _ = fmt.Fprintf(sb, "title ILIKE $%d", len(params))
		conds = append(conds, sb.String())
	}
	if len(conds) > 0 {
		condition = "WHERE " + strings.Join(conds, " AND ")
	}
	return
}

// ContentItemRepository does CRUD on content_items.
type ContentItemRepository interface {
	// FindContentItems returns the matching items, newest first (as legacy listed them).
	FindContentItems(
		ctx context.Context,
		request *models.ContentItemFilter,
	) ([]*models.ContentItem, error)
	FindContentItem(
		ctx context.Context,
		request *models.ContentItemFilter,
	) (*models.ContentItem, error)
	CreateContentItem(
		ctx context.Context,
		tx pgx.Tx,
		request *models.ContentItem,
	) (*models.ContentItem, error)
	UpdateContentItem(
		ctx context.Context,
		tx pgx.Tx,
		request *models.ContentItem,
	) (*models.ContentItem, error)
}

type contentItemRepository struct {
	dbRead,
	dbWrite *pgxpool.Pool
}

func NewContentItemRepository(
	dbRead,
	dbWrite *pgxpool.Pool,
) ContentItemRepository {
	return &contentItemRepository{
		dbRead:  dbRead,
		dbWrite: dbWrite,
	}
}

const contentItemColumns = `id
	, record_status
	, content_id
	, product_id
	, photo
	, link_id
	, caption
	, created_by
	, created_at
	, updated_by
	, updated_at
	, deleted_by
	, deleted_at
	, deletion_reason`

func scanContentItem(row pgx.Row, item *models.ContentItem) error {
	return row.Scan(
		&item.ID,
		&item.RecordStatus,
		&item.ContentID,
		&item.ProductID,
		&item.Photo,
		&item.LinkID,
		&item.Caption,
		&item.CreatedBy,
		&item.CreatedAt,
		&item.UpdatedBy,
		&item.UpdatedAt,
		&item.DeletedBy,
		&item.DeletedAt,
		&item.DeletionReason,
	)
}

func contentItemError(err error) error {
	if pgxErr, ok := errors.AsType[*pgconn.PgError](err); ok &&
		pgxErr.Code == pgerrcode.UniqueViolation &&
		pgxErr.ConstraintName == "content_items_unique_content_product_idx" {
		return models.ErrContentItemDuplicatedProduct
	}
	return err
}

func (q *contentItemRepository) FindContentItems(
	ctx context.Context,
	request *models.ContentItemFilter,
) ([]*models.ContentItem, error) {
	ctxt := "ContentItemRepository-FindContentItems"
	condition, params := q.buildCondition(request)
	rows, err := q.dbRead.Query(ctx, "SELECT "+contentItemColumns+" FROM content_items "+condition+" ORDER BY id DESC", params...)
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrQuery")
		return nil, err
	}
	defer rows.Close()
	var response []*models.ContentItem
	for rows.Next() {
		var item models.ContentItem
		if err = scanContentItem(rows, &item); err != nil {
			helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
			return nil, err
		}
		item.RowNo = int64(len(response) + 1)
		response = append(response, &item)
	}
	if err = rows.Err(); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrErr")
		return nil, err
	}
	return response, nil
}

func (q *contentItemRepository) FindContentItem(
	ctx context.Context,
	request *models.ContentItemFilter,
) (*models.ContentItem, error) {
	ctxt := "ContentItemRepository-FindContentItem"
	condition, params := q.buildCondition(request)
	var response models.ContentItem
	err := scanContentItem(q.dbRead.QueryRow(ctx, "SELECT "+contentItemColumns+" FROM content_items "+condition+" LIMIT 1", params...), &response)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, models.ErrContentItemNotFound
	}
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
		return nil, err
	}
	return &response, nil
}

func (q *contentItemRepository) CreateContentItem(
	ctx context.Context,
	tx pgx.Tx,
	request *models.ContentItem,
) (*models.ContentItem, error) {
	ctxt := "ContentItemRepository-CreateContentItem"
	var response models.ContentItem
	if err := scanContentItem(
		tx.QueryRow(
			ctx,
			`INSERT INTO content_items (
				record_status, content_id, product_id, photo, link_id, caption,
				created_by, created_at, updated_by, updated_at
			) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
			RETURNING `+contentItemColumns,
			request.RecordStatus,
			request.ContentID,
			request.ProductID,
			request.Photo,
			request.LinkID,
			request.Caption,
			request.CreatedBy,
			request.CreatedAt,
			request.UpdatedBy,
			request.UpdatedAt,
		),
		&response,
	); err != nil {
		if err = contentItemError(err); !errors.Is(err, models.ErrContentItemDuplicatedProduct) {
			helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
		}
		return nil, err
	}
	return &response, nil
}

func (q *contentItemRepository) UpdateContentItem(
	ctx context.Context,
	tx pgx.Tx,
	request *models.ContentItem,
) (*models.ContentItem, error) {
	ctxt := "ContentItemRepository-UpdateContentItem"
	var response models.ContentItem
	err := scanContentItem(
		tx.QueryRow(
			ctx,
			`UPDATE content_items SET
				record_status = $1
				, product_id = $2
				, photo = $3
				, link_id = $4
				, caption = $5
				, updated_by = $6
				, updated_at = $7
				, deleted_by = $8
				, deleted_at = $9
				, deletion_reason = $10
			WHERE id = $11
			RETURNING `+contentItemColumns,
			request.RecordStatus,
			request.ProductID,
			request.Photo,
			request.LinkID,
			request.Caption,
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
		return nil, models.ErrContentItemNotFound
	}
	if err != nil {
		if err = contentItemError(err); !errors.Is(err, models.ErrContentItemDuplicatedProduct) {
			helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
		}
		return nil, err
	}
	return &response, nil
}

func (q *contentItemRepository) buildCondition(request *models.ContentItemFilter) (condition string, params []any) {
	var conds []string
	if len(request.ContentItemIDs) > 0 {
		params = append(params, request.ContentItemIDs)
		conds = append(conds, fmt.Sprintf("id = ANY($%d)", len(params)))
	}
	if len(request.ContentIDs) > 0 {
		params = append(params, request.ContentIDs)
		conds = append(conds, fmt.Sprintf("content_id = ANY($%d)", len(params)))
	}
	if len(request.RecordStatuses) > 0 {
		// as int16: a []uint8 would be sent as bytea
		recordStatuses := make([]int16, len(request.RecordStatuses))
		for i := range request.RecordStatuses {
			recordStatuses[i] = int16(request.RecordStatuses[i])
		}
		params = append(params, recordStatuses)
		conds = append(conds, fmt.Sprintf("record_status = ANY($%d)", len(params)))
	}
	if len(conds) > 0 {
		condition = "WHERE " + strings.Join(conds, " AND ")
	}
	return
}
