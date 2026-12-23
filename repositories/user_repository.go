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

type UserRepository interface {
	// CountBuyersCreated counts the buyer accounts created in [start, end) (the dashboard's statistics)
	CountBuyersCreated(ctx context.Context, start, end models.NanoTime) (int64, error)
	// FindDeletedUserIDs answers the accounts deleted before the time.
	FindDeletedUserIDs(ctx context.Context, before models.NanoTime) ([]uuid.UUID, error)
	// ClearDeletedMobilePhoneHashes forgets the number hashes of accounts deleted before the time (their block over),
	// but those blocked for good.
	ClearDeletedMobilePhoneHashes(ctx context.Context, before models.NanoTime) (int64, error)
	// AnonymizeUser turns a buyer account into a deleted one (status deleted): no name, mobile phone, username,
	// password, referral code, sign-in details or code of theirs, the default photo; the number kept only as
	// mobilePhoneHash.
	AnonymizeUser(
		ctx context.Context,
		tx pgx.Tx,
		userID uuid.UUID,
		mobilePhoneHash,
		photo string,
		blockedPermanently bool,
		now models.NanoTime,
	) error
	// DeletedMobilePhoneExists answers whether an account with this number's hash was deleted at or after since, or
	// deleted while banned (blocked for good).
	DeletedMobilePhoneExists(
		ctx context.Context,
		mobilePhoneHash string,
		since models.NanoTime,
	) (bool, error)
	FindUsers(
		ctx context.Context,
		request *models.UserFilter,
	) ([]*models.User, int64, int64, error)
	FindUser(
		ctx context.Context,
		request *models.UserFilter,
	) (*models.User, error)
	CreateUser(
		ctx context.Context,
		tx pgx.Tx,
		request *models.User,
	) (*models.User, error)
	UpdateUser(
		ctx context.Context,
		tx pgx.Tx,
		request *models.User,
	) (*models.User, error)
	AddUserBalances(
		ctx context.Context,
		tx pgx.Tx,
		userID uuid.UUID,
		points,
		wallet int64,
		now time.Time,
	) (*models.User, error)
	AddUnreadNotifications(
		ctx context.Context,
		tx pgx.Tx,
		userID uuid.UUID,
		n int64,
	) error
	ReplacePhoto(
		ctx context.Context,
		tx pgx.Tx,
		role,
		oldPhoto,
		newPhoto string,
	) error
	AddFailedAttempts(
		ctx context.Context,
		tx pgx.Tx,
		userID uuid.UUID,
		lockedAt models.NanoTime,
	) (*models.User, error)
	LockUser(
		ctx context.Context,
		tx pgx.Tx,
		userID uuid.UUID,
	) (*models.User, error)
	SaveSignIn(
		ctx context.Context,
		tx pgx.Tx,
		userID uuid.UUID,
		signedInAt models.NanoTime,
		ip string,
	) (*models.User, error)
	ConfirmOtp(
		ctx context.Context,
		tx pgx.Tx,
		mobilePhone,
		otpSecret string,
		confirmedAt models.NanoTime,
	) ([]string, error)
}

type userRepository struct {
	dbRead,
	dbWrite *pgxpool.Pool
}

func NewUserRepository(
	dbRead,
	dbWrite *pgxpool.Pool,
) UserRepository {
	return &userRepository{
		dbRead:  dbRead,
		dbWrite: dbWrite,
	}
}

func (q *userRepository) FindUsers(
	ctx context.Context,
	request *models.UserFilter,
) ([]*models.User, int64, int64, error) {
	ctxt := "UserRepository-FindUsers"
	sb := pools.BuilderPool.Get()
	defer func() {
		sb.Reset()
		pools.BuilderPool.Put(sb)
	}()
	sb.Reset()
	condition, params := q.buildCondition(request, sb)
	sb.Reset()
	_, _ = fmt.Fprintf(sb, "SELECT COUNT(1) FROM users %s", condition)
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
			, role
			, status
			, name
			, unconfirmed_mobile_phone
			, mobile_phone_confirmed_at
			, mobile_phone
			, username
			, encrypted_password
			, password_changed_at
			, sign_in_count
			, current_sign_in_at
			, last_sign_in_at
			, current_sign_in_ip
			, last_sign_in_ip
			, failed_attempts
			, locked_at
			, otp_secret
			, otp_expired_at
			, otp_purpose
			, otp_challenge
			, otp_confirmed_at
			, photo
			, user_level
			, referral_code
			, referrer_id
			, points
			, wallet
			, unread_notifications
			, created_by
			, created_at
			, updated_by
			, updated_at
			, deactivated_by
			, deactivated_at
			, deactivation_reason
		FROM users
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
	var response []*models.User
	for rows.Next() {
		var user models.User
		if err = rows.Scan(
			&user.ID,
			&user.Role,
			&user.Status,
			&user.Name,
			&user.UnconfirmedMobilePhone,
			&user.MobilePhoneConfirmedAt,
			&user.MobilePhone,
			&user.Username,
			&user.EncryptedPassword,
			&user.PasswordChangedAt,
			&user.SignInCount,
			&user.CurrentSignInAt,
			&user.LastSignInAt,
			&user.CurrentSignInIP,
			&user.LastSignInIP,
			&user.FailedAttempts,
			&user.LockedAt,
			&user.OtpSecret,
			&user.OtpExpiredAt,
			&user.OtpPurpose,
			&user.OtpChallenge,
			&user.OtpConfirmedAt,
			&user.Photo,
			&user.UserLevel,
			&user.ReferralCode,
			&user.ReferrerID,
			&user.Points,
			&user.Wallet,
			&user.UnreadNotifications,
			&user.CreatedBy,
			&user.CreatedAt,
			&user.UpdatedBy,
			&user.UpdatedAt,
			&user.DeactivatedBy,
			&user.DeactivatedAt,
			&user.DeactivationReason,
		); err != nil {
			helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
			return nil, 0, 0, helper.Unexpected(err)
		}
		offset++
		user.RowNo = offset
		response = append(response, &user)
	}
	if err = rows.Err(); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrErr")
		return nil, 0, 0, helper.Unexpected(err)
	}
	return response, total, pages, nil
}

