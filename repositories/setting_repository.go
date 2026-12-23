package repositories

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/roysitumorang/laukpauk/helper"
	"github.com/roysitumorang/laukpauk/models"
	"github.com/roysitumorang/laukpauk/pools"
)

type SettingRepository interface {
	FindSetting(
		ctx context.Context,
	) (*models.Setting, error)
	UpdateSetting(
		ctx context.Context,
		tx pgx.Tx,
		request *models.Setting,
	) (*models.Setting, error)
}

type settingRepository struct {
	dbRead,
	dbWrite *pgxpool.Pool
}

func NewSettingRepository(
	dbRead,
	dbWrite *pgxpool.Pool,
) SettingRepository {
	return &settingRepository{
		dbRead:  dbRead,
		dbWrite: dbWrite,
	}
}

func (q *settingRepository) FindSetting(
	ctx context.Context,
) (*models.Setting, error) {
	ctxt := "SettingRepository-FindSetting"
	var response models.Setting
	err := q.dbRead.QueryRow(
		ctx,
		`SELECT
			id
			, vacation_mode
			, vacation_end_date
			, voucher_enabled
			, gift_enabled
			, best_selling_products_count
			, referral_points_enabled
			, referral_points_minimum_shopping_cost
			, referrer_points_amount
			, referrer_points_slots
			, referee_points
			, points_accumulation_window_in_days
			, deleted_mobile_phone_block_in_days
			, delivery_origin_longitude
			, delivery_origin_latitude
			, delivery_cost_per_km
			, delivery_max_distance_km
			, whatsapp_phone_number
			, telegram_phone_number
			, bank_account_number
			, bank_account_holder
			, privacy_policy_url
			, minimum_payout_amount
			, payment_terms
			, maximum_delivery_time
			, transaction_auto_cancellation_enabled
			, lower(transaction_auto_cancellation_window)
			, upper(transaction_auto_cancellation_window) - 1
			, otp_required_for_login
			, seller_default_photo
			, buyer_default_photo
			, banner_default_photo
			, product_category_default_photo
			, product_default_photo
			, voucher_default_photo
			, recipe_default_photo
			, created_by
			, created_at
			, updated_by
			, updated_at
		FROM setting`,
	).Scan(
		&response.ID,
		&response.VacationMode,
		&response.VacationEndDate,
		&response.VoucherEnabled,
		&response.GiftEnabled,
		&response.BestSellingProductsCount,
		&response.ReferralPointsEnabled,
		&response.ReferralPointsMinimumShoppingCost,
		&response.ReferrerPointsAmount,
		&response.ReferrerPointsSlots,
		&response.RefereePoints,
		&response.PointsAccumulationWindowInDays,
		&response.DeletedMobilePhoneBlockInDays,
		&response.DeliveryOriginLongitude,
		&response.DeliveryOriginLatitude,
		&response.DeliveryCostPerKM,
		&response.DeliveryMaxDistanceKM,
		&response.WhatsappPhoneNumber,
		&response.TelegramPhoneNumber,
		&response.BankAccountNumber,
		&response.BankAccountHolder,
		&response.PrivacyPolicyURL,
		&response.MinimumPayoutAmount,
		&response.PaymentTerms,
		&response.MaximumDeliveryTime,
		&response.TransactionAutoCancellationEnabled,
		&response.TransactionAutoCancellationWindowMin,
		&response.TransactionAutoCancellationWindowMax,
		&response.OtpRequiredForLogin,
		&response.SellerDefaultPhoto,
		&response.BuyerDefaultPhoto,
		&response.BannerDefaultPhoto,
		&response.ProductCategoryDefaultPhoto,
		&response.ProductDefaultPhoto,
		&response.VoucherDefaultPhoto,
		&response.RecipeDefaultPhoto,
		&response.CreatedBy,
		&response.CreatedAt,
		&response.UpdatedBy,
		&response.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return &response, models.ErrSettingNotFound
	}
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
		return &response, helper.Unexpected(err)
	}
	return (&response).Populate(), nil
}

