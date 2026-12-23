package services

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"
	"uuid"

	"github.com/dustin/go-humanize"
	"github.com/jackc/pgx/v5"
	"github.com/roysitumorang/laukpauk/externals"
	"github.com/roysitumorang/laukpauk/helper"
	"github.com/roysitumorang/laukpauk/models"
	"github.com/roysitumorang/laukpauk/pools"
	"github.com/roysitumorang/laukpauk/repositories"
)

type TransactionService interface {
	// SimulatePayment asks the order's payment gateway, in test mode only, to settle the order's pending payment as
	// if the buyer paid (the buyer app's development builds): the gateway's notification then marks it paid
	SimulatePayment(ctx context.Context, transaction *models.Transaction) error
	// FindUnshippedPaidTransactions answers a buyer's orders that are paid or processed but not shipped yet.
	FindUnshippedPaidTransactions(ctx context.Context, userID uuid.UUID) ([]*models.Transaction, error)
	// CancelUnpaidTransactions cancels a buyer's unpaid orders in tx, as the overdue auto-cancel does (cancelledBy
	// the seller deactivating the buyer), and answers the notifications to publish once tx commits.
	CancelUnpaidTransactions(ctx context.Context, tx pgx.Tx, userID, cancelledBy uuid.UUID) ([]uuid.UUID, error)
	FindTransactions(
		ctx context.Context,
		request *models.TransactionFilter,
	) ([]*models.Transaction, *models.Pagination, error)
	FindTransaction(
		ctx context.Context,
		request *models.TransactionFilter,
	) (*models.Transaction, error)
	CreateTransaction(
		ctx context.Context,
		buyer *models.User,
		request *models.Transaction,
	) (*models.Transaction, []uuid.UUID, error)
	UpdateTransaction(
		ctx context.Context,
		tx pgx.Tx,
		request *models.Transaction,
	) (*models.Transaction, error)
	NotifyTransaction(
		ctx context.Context,
		tx pgx.Tx,
		transaction *models.Transaction,
		event models.TransactionEvent,
		createdBy uuid.UUID,
	) ([]uuid.UUID, error)
	PublishNotifications(ctx context.Context, notificationIDs ...uuid.UUID)
	// ReceivePayment reads a payment gateway's webhook request and applies it to its order.
	ReceivePayment(
		ctx context.Context,
		gateway models.PaymentGateway,
		request externals.PaymentWebhookRequest,
	) error
	// IssuePaymentToken answers a gateway's request for an access token (DOKU SNAP asks one before notifying).
	IssuePaymentToken(
		ctx context.Context,
		gateway models.PaymentGateway,
		request externals.PaymentWebhookRequest,
	) (int, any)
	AutoCancelOverdueTransactions(ctx context.Context) error
	RequestCancellation(
		ctx context.Context,
		request *models.Transaction,
	) (*models.Transaction, error)
	CancelTransaction(
		ctx context.Context,
		request *models.Transaction,
	) (*models.Transaction, error)
	CompleteTransaction(
		ctx context.Context,
		request *models.Transaction,
	) (*models.Transaction, error)
	AutoCompleteTransactions(ctx context.Context) error
	AccumulatePointEarnings(ctx context.Context) error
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
}

type transactionService struct {
	transactionRepository            repositories.TransactionRepository
	transactionCounterRepository     repositories.TransactionCounterRepository
	cartRepository                   repositories.CartRepository
	deliveryPlanRepository           repositories.DeliveryPlanRepository
	deliveryAddressRepository        repositories.DeliveryAddressRepository
	settingRepository                repositories.SettingRepository
	voucherRepository                repositories.VoucherRepository
	giftRepository                   repositories.GiftRepository
	voucherExcludedProductRepository repositories.VoucherExcludedProductRepository
	promotionRepository              repositories.PromotionRepository
	pointSpendingCapRepository       repositories.PointSpendingCapRepository
	pointEarningCapRepository        repositories.PointEarningCapRepository
	pointEarningRepository           repositories.PointEarningRepository
	pointRepository                  repositories.PointRepository
	walletRepository                 repositories.WalletRepository
	productVariantRepository         repositories.ProductVariantRepository
	paymentChannelRepository         repositories.PaymentChannelRepository
	userRepository                   repositories.UserRepository
	notificationRepository           repositories.NotificationRepository
	promotionItemRepository          repositories.PromotionItemRepository
	promotionItemBuyerRepository     repositories.PromotionItemBuyerRepository
	productHistoryRepository         repositories.ProductHistoryRepository
	// every gateway an order can be paid through, and the one new orders use (PAYMENT_GATEWAY)
	paymentGateways map[models.PaymentGateway]externals.PaymentGateway
	paymentGateway  models.PaymentGateway
	publisher       Publisher
	eventService    EventService
}

func NewTransactionService(
	transactionRepository repositories.TransactionRepository,
	transactionCounterRepository repositories.TransactionCounterRepository,
	cartRepository repositories.CartRepository,
	deliveryPlanRepository repositories.DeliveryPlanRepository,
	deliveryAddressRepository repositories.DeliveryAddressRepository,
	settingRepository repositories.SettingRepository,
	voucherRepository repositories.VoucherRepository,
	giftRepository repositories.GiftRepository,
	voucherExcludedProductRepository repositories.VoucherExcludedProductRepository,
	promotionRepository repositories.PromotionRepository,
	pointSpendingCapRepository repositories.PointSpendingCapRepository,
	pointEarningCapRepository repositories.PointEarningCapRepository,
	pointEarningRepository repositories.PointEarningRepository,
	pointRepository repositories.PointRepository,
	walletRepository repositories.WalletRepository,
	productVariantRepository repositories.ProductVariantRepository,
	paymentChannelRepository repositories.PaymentChannelRepository,
	userRepository repositories.UserRepository,
	notificationRepository repositories.NotificationRepository,
	promotionItemRepository repositories.PromotionItemRepository,
	promotionItemBuyerRepository repositories.PromotionItemBuyerRepository,
	productHistoryRepository repositories.ProductHistoryRepository,
	paymentGateways map[models.PaymentGateway]externals.PaymentGateway,
	paymentGateway models.PaymentGateway,
	publisher Publisher,
	eventService EventService,
) TransactionService {
	return &transactionService{
		transactionRepository:            transactionRepository,
		transactionCounterRepository:     transactionCounterRepository,
		cartRepository:                   cartRepository,
		deliveryPlanRepository:           deliveryPlanRepository,
		deliveryAddressRepository:        deliveryAddressRepository,
		settingRepository:                settingRepository,
		voucherRepository:                voucherRepository,
		giftRepository:                   giftRepository,
		voucherExcludedProductRepository: voucherExcludedProductRepository,
		promotionRepository:              promotionRepository,
		pointSpendingCapRepository:       pointSpendingCapRepository,
		pointEarningCapRepository:        pointEarningCapRepository,
		pointEarningRepository:           pointEarningRepository,
		pointRepository:                  pointRepository,
		walletRepository:                 walletRepository,
		productVariantRepository:         productVariantRepository,
		paymentChannelRepository:         paymentChannelRepository,
		userRepository:                   userRepository,
		notificationRepository:           notificationRepository,
		promotionItemRepository:          promotionItemRepository,
		promotionItemBuyerRepository:     promotionItemBuyerRepository,
		productHistoryRepository:         productHistoryRepository,
		paymentGateways:                  paymentGateways,
		paymentGateway:                   paymentGateway,
		publisher:                        publisher,
		eventService:                     eventService,
	}
}

// applyPromotionItems prices at promo_price the lines whose variant is in a product promotion running at now, with
// units left and not bought by the buyer before; such a line may hold at most max_quantity_per_buyer units.
func (q *transactionService) applyPromotionItems(ctx context.Context, buyerID uuid.UUID, now time.Time, items []*models.TransactionItem) error {
	ctxt := "TransactionService-applyPromotionItems"
	productVariantIDs := make([]uuid.UUID, len(items))
	for i, item := range items {
		productVariantIDs[i] = item.ProductVariantID
	}
	promotionItems, _, _, err := q.promotionItemRepository.FindPromotionItems(
		ctx,
		models.NewPromotionItemFilter().
			WithProductVariantIDs(productVariantIDs...).
			WithRecordStatuses(models.RecordStatusActive).
			WithActiveAt(now).
			WithAvailable(true),
	)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindPromotionItems")
		return err
	}
	if len(promotionItems) == 0 {
		return nil
	}
	promotionItemIDs := make([]uuid.UUID, len(promotionItems))
	// one at a time per variant (promotion_items_no_overlap)
	mapPromotionItems := make(map[uuid.UUID]*models.PromotionItem, len(promotionItems))
	for i, promotionItem := range promotionItems {
		promotionItemIDs[i] = promotionItem.ID
		mapPromotionItems[promotionItem.ProductVariantID] = promotionItem
	}
	bought, err := q.promotionItemBuyerRepository.FindBoughtPromotionItemIDs(ctx, buyerID, promotionItemIDs...)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindBoughtPromotionItemIDs")
		return err
	}
	for i, item := range items {
		promotionItem, ok := mapPromotionItems[item.ProductVariantID]
		if !ok {
			continue
		}
		if _, ok = bought[promotionItem.ID]; ok {
			continue
		}
		if item.Quantity > promotionItem.MaxQuantityPerBuyer {
			return fmt.Errorf("items[%d].quantity: maximum %d at the promo price", i, promotionItem.MaxQuantityPerBuyer)
		}
		if item.Quantity > promotionItem.AvailableQuantity() {
			return fmt.Errorf("items[%d].quantity: only %d left at the promo price", i, promotionItem.AvailableQuantity())
		}
		item.PromotionItemID = &promotionItem.ID
		item.PromotionDiscount = promotionItem.PromotionDiscount
	}
	return nil
}