func (q *userRepository) FindUser(
	ctx context.Context,
	request *models.UserFilter,
) (*models.User, error) {
	ctxt := "UserRepository-FindUser"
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
			, role
			, status
			, name
			, unconfirmed_mobile_phone
			, mobile_phone_confirmed_at
			, mobile_phone
			, username
			, encrypted_password
			, password_changed_at
			, sign_in_count
			, current_sign_in_at
			, last_sign_in_at
			, current_sign_in_ip
			, last_sign_in_ip
			, failed_attempts
			, locked_at
			, otp_secret
			, otp_expired_at
			, otp_purpose
			, otp_challenge
			, otp_confirmed_at
			, photo
			, user_level
			, referral_code
			, referrer_id
			, points
			, wallet
			, unread_notifications
			, created_by
			, created_at
			, updated_by
			, updated_at
			, deactivated_by
			, deactivated_at
			, deactivation_reason
		FROM users %s`,
		condition,
	)
	var response models.User
	err := q.dbRead.QueryRow(ctx, sb.String(), params...).Scan(
		&response.ID,
		&response.Role,
		&response.Status,
		&response.Name,
		&response.UnconfirmedMobilePhone,
		&response.MobilePhoneConfirmedAt,
		&response.MobilePhone,
		&response.Username,
		&response.EncryptedPassword,
		&response.PasswordChangedAt,
		&response.SignInCount,
		&response.CurrentSignInAt,
		&response.LastSignInAt,
		&response.CurrentSignInIP,
		&response.LastSignInIP,
		&response.FailedAttempts,
		&response.LockedAt,
		&response.OtpSecret,
		&response.OtpExpiredAt,
		&response.OtpPurpose,
		&response.OtpChallenge,
		&response.OtpConfirmedAt,
		&response.Photo,
		&response.UserLevel,
		&response.ReferralCode,
		&response.ReferrerID,
		&response.Points,
		&response.Wallet,
		&response.UnreadNotifications,
		&response.CreatedBy,
		&response.CreatedAt,
		&response.UpdatedBy,
		&response.UpdatedAt,
		&response.DeactivatedBy,
		&response.DeactivatedAt,
		&response.DeactivationReason,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return &response, models.ErrUserNotFound
	}
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
		return &response, helper.Unexpected(err)
	}
	return &response, nil
}

func (q *userRepository) buildCondition(request *models.UserFilter, sb *strings.Builder) (condition string, params []any) {
	var conds []string
	if len(request.UserIDs) > 0 {
		sb.Reset()
		params = append(params, request.UserIDs)
		_, _ = fmt.Fprintf(sb, "id = ANY($%d)", len(params))
		conds = append(conds, sb.String())
	}
	if len(request.ExcludedUserIDs) > 0 {
		sb.Reset()
		params = append(params, request.ExcludedUserIDs)
		_, _ = fmt.Fprintf(sb, "NOT (id = ANY($%d))", len(params))
		conds = append(conds, sb.String())
	}
	if len(request.Roles) > 0 {
		sb.Reset()
		params = append(params, request.Roles)
		_, _ = fmt.Fprintf(sb, "role = ANY($%d)", len(params))
		conds = append(conds, sb.String())
	}
	if len(request.Statuses) > 0 {
		sb.Reset()
		params = append(params, request.Statuses)
		_, _ = fmt.Fprintf(sb, "status = ANY($%d)", len(params))
		conds = append(conds, sb.String())
	}
	if request.Locked {
		conds = append(conds, "locked_at IS NOT NULL")
	}
	if len(request.ReferralCodes) > 0 {
		// a blank code (sellers', deleted accounts') never matches
		referralCodes := []string{}
		for _, referralCode := range request.ReferralCodes {
			if referralCode = strings.TrimSpace(referralCode); referralCode != "" {
				referralCodes = append(referralCodes, referralCode)
			}
		}
		params = append(params, referralCodes)
		sb.Reset()
		_, _ = fmt.Fprintf(sb, "referral_code = ANY($%d) AND referral_code <> ''", len(params))
		conds = append(conds, sb.String())
	}
	if request.Login != "" {
		params = append(params, request.Login)
		n := len(params)
		sb.Reset()
		_, _ = fmt.Fprintf(sb, "(username = $%d OR mobile_phone = $%d)", n, n)
		conds = append(conds, sb.String())
	}
	if request.Keyword != "" {
		sb.Reset()
		// search_text: name, username and mobile phone lowercased, served by a trigram index
		_, _ = fmt.Fprintf(sb, "%%%s%%", strings.ToLower(request.Keyword))
		params = append(params, sb.String())
		sb.Reset()
		_, _ = fmt.Fprintf(sb, "search_text LIKE $%d", len(params))
		conds = append(conds, sb.String())
	}
	if request.Username != "" {
		params = append(params, request.Username)
		sb.Reset()
		_, _ = fmt.Fprintf(sb, "username = $%d AND username <> ''", len(params))
		conds = append(conds, sb.String())
	}
	if request.MobilePhone != "" {
		params = append(params, request.MobilePhone)
		sb.Reset()
		_, _ = fmt.Fprintf(sb, "mobile_phone = $%d", len(params))
		conds = append(conds, sb.String())
	}
	if request.OtpChallenge != "" {
		params = append(params, request.OtpChallenge)
		sb.Reset()
		_, _ = fmt.Fprintf(sb, "otp_challenge = $%d", len(params))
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

func (q *userRepository) CreateUser(
	ctx context.Context,
	tx pgx.Tx,
	request *models.User,
) (*models.User, error) {
	ctxt := "UserRepository-CreateUser"
	var response models.User
	err := tx.QueryRow(
		ctx,
		`INSERT INTO users (
			role
			, status
			, name
			, unconfirmed_mobile_phone
			, mobile_phone_confirmed_at
			, mobile_phone
			, username
			, encrypted_password
			, password_changed_at
			, sign_in_count
			, current_sign_in_at
			, last_sign_in_at
			, current_sign_in_ip
			, last_sign_in_ip
			, failed_attempts
			, locked_at
			, otp_secret
			, otp_expired_at
			, otp_purpose
			, otp_challenge
			, otp_confirmed_at
			, photo
			, user_level
			, referral_code
			, referrer_id
			, points
			, wallet
			, created_by
			, created_at
			, updated_by
			, updated_at
			, deactivated_by
			, deactivated_at
			, deactivation_reason
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10
			, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20
			, $21, $22, $23, $24, $25, $26, $27, $28, $29, $30
			, $31, $32, $33, $34
		)
		RETURNING id
			, role
			, status
			, name
			, unconfirmed_mobile_phone
			, mobile_phone_confirmed_at
			, mobile_phone
			, username
			, encrypted_password
			, password_changed_at
			, sign_in_count
			, current_sign_in_at
			, last_sign_in_at
			, current_sign_in_ip
			, last_sign_in_ip
			, failed_attempts
			, locked_at
			, otp_secret
			, otp_expired_at
			, otp_purpose
			, otp_challenge
			, otp_confirmed_at
			, photo
			, user_level
			, referral_code
			, referrer_id
			, points
			, wallet
			, unread_notifications
			, created_by
			, created_at
			, updated_by
			, updated_at
			, deactivated_by
			, deactivated_at
			, deactivation_reason`,
		request.Role,
		request.Status,
		request.Name,
		request.UnconfirmedMobilePhone,
		request.MobilePhoneConfirmedAt,
		request.MobilePhone,
		request.Username,
		request.EncryptedPassword,
		request.PasswordChangedAt,
		request.SignInCount,
		request.CurrentSignInAt,
		request.LastSignInAt,
		request.CurrentSignInIP,
		request.LastSignInIP,
		request.FailedAttempts,
		request.LockedAt,
		request.OtpSecret,
		request.OtpExpiredAt,
		request.OtpPurpose,
		request.OtpChallenge,
		request.OtpConfirmedAt,
		request.Photo,
		request.UserLevel,
		request.ReferralCode,
		request.ReferrerID,
		request.Points,
		request.Wallet,
		request.CreatedBy,
		request.CreatedAt,
		request.UpdatedBy,
		request.UpdatedAt,
		request.DeactivatedBy,
		request.DeactivatedAt,
		request.DeactivationReason,
	).Scan(
		&response.ID,
		&response.Role,
		&response.Status,
		&response.Name,
		&response.UnconfirmedMobilePhone,
		&response.MobilePhoneConfirmedAt,
		&response.MobilePhone,
		&response.Username,
		&response.EncryptedPassword,
		&response.PasswordChangedAt,
		&response.SignInCount,
		&response.CurrentSignInAt,
		&response.LastSignInAt,
		&response.CurrentSignInIP,
		&response.LastSignInIP,
		&response.FailedAttempts,
		&response.LockedAt,
		&response.OtpSecret,
		&response.OtpExpiredAt,
		&response.OtpPurpose,
		&response.OtpChallenge,
		&response.OtpConfirmedAt,
		&response.Photo,
		&response.UserLevel,
		&response.ReferralCode,
		&response.ReferrerID,
		&response.Points,
		&response.Wallet,
		&response.UnreadNotifications,
		&response.CreatedBy,
		&response.CreatedAt,
		&response.UpdatedBy,
		&response.UpdatedAt,
		&response.DeactivatedBy,
		&response.DeactivatedAt,
		&response.DeactivationReason,
	)
	if err != nil {
		if pgxErr, ok := errors.AsType[*pgconn.PgError](err); ok &&
			pgxErr.Code == pgerrcode.UniqueViolation {
			switch pgxErr.ConstraintName {
			case "users_unique_username":
				err = models.ErrUniqueUserUsernameViolation
			case "users_unique_mobile_phone":
				err = models.ErrUniqueUserMobilePhoneViolation
			}
		} else {
			helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
			err = helper.Unexpected(err)
		}
		return nil, err
	}
	return &response, nil
}

func (q *userRepository) UpdateUser(
	ctx context.Context,
	tx pgx.Tx,
	request *models.User,
) (*models.User, error) {
	ctxt := "UserRepository-UpdateUser"
	response, err := q.LockUser(ctx, tx, request.ID)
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
	_, _ = sb.WriteString("UPDATE users SET")
	if response.Status != request.Status {
		params = append(params, request.Status)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " status = $%d", n)
	}
	if response.UserLevel != request.UserLevel {
		params = append(params, request.UserLevel)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " user_level = $%d", n)
	}
	if response.Name != request.Name {
		params = append(params, request.Name)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " name = $%d", n)
	}
	if (response.MobilePhoneConfirmedAt != nil && request.MobilePhoneConfirmedAt == nil) ||
		(response.MobilePhoneConfirmedAt == nil && request.MobilePhoneConfirmedAt != nil) ||
		(response.MobilePhoneConfirmedAt != nil && request.MobilePhoneConfirmedAt != nil &&
			!response.MobilePhoneConfirmedAt.Equal(request.MobilePhoneConfirmedAt.Time)) {
		params = append(params, request.MobilePhoneConfirmedAt)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " mobile_phone_confirmed_at = $%d", n)
	}
	if response.MobilePhone != request.MobilePhone {
		params = append(params, request.MobilePhone)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " mobile_phone = $%d", n)
	}
	if response.Username != request.Username {
		params = append(params, request.Username)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " username = $%d", n)
	}
	if (response.EncryptedPassword != nil && request.EncryptedPassword == nil) ||
		(response.EncryptedPassword == nil && request.EncryptedPassword != nil) ||
		(response.EncryptedPassword != nil && request.EncryptedPassword != nil &&
			*response.EncryptedPassword != *request.EncryptedPassword) {
		params = append(params, request.EncryptedPassword)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " encrypted_password = $%d", n)
	}
	if (response.PasswordChangedAt != nil && request.PasswordChangedAt == nil) ||
		(response.PasswordChangedAt == nil && request.PasswordChangedAt != nil) ||
		(response.PasswordChangedAt != nil && request.PasswordChangedAt != nil &&
			!response.PasswordChangedAt.Equal(request.PasswordChangedAt.Time)) {
		params = append(params, request.PasswordChangedAt)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " password_changed_at = $%d", n)
	}
	if response.SignInCount != request.SignInCount {
		params = append(params, request.SignInCount)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " sign_in_count = $%d", n)
	}
	if (response.CurrentSignInAt != nil && request.CurrentSignInAt == nil) ||
		(response.CurrentSignInAt == nil && request.CurrentSignInAt != nil) ||
		(response.CurrentSignInAt != nil && request.CurrentSignInAt != nil &&
			!response.CurrentSignInAt.Equal(request.CurrentSignInAt.Time)) {
		params = append(params, request.CurrentSignInAt)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " current_sign_in_at = $%d", n)
	}
	if (response.LastSignInAt != nil && request.LastSignInAt == nil) ||
		(response.LastSignInAt == nil && request.LastSignInAt != nil) ||
		(response.LastSignInAt != nil && request.LastSignInAt != nil &&
			!response.LastSignInAt.Equal(request.LastSignInAt.Time)) {
		params = append(params, request.LastSignInAt)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " last_sign_in_at = $%d", n)
	}
	if (response.CurrentSignInIP != nil && request.CurrentSignInIP == nil) ||
		(response.CurrentSignInIP == nil && request.CurrentSignInIP != nil) ||
		(response.CurrentSignInIP != nil && request.CurrentSignInIP != nil &&
			*response.CurrentSignInIP != *request.CurrentSignInIP) {
		params = append(params, request.CurrentSignInIP)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " current_sign_in_ip = $%d", n)
	}
	if (response.LastSignInIP != nil && request.LastSignInIP == nil) ||
		(response.LastSignInIP == nil && request.LastSignInIP != nil) ||
		(response.LastSignInIP != nil && request.LastSignInIP != nil &&
			*response.LastSignInIP != *request.LastSignInIP) {
		params = append(params, request.LastSignInIP)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " last_sign_in_ip = $%d", n)
	}
	if response.FailedAttempts != request.FailedAttempts {
		params = append(params, request.FailedAttempts)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " failed_attempts = $%d", n)
	}
	if (response.LockedAt != nil && request.LockedAt == nil) ||
		(response.LockedAt == nil && request.LockedAt != nil) ||
		(response.LockedAt != nil && request.LockedAt != nil &&
			!response.LockedAt.Equal(request.LockedAt.Time)) {
		params = append(params, request.LockedAt)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " locked_at = $%d", n)
	}
	if (response.OtpSecret != nil && request.OtpSecret == nil) ||
		(response.OtpSecret == nil && request.OtpSecret != nil) ||
		(response.OtpSecret != nil && request.OtpSecret != nil &&
			*response.OtpSecret != *request.OtpSecret) {
		params = append(params, request.OtpSecret)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " otp_secret = $%d", n)
	}
	if (response.OtpExpiredAt != nil && request.OtpExpiredAt == nil) ||
		(response.OtpExpiredAt == nil && request.OtpExpiredAt != nil) ||
		(response.OtpExpiredAt != nil && request.OtpExpiredAt != nil &&
			!response.OtpExpiredAt.Equal(request.OtpExpiredAt.Time)) {
		params = append(params, request.OtpExpiredAt)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " otp_expired_at = $%d", n)
	}
	if (response.OtpPurpose != nil && request.OtpPurpose == nil) ||
		(response.OtpPurpose == nil && request.OtpPurpose != nil) ||
		(response.OtpPurpose != nil && request.OtpPurpose != nil &&
			*response.OtpPurpose != *request.OtpPurpose) {
		params = append(params, request.OtpPurpose)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " otp_purpose = $%d", n)
	}
	if (response.OtpChallenge != nil && request.OtpChallenge == nil) ||
		(response.OtpChallenge == nil && request.OtpChallenge != nil) ||
		(response.OtpChallenge != nil && request.OtpChallenge != nil &&
			*response.OtpChallenge != *request.OtpChallenge) {
		params = append(params, request.OtpChallenge)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " otp_challenge = $%d", n)
	}
	if (response.OtpConfirmedAt != nil && request.OtpConfirmedAt == nil) ||
		(response.OtpConfirmedAt == nil && request.OtpConfirmedAt != nil) ||
		(response.OtpConfirmedAt != nil && request.OtpConfirmedAt != nil &&
			!response.OtpConfirmedAt.Equal(request.OtpConfirmedAt.Time)) {
		params = append(params, request.OtpConfirmedAt)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " otp_confirmed_at = $%d", n)
	}
	if (response.UnconfirmedMobilePhone != nil && request.UnconfirmedMobilePhone == nil) ||
		(response.UnconfirmedMobilePhone == nil && request.UnconfirmedMobilePhone != nil) ||
		(response.UnconfirmedMobilePhone != nil && request.UnconfirmedMobilePhone != nil &&
			*response.UnconfirmedMobilePhone != *request.UnconfirmedMobilePhone) {
		params = append(params, request.UnconfirmedMobilePhone)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " unconfirmed_mobile_phone = $%d", n)
	}
	if response.Photo != request.Photo {
		params = append(params, request.Photo)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " photo = $%d", n)
	}
	if (response.ReferrerID == nil && request.ReferrerID != nil) ||
		(response.ReferrerID != nil && request.ReferrerID == nil) ||
		(response.ReferrerID != nil && request.ReferrerID != nil &&
			response.ReferrerID.Compare(*request.ReferrerID) != 0) {
		params = append(params, request.ReferrerID)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " referrer_id = $%d", n)
	}
	if len(params) == 0 {
		return response, nil
	}
	if (response.UpdatedBy != nil && request.UpdatedBy == nil) ||
		(response.UpdatedBy == nil && request.UpdatedBy != nil) ||
		(response.UpdatedBy != nil && request.UpdatedBy != nil &&
			*response.UpdatedBy != *request.UpdatedBy) {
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
	if (response.DeactivatedBy != nil && request.DeactivatedBy == nil) ||
		(response.DeactivatedBy == nil && request.DeactivatedBy != nil) ||
		(response.DeactivatedBy != nil && request.DeactivatedBy != nil &&
			*response.DeactivatedBy != *request.DeactivatedBy) {
		params = append(params, request.DeactivatedBy)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " deactivated_by = $%d", n)
	}
	if (response.DeactivatedAt != nil && request.DeactivatedAt == nil) ||
		(response.DeactivatedAt == nil && request.DeactivatedAt != nil) ||
		(response.DeactivatedAt != nil && request.DeactivatedAt != nil &&
			!response.DeactivatedAt.Equal(request.DeactivatedAt.Time)) {
		params = append(params, request.DeactivatedAt)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " deactivated_at = $%d", n)
	}
	if (response.DeactivationReason != nil && request.DeactivationReason == nil) ||
		(response.DeactivationReason == nil && request.DeactivationReason != nil) ||
		(response.DeactivationReason != nil && request.DeactivationReason != nil &&
			*response.DeactivationReason != *request.DeactivationReason) {
		params = append(params, request.DeactivationReason)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " deactivation_reason = $%d", n)
	}
	params = append(params, response.ID)
	_, _ = fmt.Fprintf(
		sb,
		` WHERE id = $%d
		RETURNING id
			, role
			, status
			, name
			, unconfirmed_mobile_phone
			, mobile_phone_confirmed_at
			, mobile_phone
			, username
			, encrypted_password
			, password_changed_at
			, sign_in_count
			, current_sign_in_at
			, last_sign_in_at
			, current_sign_in_ip
			, last_sign_in_ip
			, failed_attempts
			, locked_at
			, otp_secret
			, otp_expired_at
			, otp_purpose
			, otp_challenge
			, otp_confirmed_at
			, photo
			, user_level
			, referral_code
			, referrer_id
			, points
			, wallet
			, unread_notifications
			, created_by
			, created_at
			, updated_by
			, updated_at
			, deactivated_by
			, deactivated_at
			, deactivation_reason`,
		len(params),
	)
	err = tx.QueryRow(ctx, sb.String(), params...).Scan(
		&response.ID,
		&response.Role,
		&response.Status,
		&response.Name,
		&response.UnconfirmedMobilePhone,
		&response.MobilePhoneConfirmedAt,
		&response.MobilePhone,
		&response.Username,
		&response.EncryptedPassword,
		&response.PasswordChangedAt,
		&response.SignInCount,
		&response.CurrentSignInAt,
		&response.LastSignInAt,
		&response.CurrentSignInIP,
		&response.LastSignInIP,
		&response.FailedAttempts,
		&response.LockedAt,
		&response.OtpSecret,
		&response.OtpExpiredAt,
		&response.OtpPurpose,
		&response.OtpChallenge,
		&response.OtpConfirmedAt,
		&response.Photo,
		&response.UserLevel,
		&response.ReferralCode,
		&response.ReferrerID,
		&response.Points,
		&response.Wallet,
		&response.UnreadNotifications,
		&response.CreatedBy,
		&response.CreatedAt,
		&response.UpdatedBy,
		&response.UpdatedAt,
		&response.DeactivatedBy,
		&response.DeactivatedAt,
		&response.DeactivationReason,
	)
	if err != nil {
		if pgxErr, ok := errors.AsType[*pgconn.PgError](err); ok &&
			pgxErr.Code == pgerrcode.UniqueViolation {
			switch pgxErr.ConstraintName {
			case "users_unique_username":
				err = models.ErrUniqueUserUsernameViolation
			case "users_unique_mobile_phone":
				err = models.ErrUniqueUserMobilePhoneViolation
			}
		} else {
			helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
			err = helper.Unexpected(err)
		}
		return response, err
	}
	return response, nil
}

// AddUserBalances adds the given amounts (which may be negative) to a user's
// referral points, reward points and wallet. Zero amounts are left alone.
func (q *userRepository) AddUserBalances(
	ctx context.Context,
	tx pgx.Tx,
	userID uuid.UUID,
	points,
	wallet int64,
	now time.Time,
) (*models.User, error) {
	ctxt := "UserRepository-AddUserBalances"
	response, err := q.LockUser(ctx, tx, userID)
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
	_, _ = sb.WriteString("UPDATE users SET")
	if points != 0 {
		params = append(params, points)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " points = COALESCE(points, 0) + $%d", n)
	}
	if wallet != 0 {
		params = append(params, wallet)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " wallet = COALESCE(wallet, 0) + $%d", n)
	}
	if len(params) == 0 {
		return response, nil
	}
	params = append(params, models.NanoTime{Time: now})
	if n = len(params); n > 1 {
		_, _ = sb.WriteString(",")
	}
	_, _ = fmt.Fprintf(sb, " updated_at = $%d", n)
	params = append(params, userID)
	_, _ = fmt.Fprintf(
		sb,
		` WHERE id = $%d
		RETURNING id
			, role
			, status
			, name
			, unconfirmed_mobile_phone
			, mobile_phone_confirmed_at
			, mobile_phone
			, username
			, encrypted_password
			, password_changed_at
			, sign_in_count
			, current_sign_in_at
			, last_sign_in_at
			, current_sign_in_ip
			, last_sign_in_ip
			, failed_attempts
			, locked_at
			, otp_secret
			, otp_expired_at
			, otp_purpose
			, otp_challenge
			, otp_confirmed_at
			, photo
			, user_level
			, referral_code
			, referrer_id
			, points
			, wallet
			, unread_notifications
			, created_by
			, created_at
			, updated_by
			, updated_at
			, deactivated_by
			, deactivated_at
			, deactivation_reason`,
		len(params),
	)
	err = tx.QueryRow(ctx, sb.String(), params...).Scan(
		&response.ID,
		&response.Role,
		&response.Status,
		&response.Name,
		&response.UnconfirmedMobilePhone,
		&response.MobilePhoneConfirmedAt,
		&response.MobilePhone,
		&response.Username,
		&response.EncryptedPassword,
		&response.PasswordChangedAt,
		&response.SignInCount,
		&response.CurrentSignInAt,
		&response.LastSignInAt,
		&response.CurrentSignInIP,
		&response.LastSignInIP,
		&response.FailedAttempts,
		&response.LockedAt,
		&response.OtpSecret,
		&response.OtpExpiredAt,
		&response.OtpPurpose,
		&response.OtpChallenge,
		&response.OtpConfirmedAt,
		&response.Photo,
		&response.UserLevel,
		&response.ReferralCode,
		&response.ReferrerID,
		&response.Points,
		&response.Wallet,
		&response.UnreadNotifications,
		&response.CreatedBy,
		&response.CreatedAt,
		&response.UpdatedBy,
		&response.UpdatedAt,
		&response.DeactivatedBy,
		&response.DeactivatedAt,
		&response.DeactivationReason,
	)
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
		return response, helper.Unexpected(err)
	}
	return response, nil
}

// AddUnreadNotifications adds n (negative to take off) to the user's unread notifications, in the database, so
// concurrent changes add up.
func (q *userRepository) AddUnreadNotifications(
	ctx context.Context,
	tx pgx.Tx,
	userID uuid.UUID,
	n int64,
) error {
	ctxt := "UserRepository-AddUnreadNotifications"
	if n == 0 {
		return nil
	}
	tag, err := tx.Exec(ctx, "UPDATE users SET unread_notifications = unread_notifications + $1 WHERE id = $2", n, userID)
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
		return helper.Unexpected(err)
	}
	if tag.RowsAffected() == 0 {
		return models.ErrUserNotFound
	}
	return nil
}

func (q *userRepository) ReplacePhoto(
	ctx context.Context,
	tx pgx.Tx,
	role,
	oldPhoto,
	newPhoto string,
) error {
	ctxt := "UserRepository-ReplacePhoto"
	if oldPhoto == newPhoto {
		return nil
	}
	_, err := tx.Exec(
		ctx,
		`UPDATE users SET
			photo = $1
		WHERE role = $2
			AND photo = $3`,
		newPhoto,
		role,
		oldPhoto,
	)
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
		err = helper.Unexpected(err)
	}
	return err
}

func (q *userRepository) AddFailedAttempts(
	ctx context.Context,
	tx pgx.Tx,
	userID uuid.UUID,
	lockedAt models.NanoTime,
) (*models.User, error) {
	ctxt := "UserRepository-AddFailedAttempts"
	var response models.User
	err := tx.QueryRow(
		ctx,
		`UPDATE users SET
			failed_attempts = CASE WHEN locked_at IS NOT NULL AND locked_at <= $2 THEN 1 ELSE failed_attempts + 1 END
			, locked_at = CASE WHEN locked_at IS NOT NULL AND locked_at <= $2 THEN NULL ELSE locked_at END
		WHERE id = $1
		RETURNING id
			, role
			, status
			, name
			, unconfirmed_mobile_phone
			, mobile_phone_confirmed_at
			, mobile_phone
			, username
			, encrypted_password
			, password_changed_at
			, sign_in_count
			, current_sign_in_at
			, last_sign_in_at
			, current_sign_in_ip
			, last_sign_in_ip
			, failed_attempts
			, locked_at
			, otp_secret
			, otp_expired_at
			, otp_purpose
			, otp_challenge
			, otp_confirmed_at
			, photo
			, user_level
			, referral_code
			, referrer_id
			, points
			, wallet
			, unread_notifications
			, created_by
			, created_at
			, updated_by
			, updated_at
			, deactivated_by
			, deactivated_at
			, deactivation_reason`,
		userID,
		lockedAt,
	).Scan(
		&response.ID,
		&response.Role,
		&response.Status,
		&response.Name,
		&response.UnconfirmedMobilePhone,
		&response.MobilePhoneConfirmedAt,
		&response.MobilePhone,
		&response.Username,
		&response.EncryptedPassword,
		&response.PasswordChangedAt,
		&response.SignInCount,
		&response.CurrentSignInAt,
		&response.LastSignInAt,
		&response.CurrentSignInIP,
		&response.LastSignInIP,
		&response.FailedAttempts,
		&response.LockedAt,
		&response.OtpSecret,
		&response.OtpExpiredAt,
		&response.OtpPurpose,
		&response.OtpChallenge,
		&response.OtpConfirmedAt,
		&response.Photo,
		&response.UserLevel,
		&response.ReferralCode,
		&response.ReferrerID,
		&response.Points,
		&response.Wallet,
		&response.UnreadNotifications,
		&response.CreatedBy,
		&response.CreatedAt,
		&response.UpdatedBy,
		&response.UpdatedAt,
		&response.DeactivatedBy,
		&response.DeactivatedAt,
		&response.DeactivationReason,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return &response, models.ErrUserNotFound
	}
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
		return &response, helper.Unexpected(err)
	}
	return &response, nil
}

// SaveSignIn records a successful sign-in at signedInAt from ip: the count goes up, the previous sign-in becomes the
// last one, and failed attempts and a lock are cleared.
func (q *userRepository) SaveSignIn(
	ctx context.Context,
	tx pgx.Tx,
	userID uuid.UUID,
	signedInAt models.NanoTime,
	ip string,
) (*models.User, error) {
	ctxt := "UserRepository-SaveSignIn"
	var response models.User
	err := tx.QueryRow(
		ctx,
		`UPDATE users SET
			sign_in_count = sign_in_count + 1
			, last_sign_in_at = current_sign_in_at
			, last_sign_in_ip = current_sign_in_ip
			, current_sign_in_at = $2
			, current_sign_in_ip = $3
			, failed_attempts = 0
			, locked_at = NULL
		WHERE id = $1
		RETURNING id
			, role
			, status
			, name
			, unconfirmed_mobile_phone
			, mobile_phone_confirmed_at
			, mobile_phone
			, username
			, encrypted_password
			, password_changed_at
			, sign_in_count
			, current_sign_in_at
			, last_sign_in_at
			, current_sign_in_ip
			, last_sign_in_ip
			, failed_attempts
			, locked_at
			, otp_secret
			, otp_expired_at
			, otp_purpose
			, otp_challenge
			, otp_confirmed_at
			, photo
			, user_level
			, referral_code
			, referrer_id
			, points
			, wallet
			, unread_notifications
			, created_by
			, created_at
			, updated_by
			, updated_at
			, deactivated_by
			, deactivated_at
			, deactivation_reason`,
		userID,
		signedInAt,
		ip,
	).Scan(
		&response.ID,
		&response.Role,
		&response.Status,
		&response.Name,
		&response.UnconfirmedMobilePhone,
		&response.MobilePhoneConfirmedAt,
		&response.MobilePhone,
		&response.Username,
		&response.EncryptedPassword,
		&response.PasswordChangedAt,
		&response.SignInCount,
		&response.CurrentSignInAt,
		&response.LastSignInAt,
		&response.CurrentSignInIP,
		&response.LastSignInIP,
		&response.FailedAttempts,
		&response.LockedAt,
		&response.OtpSecret,
		&response.OtpExpiredAt,
		&response.OtpPurpose,
		&response.OtpChallenge,
		&response.OtpConfirmedAt,
		&response.Photo,
		&response.UserLevel,
		&response.ReferralCode,
		&response.ReferrerID,
		&response.Points,
		&response.Wallet,
		&response.UnreadNotifications,
		&response.CreatedBy,
		&response.CreatedAt,
		&response.UpdatedBy,
		&response.UpdatedAt,
		&response.DeactivatedBy,
		&response.DeactivatedAt,
		&response.DeactivationReason,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return &response, models.ErrUserNotFound
	}
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
		return &response, helper.Unexpected(err)
	}
	return &response, nil
}

func (q *userRepository) LockUser(
	ctx context.Context,
	tx pgx.Tx,
	userID uuid.UUID,
) (*models.User, error) {
	ctxt := "UserRepository-LockUser"
	var response models.User
	err := tx.QueryRow(
		ctx,
		`SELECT id
			, role
			, status
			, name
			, unconfirmed_mobile_phone
			, mobile_phone_confirmed_at
			, mobile_phone
			, username
			, encrypted_password
			, password_changed_at
			, sign_in_count
			, current_sign_in_at
			, last_sign_in_at
			, current_sign_in_ip
			, last_sign_in_ip
			, failed_attempts
			, locked_at
			, otp_secret
			, otp_expired_at
			, otp_purpose
			, otp_challenge
			, otp_confirmed_at
			, photo
			, user_level
			, referral_code
			, referrer_id
			, points
			, wallet
			, unread_notifications
			, created_by
			, created_at
			, updated_by
			, updated_at
			, deactivated_by
			, deactivated_at
			, deactivation_reason
		FROM users
		WHERE id = $1
		FOR NO KEY UPDATE`,
		userID,
	).Scan(
		&response.ID,
		&response.Role,
		&response.Status,
		&response.Name,
		&response.UnconfirmedMobilePhone,
		&response.MobilePhoneConfirmedAt,
		&response.MobilePhone,
		&response.Username,
		&response.EncryptedPassword,
		&response.PasswordChangedAt,
		&response.SignInCount,
		&response.CurrentSignInAt,
		&response.LastSignInAt,
		&response.CurrentSignInIP,
		&response.LastSignInIP,
		&response.FailedAttempts,
		&response.LockedAt,
		&response.OtpSecret,
		&response.OtpExpiredAt,
		&response.OtpPurpose,
		&response.OtpChallenge,
		&response.OtpConfirmedAt,
		&response.Photo,
		&response.UserLevel,
		&response.ReferralCode,
		&response.ReferrerID,
		&response.Points,
		&response.Wallet,
		&response.UnreadNotifications,
		&response.CreatedBy,
		&response.CreatedAt,
		&response.UpdatedBy,
		&response.UpdatedAt,
		&response.DeactivatedBy,
		&response.DeactivatedAt,
		&response.DeactivationReason,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return &response, models.ErrUserNotFound
	}
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
		return &response, helper.Unexpected(err)
	}
	return &response, nil
}

// ConfirmOtp marks the waiting, unexpired code sent from mobilePhone confirmed when its HMAC is otpSecret: the
// account's own number, or the new number of a mobile phone change. It answers the challenge HMACs of the codes it
// confirmed (their events' channels), none when no code matched.
func (q *userRepository) ConfirmOtp(
	ctx context.Context,
	tx pgx.Tx,
	mobilePhone,
	otpSecret string,
	confirmedAt models.NanoTime,
) ([]string, error) {
	ctxt := "UserRepository-ConfirmOtp"
	rows, err := tx.Query(
		ctx,
		`UPDATE users SET
			otp_confirmed_at = $3
			, updated_at = $3
		WHERE (
				-- a new mobile phone is confirmed from itself; every other code from the account's own number
				(otp_purpose = 'mobile_phone_change' AND unconfirmed_mobile_phone = $1)
				OR (otp_purpose <> 'mobile_phone_change' AND mobile_phone = $1)
			)
			AND otp_secret = $2
			AND otp_expired_at > $3
			AND otp_confirmed_at IS NULL
		RETURNING COALESCE(otp_challenge, '')`,
		mobilePhone,
		otpSecret,
		confirmedAt,
	)
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrQuery")
		return nil, helper.Unexpected(err)
	}
	defer rows.Close()
	var response []string
	for rows.Next() {
		var otpChallenge string
		if err = rows.Scan(&otpChallenge); err != nil {
			helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
			return nil, helper.Unexpected(err)
		}
		response = append(response, otpChallenge)
	}
	if err = rows.Err(); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrErr")
		return nil, helper.Unexpected(err)
	}
	return response, nil
}

func (q *userRepository) AnonymizeUser(
	ctx context.Context,
	tx pgx.Tx,
	userID uuid.UUID,
	mobilePhoneHash,
	photo string,
	blockedPermanently bool,
	now models.NanoTime,
) error {
	ctxt := "UserRepository-AnonymizeUser"
	// mobile_phone is required and unique: a placeholder that is no number and can't match one
	if _, err := tx.Exec(
		ctx,
		`UPDATE users SET
			status = $2
			, name = 'Akun dihapus'
			, mobile_phone = 'deleted:' || id::text
			, unconfirmed_mobile_phone = NULL
			, mobile_phone_confirmed_at = NULL
			, username = ''
			, encrypted_password = NULL
			, password_changed_at = NULL
			, current_sign_in_ip = NULL
			, last_sign_in_ip = NULL
			, failed_attempts = 0
			, locked_at = NULL
			, otp_secret = NULL
			, otp_expired_at = NULL
			, otp_purpose = NULL
			, otp_challenge = NULL
			, otp_confirmed_at = NULL
			, photo = $3
			, referral_code = ''
			, updated_by = id
			, updated_at = $4
			, deactivated_by = id
			, deactivated_at = $4
			, deactivation_reason = 'account deleted'
			, deleted_mobile_phone_hash = $5
			, deleted_mobile_phone_blocked_permanently = $6
		WHERE id = $1`,
		userID,
		models.UserStatusDeleted,
		photo,
		now,
		mobilePhoneHash,
		blockedPermanently,
	); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
		return helper.Unexpected(err)
	}
	return nil
}

func (q *userRepository) DeletedMobilePhoneExists(
	ctx context.Context,
	mobilePhoneHash string,
	since models.NanoTime,
) (bool, error) {
	ctxt := "UserRepository-DeletedMobilePhoneExists"
	var exists bool
	if err := q.dbRead.QueryRow(
		ctx,
		`SELECT EXISTS (
			SELECT 1
			FROM users
			WHERE deleted_mobile_phone_hash = $1
				AND deleted_mobile_phone_hash <> ''
				AND (deleted_mobile_phone_blocked_permanently OR deactivated_at >= $2)
		)`,
		mobilePhoneHash,
		since,
	).Scan(&exists); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
		return false, helper.Unexpected(err)
	}
	return exists, nil
}

func (q *userRepository) FindDeletedUserIDs(ctx context.Context, before models.NanoTime) ([]uuid.UUID, error) {
	ctxt := "UserRepository-FindDeletedUserIDs"
	rows, err := q.dbRead.Query(ctx, `SELECT id FROM users WHERE status = $1 AND deactivated_at < $2`, models.UserStatusDeleted, before)
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrQuery")
		return nil, helper.Unexpected(err)
	}
	defer rows.Close()
	var response []uuid.UUID
	for rows.Next() {
		var id uuid.UUID
		if err = rows.Scan(&id); err != nil {
			helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
			return nil, helper.Unexpected(err)
		}
		response = append(response, id)
	}
	if err = rows.Err(); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrRows")
		return nil, helper.Unexpected(err)
	}
	return response, nil
}

func (q *userRepository) ClearDeletedMobilePhoneHashes(ctx context.Context, before models.NanoTime) (int64, error) {
	ctxt := "UserRepository-ClearDeletedMobilePhoneHashes"
	result, err := q.dbWrite.Exec(
		ctx,
		`UPDATE users SET deleted_mobile_phone_hash = ''
		WHERE status = $1
			AND deleted_mobile_phone_hash <> ''
			AND NOT deleted_mobile_phone_blocked_permanently
			AND deactivated_at < $2`,
		models.UserStatusDeleted,
		before,
	)
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrExec")
		return 0, helper.Unexpected(err)
	}
	return result.RowsAffected(), nil
}

func (q *userRepository) CountBuyersCreated(
	ctx context.Context,
	start,
	end models.NanoTime,
) (int64, error) {
	ctxt := "UserRepository-CountBuyersCreated"
	var response int64
	if err := q.dbRead.QueryRow(
		ctx,
		`SELECT COUNT(1)
		FROM users
		WHERE role = $1
			AND created_at >= $2
			AND created_at < $3`,
		models.RoleBuyer,
		start,
		end,
	).Scan(&response); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
		return 0, helper.Unexpected(err)
	}
	return response, nil
}