func (q *settingRepository) UpdateSetting(
	ctx context.Context,
	tx pgx.Tx,
	request *models.Setting,
) (*models.Setting, error) {
	ctxt := "SettingRepository-UpdateSetting"
	var response models.Setting
	err := tx.QueryRow(
		ctx,
		`SELECT
			id
			, vacation_mode
			, vacation_end_date
			, voucher_enabled
			, gift_enabled
			, best_selling_products_count
			, referral_points_enabled
			, referral_points_minimum_shopping_cost
			, referrer_points_amount
			, referrer_points_slots
			, referee_points
			, points_accumulation_window_in_days
			, deleted_mobile_phone_block_in_days
			, delivery_origin_longitude
			, delivery_origin_latitude
			, delivery_cost_per_km
			, delivery_max_distance_km
			, whatsapp_phone_number
			, telegram_phone_number
			, bank_account_number
			, bank_account_holder
			, privacy_policy_url
			, minimum_payout_amount
			, payment_terms
			, maximum_delivery_time
			, transaction_auto_cancellation_enabled
			, lower(transaction_auto_cancellation_window)
			, upper(transaction_auto_cancellation_window) - 1
			, otp_required_for_login
			, seller_default_photo
			, buyer_default_photo
			, banner_default_photo
			, product_category_default_photo
			, product_default_photo
			, voucher_default_photo
			, recipe_default_photo
			, created_by
			, created_at
			, updated_by
			, updated_at
		FROM setting
		FOR NO KEY UPDATE`,
	).Scan(
		&response.ID,
		&response.VacationMode,
		&response.VacationEndDate,
		&response.VoucherEnabled,
		&response.GiftEnabled,
		&response.BestSellingProductsCount,
		&response.ReferralPointsEnabled,
		&response.ReferralPointsMinimumShoppingCost,
		&response.ReferrerPointsAmount,
		&response.ReferrerPointsSlots,
		&response.RefereePoints,
		&response.PointsAccumulationWindowInDays,
		&response.DeletedMobilePhoneBlockInDays,
		&response.DeliveryOriginLongitude,
		&response.DeliveryOriginLatitude,
		&response.DeliveryCostPerKM,
		&response.DeliveryMaxDistanceKM,
		&response.WhatsappPhoneNumber,
		&response.TelegramPhoneNumber,
		&response.BankAccountNumber,
		&response.BankAccountHolder,
		&response.PrivacyPolicyURL,
		&response.MinimumPayoutAmount,
		&response.PaymentTerms,
		&response.MaximumDeliveryTime,
		&response.TransactionAutoCancellationEnabled,
		&response.TransactionAutoCancellationWindowMin,
		&response.TransactionAutoCancellationWindowMax,
		&response.OtpRequiredForLogin,
		&response.SellerDefaultPhoto,
		&response.BuyerDefaultPhoto,
		&response.BannerDefaultPhoto,
		&response.ProductCategoryDefaultPhoto,
		&response.ProductDefaultPhoto,
		&response.VoucherDefaultPhoto,
		&response.RecipeDefaultPhoto,
		&response.CreatedBy,
		&response.CreatedAt,
		&response.UpdatedBy,
		&response.UpdatedAt,
	)
	if err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
		return nil, helper.Unexpected(err)
	}
	var params []any
	var n int
	sb := pools.BuilderPool.Get()
	defer func() {
		sb.Reset()
		pools.BuilderPool.Put(sb)
	}()
	sb.Reset()
	_, _ = sb.WriteString("UPDATE setting SET")
	if response.VacationMode != request.VacationMode {
		params = append(params, request.VacationMode)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " vacation_mode = $%d", n)
	}
	if (response.VacationEndDate == nil &&
		request.VacationEndDate != nil) ||
		(response.VacationEndDate != nil &&
			request.VacationEndDate == nil) ||
		(response.VacationEndDate != nil &&
			request.VacationEndDate != nil &&
			!response.VacationEndDate.Equal(request.VacationEndDate.Time)) {
		params = append(params, request.VacationEndDate)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " vacation_end_date = $%d", n)
	}
	if response.VoucherEnabled != request.VoucherEnabled {
		params = append(params, request.VoucherEnabled)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " voucher_enabled = $%d", n)
	}
	if response.GiftEnabled != request.GiftEnabled {
		params = append(params, request.GiftEnabled)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " gift_enabled = $%d", n)
	}
	if response.BestSellingProductsCount != request.BestSellingProductsCount {
		params = append(params, request.BestSellingProductsCount)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " best_selling_products_count = $%d", n)
	}
	if response.ReferralPointsEnabled != request.ReferralPointsEnabled {
		params = append(params, request.ReferralPointsEnabled)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " referral_points_enabled = $%d", n)
	}
	if response.ReferralPointsMinimumShoppingCost != request.ReferralPointsMinimumShoppingCost {
		params = append(params, request.ReferralPointsMinimumShoppingCost)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " referral_points_minimum_shopping_cost = $%d", n)
	}
	if response.ReferrerPointsAmount != request.ReferrerPointsAmount {
		params = append(params, request.ReferrerPointsAmount)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " referrer_points_amount = $%d", n)
	}
	if slices.Compare(response.ReferrerPointsSlots, request.ReferrerPointsSlots) != 0 {
		if request.ReferrerPointsSlots == nil {
			request.ReferrerPointsSlots = []int64{}
		}
		params = append(params, request.ReferrerPointsSlots)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " referrer_points_slots = $%d", n)
	}
	if response.RefereePoints != request.RefereePoints {
		params = append(params, request.RefereePoints)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " referee_points = $%d", n)
	}
	if response.PointsAccumulationWindowInDays != request.PointsAccumulationWindowInDays {
		params = append(params, request.PointsAccumulationWindowInDays)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " points_accumulation_window_in_days = $%d", n)
	}
	if response.DeletedMobilePhoneBlockInDays != request.DeletedMobilePhoneBlockInDays {
		params = append(params, request.DeletedMobilePhoneBlockInDays)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " deleted_mobile_phone_block_in_days = $%d", n)
	}
	if response.DeliveryOriginLongitude != request.DeliveryOriginLongitude {
		params = append(params, request.DeliveryOriginLongitude)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " delivery_origin_longitude = $%d", n)
	}
	if response.DeliveryOriginLatitude != request.DeliveryOriginLatitude {
		params = append(params, request.DeliveryOriginLatitude)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " delivery_origin_latitude = $%d", n)
	}
	if response.DeliveryCostPerKM != request.DeliveryCostPerKM {
		params = append(params, request.DeliveryCostPerKM)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " delivery_cost_per_km = $%d", n)
	}
	if response.DeliveryMaxDistanceKM != request.DeliveryMaxDistanceKM {
		params = append(params, request.DeliveryMaxDistanceKM)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " delivery_max_distance_km = $%d", n)
	}
	if response.WhatsappPhoneNumber != request.WhatsappPhoneNumber {
		params = append(params, request.WhatsappPhoneNumber)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " whatsapp_phone_number = $%d", n)
	}
	if response.TelegramPhoneNumber != request.TelegramPhoneNumber {
		params = append(params, request.TelegramPhoneNumber)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " telegram_phone_number = $%d", n)
	}
	if response.BankAccountNumber != request.BankAccountNumber {
		params = append(params, request.BankAccountNumber)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " bank_account_number = $%d", n)
	}
	if response.BankAccountHolder != request.BankAccountHolder {
		params = append(params, request.BankAccountHolder)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " bank_account_holder = $%d", n)
	}
	if response.PrivacyPolicyURL != request.PrivacyPolicyURL {
		params = append(params, request.PrivacyPolicyURL)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " privacy_policy_url = $%d", n)
	}
	if response.MinimumPayoutAmount != request.MinimumPayoutAmount {
		params = append(params, request.MinimumPayoutAmount)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " minimum_payout_amount = $%d", n)
	}
	if response.PaymentTerms != request.PaymentTerms {
		params = append(params, request.PaymentTerms)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " payment_terms = $%d", n)
	}
	if response.MaximumDeliveryTime != request.MaximumDeliveryTime {
		params = append(params, request.MaximumDeliveryTime)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " maximum_delivery_time = $%d", n)
	}
	if response.TransactionAutoCancellationEnabled != request.TransactionAutoCancellationEnabled {
		params = append(params, request.TransactionAutoCancellationEnabled)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " transaction_auto_cancellation_enabled = $%d", n)
	}
	var requestWindowMin,
		responseWindowMin,
		requestWindowMax,
		responseWindowMax models.NanoTime
	if request.TransactionAutoCancellationWindowMin != nil {
		requestWindowMin = *request.TransactionAutoCancellationWindowMin
	}
	if response.TransactionAutoCancellationWindowMin != nil {
		responseWindowMin = *response.TransactionAutoCancellationWindowMin
	}
	if request.TransactionAutoCancellationWindowMax != nil {
		requestWindowMax = *request.TransactionAutoCancellationWindowMax
	}
	if response.TransactionAutoCancellationWindowMax != nil {
		responseWindowMax = *response.TransactionAutoCancellationWindowMax
	}
	if !responseWindowMin.Equal(requestWindowMin.Time) ||
		!responseWindowMax.Equal(requestWindowMax.Time) {
		params = append(
			params,
			request.TransactionAutoCancellationWindowMin,
			request.TransactionAutoCancellationWindowMax,
		)
		if n = len(params); n > 2 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " transaction_auto_cancellation_window = int8range($%d, $%d, '[]')", n-1, n)
	}
	if response.OtpRequiredForLogin != request.OtpRequiredForLogin {
		params = append(params, request.OtpRequiredForLogin)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " otp_required_for_login = $%d", n)
	}
	if response.SellerDefaultPhoto != request.SellerDefaultPhoto {
		params = append(params, request.SellerDefaultPhoto)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " seller_default_photo = $%d", n)
	}
	if response.BuyerDefaultPhoto != request.BuyerDefaultPhoto {
		params = append(params, request.BuyerDefaultPhoto)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " buyer_default_photo = $%d", n)
	}
	if response.BannerDefaultPhoto != request.BannerDefaultPhoto {
		params = append(params, request.BannerDefaultPhoto)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " banner_default_photo = $%d", n)
	}
	if response.ProductCategoryDefaultPhoto != request.ProductCategoryDefaultPhoto {
		params = append(params, request.ProductCategoryDefaultPhoto)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " product_category_default_photo = $%d", n)
	}
	if response.ProductDefaultPhoto != request.ProductDefaultPhoto {
		params = append(params, request.ProductDefaultPhoto)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " product_default_photo = $%d", n)
	}
	if response.VoucherDefaultPhoto != request.VoucherDefaultPhoto {
		params = append(params, request.VoucherDefaultPhoto)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " voucher_default_photo = $%d", n)
	}
	if response.RecipeDefaultPhoto != request.RecipeDefaultPhoto {
		params = append(params, request.RecipeDefaultPhoto)
		if n = len(params); n > 1 {
			_, _ = sb.WriteString(",")
		}
		_, _ = fmt.Fprintf(sb, " recipe_default_photo = $%d", n)
	}
	if len(params) == 0 {
		return &response, nil
	}
	params = append(params, request.UpdatedBy, request.UpdatedAt, response.ID)
	n = len(params)
	_, _ = fmt.Fprintf(
		sb,
		`, updated_by = $%d
		, updated_at = $%d
		WHERE id = $%d
		RETURNING id
			, vacation_mode
			, vacation_end_date
			, voucher_enabled
			, gift_enabled
			, best_selling_products_count
			, referral_points_enabled
			, referral_points_minimum_shopping_cost
			, referrer_points_amount
			, referrer_points_slots
			, referee_points
			, points_accumulation_window_in_days
			, deleted_mobile_phone_block_in_days
			, delivery_origin_longitude
			, delivery_origin_latitude
			, delivery_cost_per_km
			, delivery_max_distance_km
			, whatsapp_phone_number
			, telegram_phone_number
			, bank_account_number
			, bank_account_holder
			, privacy_policy_url
			, minimum_payout_amount
			, payment_terms
			, maximum_delivery_time
			, transaction_auto_cancellation_enabled
			, lower(transaction_auto_cancellation_window)
			, upper(transaction_auto_cancellation_window) - 1
			, otp_required_for_login
			, seller_default_photo
			, buyer_default_photo
			, banner_default_photo
			, product_category_default_photo
			, product_default_photo
			, voucher_default_photo
			, recipe_default_photo
			, created_by
			, created_at
			, updated_by
			, updated_at`,
		n-2, n-1, n,
	)
	if err = tx.QueryRow(ctx, sb.String(), params...).Scan(
		&response.ID,
		&response.VacationMode,
		&response.VacationEndDate,
		&response.VoucherEnabled,
		&response.GiftEnabled,
		&response.BestSellingProductsCount,
		&response.ReferralPointsEnabled,
		&response.ReferralPointsMinimumShoppingCost,
		&response.ReferrerPointsAmount,
		&response.ReferrerPointsSlots,
		&response.RefereePoints,
		&response.PointsAccumulationWindowInDays,
		&response.DeletedMobilePhoneBlockInDays,
		&response.DeliveryOriginLongitude,
		&response.DeliveryOriginLatitude,
		&response.DeliveryCostPerKM,
		&response.DeliveryMaxDistanceKM,
		&response.WhatsappPhoneNumber,
		&response.TelegramPhoneNumber,
		&response.BankAccountNumber,
		&response.BankAccountHolder,
		&response.PrivacyPolicyURL,
		&response.MinimumPayoutAmount,
		&response.PaymentTerms,
		&response.MaximumDeliveryTime,
		&response.TransactionAutoCancellationEnabled,
		&response.TransactionAutoCancellationWindowMin,
		&response.TransactionAutoCancellationWindowMax,
		&response.OtpRequiredForLogin,
		&response.SellerDefaultPhoto,
		&response.BuyerDefaultPhoto,
		&response.BannerDefaultPhoto,
		&response.ProductCategoryDefaultPhoto,
		&response.ProductDefaultPhoto,
		&response.VoucherDefaultPhoto,
		&response.RecipeDefaultPhoto,
		&response.CreatedBy,
		&response.CreatedAt,
		&response.UpdatedBy,
		&response.UpdatedAt,
	); err != nil {
		helper.Capture(ctx, slog.LevelError, err, ctxt, "ErrScan")
		return nil, helper.Unexpected(err)
	}
	return (&response).Populate(), nil
}