// reservePromotionItems takes a new transaction's promo lines off their items' units (never past total_quantity)
// and records that the buyer bought them, in the transaction's database transaction.
func (q *transactionService) reservePromotionItems(ctx context.Context, tx pgx.Tx, transaction *models.Transaction, now time.Time) error {
	ctxt := "TransactionService-reservePromotionItems"
	for _, item := range transaction.Items {
		if item.PromotionItemID == nil {
			continue
		}
		if err := q.promotionItemRepository.AddSoldQuantity(ctx, tx, *item.PromotionItemID, item.Quantity); err != nil {
			if !errors.Is(err, models.ErrPromotionItemSoldOut) {
				helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrAddSoldQuantity")
			}
			return err
		}
		if err := q.promotionItemBuyerRepository.CreatePromotionItemBuyer(ctx, tx, &models.PromotionItemBuyer{
			PromotionItemID: *item.PromotionItemID,
			UserID:          transaction.UserID,
			TransactionID:   transaction.ID,
			Quantity:        item.Quantity,
			CreatedAt:       models.NanoTime{Time: now},
		}); err != nil {
			if !errors.Is(err, models.ErrPromotionItemAlreadyBought) {
				helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCreatePromotionItemBuyer")
			}
			return err
		}
	}
	return nil
}

// releasePromotionItems gives a cancelled transaction's promo units back to their items, and lets the buyer buy
// them again.
func (q *transactionService) releasePromotionItems(ctx context.Context, tx pgx.Tx, transactionID uuid.UUID) error {
	ctxt := "TransactionService-releasePromotionItems"
	buyers, err := q.promotionItemBuyerRepository.DeletePromotionItemBuyers(ctx, tx, transactionID)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrDeletePromotionItemBuyers")
		return err
	}
	for _, buyer := range buyers {
		if err = q.promotionItemRepository.AddSoldQuantity(ctx, tx, buyer.PromotionItemID, -buyer.Quantity); err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrAddSoldQuantity")
			return err
		}
	}
	return nil
}

// NotifyTransaction saves, in the database transaction of the change, the notifications of a transaction event: to
// the buyer, or to every active seller (the push goes to those with a push target). They link to the transaction
// app-neutrally (link "transactions" and its ID; the push carries "/transactions/<id>"). Their IDs go to
// PublishNotifications after the commit.
func (q *transactionService) NotifyTransaction(
	ctx context.Context,
	tx pgx.Tx,
	transaction *models.Transaction,
	event models.TransactionEvent,
	createdBy uuid.UUID,
) ([]uuid.UUID, error) {
	ctxt := "TransactionService-NotifyTransaction"
	var subject, body string
	recipientIDs := []uuid.UUID{transaction.UserID}
	switch event {
	case models.TransactionEventProcessed:
		subject = "Pesanan diproses"
		body = helper.Sprintf("Pesanan %s sedang disiapkan penjual.", transaction.ReferenceNumber)
	case models.TransactionEventShipped:
		subject = "Pesanan dikirim"
		body = helper.Sprintf("Pesanan %s sedang dalam perjalanan.", transaction.ReferenceNumber)
	case models.TransactionEventCompleted:
		subject = "Pesanan selesai"
		body = helper.Sprintf("Pesanan %s selesai. Terima kasih sudah berbelanja!", transaction.ReferenceNumber)
	case models.TransactionEventLatePaymentRefunded:
		subject = "Pembayaran dikembalikan"
		body = helper.Sprintf("Pembayaran untuk pesanan %s masuk setelah pesanan dibatalkan, dan dikembalikan ke dompet Anda.", transaction.ReferenceNumber)
	case models.TransactionEventCancelled:
		subject = "Pesanan dibatalkan"
		body = helper.Sprintf("Pesanan %s dibatalkan.", transaction.ReferenceNumber)
		if transaction.PaidAt != nil {
			body = helper.Sprintf("Pesanan %s dibatalkan. Pembayaran Anda dikembalikan ke dompet.", transaction.ReferenceNumber)
		}
	default:
		switch event {
		case models.TransactionEventPaid:
			subject = "Pesanan baru"
			body = helper.Sprintf("Pesanan %s sudah dibayar dan siap diproses.", transaction.ReferenceNumber)
		case models.TransactionEventCancellationRequested:
			subject = "Permintaan pembatalan"
			body = helper.Sprintf("Pembeli meminta pembatalan pesanan %s.", transaction.ReferenceNumber)
			if transaction.CancellationReason != nil {
				body = helper.Sprintf("Pembeli meminta pembatalan pesanan %s: %s", transaction.ReferenceNumber, *transaction.CancellationReason)
			}
		case models.TransactionEventReceived:
			subject = "Pesanan diterima"
			body = helper.Sprintf("Pembeli sudah menerima pesanan %s.", transaction.ReferenceNumber)
		case models.TransactionEventComplained:
			subject = "Komplain pesanan"
			body = helper.Sprintf("Pembeli mengomplain pesanan %s. Hubungi pembeli.", transaction.ReferenceNumber)
			if transaction.Complaint != nil {
				body = helper.Sprintf("Pembeli mengomplain pesanan %s: %s. Hubungi pembeli.", transaction.ReferenceNumber, *transaction.Complaint)
			}
		case models.TransactionEventAutoCompleted:
			subject = "Pesanan selesai otomatis"
			body = helper.Sprintf("Pesanan %s selesai otomatis.", transaction.ReferenceNumber)
		case models.TransactionEventLatePaymentReceived:
			subject = "Pembayaran setelah pembatalan"
			body = helper.Sprintf("Pembayaran untuk pesanan %s masuk setelah pesanan dibatalkan, dan akun pembelinya tidak aktif. Kembalikan dananya ke pembeli di luar aplikasi.",
				transaction.ReferenceNumber)
		default:
			return nil, nil
		}
		sellers, _, _, err := q.userRepository.FindUsers(
			ctx,
			models.NewUserFilter().
				WithRoles(models.RoleSeller).
				WithStatuses(models.UserStatusActive),
		)
		if err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindUsers")
			return nil, err
		}
		recipientIDs = make([]uuid.UUID, len(sellers))
		for i, seller := range sellers {
			recipientIDs[i] = seller.ID
		}
	}
	now := models.NanoTime{Time: time.Now()}
	notificationIDs := make([]uuid.UUID, 0, len(recipientIDs))
	for _, recipientID := range recipientIDs {
		notification, err := q.notificationRepository.CreateNotification(
			ctx,
			tx,
			&models.Notification{
				UserID:           recipientID,
				NotificationType: models.NotificationTypeTransaction,
				Link:             new("transactions"),
				LinkID:           &transaction.ID,
				Subject:          subject,
				Body:             body,
				Params: map[string]string{
					"id":    transaction.ID.String(),
					"event": string(event),
					"link":  helper.Sprintf("/transactions/%s", transaction.ID.String()),
				},
				CreatedBy: createdBy,
				CreatedAt: now,
				QueuedAt:  new(now),
			},
		)
		if err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCreateNotification")
			return nil, err
		}
		// queued and unread: one more on the recipient's badge
		if err = q.userRepository.AddUnreadNotifications(ctx, tx, recipientID, 1); err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrAddUnreadNotifications")
			return nil, err
		}
		notificationIDs = append(notificationIDs, notification.ID)
	}
	return notificationIDs, nil
}

// PublishNotifications asks for the pushes of committed notifications (the notification topic's send event); a
// failure is logged, the change stands.
func (q *transactionService) PublishNotifications(ctx context.Context, notificationIDs ...uuid.UUID) {
	ctxt := "TransactionService-PublishNotifications"
	if len(notificationIDs) == 0 {
		return
	}
	messages := make([]models.TopicPayload, len(notificationIDs))
	for i := range notificationIDs {
		messages[i] = models.TopicPayload{
			Topic: models.TopicNotification,
			Event: models.TopicNotificationEventSend,
			ID:    notificationIDs[i],
		}
	}
	if err := q.publisher.Publish(ctx, messages...); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrPublish")
	}
	q.publishTransactionEvents(ctx, notificationIDs)
}

// publishTransactionEvents tells the event streams (GET /v1/buyer/events, /v1/seller/events) of the committed
// transaction notifications: each recipient, and the transaction's buyer even when the notification went to the
// sellers (a payment), learn which transaction changed, what happened and their unread count. A failure is logged;
// the apps reload on their own now and then.
func (q *transactionService) publishTransactionEvents(ctx context.Context, notificationIDs []uuid.UUID) {
	ctxt := "TransactionService-publishTransactionEvents"
	if q.eventService == nil {
		return
	}
	notifications, _, _, err := q.notificationRepository.FindNotifications(
		ctx,
		models.NewNotificationFilter().
			WithNotificationIDs(notificationIDs...).
			WithNotificationTypes(models.NotificationTypeTransaction).
			WithLimit(int64(len(notificationIDs))),
	)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindNotifications")
		return
	}
	type recipient struct {
		userID        uuid.UUID
		transactionID uuid.UUID
	}
	// one event per user and transaction, whatever happened: the first notification's event names it
	events := map[recipient]string{}
	var recipients []recipient
	add := func(userID, transactionID uuid.UUID, event string) {
		key := recipient{userID: userID, transactionID: transactionID}
		if _, ok := events[key]; !ok {
			events[key] = event
			recipients = append(recipients, key)
		}
	}
	var transactionIDs []uuid.UUID
	seen := map[uuid.UUID]bool{}
	for _, notification := range notifications {
		if notification.LinkID == nil {
			continue
		}
		add(notification.UserID, *notification.LinkID, notification.Params["event"])
		if !seen[*notification.LinkID] {
			seen[*notification.LinkID] = true
			transactionIDs = append(transactionIDs, *notification.LinkID)
		}
	}
	if len(transactionIDs) == 0 {
		return
	}
	transactions, _, _, err := q.transactionRepository.FindTransactions(
		ctx,
		models.NewTransactionFilter().
			WithTransactionIDs(transactionIDs...).
			WithLimit(int64(len(transactionIDs))),
	)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindTransactions")
		return
	}
	for _, transaction := range transactions {
		for _, notification := range notifications {
			if notification.LinkID != nil && *notification.LinkID == transaction.ID {
				add(transaction.UserID, transaction.ID, notification.Params["event"])
				break
			}
		}
	}
	userIDs := make([]uuid.UUID, 0, len(recipients))
	seen = map[uuid.UUID]bool{}
	for _, recipient := range recipients {
		if !seen[recipient.userID] {
			seen[recipient.userID] = true
			userIDs = append(userIDs, recipient.userID)
		}
	}
	users, _, _, err := q.userRepository.FindUsers(
		ctx,
		models.NewUserFilter().
			WithUserIDs(userIDs...).
			WithLimit(int64(len(userIDs))),
	)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindUsers")
		return
	}
	unreadNotifications := make(map[uuid.UUID]int64, len(users))
	for _, user := range users {
		unreadNotifications[user.ID] = user.UnreadNotifications
	}
	for _, recipient := range recipients {
		event, err := models.NewEvent(models.EventNameTransaction, models.TransactionEventData{
			ID:                  recipient.transactionID,
			Event:               events[recipient],
			UnreadNotifications: unreadNotifications[recipient.userID],
		})
		if err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrNewEvent")
			return
		}
		_ = q.eventService.Publish(ctx, models.UserEventChannel(recipient.userID), event)
	}
}

