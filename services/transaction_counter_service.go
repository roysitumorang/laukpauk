package services

import (
	"context"

	"github.com/roysitumorang/laukpauk/models"
	"github.com/roysitumorang/laukpauk/repositories"
)

type (
	TransactionCounterService interface {
		SaveTransactionCounter(
			ctx context.Context,
			request *models.TransactionCounter,
		) (*models.TransactionCounter, error)
	}

	transactionCounterService struct {
		transactionCounterRepository repositories.TransactionCounterRepository
	}
)

func NewTransactionCounterService(
	transactionCounterRepository repositories.TransactionCounterRepository,
) TransactionCounterService {
	return &transactionCounterService{
		transactionCounterRepository: transactionCounterRepository,
	}
}

func (q *transactionCounterService) SaveTransactionCounter(
	ctx context.Context,
	request *models.TransactionCounter,
) (*models.TransactionCounter, error) {
	return q.transactionCounterRepository.SaveTransactionCounter(ctx, request)
}
