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

type NotificationRepository interface {
	// DeleteUserNotifications deletes every notification of the users; answers how many.
	DeleteUserNotifications(ctx context.Context, userIDs ...uuid.UUID) (int64, error)
	FindNotifications(
		ctx context.Context,
		request *models.NotificationFilter,
	) ([]*models.Notification, int64, int64, error)
	FindNotificationsBeforeID(
		ctx context.Context,
		request *models.NotificationFilter,
	) ([]*models.Notification, *uuid.UUID, error)
	FindNotification(
		ctx context.Context,
		request *models.NotificationFilter,
	) (*models.Notification, error)
	CreateNotification(
		ctx context.Context,
		tx pgx.Tx,
		request *models.Notification,
	) (*models.Notification, error)
	LockNotification(
		ctx context.Context,
		tx pgx.Tx,
		notificationID uuid.UUID,
	) (*models.Notification, error)
	UpdateNotification(
		ctx context.Context,
		tx pgx.Tx,
		request *models.Notification,
	) (*models.Notification, error)
	MarkNotificationsRead(
		ctx context.Context,
		tx pgx.Tx,
		userID uuid.UUID,
		readAt models.NanoTime,
	) (int64, error)
	DeleteNotification(
		ctx context.Context,
		tx pgx.Tx,
		notificationID uuid.UUID,
	) error
}

type notificationRepository struct {
	dbRead,
	dbWrite *pgxpool.Pool
}

func NewNotificationRepository(
	dbRead,
	dbWrite *pgxpool.Pool,
) NotificationRepository {
	return &notificationRepository{
		dbRead:  dbRead,
		dbWrite: dbWrite,
	}
}

func (q *notificationRepository) FindNotifications(
	ctx context.Context,
	request *models.NotificationFilter,
) ([]*models.Notification, int64, int64, error) {
	ctxt := "NotificationRepository-FindNotifications"
	sb := pools.BuilderPool.Get()
	defer func() {
		sb.Reset()
		pools.BuilderPool.Put(sb)
	}()
	sb.Reset()
	condition, params := q.buildCondition(request, sb)
	sb.Reset()
	_, _ = fmt.Fprintf(sb, "SELECT COUNT(1) FROM notifications %s", condition)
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
			, notification_type
			, link
			, link_id
			, subject
			, body
			, photo
			, params
			, created_by
			, created_at
			, queued_at
			, sent_at
			, read_at
		FROM notifications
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
	var response []*models.Notification
	for rows.Next() {
		var notification models.Notification
		if err = rows.Scan(
			&notification.ID,
			&notification.UserID,
			&notification.NotificationType,
			&notification.Link,
			&notification.LinkID,
			&notification.Subject,
			&notification.Body,
			&notification.Photo,
			&notification.Params,
			&notification.CreatedBy,
			&notification.CreatedAt,
			&notification.QueuedAt,
			&notification.SentAt,
			&notification.ReadAt,
		); err != nil {
			helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
			return nil, 0, 0, helper.Unexpected(err)
		}
		offset++
		notification.RowNo = offset
		response = append(response, &notification)
	}
	if err = rows.Err(); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrErr")
		return nil, 0, 0, helper.Unexpected(err)
	}
	return response, total, pages, nil
}

// FindNotificationsBeforeID returns a page of notifications, newest first, older than request.BeforeID when set, and the id to pass as
// BeforeID for the next page (nil on the last page). ids are uuidv7, so they are in creation order; one row more than
// the page is read only to tell whether a next page exists.
func (q *notificationRepository) FindNotificationsBeforeID(
	ctx context.Context,
	request *models.NotificationFilter,
) ([]*models.Notification, *uuid.UUID, error) {
	ctxt := "NotificationRepository-FindNotificationsBeforeID"
	sb := pools.BuilderPool.Get()
	defer func() {
		sb.Reset()
		pools.BuilderPool.Put(sb)
	}()
	sb.Reset()
	condition, params := q.buildCondition(request, sb)
	params = append(params, request.Limit+1)
	sb.Reset()
	_, _ = fmt.Fprintf(
		sb,
		`SELECT
			id
			, user_id
			, notification_type
			, link
			, link_id
			, subject
			, body
			, photo
			, params
			, created_by
			, created_at
			, queued_at
			, sent_at
			, read_at
		FROM notifications
		%s
		ORDER BY id DESC
		LIMIT $%d`,
		condition,
		len(params),
	)
	rows, err := q.dbRead.Query(ctx, sb.String(), params...)
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrQuery")
		return nil, nil, helper.Unexpected(err)
	}
	defer rows.Close()
	var response []*models.Notification
	for rows.Next() {
		var notification models.Notification
		if err = rows.Scan(
			&notification.ID,
			&notification.UserID,
			&notification.NotificationType,
			&notification.Link,
			&notification.LinkID,
			&notification.Subject,
			&notification.Body,
			&notification.Photo,
			&notification.Params,
			&notification.CreatedBy,
			&notification.CreatedAt,
			&notification.QueuedAt,
			&notification.SentAt,
			&notification.ReadAt,
		); err != nil {
			helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
			return nil, nil, helper.Unexpected(err)
		}
		response = append(response, &notification)
	}
	if err = rows.Err(); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrErr")
		return nil, nil, helper.Unexpected(err)
	}
	if int64(len(response)) <= request.Limit {
		return response, nil, nil
	}
	response = response[:request.Limit]
	nextBeforeID := response[request.Limit-1].ID
	return response, &nextBeforeID, nil
}