// IssuePaymentToken lets the gateway answer its own token request; 404 for a gateway that asks none.
func (q *transactionService) IssuePaymentToken(
	ctx context.Context,
	gatewayID models.PaymentGateway,
	request externals.PaymentWebhookRequest,
) (int, any) {
	issuer, ok := q.paymentGateways[gatewayID].(externals.PaymentTokenIssuer)
	if !ok {
		return 404, map[string]string{"message": "payment gateway: issues no token"}
	}
	return issuer.IssueToken(ctx, request)
}

// ErrPaymentMismatch: a notification for an order that another gateway or another payment request handles, or for
// another amount than the order's.
var ErrPaymentMismatch = errors.New("payment notification: does not match the order")

// SimulatePayment asks the order's gateway, in test mode, to pay its pending payment; the gateway's notification
// then marks the order paid.
func (q *transactionService) SimulatePayment(ctx context.Context, transaction *models.Transaction) error {
	ctxt := "TransactionService-SimulatePayment"
	if transaction.Status != models.TransactionStatusPending ||
		transaction.PaymentGateway == nil ||
		(transaction.PaymentStatus != nil && *transaction.PaymentStatus != models.PaymentStatusPending) {
		return externals.ErrPaymentNotPending
	}
	simulator, ok := q.paymentGateways[*transaction.PaymentGateway].(externals.PaymentSimulator)
	if !ok || !simulator.TestMode() {
		return externals.ErrPaymentSimulationUnavailable
	}
	if err := simulator.SimulatePayment(ctx, transaction.PaymentDetails); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrSimulatePayment")
		return err
	}
	return nil
}

// ReceivePayment authenticates and reads a gateway's notification, then applies it to the order it names: a payment
// of the order's amount marks a pending order paid (the sellers hear of it); a failed or expired payment is recorded
// and the order waits for its deadline. A notification for an order that is no longer pending changes nothing, so
// repeated deliveries are harmless.
func (q *transactionService) ReceivePayment(
	ctx context.Context,
	gatewayID models.PaymentGateway,
	request externals.PaymentWebhookRequest,
) error {
	ctxt := "TransactionService-ReceivePayment"
	gateway, ok := q.paymentGateways[gatewayID]
	if !ok {
		return externals.ErrPaymentNotificationUnauthenticated
	}
	notification, err := gateway.Notification(ctx, request)
	if err != nil || notification == nil {
		return err
	}
	transactionID, err := uuid.Parse(notification.OrderID)
	if err != nil {
		return models.ErrTransactionNotFound
	}
	tx, err := repositories.BeginTx(ctx)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrBeginTx")
		return err
	}
	defer func(ctx context.Context) {
		if err := tx.Rollback(ctx); err != nil && !errors.Is(err, pgx.ErrTxClosed) {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrRollback")
		}
	}(ctx)
	// locked until this transaction ends, so two deliveries of one notification apply once
	transaction, err := q.transactionRepository.LockTransaction(ctx, tx, models.NewTransactionFilter().WithTransactionIDs(transactionID))
	if err != nil {
		return err
	}
	if transaction.PaymentGateway == nil || *transaction.PaymentGateway != gatewayID ||
		transaction.PaymentReference == nil || (notification.Reference != "" && *transaction.PaymentReference != notification.Reference) {
		helper.Log(ctx, slog.LevelWarn, ErrPaymentMismatch.Error(), ctxt, "ErrPaymentMismatch")
		return ErrPaymentMismatch
	}
	// paid after its cancellation (an open payment link, e.g. Kasera's, which can't be voided): kept on the order and
	// given back
	if transaction.Status == models.TransactionStatusCancelled && transaction.PaidAt == nil &&
		notification.Status == models.PaymentStatusPaid {
		return q.receiveLatePayment(ctx, tx, transaction, notification)
	}
	if transaction.Status != models.TransactionStatusPending {
		return nil
	}
	var notificationIDs []uuid.UUID
	switch notification.Status {
	case models.PaymentStatusPaid:
		if notification.Amount != transaction.PaymentAmount {
			helper.Log(ctx, slog.LevelWarn, ErrPaymentMismatch.Error(), ctxt, "ErrPaymentAmount")
			return ErrPaymentMismatch
		}
		transaction.Status = models.TransactionStatusPaid
		transaction.SubStatus = models.TransactionStatusPaid
		transaction.PaidAt = new(models.NanoTime{Time: notification.PaidAt.In(time.Local)})
		transaction.PaymentNotificationID = &notification.ID
		transaction.PaymentFee = notification.Fee
	case models.PaymentStatusFailed, models.PaymentStatusExpired:
		transaction.PaymentFailureReason = notification.FailureReason
	default:
		return nil
	}
	transaction.PaymentStatus = &notification.Status
	transaction.UpdatedAt = models.NanoTime{Time: time.Now()}
	response, err := q.transactionRepository.UpdateTransaction(ctx, tx, transaction)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrUpdateTransaction")
		return err
	}
	// the sellers hear of an order once it is paid
	if response.Status == models.TransactionStatusPaid {
		if notificationIDs, err = q.NotifyTransaction(ctx, tx, response, models.TransactionEventPaid, response.UserID); err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrNotifyTransaction")
			return err
		}
	}
	if err = tx.Commit(ctx); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCommit")
		return err
	}
	q.PublishNotifications(ctx, notificationIDs...)
	return nil
}

func (q *transactionService) FindTransactions(
	ctx context.Context,
	request *models.TransactionFilter,
) ([]*models.Transaction, *models.Pagination, error) {
	ctxt := "TransactionService-FindTransactions"
	transactions, total, pages, err := q.transactionRepository.FindTransactions(ctx, request)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindTransactions")
		return nil, nil, err
	}
	n := len(transactions)
	rows := make([]*models.Transaction, n)
	if n > 0 {
		copy(rows, transactions)
	}
	pagination, err := models.NewPagination(
		total,
		pages,
		request.Limit,
		request.Page,
		request.PaginationURL,
		request.UrlValues,
	)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrNewPagination")
		return nil, nil, err
	}
	return rows, pagination, nil
}

func (q *transactionService) FindTransaction(
	ctx context.Context,
	request *models.TransactionFilter,
) (*models.Transaction, error) {
	ctxt := "TransactionService-FindTransaction"
	response, err := q.transactionRepository.FindTransaction(ctx, request)
	if err != nil && !errors.Is(err, models.ErrTransactionNotFound) {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindTransaction")
	}
	return response, err
}

