package services

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/roysitumorang/laukpauk/externals"
	"github.com/roysitumorang/laukpauk/helper"
	"github.com/roysitumorang/laukpauk/models"
	"github.com/roysitumorang/laukpauk/repositories"
)

type (
	PaymentChannelService interface {
		FindPaymentChannels(
			ctx context.Context,
			request *models.PaymentChannelFilter,
		) ([]*models.PaymentChannel, *models.Pagination, error)
		FindPaymentChannel(
			ctx context.Context,
			request *models.PaymentChannelFilter,
		) (*models.PaymentChannel, error)
		// SyncPaymentChannels keeps the active gateway's payment_channels in step with the methods it lists.
		SyncPaymentChannels(ctx context.Context) (int, error)
	}

	paymentChannelService struct {
		paymentChannelRepository repositories.PaymentChannelRepository
		// the gateway new orders are paid through: only its active channels are offered
		paymentGateway  models.PaymentGateway
		paymentGateways map[models.PaymentGateway]externals.PaymentGateway
	}
)

func NewPaymentChannelService(
	paymentChannelRepository repositories.PaymentChannelRepository,
	paymentGateway models.PaymentGateway,
	paymentGateways map[models.PaymentGateway]externals.PaymentGateway,
) PaymentChannelService {
	return &paymentChannelService{
		paymentChannelRepository: paymentChannelRepository,
		paymentGateway:           paymentGateway,
		paymentGateways:          paymentGateways,
	}
}

// SyncPaymentChannels reads the active gateway's payment methods and saves them as its channels (the ones it no
// longer lists are turned off); it answers how many it listed. Only gateways that list their methods can.
func (q *paymentChannelService) SyncPaymentChannels(ctx context.Context) (int, error) {
	ctxt := "PaymentChannelService-SyncPaymentChannels"
	lister, ok := q.paymentGateways[q.paymentGateway].(externals.PaymentMethodLister)
	if !ok {
		return 0, fmt.Errorf("payment gateway %s: does not list its payment methods", q.paymentGateway)
	}
	channels, err := lister.PaymentMethods(ctx)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrPaymentMethods")
		return 0, err
	}
	if len(channels) == 0 {
		// an empty answer is more likely a fault than a gateway without methods: change nothing
		return 0, errors.New("payment methods: none listed")
	}
	if err = q.paymentChannelRepository.SyncPaymentChannels(ctx, q.paymentGateway, channels); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrSyncPaymentChannels")
		return 0, err
	}
	return len(channels), nil
}

func (q *paymentChannelService) FindPaymentChannels(
	ctx context.Context,
	request *models.PaymentChannelFilter,
) ([]*models.PaymentChannel, *models.Pagination, error) {
	ctxt := "PaymentChannelService-FindPaymentChannels"
	if len(request.PaymentGateways) == 0 {
		request.WithPaymentGateways(q.paymentGateway).WithActiveOnly()
	}
	paymentChannels, total, pages, err := q.paymentChannelRepository.FindPaymentChannels(ctx, request)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindPaymentChannels")
		return nil, nil, err
	}
	n := len(paymentChannels)
	rows := make([]*models.PaymentChannel, n)
	if n > 0 {
		copy(rows, paymentChannels)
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

func (q *paymentChannelService) FindPaymentChannel(
	ctx context.Context,
	request *models.PaymentChannelFilter,
) (*models.PaymentChannel, error) {
	ctxt := "PaymentChannelService-FindPaymentChannel"
	response, err := q.paymentChannelRepository.FindPaymentChannel(ctx, request)
	if err != nil && !errors.Is(err, models.ErrPaymentChannelNotFound) {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindPaymentChannel")
	}
	return response, err
}