func (q *notificationRepository) FindNotification(
	ctx context.Context,
	request *models.NotificationFilter,
) (*models.Notification, error) {
	ctxt := "NotificationRepository-FindNotification"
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
			, notification_type
			, link
			, link_id
			, subject
			, body
			, photo
			, params
			, created_by
			, created_at
			, queued_at
			, sent_at
			, read_at
		FROM notifications %s`,
		condition,
	)
	var response models.Notification
	err := q.dbRead.QueryRow(ctx, sb.String(), params...).Scan(
		&response.ID,
		&response.UserID,
		&response.NotificationType,
		&response.Link,
		&response.LinkID,
		&response.Subject,
		&response.Body,
		&response.Photo,
		&response.Params,
		&response.CreatedBy,
		&response.CreatedAt,
		&response.QueuedAt,
		&response.SentAt,
		&response.ReadAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return &response, models.ErrNotificationNotFound
	}
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
		return &response, helper.Unexpected(err)
	}
	return &response, nil
}

func (q *notificationRepository) CreateNotification(
	ctx context.Context,
	tx pgx.Tx,
	request *models.Notification,
) (*models.Notification, error) {
	ctxt := "NotificationRepository-CreateNotification"
	var response models.Notification
	if err := tx.QueryRow(
		ctx,
		`INSERT INTO notifications (
			user_id
			, notification_type
			, link
			, link_id
			, subject
			, body
			, photo
			, params
			, created_by
			, created_at
			, queued_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		RETURNING id
			, user_id
			, notification_type
			, link
			, link_id
			, subject
			, body
			, photo
			, params
			, created_by
			, created_at
			, queued_at
			, sent_at
			, read_at`,
		request.UserID,
		request.NotificationType,
		request.Link,
		request.LinkID,
		request.Subject,
		request.Body,
		request.Photo,
		request.Params,
		request.CreatedBy,
		request.CreatedAt,
		request.QueuedAt,
	).Scan(
		&response.ID,
		&response.UserID,
		&response.NotificationType,
		&response.Link,
		&response.LinkID,
		&response.Subject,
		&response.Body,
		&response.Photo,
		&response.Params,
		&response.CreatedBy,
		&response.CreatedAt,
		&response.QueuedAt,
		&response.SentAt,
		&response.ReadAt,
	); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
		return nil, helper.Unexpected(err)
	}
	return &response, nil
}

// LockNotification reads a notification and locks it for an update in tx.
func (q *notificationRepository) LockNotification(
	ctx context.Context,
	tx pgx.Tx,
	notificationID uuid.UUID,
) (*models.Notification, error) {
	ctxt := "NotificationRepository-LockNotification"
	var response models.Notification
	err := tx.QueryRow(
		ctx,
		`SELECT
			id
			, user_id
			, notification_type
			, link
			, link_id
			, subject
			, body
			, photo
			, params
			, created_by
			, created_at
			, queued_at
			, sent_at
			, read_at
		FROM notifications
		WHERE id = $1
		FOR NO KEY UPDATE`,
		notificationID,
	).Scan(
		&response.ID,
		&response.UserID,
		&response.NotificationType,
		&response.Link,
		&response.LinkID,
		&response.Subject,
		&response.Body,
		&response.Photo,
		&response.Params,
		&response.CreatedBy,
		&response.CreatedAt,
		&response.QueuedAt,
		&response.SentAt,
		&response.ReadAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return &response, models.ErrNotificationNotFound
	}
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
		return &response, helper.Unexpected(err)
	}
	return &response, nil
}

func (q *notificationRepository) UpdateNotification(
	ctx context.Context,
	tx pgx.Tx,
	request *models.Notification,
) (*models.Notification, error) {
	ctxt := "NotificationRepository-UpdateNotification"
	response, err := q.LockNotification(ctx, tx, request.ID)
	if err != nil {
		return response, err
	}
	var params []any
	var n int
	sb := pools.BuilderPool.Get()
	defer func() {
		sb.Reset()
		pools.BuilderPool.Put(sb)
	}()
	sb.Reset()
	_, _ = sb.WriteString("UPDATE notifications SET")
	if response.UserID != request.UserID {
		params = append(params, request.UserID)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " user_id = $%d", n)
	}
	if response.Subject != request.Subject {
		params = append(params, request.Subject)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " subject = $%d", n)
	}
	if response.Body != request.Body {
		params = append(params, request.Body)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " body = $%d", n)
	}
	if (response.Photo == nil) != (request.Photo == nil) ||
		(response.Photo != nil && request.Photo != nil && *response.Photo != *request.Photo) {
		params = append(params, request.Photo)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " photo = $%d", n)
	}
	if (response.QueuedAt == nil && request.QueuedAt != nil) ||
		(response.QueuedAt != nil && request.QueuedAt == nil) ||
		(response.QueuedAt != nil && request.QueuedAt != nil &&
			!response.QueuedAt.Equal(request.QueuedAt.Time)) {
		params = append(params, request.QueuedAt)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " queued_at = $%d", n)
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
	if (response.ReadAt == nil && request.ReadAt != nil) ||
		(response.ReadAt != nil && request.ReadAt == nil) ||
		(response.ReadAt != nil && request.ReadAt != nil &&
			!response.ReadAt.Equal(request.ReadAt.Time)) {
		params = append(params, request.ReadAt)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " read_at = $%d", n)
	}
	if len(params) == 0 {
		return response, nil
	}
	params = append(params, request.ID)
	_, _ = fmt.Fprintf(
		sb,
		` WHERE id = $%d
		RETURNING id
			, user_id
			, notification_type
			, link
			, link_id
			, subject
			, body
			, photo
			, params
			, created_by
			, created_at
			, queued_at
			, sent_at
			, read_at`,
		len(params),
	)
	if err = tx.QueryRow(ctx, sb.String(), params...).Scan(
		&response.ID,
		&response.UserID,
		&response.NotificationType,
		&response.Link,
		&response.LinkID,
		&response.Subject,
		&response.Body,
		&response.Photo,
		&response.Params,
		&response.CreatedBy,
		&response.CreatedAt,
		&response.QueuedAt,
		&response.SentAt,
		&response.ReadAt,
	); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
		return response, helper.Unexpected(err)
	}
	return response, nil
}

// MarkNotificationsRead marks every queued, unread notification of the user read at readAt, and returns how many
// it marked.
func (q *notificationRepository) MarkNotificationsRead(
	ctx context.Context,
	tx pgx.Tx,
	userID uuid.UUID,
	readAt models.NanoTime,
) (int64, error) {
	ctxt := "NotificationRepository-MarkNotificationsRead"
	tag, err := tx.Exec(
		ctx,
		`UPDATE notifications SET read_at = $1
		WHERE user_id = $2
			AND queued_at IS NOT NULL
			AND read_at IS NULL`,
		readAt,
		userID,
	)
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
		return 0, helper.Unexpected(err)
	}
	return tag.RowsAffected(), nil
}

// DeleteNotification removes a notification; it is only used for drafts.
func (q *notificationRepository) DeleteNotification(
	ctx context.Context,
	tx pgx.Tx,
	notificationID uuid.UUID,
) error {
	ctxt := "NotificationRepository-DeleteNotification"
	tag, err := tx.Exec(ctx, "DELETE FROM notifications WHERE id = $1", notificationID)
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
		return helper.Unexpected(err)
	}
	if tag.RowsAffected() == 0 {
		return models.ErrNotificationNotFound
	}
	return nil
}

func (q *notificationRepository) buildCondition(request *models.NotificationFilter, sb *strings.Builder) (condition string, params []any) {
	var conds []string
	if request.BeforeID != nil {
		params = append(params, *request.BeforeID)
		sb.Reset()
		_, _ = fmt.Fprintf(sb, "id < $%d", len(params))
		conds = append(conds, sb.String())
	}
	if len(request.NotificationIDs) > 0 {
		sb.Reset()
		params = append(params, request.NotificationIDs)
		_, _ = fmt.Fprintf(sb, "id = ANY($%d)", len(params))
		conds = append(conds, sb.String())
	}
	if len(request.UserIDs) > 0 {
		sb.Reset()
		params = append(params, request.UserIDs)
		_, _ = fmt.Fprintf(sb, "user_id = ANY($%d)", len(params))
		conds = append(conds, sb.String())
	}
	if len(request.NotificationTypes) > 0 {
		sb.Reset()
		params = append(params, request.NotificationTypes)
		_, _ = fmt.Fprintf(sb, "notification_type = ANY($%d)", len(params))
		conds = append(conds, sb.String())
	}
	if request.QueuedAtBlank != nil {
		if *request.QueuedAtBlank {
			conds = append(conds, "queued_at IS NULL")
		} else {
			conds = append(conds, "queued_at IS NOT NULL")
		}
	}
	if request.SentAtBlank != nil {
		if *request.SentAtBlank {
			conds = append(conds, "sent_at IS NULL")
		} else {
			conds = append(conds, "sent_at IS NOT NULL")
		}
	}
	if request.ReadAtBlank != nil {
		if *request.ReadAtBlank {
			conds = append(conds, "read_at IS NULL")
		} else {
			conds = append(conds, "read_at IS NOT NULL")
		}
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
				WHERE users.id = notifications.user_id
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

func (q *notificationRepository) DeleteUserNotifications(ctx context.Context, userIDs ...uuid.UUID) (int64, error) {
	ctxt := "NotificationRepository-DeleteUserNotifications"
	if len(userIDs) == 0 {
		return 0, nil
	}
	result, err := q.dbWrite.Exec(ctx, `DELETE FROM notifications WHERE user_id = ANY($1)`, userIDs)
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
		return 0, helper.Unexpected(err)
	}
	return result.RowsAffected(), nil
}