func (q *transactionService) CreateTransaction(
	ctx context.Context,
	buyer *models.User,
	request *models.Transaction,
) (*models.Transaction, []uuid.UUID, error) {
	ctxt := "TransactionService-CreateTransaction"
	setting, err := q.settingRepository.FindSetting(ctx)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindSetting")
		return nil, nil, err
	}
	cart, err := q.cartRepository.FindCart(
		ctx,
		models.NewCartFilter().
			WithUserIDs(buyer.ID),
	)
	if err != nil && !errors.Is(err, models.ErrCartNotFound) {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindCart")
		return nil, nil, err
	}
	if errors.Is(err, models.ErrCartNotFound) || request.CartID == nil || request.CartID.Compare(cart.ID) != 0 {
		return nil, nil, errors.New("cart_id: not found")
	}
	mapCartItems := map[uuid.UUID]*models.CartItem{}
	for _, cartItem := range cart.Items {
		mapCartItems[cartItem.ID] = cartItem
	}
	// the cart's gift goes with the order (legacy claimGiftTransaksiToTransaksi), with a copy of its name, description
	// and photo; not while gifts are off, nor one deleted since
	request.GiftID, request.GiftName, request.GiftDescription, request.GiftPhoto = nil, nil, nil, nil
	var giftMinimumPurchase int64
	if setting.GiftEnabled && cart.GiftID != nil {
		gift, err := q.giftRepository.FindGift(
			ctx,
			models.NewGiftFilter().
				WithRecordStatuses(models.RecordStatusActive).
				WithGiftIDs(*cart.GiftID),
		)
		if err != nil && !errors.Is(err, models.ErrGiftNotFound) {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindGift")
			return nil, nil, err
		}
		if err == nil {
			giftMinimumPurchase = gift.MinimumPurchase
			request.GiftID = &gift.ID
			request.GiftName = &gift.Name
			request.GiftDescription = &gift.Description
			request.GiftPhoto = gift.Photo
		}
	}
	deliveryAddress, err := q.deliveryAddressRepository.FindDeliveryAddress(
		ctx,
		models.NewDeliveryAddressFilter().
			WithDeliveryAddressIDs(request.DeliveryAddressID),
	)
	if errors.Is(err, models.ErrDeliveryAddressNotFound) {
		deliveryAddress, err = nil, nil
	}
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindDeliveryAddress")
		return nil, nil, err
	}
	if deliveryAddress == nil {
		return nil, nil, errors.New("delivery_address_id: not found")
	}
	request.DeliveryDestinationLongitude = deliveryAddress.DestinationLongitude
	request.DeliveryDestinationLatitude = deliveryAddress.DestinationLatitude
	request.DeliveryDistanceKM = deliveryAddress.DistanceKM
	request.DeliveryStreetAddress = deliveryAddress.StreetAddress
	request.DeliveryStreetAddressNote = deliveryAddress.StreetAddressNote
	now := time.Now().In(time.Local)
	deliveryPlan, err := q.deliveryPlanRepository.FindDeliveryPlan(
		ctx,
		models.NewDeliveryPlanFilter().
			WithRecordStatuses(models.RecordStatusActive).
			WithTransactionDatetime(now),
	)
	if errors.Is(err, models.ErrDeliveryPlanNotFound) {
		return nil, nil, models.ErrDeliveryPlanNotFound
	}
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindDeliveryPlan")
		return nil, nil, err
	}
	if _, ok := deliveryPlan.MapDeliveryTimes[request.DeliveryDatetime.UnixNano()]; !ok {
		return nil, nil, errors.New("delivery_time: not found")
	}
	request.DeliveryEstimatedCost = request.DeliveryDistanceKM * setting.DeliveryCostPerKM
	if n := len(request.Items); n > 0 {
		mapCartItemIDs := map[uuid.UUID]struct{}{}
		productVariantIDs := make([]uuid.UUID, len(request.Items))
		for i, item := range request.Items {
			if item.CartItemID == nil {
				return nil, nil, fmt.Errorf("items[%d].cart_item_id: is required", i)
			}
			cartItem, ok := mapCartItems[*item.CartItemID]
			if !ok {
				return nil, nil, fmt.Errorf("items[%d].cart_item_id: not found in your cart", i)
			}
			if _, ok = mapCartItemIDs[*item.CartItemID]; ok {
				return nil, nil, fmt.Errorf("items[%d].cart_item_id: duplicated", i)
			}
			mapCartItemIDs[*item.CartItemID] = struct{}{}
			item.ProductVariantID = cartItem.ProductVariantID
			item.Quantity = cartItem.Quantity
			request.Items[i] = item
			productVariantIDs[i] = item.ProductVariantID
		}
		productVariants, _, _, err := q.productVariantRepository.FindProductVariants(
			ctx,
			models.NewProductVariantFilter().
				WithRecordStatuses(models.RecordStatusActive).
				WithProductVariantIDs(productVariantIDs...),
		)
		if err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindProductVariants")
			return nil, nil, err
		}
		mapProductVariants := make(map[uuid.UUID]*models.ProductVariant, len(productVariants))
		for _, productVariant := range productVariants {
			mapProductVariants[productVariant.ID] = productVariant
		}
		for i, item := range request.Items {
			productVariant, ok := mapProductVariants[item.ProductVariantID]
			if !ok || !productVariant.ProductReadyStock {
				return nil, nil, fmt.Errorf("items[%d].product_variant_id: not found or out of stock", i)
			}
			item.ProductID = productVariant.ProductID
			item.ProductName = productVariant.ProductName
			item.ProductPhoto = productVariant.ProductPhoto
			item.StockUnit = productVariant.StockUnit
			// prices come from the variant only: discount_amount sent with the request is ignored
			item.DiscountMinimumQuantity = productVariant.DiscountMinimumQuantity
			item.DiscountAmount = productVariant.DiscountAmount
			item.CostPrice = productVariant.CostPrice
			item.SellingPrice = productVariant.SellingPrice
			item.PromotionItemID = nil
			item.PromotionDiscount = 0
			request.Items[i] = item
		}
		if err = q.applyPromotionItems(ctx, buyer.ID, now, request.Items); err != nil {
			return nil, nil, err
		}
	}
	request.CalculateShoppingCost()
	// the cart reached the gift, but the buyer may order only some of its items: the order's own items must reach it
	if request.GiftID != nil && request.ShoppingCost < giftMinimumPurchase {
		request.GiftID, request.GiftName, request.GiftDescription, request.GiftPhoto = nil, nil, nil, nil
	}
	if setting.ReferralPointsEnabled {
		if request.ReferralCode != nil {
			if request.ShoppingCost < setting.ReferralPointsMinimumShoppingCost {
				return nil, nil, fmt.Errorf("referral_code: requires shopping cost minimum %s", humanize.Comma(setting.ReferralPointsMinimumShoppingCost))
			}
			referrer, err := q.userRepository.FindUser(
				ctx,
				models.NewUserFilter().
					WithRoles(models.RoleBuyer).
					WithReferralCodes(*request.ReferralCode),
			)
			if errors.Is(err, models.ErrUserNotFound) {
				referrer, err = nil, nil
			}
			if err != nil {
				helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindUser")
				return nil, nil, err
			}
			if referrer == nil {
				return nil, nil, errors.New("referral_code: is invalid")
			}
			_, total, _, err := q.transactionRepository.FindTransactions(
				ctx,
				models.NewTransactionFilter().
					WithUserIDs(buyer.ID).
					WithExcludedTransactionStatuses(
						models.TransactionStatusCancelled,
					).
					WithReferrerIDs(referrer.ID).
					WithReturnCountOnly(true),
			)
			if err != nil {
				helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindTransactions")
				return nil, nil, err
			}
			if (buyer.ReferrerID != nil &&
				buyer.ReferrerID.Compare(referrer.ID) != 0) ||
				int(total) >= len(setting.ReferrerPointsSlots) {
				return nil, nil, errors.New("referral_code: is invalid")
			}
			request.ReferrerID = &referrer.ID
			request.ReferrerPoints = setting.ReferrerPointsSlots[total]
			// the referee's points come with their first referral transaction only
			request.RefereePoints = 0
			if total == 0 {
				request.RefereePoints = max(0, setting.RefereePoints)
			}
		} else {
			request.ReferrerID = nil
			request.ReferrerPoints = 0
			request.RefereePoints = 0
		}
	}
	if request.PromotionID != nil {
		promotion, err := q.promotionRepository.FindPromotion(
			ctx,
			models.NewPromotionFilter().
				WithRecordStatuses(models.RecordStatusActive).
				WithTransactionDatetime(now).
				WithPromotionIDs(*request.PromotionID),
		)
		if errors.Is(err, models.ErrPromotionNotFound) {
			return nil, nil, models.ErrPromotionNotFound
		}
		if err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindPromotion")
			return nil, nil, err
		}
		mapPromotionsUsages, err := q.transactionRepository.FindPromotionsUsages(
			ctx,
			buyer.ID,
			promotion.ID,
		)
		if err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindPromotionsUsages")
			return nil, nil, err
		}
		if mapPromotionsUsages[promotion.ID] >= promotion.QuotaPerBuyer {
			return nil, nil, errors.New("promotion_id: quota exceeded")
		}
		request.PromotionID = &promotion.ID
		request.PromotionCode = promotion.Code
		request.PromotionDiscount = promotion.Discount
	} else {
		request.PromotionID = nil
		request.PromotionCode = nil
		request.PromotionDiscount = 0
	}
	request.PointsDiscount = 0
	// only checkout marks the items a voucher excludes
	for _, item := range request.Items {
		item.ExcludedFromVoucher = false
	}
	if request.PointsDiscounted {
		pointSpendingCap, err := q.pointSpendingCapRepository.FindPointSpendingCap(
			ctx,
			models.NewPointSpendingCapFilter().
				WithRecordStatuses(models.RecordStatusActive).
				WithShoppingCost(request.ShoppingCost, request.ShoppingCost),
		)
		if errors.Is(err, models.ErrPointSpendingCapNotFound) {
			pointSpendingCap, err = nil, nil
		}
		if err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindPointSpendingCap")
			return nil, nil, err
		}
		if pointSpendingCap != nil {
			request.PointsDiscount = pointSpendingCap.MaxSpendablePoints
		}
	} else if setting.VoucherEnabled {
		if request.VoucherID != nil {
			voucher, err := q.voucherRepository.FindVoucher(
				ctx,
				models.NewVoucherFilter().
					WithRecordStatuses(models.RecordStatusActive).
					WithUserIDs(buyer.ID).
					WithTransactionDatetime(now).
					WithVoucherIDs(*request.VoucherID),
			)
			if errors.Is(err, models.ErrVoucherNotFound) {
				voucher, err = nil, nil
			}
			if err != nil {
				helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindVoucher")
				return nil, nil, err
			}
			if voucher == nil {
				return nil, nil, models.ErrVoucherNotFound
			}
			// the items whose products the voucher excludes count toward neither its minimum purchase nor its
			// discount
			productIDs := make([]uuid.UUID, len(request.Items))
			for i, item := range request.Items {
				productIDs[i] = item.ProductID
			}
			mapExcludedProductIDs, err := q.voucherExcludedProductRepository.FindExcludedProductIDs(
				ctx,
				[]uuid.UUID{voucher.ID},
				productIDs...,
			)
			if err != nil {
				helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindExcludedProductIDs")
				return nil, nil, err
			}
			excludedProductIDs := make(map[uuid.UUID]struct{}, len(mapExcludedProductIDs[voucher.ID]))
			for _, productID := range mapExcludedProductIDs[voucher.ID] {
				excludedProductIDs[productID] = struct{}{}
			}
			for _, item := range request.Items {
				_, item.ExcludedFromVoucher = excludedProductIDs[item.ProductID]
			}
			// the eligible items' subtotal, without the unique code added to ShoppingCost
			eligibleShoppingCost := request.VoucherEligibleShoppingCost(false)
			if eligibleShoppingCost == 0 {
				return nil, nil, models.ErrVoucherNoEligibleProducts
			}
			if eligibleShoppingCost < voucher.MinimumPurchase {
				return nil, nil, errors.New("voucher_id: minimum purchase not reached")
			}
			if voucher.QuotaPerBuyer > 0 {
				mapVouchersUsages, err := q.transactionRepository.FindVouchersUsages(
					ctx,
					buyer.ID,
					voucher.ID,
				)
				if err != nil {
					helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindVouchersUsages")
					return nil, nil, err
				}
				if mapVouchersUsages[voucher.ID] >= voucher.QuotaPerBuyer {
					return nil, nil, errors.New("voucher_id: quota exceeded")
				}
			}
			request.VoucherID = &voucher.ID
			request.VoucherDiscount = voucher.Discount
			request.VoucherType = &voucher.VoucherType
		} else {
			request.VoucherID = nil
			request.VoucherDiscount = 0
			request.VoucherType = nil
		}
	}
	tx, err := repositories.BeginTx(ctx)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrBeginTx")
		return nil, nil, err
	}
	defer func(ctx context.Context) {
		if err = tx.Rollback(ctx); errors.Is(err, pgx.ErrTxClosed) {
			err = nil
		}
		if err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrRollback")
		}
	}(ctx)
	// the buyer's balances, read from the database and locked until this transaction ends, so two orders can't
	// spend them twice; the request's wallet_amount is ignored
	balances, err := q.userRepository.AddUserBalances(ctx, tx, buyer.ID, 0, 0, now)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrAddUserBalances")
		return nil, nil, err
	}
	request.WalletAmount = 0
	if balances.Wallet != nil {
		request.WalletAmount = max(0, *balances.Wallet)
	}
	if request.PointsDiscounted {
		var points int64
		if balances.Points != nil {
			points = max(0, *balances.Points)
		}
		request.PointsDiscount = min(request.PointsDiscount, points)
	}
	request.CalculateDiscount()
	var paymentChannel *models.PaymentChannel
	if request.PaymentAmount > 0 {
		if request.PaymentChannelID == nil || request.PaymentChannelID.Compare(uuid.Nil()) == 0 {
			return nil, nil, errors.New("payment_channel_id: is required")
		}
		paymentChannel, err = q.paymentChannelRepository.FindPaymentChannel(
			ctx,
			models.NewPaymentChannelFilter().
				WithPaymentChannelIDs(*request.PaymentChannelID).
				WithPaymentGateways(q.paymentGateway).
				WithActiveOnly(),
		)
		if errors.Is(err, models.ErrPaymentChannelNotFound) {
			return nil, nil, errors.New("payment_channel_id: not found")
		}
		if err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindPaymentChannel")
			return nil, nil, err
		}
		// a maximum of 0 means no maximum
		if request.PaymentAmount < paymentChannel.MinimumAmount ||
			(paymentChannel.MaximumAmount > 0 && request.PaymentAmount > paymentChannel.MaximumAmount) {
			return nil, nil, errors.New("payment_channel_id: payment amount out of the channel's range")
		}
	}
	sb := pools.BuilderPool.Get()
	defer func() {
		sb.Reset()
		pools.BuilderPool.Put(sb)
	}()
	sb.Reset()
	_, _ = fmt.Fprintf(sb, "%s%03d", now.Format("06"), now.YearDay())
	counter, err := q.transactionCounterRepository.SaveTransactionCounter(
		ctx,
		&models.TransactionCounter{
			TransactionWindow: sb.String(),
			CreatedAt:         models.NanoTime{Time: now},
			UpdatedAt:         models.NanoTime{Time: now},
		},
	)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrSaveTransactionCounter")
		return nil, nil, err
	}
	sb.Reset()
	_, _ = fmt.Fprintf(
		sb,
		models.TransactionReferenceNumberFormat,
		counter.TransactionWindow,
		counter.Hits,
		strings.ToUpper(helper.RandomString(4)),
	)
	if request.PaymentAmount > 0 {
		request.Status = models.TransactionStatusPending
		request.SubStatus = models.TransactionStatusPending
	} else {
		request.Status = models.TransactionStatusPaid
		request.SubStatus = models.TransactionStatusPaid
		request.PaidAt = new(models.NanoTime{Time: now})
	}
	request.ReferenceNumber = sb.String()
	request.CreatedAt = models.NanoTime{Time: now}
	request.UpdatedAt = models.NanoTime{Time: now}
	response, err := q.transactionRepository.CreateTransaction(ctx, tx, request)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCreateTransaction")
		return nil, nil, err
	}
	if err = q.reservePromotionItems(ctx, tx, response, now); err != nil {
		return nil, nil, err
	}
	if request.PaymentAmount > 0 {
		gateway, ok := q.paymentGateways[q.paymentGateway]
		if !ok {
			return nil, nil, fmt.Errorf("payment gateway %s: not configured", q.paymentGateway)
		}
		payment, err := gateway.Create(ctx, externals.PaymentOrder{
			OrderID:         response.ID.String(),
			ReferenceNumber: response.ReferenceNumber,
			Amount:          request.PaymentAmount,
			ChannelCode:     paymentChannel.ChannelCode,
			Description:     helper.Sprintf("Pembayaran Transaksi %s", response.ReferenceNumber),
			ExpiresIn:       time.Duration(setting.PaymentTerms),
			CustomerName:    response.RecipientName,
			CustomerPhone:   response.RecipientMobilePhone,
			DeliveryDate:    response.DeliveryDatetime.Time,
		})
		if err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCreatePayment")
			return nil, nil, err
		}
		pending := models.PaymentStatusPending
		response.PaymentDueDate = new(models.NanoTime{Time: payment.ExpiresAt.In(time.Local)})
		response.PaymentChannelID = request.PaymentChannelID
		response.PaymentChannelName = &paymentChannel.Name
		response.PaymentGateway = &q.paymentGateway
		response.PaymentReference = &payment.Reference
		response.PaymentType = &payment.Type
		response.PaymentCode = payment.Code
		response.PaymentURL = payment.URL
		response.PaymentInstructions = payment.Instructions
		response.PaymentStatus = &pending
		response.PaymentDetails = payment.Details
		if response, err = q.transactionRepository.UpdateTransaction(ctx, tx, response); err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrUpdateTransaction")
			return nil, nil, err
		}
	}
	// the points and wallet this order uses, taken now and recorded in the buyer's histories (given back when it is
	// cancelled)
	if request.PointsDiscount > 0 || request.WalletDiscount > 0 {
		if _, err = q.userRepository.AddUserBalances(ctx, tx, buyer.ID, -request.PointsDiscount, -request.WalletDiscount, now); err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrAddUserBalances")
			return nil, nil, err
		}
	}
	if request.PointsDiscount > 0 {
		if _, err = q.pointRepository.CreatePoint(ctx, tx, &models.Point{
			RecordStatus:  models.RecordStatusActive,
			PointType:     models.PointTypeDiscount,
			UserID:        buyer.ID,
			Amount:        -request.PointsDiscount,
			TransactionID: &response.ID,
			Description:   helper.Sprintf("Potongan poin transaksi %s", response.ReferenceNumber),
			CreatedAt:     models.NanoTime{Time: now},
			UpdatedAt:     models.NanoTime{Time: now},
		}); err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCreatePoint")
			return nil, nil, err
		}
	}
	if request.WalletDiscount > 0 {
		if _, err = q.walletRepository.CreateWallet(ctx, tx, &models.Wallet{
			UserID:             buyer.ID,
			WalletTransferType: models.WalletTransferTypePayment,
			TransactionID:      &response.ID,
			Amount:             -request.WalletDiscount,
			Description:        helper.Sprintf("Potongan dompet transaksi %s", response.ReferenceNumber),
			CreatedAt:          models.NanoTime{Time: now},
		}); err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCreateWallet")
			return nil, nil, err
		}
	}
	// the items not ordered stay in the cart (the buyer checked out some of them); a cart with none left is closed
	mapOrderedCartItemIDs := map[uuid.UUID]struct{}{}
	for _, item := range request.Items {
		if item.CartItemID != nil {
			mapOrderedCartItemIDs[*item.CartItemID] = struct{}{}
		}
	}
	var remainingCartItems []*models.CartItem
	for _, cartItem := range cart.Items {
		if _, ok := mapOrderedCartItemIDs[cartItem.ID]; !ok {
			remainingCartItems = append(remainingCartItems, cartItem)
		}
	}
	cart.UpdatedAt = models.NanoTime{Time: now}
	if len(remainingCartItems) == 0 {
		cart.UserID = nil
		cart.DeletedUserID = &buyer.ID
		cart.Items = nil
	} else {
		cart.Items = remainingCartItems
		// the gift is checked again against the remaining items on the cart's next change
		cart.GiftID = nil
	}
	if _, err = q.cartRepository.SaveCart(ctx, tx, cart); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrSaveCart")
		return nil, nil, err
	}
	var notificationIDs []uuid.UUID
	if response.Status == models.TransactionStatusPaid {
		if notificationIDs, err = q.NotifyTransaction(ctx, tx, response, models.TransactionEventPaid, buyer.ID); err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrNotifyTransaction")
			return nil, nil, err
		}
	}
	if err = tx.Commit(ctx); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCommit")
		return nil, nil, err
	}
	return response, notificationIDs, nil
}

