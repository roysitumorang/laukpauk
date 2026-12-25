package config

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/roysitumorang/laukpauk/externals"
	"github.com/roysitumorang/laukpauk/models"
)

// NewPaymentGateways: every payment gateway with credentials, and the one new orders are paid through
// (PAYMENT_GATEWAY)
func NewPaymentGateways(timeout time.Duration) (map[models.PaymentGateway]externals.PaymentGateway, models.PaymentGateway, error) {
	var none models.PaymentGateway
	paymentGateways := map[models.PaymentGateway]externals.PaymentGateway{}
	if os.Getenv("XENDIT_API_KEY") != "" {
		paymentGateways[models.PaymentGatewayXendit] = externals.NewXenditClient(
			os.Getenv("XENDIT_BASE_URL"),
			os.Getenv("XENDIT_API_KEY"),
			os.Getenv("XENDIT_WEBHOOK_TOKEN"),
			timeout,
		)
	}
	if os.Getenv("KASERA_PAY_KEY") != "" {
		paymentGateways[models.PaymentGatewayKasera] = externals.NewKaseraClient(
			os.Getenv("KASERA_PAY_BASE_URL"),
			os.Getenv("KASERA_PAY_KEY"),
			os.Getenv("KASERA_PAY_WEBHOOK_SECRET"),
			timeout,
		)
	}
	if os.Getenv("DOKU_CLIENT_ID") != "" {
		dokuClient, err := externals.NewDokuClient(
			os.Getenv("DOKU_BASE_URL"),
			os.Getenv("DOKU_CLIENT_ID"),
			os.Getenv("DOKU_SECRET_KEY"),
			os.Getenv("DOKU_PRIVATE_KEY"),
			os.Getenv("DOKU_PUBLIC_KEY"),
			timeout,
		)
		if err != nil {
			return nil, none, err
		}
		paymentGateways[models.PaymentGatewayDoku] = dokuClient
	}
	paymentGateway, ok := models.MapPaymentGateways[strings.ToLower(os.Getenv("PAYMENT_GATEWAY"))]
	if !ok {
		return nil, none, errors.New("env PAYMENT_GATEWAY: xendit, kasera or doku")
	}
	if _, ok = paymentGateways[paymentGateway]; !ok {
		return nil, none, fmt.Errorf("env PAYMENT_GATEWAY: %s has no credentials", paymentGateway)
	}
	return paymentGateways, paymentGateway, nil
}
