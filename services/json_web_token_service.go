package services

import (
	"context"
	"errors"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/roysitumorang/laukpauk/helper"
	"github.com/roysitumorang/laukpauk/models"
	"github.com/roysitumorang/laukpauk/repositories"
)

type JsonWebTokenService interface {
	FindJsonWebTokens(
		ctx context.Context,
		request *models.JsonWebTokenFilter,
	) ([]*models.JsonWebToken, *models.Pagination, error)
	FindJsonWebToken(
		ctx context.Context,
		request *models.JsonWebTokenFilter,
	) (*models.JsonWebToken, error)
	CreateJsonWebToken(
		ctx context.Context,
		tx pgx.Tx,
		request *models.JsonWebToken,
	) (*models.JsonWebToken, error)
	DeleteJsonWebToken(
		ctx context.Context,
		tx pgx.Tx,
		request *models.JsonWebTokenFilter,
	) (int64, error)
	AutoDeleteExpiredJsonWebTokens(
		ctx context.Context,
	) (int64, error)
}

type jsonWebTokenService struct {
	jsonWebTokenRepository repositories.JsonWebTokenRepository
}

func NewJsonWebTokenService(
	jsonWebTokenRepository repositories.JsonWebTokenRepository,
) JsonWebTokenService {
	return &jsonWebTokenService{
		jsonWebTokenRepository: jsonWebTokenRepository,
	}
}

func (q *jsonWebTokenService) FindJsonWebTokens(
	ctx context.Context,
	request *models.JsonWebTokenFilter,
) ([]*models.JsonWebToken, *models.Pagination, error) {
	jsonWebTokens, total, pages, err := q.jsonWebTokenRepository.FindJsonWebTokens(ctx, request)
	if err != nil {
		return nil, nil, err
	}
	n := len(jsonWebTokens)
	rows := make([]*models.JsonWebToken, n)
	if n > 0 {
		copy(rows, jsonWebTokens)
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
		return nil, nil, err
	}
	return rows, pagination, nil
}

func (q *jsonWebTokenService) FindJsonWebToken(
	ctx context.Context,
	request *models.JsonWebTokenFilter,
) (*models.JsonWebToken, error) {
	return q.jsonWebTokenRepository.FindJsonWebToken(ctx, request)
}

func (q *jsonWebTokenService) CreateJsonWebToken(
	ctx context.Context,
	tx pgx.Tx,
	request *models.JsonWebToken,
) (*models.JsonWebToken, error) {
	return q.jsonWebTokenRepository.CreateJsonWebToken(ctx, tx, request)
}

func (q *jsonWebTokenService) DeleteJsonWebToken(
	ctx context.Context,
	tx pgx.Tx,
	request *models.JsonWebTokenFilter,
) (int64, error) {
	return q.jsonWebTokenRepository.DeleteJsonWebToken(ctx, tx, request)
}

func (q *jsonWebTokenService) AutoDeleteExpiredJsonWebTokens(
	ctx context.Context,
) (int64, error) {
	ctxt := "JsonWebTokenService-AutoDeleteExpiredJsonWebTokens"
	tx, err := repositories.BeginTx(ctx)
	if err != nil {
		return 0, err
	}
	defer func(ctx context.Context) {
		if err = tx.Rollback(ctx); errors.Is(err, pgx.ErrTxClosed) {
			err = nil
		}
		if err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrRollback")
		}
	}(ctx)
	response, err := q.jsonWebTokenRepository.DeleteJsonWebToken(
		ctx,
		tx,
		models.NewJsonWebTokenFilter().
			WithExpired(new(true)),
	)
	if err != nil {
		return 0, err
	}
	if err = tx.Commit(ctx); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCommit")
		return 0, helper.Unexpected(err)
	}
	return response, nil
}