func (q *transactionService) UpdateTransaction(
	ctx context.Context,
	tx pgx.Tx,
	request *models.Transaction,
) (*models.Transaction, error) {
	ctxt := "TransactionService-UpdateTransaction"
	response, err := q.transactionRepository.UpdateTransaction(ctx, tx, request)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrUpdateTransaction")
		return nil, err
	}
	return response, nil
}

func (q *transactionService) AutoCancelOverdueTransactions(ctx context.Context) error {
	ctxt := "TransactionService-AutoCancelOverdueTransactions"
	now := time.Now().In(time.Local)
	// only unpaid orders: payment_due_date stays set after an order is paid, so without the status every paid,
	// processed, shipped and completed order would be cancelled and refunded once its due date passed
	transactions, _, _, err := q.transactionRepository.FindTransactions(
		ctx,
		models.NewTransactionFilter().
			WithTransactionStatuses(models.TransactionStatusPending).
			WithPaymentDueDate(now),
	)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindTransactions")
		return err
	}
	if len(transactions) == 0 {
		return nil
	}
	tx, err := repositories.BeginTx(ctx)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrBeginTx")
		return err
	}
	defer func(ctx context.Context) {
		if err = tx.Rollback(ctx); errors.Is(err, pgx.ErrTxClosed) {
			err = nil
		}
		if err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrRollback")
		}
	}(ctx)
	var notificationIDs []uuid.UUID
	for _, transaction := range transactions {
		ids, err := q.cancelUnpaid(ctx, tx, transaction, nil, now)
		if err != nil {
			return err
		}
		notificationIDs = append(notificationIDs, ids...)
	}
	if err = tx.Commit(ctx); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCommit")
		return err
	}
	q.PublishNotifications(ctx, notificationIDs...)
	return nil
}

func (q *transactionService) RequestCancellation(
	ctx context.Context,
	request *models.Transaction,
) (*models.Transaction, error) {
	ctxt := "TransactionService-RequestCancellation"
	setting, err := q.settingRepository.FindSetting(ctx)
	if errors.Is(err, models.ErrSettingNotFound) {
		return nil, err
	}
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindSetting")
		return nil, err
	}
	now := time.Now().In(time.Local)
	if setting.TransactionAutoCancellationEnabled &&
		setting.TransactionAutoCancellationWindowMin != nil &&
		setting.TransactionAutoCancellationWindowMax != nil &&
		!request.CreatedAt.Before(setting.TransactionAutoCancellationWindowMin.Time) &&
		!request.CreatedAt.After(setting.TransactionAutoCancellationWindowMax.Time) {
		request.Status = models.TransactionStatusCancelled
		request.SubStatus = models.TransactionStatusCancelled
		request.CancelledAt = new(models.NanoTime{Time: now})
	} else {
		request.SubStatus = models.TransactionSubStatusCancellationRequested
		request.CancellationRequestedAt = new(models.NanoTime{Time: now})
	}
	tx, err := repositories.BeginTx(ctx)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrBeginTx")
		return nil, err
	}
	defer func(ctx context.Context) {
		if err = tx.Rollback(ctx); errors.Is(err, pgx.ErrTxClosed) {
			err = nil
		}
		if err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrRollback")
		}
	}(ctx)
	response, err := q.transactionRepository.UpdateTransaction(ctx, tx, request)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrUpdateTransaction")
		return nil, err
	}
	event := models.TransactionEventCancellationRequested
	if response.Status == models.TransactionStatusCancelled {
		event = models.TransactionEventCancelled
		if err = q.refundBalances(ctx, tx, response, time.Now()); err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrRefundBalances")
			return nil, err
		}
	}
	notificationIDs, err := q.NotifyTransaction(ctx, tx, response, event, response.UserID)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrNotifyTransaction")
		return nil, err
	}
	if err = tx.Commit(ctx); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCommit")
		return nil, err
	}
	q.PublishNotifications(ctx, notificationIDs...)
	return response, nil
}

// cancelUnpaid cancels an unpaid order in tx: the wallet and points it took go back, the buyer is notified, and its
// payment is voided at the gateway while it can still be paid (Xendit's request cancelled, DOKU's virtual account
// deleted; Kasera has no way, so a late payment is given back by receiveLatePayment).
func (q *transactionService) cancelUnpaid(
	ctx context.Context,
	tx pgx.Tx,
	transaction *models.Transaction,
	cancelledBy *uuid.UUID,
	now time.Time,
) ([]uuid.UUID, error) {
	ctxt := "TransactionService-cancelUnpaid"
	transaction.Status = models.TransactionStatusCancelled
	transaction.SubStatus = models.TransactionStatusCancelled
	transaction.CancelledAt = new(models.NanoTime{Time: now})
	transaction.CancelledBy = cancelledBy
	if transaction.PaymentStatus != nil && *transaction.PaymentStatus == models.PaymentStatusPending {
		transaction.PaymentStatus = new(models.PaymentStatusCancelled)
		if cancelledBy == nil {
			transaction.PaymentStatus = new(models.PaymentStatusExpired)
		}
	}
	if _, err := q.transactionRepository.UpdateTransaction(ctx, tx, transaction); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrUpdateTransaction")
		return nil, err
	}
	if err := q.refundBalances(ctx, tx, transaction, now); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrRefundBalances")
		return nil, err
	}
	createdBy := transaction.UserID
	if cancelledBy != nil {
		createdBy = *cancelledBy
	}
	notificationIDs, err := q.NotifyTransaction(ctx, tx, transaction, models.TransactionEventCancelled, createdBy)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrNotifyTransaction")
		return nil, err
	}
	if transaction.PaymentGateway != nil && transaction.PaymentReference != nil &&
		transaction.PaymentDueDate != nil &&
		transaction.PaymentDueDate.After(now) {
		if gateway, ok := q.paymentGateways[*transaction.PaymentGateway]; ok {
			if err = gateway.Void(ctx, *transaction.PaymentReference, transaction.ID.String()); err != nil {
				helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrVoid")
				return nil, err
			}
		}
	}
	return notificationIDs, nil
}

func (q *transactionService) FindUnshippedPaidTransactions(ctx context.Context, userID uuid.UUID) ([]*models.Transaction, error) {
	ctxt := "TransactionService-FindUnshippedPaidTransactions"
	transactions, _, _, err := q.transactionRepository.FindTransactions(
		ctx,
		models.NewTransactionFilter().
			WithUserIDs(userID).
			WithTransactionStatuses(models.TransactionStatusPaid, models.TransactionStatusProcessed),
	)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindTransactions")
	}
	return transactions, err
}

func (q *transactionService) CancelUnpaidTransactions(ctx context.Context, tx pgx.Tx, userID, cancelledBy uuid.UUID) ([]uuid.UUID, error) {
	ctxt := "TransactionService-CancelUnpaidTransactions"
	transactions, _, _, err := q.transactionRepository.FindTransactions(
		ctx,
		models.NewTransactionFilter().
			WithUserIDs(userID).
			WithTransactionStatuses(models.TransactionStatusPending),
	)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindTransactions")
		return nil, err
	}
	now := time.Now().In(time.Local)
	var notificationIDs []uuid.UUID
	for _, transaction := range transactions {
		// locked, so a payment arriving meanwhile waits and finds it cancelled (a late payment)
		locked, err := q.transactionRepository.LockTransaction(ctx, tx, models.NewTransactionFilter().WithTransactionIDs(transaction.ID))
		if err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrLockTransaction")
			return nil, err
		}
		if locked.Status != models.TransactionStatusPending {
			continue
		}
		ids, err := q.cancelUnpaid(ctx, tx, locked, &cancelledBy, now)
		if err != nil {
			return nil, err
		}
		notificationIDs = append(notificationIDs, ids...)
	}
	return notificationIDs, nil
}

// receiveLatePayment keeps a payment that came for a cancelled, unpaid order on it (paid_at after cancelled_at marks
// it), and gives it back: to an active buyer's wallet (a cancellation refund, the buyer notified); for a buyer no
// longer active (deactivated or deleted), whose wallet can't be paid out, the sellers are notified to refund it
// outside the app.
func (q *transactionService) receiveLatePayment(
	ctx context.Context,
	tx pgx.Tx,
	transaction *models.Transaction,
	notification *externals.PaymentNotification,
) error {
	ctxt := "TransactionService-receiveLatePayment"
	if notification.Amount != transaction.PaymentAmount {
		helper.Log(ctx, slog.LevelWarn, ErrPaymentMismatch.Error(), ctxt, "ErrPaymentAmount")
		return ErrPaymentMismatch
	}
	buyer, err := q.userRepository.LockUser(ctx, tx, transaction.UserID)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrLockUser")
		return err
	}
	now := time.Now()
	transaction.PaidAt = new(models.NanoTime{Time: notification.PaidAt.In(time.Local)})
	transaction.PaymentNotificationID = &notification.ID
	transaction.PaymentFee = notification.Fee
	transaction.PaymentStatus = new(models.PaymentStatusPaid)
	transaction.UpdatedAt = models.NanoTime{Time: now}
	event := models.TransactionEventLatePaymentReceived
	if buyer.Status == models.UserStatusActive {
		event = models.TransactionEventLatePaymentRefunded
		if _, err = q.userRepository.AddUserBalances(ctx, tx, buyer.ID, 0, transaction.PaymentAmount, now); err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrAddUserBalances")
			return err
		}
		if _, err = q.walletRepository.CreateWallet(ctx, tx, &models.Wallet{
			UserID:             buyer.ID,
			WalletTransferType: models.WalletTransferTypeCancellationRefund,
			TransactionID:      &transaction.ID,
			Amount:             transaction.PaymentAmount,
			Description:        helper.Sprintf("Pengembalian pembayaran transaksi %s yang masuk setelah dibatalkan", transaction.ReferenceNumber),
			CreatedAt:          models.NanoTime{Time: now},
		}); err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCreateWallet")
			return err
		}
		// the transaction keeps what its cancellation gave back, as its ledger rows add up to
		transaction.CancellationRefund += transaction.PaymentAmount
	}
	update := *transaction
	update.Items = nil // its items are unchanged
	response, err := q.transactionRepository.UpdateTransaction(ctx, tx, &update)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrUpdateTransaction")
		return err
	}
	notificationIDs, err := q.NotifyTransaction(ctx, tx, response, event, response.UserID)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrNotifyTransaction")
		return err
	}
	if err = tx.Commit(ctx); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCommit")
		return err
	}
	q.PublishNotifications(ctx, notificationIDs...)
	return nil
}

func (q *transactionService) CancelTransaction(
	ctx context.Context,
	request *models.Transaction,
) (*models.Transaction, error) {
	ctxt := "TransactionService-CancelTransaction"
	// the payment isn't cancelled at the gateway: it was captured, and refundBalances gives it back to the wallet
	tx, err := repositories.BeginTx(ctx)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrBeginTx")
		return nil, err
	}
	defer func(ctx context.Context) {
		if err = tx.Rollback(ctx); errors.Is(err, pgx.ErrTxClosed) {
			err = nil
		}
		if err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrRollback")
		}
	}(ctx)
	response, err := q.transactionRepository.UpdateTransaction(ctx, tx, request)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrUpdateTransaction")
		return nil, err
	}
	var notificationIDs []uuid.UUID
	if response.Status == models.TransactionStatusCancelled {
		if err = q.refundBalances(ctx, tx, response, time.Now()); err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrRefundBalances")
			return nil, err
		}
		createdBy := response.UserID
		if response.CancelledBy != nil {
			createdBy = *response.CancelledBy
		}
		if notificationIDs, err = q.NotifyTransaction(ctx, tx, response, models.TransactionEventCancelled, createdBy); err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrNotifyTransaction")
			return nil, err
		}
	}
	if err = tx.Commit(ctx); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCommit")
		return nil, err
	}
	q.PublishNotifications(ctx, notificationIDs...)
	return response, nil
}

// refundBalances gives the buyer back what a cancelled transaction took: its payment_amount when it was paid, and the
// wallet and points its own rows took (CreateTransaction recorded them), so a seller's revision changing
// wallet_discount afterwards doesn't matter. The refund is recorded in the buyer's histories, and given only once.
func (q *transactionService) refundBalances(ctx context.Context, tx pgx.Tx, transaction *models.Transaction, now time.Time) error {
	ctxt := "TransactionService-refundBalances"
	// its promo units go back to their items (once: the purchase rows are deleted)
	if err := q.releasePromotionItems(ctx, tx, transaction.ID); err != nil {
		return err
	}
	_, walletRefunds, err := q.walletRepository.SumWalletAmounts(
		ctx,
		tx,
		models.NewWalletFilter().
			WithTransactionIDs(transaction.ID).
			WithWalletTransferTypes(models.WalletTransferTypeCancellationRefund),
	)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrSumWalletAmounts")
		return err
	}
	_, pointRefunds, err := q.pointRepository.SumPointAmounts(
		ctx,
		tx,
		models.NewPointFilter().
			WithTransactionIDs(transaction.ID).
			WithPointTypes(models.PointTypeRefund),
	)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrSumPointAmounts")
		return err
	}
	if walletRefunds > 0 || pointRefunds > 0 {
		return nil
	}
	walletSpent, _, err := q.walletRepository.SumWalletAmounts(
		ctx,
		tx,
		models.NewWalletFilter().
			WithTransactionIDs(transaction.ID).
			WithWalletTransferTypes(models.WalletTransferTypePayment),
	)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrSumWalletAmounts")
		return err
	}
	pointsSpent, _, err := q.pointRepository.SumPointAmounts(
		ctx,
		tx,
		models.NewPointFilter().
			WithTransactionIDs(transaction.ID).
			WithPointTypes(models.PointTypeDiscount),
	)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrSumPointAmounts")
		return err
	}
	wallet, points := -walletSpent, -pointsSpent
	if transaction.PaidAt != nil {
		wallet += transaction.PaymentAmount
	}
	if wallet <= 0 && points <= 0 {
		return nil
	}
	if _, err = q.userRepository.AddUserBalances(ctx, tx, transaction.UserID, max(0, points), max(0, wallet), now); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrAddUserBalances")
		return err
	}
	if wallet > 0 {
		if _, err = q.walletRepository.CreateWallet(ctx, tx, &models.Wallet{
			UserID:             transaction.UserID,
			WalletTransferType: models.WalletTransferTypeCancellationRefund,
			TransactionID:      &transaction.ID,
			Amount:             wallet,
			Description:        helper.Sprintf("Pengembalian dana transaksi %s yang dibatalkan", transaction.ReferenceNumber),
			CreatedAt:          models.NanoTime{Time: now},
		}); err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCreateWallet")
			return err
		}
	}
	if points > 0 {
		if _, err = q.pointRepository.CreatePoint(ctx, tx, &models.Point{
			RecordStatus:  models.RecordStatusActive,
			PointType:     models.PointTypeRefund,
			UserID:        transaction.UserID,
			Amount:        points,
			TransactionID: &transaction.ID,
			Description:   helper.Sprintf("Pengembalian poin transaksi %s yang dibatalkan", transaction.ReferenceNumber),
			CreatedAt:     models.NanoTime{Time: now},
			UpdatedAt:     models.NanoTime{Time: now},
		}); err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCreatePoint")
			return err
		}
	}
	// the transaction keeps what its cancellation gave back, as its ledger rows above add up to
	transaction.CancellationRefund, transaction.PointsRefund = max(0, wallet), max(0, points)
	update := *transaction
	update.Items = nil // its items are unchanged
	if _, err = q.transactionRepository.UpdateTransaction(ctx, tx, &update); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrUpdateTransaction")
		return err
	}
	return nil
}

// recordPurchases counts the products of a completed transaction in the buyer's purchases ("Beli lagi"): its items
// but those out of stock or revised to nothing
func (q *transactionService) recordPurchases(
	ctx context.Context,
	tx pgx.Tx,
	transaction *models.Transaction,
	completedAt time.Time,
) error {
	ctxt := "TransactionService-recordPurchases"
	productIDs := make([]uuid.UUID, 0, len(transaction.Items))
	for _, item := range transaction.Items {
		if item.OutOfStock || item.RevisedQuantity <= 0 {
			continue
		}
		productIDs = append(productIDs, item.ProductID)
	}
	err := q.productHistoryRepository.RecordProductPurchases(ctx, tx, transaction.UserID, productIDs, models.NanoTime{Time: completedAt})
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrRecordProductPurchases")
	}
	return err
}

func (q *transactionService) CompleteTransaction(
	ctx context.Context,
	request *models.Transaction,
) (*models.Transaction, error) {
	ctxt := "TransactionService-CompleteTransaction"
	userIDs := []uuid.UUID{request.UserID}
	if request.ReferrerID != nil {
		userIDs = append(userIDs, *request.ReferrerID)
	}
	buyers, _, _, err := q.userRepository.FindUsers(
		ctx,
		models.NewUserFilter().
			WithUserIDs(userIDs...),
	)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindUsers")
		return nil, err
	}
	mapBuyers := make(map[uuid.UUID]*models.User, len(buyers))
	for _, buyer := range buyers {
		mapBuyers[buyer.ID] = buyer
	}
	tx, err := repositories.BeginTx(ctx)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrBeginTx")
		return nil, err
	}
	defer func(ctx context.Context) {
		if err = tx.Rollback(ctx); errors.Is(err, pgx.ErrTxClosed) {
			err = nil
		}
		if err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrRollback")
		}
	}(ctx)
	now := time.Now()
	request.Status = models.TransactionStatusCompleted
	request.SubStatus = models.TransactionStatusCompleted
	request.CompletedAt = new(models.NanoTime{Time: now})
	response, err := q.transactionRepository.UpdateTransaction(ctx, tx, request)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrUpdateTransaction")
		return nil, err
	}
	if err = q.recordPurchases(ctx, tx, request, now); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrRecordPurchases")
		return nil, err
	}
	if buyer, ok := mapBuyers[response.UserID]; ok && buyer.ReferrerID == nil && response.ReferrerID != nil {
		buyer.ReferrerID = response.ReferrerID
		if _, err = q.userRepository.UpdateUser(ctx, tx, buyer); err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrUpdateUser")
			return nil, err
		}
	}
	// what the seller's revisions took off goes to the buyer's wallet, whoever completes the transaction
	if response.RevisionRefund > 0 {
		if _, err = q.userRepository.AddUserBalances(ctx, tx, response.UserID, 0, response.RevisionRefund, now); err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrAddUserBalances")
			return nil, err
		}
		if _, err = q.walletRepository.CreateWallet(ctx, tx, &models.Wallet{
			UserID:             response.UserID,
			WalletTransferType: models.WalletTransferTypeRevisionRefund,
			TransactionID:      &response.ID,
			Amount:             response.RevisionRefund,
			Description:        helper.Sprintf("Pengembalian revisi transaksi %s", response.ReferenceNumber),
			CreatedAt:          models.NanoTime{Time: now},
		}); err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCreateWallet")
			return nil, err
		}
	}
	if response.ReferrerID != nil {
		if buyer, ok := mapBuyers[*response.ReferrerID]; ok {
			if _, err = q.userRepository.AddUserBalances(ctx, tx, buyer.ID, response.ReferrerPoints, 0, now); err != nil {
				helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrAddUserBalances")
				return nil, err
			}
		}
	}
	// the referee's points, set when the transaction was created, go to their points once it completes
	if response.RefereePoints > 0 {
		if _, err = q.userRepository.AddUserBalances(ctx, tx, response.UserID, response.RefereePoints, 0, now); err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrAddUserBalances")
			return nil, err
		}
	}
	// the referral points the transaction gave go to the points history (the points it spent were recorded when it
	// was created)
	var points []*models.Point
	if response.ReferrerID != nil && response.ReferrerPoints > 0 {
		points = append(points, &models.Point{
			PointType:   models.PointTypeReferral,
			UserID:      *response.ReferrerID,
			Amount:      response.ReferrerPoints,
			Description: helper.Sprintf("Poin referal dari transaksi %s", response.ReferenceNumber),
		})
	}
	if response.RefereePoints > 0 {
		points = append(points, &models.Point{
			PointType:   models.PointTypeReferral,
			UserID:      response.UserID,
			Amount:      response.RefereePoints,
			Description: helper.Sprintf("Poin referal transaksi %s", response.ReferenceNumber),
		})
	}
	for _, point := range points {
		point.RecordStatus = models.RecordStatusActive
		point.TransactionID = &response.ID
		point.CreatedAt = models.NanoTime{Time: now}
		point.UpdatedAt = point.CreatedAt
		if _, err = q.pointRepository.CreatePoint(ctx, tx, point); err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCreatePoint")
			return nil, err
		}
	}
	createdBy := response.UserID
	if response.CompletedBy != nil {
		createdBy = *response.CompletedBy
	}
	notificationIDs, err := q.NotifyTransaction(ctx, tx, response, models.TransactionEventCompleted, createdBy)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrNotifyTransaction")
		return nil, err
	}
	if err = tx.Commit(ctx); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCommit")
		return nil, err
	}
	q.PublishNotifications(ctx, notificationIDs...)
	return response, nil
}

func (q *transactionService) AutoCompleteTransactions(ctx context.Context) error {
	ctxt := "TransactionService-AutoCompleteTransactions"
	transactions, _, _, err := q.transactionRepository.FindTransactions(
		ctx,
		models.NewTransactionFilter().
			WithTransactionStatuses(models.TransactionStatusShipped),
	)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindTransactions")
		return err
	}
	if len(transactions) == 0 {
		return nil
	}
	now := time.Now().In(time.Local)
	var userIDs []uuid.UUID
	mapBuyerIDs := map[uuid.UUID]struct{}{}
	for _, transaction := range transactions {
		if _, ok := mapBuyerIDs[transaction.UserID]; !ok {
			userIDs = append(userIDs, transaction.UserID)
			mapBuyerIDs[transaction.UserID] = struct{}{}
		}
		if transaction.ReferrerID != nil {
			if _, ok := mapBuyerIDs[*transaction.ReferrerID]; !ok {
				userIDs = append(userIDs, *transaction.ReferrerID)
				mapBuyerIDs[*transaction.ReferrerID] = struct{}{}
			}
		}
	}
	setting, err := q.settingRepository.FindSetting(ctx)
	if errors.Is(err, models.ErrSettingNotFound) {
		return nil
	}
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindSetting")
		return err
	}
	buyers, _, _, err := q.userRepository.FindUsers(
		ctx,
		models.NewUserFilter().
			WithUserIDs(userIDs...),
	)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindUsers")
		return err
	}
	mapBuyers := make(map[uuid.UUID]*models.User, len(buyers))
	for _, buyer := range buyers {
		mapBuyers[buyer.ID] = buyer
	}
	tx, err := repositories.BeginTx(ctx)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrBeginTx")
		return err
	}
	defer func(ctx context.Context) {
		if err = tx.Rollback(ctx); errors.Is(err, pgx.ErrTxClosed) {
			err = nil
		}
		if err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrRollback")
		}
	}(ctx)
	var notificationIDs []uuid.UUID
	for _, transaction := range transactions {
		// a complained transaction waits for the seller, who completes or cancels it after talking to the buyer
		if transaction.SubStatus == models.TransactionSubStatusComplained ||
			!transaction.ShippedAt.Before(now.Add(time.Duration(-setting.MaximumDeliveryTime))) {
			continue
		}
		transaction.Status = models.TransactionStatusCompleted
		transaction.SubStatus = models.TransactionStatusCompleted
		transaction.CompletedAt = new(models.NanoTime{Time: now})
		response, err := q.transactionRepository.UpdateTransaction(ctx, tx, transaction)
		if err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrUpdateTransaction")
			return err
		}
		if err = q.recordPurchases(ctx, tx, transaction, now); err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrRecordPurchases")
			return err
		}
		for _, event := range []models.TransactionEvent{models.TransactionEventCompleted, models.TransactionEventAutoCompleted} {
			ids, err := q.NotifyTransaction(ctx, tx, response, event, response.UserID)
			if err != nil {
				helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrNotifyTransaction")
				return err
			}
			notificationIDs = append(notificationIDs, ids...)
		}
		if buyer, ok := mapBuyers[response.UserID]; ok && buyer.ReferrerID == nil && response.ReferrerID != nil {
			buyer.ReferrerID = response.ReferrerID
			if _, err = q.userRepository.UpdateUser(ctx, tx, buyer); err != nil {
				helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrUpdateUser")
				return err
			}
		}
		// what the seller's revisions took off goes to the buyer's wallet, whoever completes the transaction
		if response.RevisionRefund > 0 {
			if _, err = q.userRepository.AddUserBalances(ctx, tx, response.UserID, 0, response.RevisionRefund, now); err != nil {
				helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrAddUserBalances")
				return err
			}
			if _, err = q.walletRepository.CreateWallet(ctx, tx, &models.Wallet{
				UserID:             response.UserID,
				WalletTransferType: models.WalletTransferTypeRevisionRefund,
				TransactionID:      &response.ID,
				Amount:             response.RevisionRefund,
				Description:        helper.Sprintf("Pengembalian revisi transaksi %s", response.ReferenceNumber),
				CreatedAt:          models.NanoTime{Time: now},
			}); err != nil {
				helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCreateWallet")
				return err
			}
		}
		if response.ReferrerID != nil {
			if buyer, ok := mapBuyers[*response.ReferrerID]; ok {
				if _, err = q.userRepository.AddUserBalances(ctx, tx, buyer.ID, response.ReferrerPoints, 0, now); err != nil {
					helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrAddUserBalances")
					return err
				}
			}
		}
		// the referee's points, set when the transaction was created, go to their points once it completes
		if response.RefereePoints > 0 {
			if _, err = q.userRepository.AddUserBalances(ctx, tx, response.UserID, response.RefereePoints, 0, now); err != nil {
				helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrAddUserBalances")
				return err
			}
		}
		// the referral points the transaction gave go to the points history (the points it spent were recorded when it
		// was created)
		var points []*models.Point
		if response.ReferrerID != nil && response.ReferrerPoints > 0 {
			points = append(points, &models.Point{
				PointType:   models.PointTypeReferral,
				UserID:      *response.ReferrerID,
				Amount:      response.ReferrerPoints,
				Description: helper.Sprintf("Poin referal dari transaksi %s", response.ReferenceNumber),
			})
		}
		if response.RefereePoints > 0 {
			points = append(points, &models.Point{
				PointType:   models.PointTypeReferral,
				UserID:      response.UserID,
				Amount:      response.RefereePoints,
				Description: helper.Sprintf("Poin referal transaksi %s", response.ReferenceNumber),
			})
		}
		for _, point := range points {
			point.RecordStatus = models.RecordStatusActive
			point.TransactionID = &response.ID
			point.CreatedAt = models.NanoTime{Time: now}
			point.UpdatedAt = point.CreatedAt
			if _, err = q.pointRepository.CreatePoint(ctx, tx, point); err != nil {
				helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCreatePoint")
				return err
			}
		}
	}
	if err = tx.Commit(ctx); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCommit")
		return err
	}
	q.PublishNotifications(ctx, notificationIDs...)
	return nil
}

// AccumulatePointEarnings gives buyers their shopping points. A buyer's first period starts on the day of their
// first completed transaction and lasts points_accumulation_window_in_days days, each next period the same number
// of days after it. Once a period's last day is over, the shopping cost of the transactions completed in it is
// matched against point_earning_caps: the earned points are recorded in point_earnings (0 too, so the period isn't
// counted again), added to the buyer's points and listed in the points history.
func (q *transactionService) AccumulatePointEarnings(ctx context.Context) error {
	ctxt := "TransactionService-AccumulatePointEarnings"
	setting, err := q.settingRepository.FindSetting(ctx)
	if errors.Is(err, models.ErrSettingNotFound) {
		return nil
	}
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindSetting")
		return err
	}
	days := int(setting.PointsAccumulationWindowInDays)
	if days < 1 {
		return nil
	}
	transactions, _, _, err := q.transactionRepository.FindTransactions(
		ctx,
		models.NewTransactionFilter().
			WithTransactionStatuses(models.TransactionStatusCompleted),
	)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindTransactions")
		return err
	}
	mapTransactions := map[uuid.UUID][]*models.Transaction{}
	for _, transaction := range transactions {
		if transaction.CompletedAt != nil {
			mapTransactions[transaction.UserID] = append(mapTransactions[transaction.UserID], transaction)
		}
	}
	if len(mapTransactions) == 0 {
		return nil
	}
	now := time.Now().In(time.Local)
	tx, err := repositories.BeginTx(ctx)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrBeginTx")
		return err
	}
	defer func(ctx context.Context) {
		if err = tx.Rollback(ctx); errors.Is(err, pgx.ErrTxClosed) {
			err = nil
		}
		if err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrRollback")
		}
	}(ctx)
	for userID, userTransactions := range mapTransactions {
		first := userTransactions[0].CompletedAt.In(time.Local)
		for _, transaction := range userTransactions {
			if completedAt := transaction.CompletedAt.In(time.Local); completedAt.Before(first) {
				first = completedAt
			}
		}
		pointEarnings, _, _, err := q.pointEarningRepository.FindPointEarnings(
			ctx,
			models.NewPointEarningFilter().
				WithUserIDs(userID),
		)
		if err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindPointEarnings")
			return err
		}
		mapPeriods := make(map[int64]struct{}, len(pointEarnings))
		for _, pointEarning := range pointEarnings {
			mapPeriods[pointEarning.StartDate.UnixNano()] = struct{}{}
		}
		for start := time.Date(first.Year(), first.Month(), first.Day(), 0, 0, 0, 0, time.Local); ; start = start.AddDate(0, 0, days) {
			end := start.AddDate(0, 0, days)
			if end.After(now) {
				break
			}
			if _, ok := mapPeriods[start.UnixNano()]; ok {
				continue
			}
			var shoppingCost int64
			for _, transaction := range userTransactions {
				if !transaction.CompletedAt.Before(start) && transaction.CompletedAt.Before(end) {
					shoppingCost += transaction.RevisedShoppingCost
				}
			}
			var earnedPoints int64
			if shoppingCost > 0 {
				pointEarningCap, err := q.pointEarningCapRepository.FindPointEarningCap(
					ctx,
					models.NewPointEarningCapFilter().
						WithRecordStatuses(models.RecordStatusActive).
						WithShoppingCost(shoppingCost, shoppingCost),
				)
				if err != nil && !errors.Is(err, models.ErrPointEarningCapNotFound) {
					helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindPointEarningCap")
					return err
				}
				if err == nil {
					earnedPoints = pointEarningCap.EarnedPoints
				}
			}
			if _, err = q.pointEarningRepository.CreatePointEarning(ctx, tx, &models.PointEarning{
				UserID:    userID,
				StartDate: models.NanoTime{Time: start},
				EndDate:   models.NanoTime{Time: end},
				Amount:    int(earnedPoints),
				CreatedAt: models.NanoTime{Time: now},
				UpdatedAt: models.NanoTime{Time: now},
			}); err != nil {
				helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCreatePointEarning")
				return err
			}
			if earnedPoints < 1 {
				continue
			}
			if _, err = q.userRepository.AddUserBalances(ctx, tx, userID, earnedPoints, 0, now); err != nil {
				helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrAddUserBalances")
				return err
			}
			if _, err = q.pointRepository.CreatePoint(ctx, tx, &models.Point{
				RecordStatus: models.RecordStatusActive,
				PointType:    models.PointTypeReward,
				UserID:       userID,
				Amount:       earnedPoints,
				Description: helper.Sprintf(
					"Poin belanja %s - %s",
					start.Format("2 Jan 2006"),
					end.AddDate(0, 0, -1).Format("2 Jan 2006"),
				),
				CreatedAt: models.NanoTime{Time: now},
				UpdatedAt: models.NanoTime{Time: now},
			}); err != nil {
				helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCreatePoint")
				return err
			}
		}
	}
	if err = tx.Commit(ctx); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCommit")
		return err
	}
	return nil
}

func (q *transactionService) FindVouchersUsages(
	ctx context.Context,
	userID uuid.UUID,
	voucherIDs ...uuid.UUID,
) (map[uuid.UUID]int64, error) {
	ctxt := "TransactionService-FindVouchersUsages"
	response, err := q.transactionRepository.FindVouchersUsages(
		ctx,
		userID,
		voucherIDs...,
	)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindVouchersUsages")
	}
	return response, err
}

func (q *transactionService) FindPromotionsUsages(
	ctx context.Context,
	userID uuid.UUID,
	promotionIDs ...uuid.UUID,
) (map[uuid.UUID]int64, error) {
	ctxt := "TransactionService-FindPromotionsUsages"
	response, err := q.transactionRepository.FindPromotionsUsages(
		ctx,
		userID,
		promotionIDs...,
	)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindPromotionsUsages")
	}
	return response, err
}
