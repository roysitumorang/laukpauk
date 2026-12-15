package services

import (
	"context"
	"errors"
	"log/slog"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/roysitumorang/laukpauk/helper"
	"github.com/roysitumorang/laukpauk/models"
	"github.com/roysitumorang/laukpauk/repositories"
)

type PointService interface {
	FindPoints(
		ctx context.Context,
		request *models.PointFilter,
	) ([]*models.Point, *models.Pagination, error)
	FindPointsBeforeID(
		ctx context.Context,
		request *models.PointFilter,
	) (*models.CursorPage, error)
	FindPoint(
		ctx context.Context,
		request *models.PointFilter,
	) (*models.Point, error)
	CreatePoint(
		ctx context.Context,
		tx pgx.Tx,
		request *models.Point,
	) (*models.Point, error)
	UpdatePoint(
		ctx context.Context,
		tx pgx.Tx,
		request *models.Point,
	) (*models.Point, error)
}

type pointService struct {
	pointRepository       repositories.PointRepository
	userRepository        repositories.UserRepository
	transactionRepository repositories.TransactionRepository
}

func NewPointService(
	pointRepository repositories.PointRepository,
	userRepository repositories.UserRepository,
	transactionRepository repositories.TransactionRepository,
) PointService {
	return &pointService{
		pointRepository:       pointRepository,
		userRepository:        userRepository,
		transactionRepository: transactionRepository,
	}
}

func (q *pointService) FindPoints(
	ctx context.Context,
	request *models.PointFilter,
) ([]*models.Point, *models.Pagination, error) {
	ctxt := "PointService-FindPoints"
	points, total, pages, err := q.pointRepository.FindPoints(ctx, request)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindPoints")
		return nil, nil, err
	}
	rows, err := q.withBuyersAndReferenceNumbers(ctx, points)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrWithBuyersAndReferenceNumbers")
		return nil, nil, err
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

// FindPointsBeforeID returns a page of points, newest first, whose links.next continues after its last row (before_id).
func (q *pointService) FindPointsBeforeID(
	ctx context.Context,
	request *models.PointFilter,
) (*models.CursorPage, error) {
	ctxt := "PointService-FindPointsBeforeID"
	points, nextBeforeID, err := q.pointRepository.FindPointsBeforeID(ctx, request)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindPointsBeforeID")
		return nil, err
	}
	rows, err := q.withBuyersAndReferenceNumbers(ctx, points)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrWithBuyersAndReferenceNumbers")
		return nil, err
	}
	page, err := models.NewCursorPage(request.Limit, nextBeforeID, request.PaginationURL, request.UrlValues, len(rows))
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrNewCursorPage")
		return nil, err
	}
	for i := range rows {
		page.Rows[i] = rows[i]
	}
	return page, nil
}

// withBuyersAndReferenceNumbers adds each point row's buyer and transaction reference number.
func (q *pointService) withBuyersAndReferenceNumbers(ctx context.Context, points []*models.Point) ([]*models.Point, error) {
	ctxt := "PointService-withBuyersAndReferenceNumbers"
	n := len(points)
	rows := make([]*models.Point, n)
	if n > 0 {
		var userIDs []uuid.UUID
		mapBuyerIDs := map[uuid.UUID]struct{}{}
		var transactionIDs []uuid.UUID
		mapTransactionIDs := map[uuid.UUID]struct{}{}
		var ok bool
		for _, point := range points {
			if _, ok = mapBuyerIDs[point.UserID]; !ok {
				userIDs = append(userIDs, point.UserID)
				mapBuyerIDs[point.UserID] = struct{}{}
			}
			if point.TransactionID != nil {
				if _, ok = mapTransactionIDs[*point.TransactionID]; !ok {
					transactionIDs = append(transactionIDs, *point.TransactionID)
					mapTransactionIDs[*point.TransactionID] = struct{}{}
				}
			}
		}
		mapBuyers := map[uuid.UUID]*models.User{}
		if len(userIDs) > 0 {
			buyers, _, _, err := q.userRepository.FindUsers(
				ctx,
				models.NewUserFilter().
					WithUserIDs(userIDs...),
			)
			if err != nil {
				helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindUsers")
				return nil, err
			}
			for _, buyer := range buyers {
				mapBuyers[buyer.ID] = buyer
			}
		}
		mapTransactions := map[uuid.UUID]*models.Transaction{}
		if len(transactionIDs) > 0 {
			transactions, _, _, err := q.transactionRepository.FindTransactions(
				ctx,
				models.NewTransactionFilter().
					WithTransactionIDs(transactionIDs...),
			)
			if err != nil {
				helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindTransactions")
				return nil, err
			}
			for _, transaction := range transactions {
				mapTransactions[transaction.ID] = transaction
			}
		}
		for i, point := range points {
			if buyer, ok := mapBuyers[point.UserID]; ok {
				point.SetBuyer(buyer)
			}
			if point.TransactionID != nil {
				if transaction, ok := mapTransactions[*point.TransactionID]; ok {
					point.TransactionReferenceNumber = &transaction.ReferenceNumber
				}
			}
			points[i] = point
		}
		copy(rows, points)
	}
	return rows, nil
}

func (q *pointService) FindPoint(
	ctx context.Context,
	request *models.PointFilter,
) (*models.Point, error) {
	ctxt := "PointService-FindPoint"
	response, err := q.pointRepository.FindPoint(ctx, request)
	if errors.Is(err, models.ErrPointNotFound) {
		return nil, err
	}
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindPoint")
		return nil, err
	}
	buyer, err := q.userRepository.FindUser(
		ctx,
		models.NewUserFilter().
			WithUserIDs(response.UserID),
	)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindUser")
		return nil, err
	}
	response.SetBuyer(buyer)
	if response.TransactionID != nil {
		transaction, err := q.transactionRepository.FindTransaction(
			ctx,
			models.NewTransactionFilter().
				WithTransactionIDs(*response.TransactionID),
		)
		if err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindTransaction")
			return nil, err
		}
		response.TransactionReferenceNumber = &transaction.ReferenceNumber
	}
	return response, nil
}

func (q *pointService) CreatePoint(
	ctx context.Context,
	tx pgx.Tx,
	request *models.Point,
) (*models.Point, error) {
	ctxt := "PointService-CreatePoint"
	response, err := q.pointRepository.CreatePoint(ctx, tx, request)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCreatePoint")
		return nil, err
	}
	buyer, err := q.userRepository.FindUser(
		ctx,
		models.NewUserFilter().
			WithUserIDs(response.UserID),
	)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindUser")
		return nil, err
	}
	response.SetBuyer(buyer)
	if response.TransactionID != nil {
		transaction, err := q.transactionRepository.FindTransaction(
			ctx,
			models.NewTransactionFilter().
				WithTransactionIDs(*response.TransactionID),
		)
		if err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindTransaction")
			return nil, err
		}
		response.TransactionReferenceNumber = &transaction.ReferenceNumber
	}
	return response, nil
}

func (q *pointService) UpdatePoint(
	ctx context.Context,
	tx pgx.Tx,
	request *models.Point,
) (*models.Point, error) {
	ctxt := "PointService-UpdatePoint"
	response, err := q.pointRepository.UpdatePoint(ctx, tx, request)
	if errors.Is(err, models.ErrPointNotFound) {
		return nil, err
	}
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrUpdatePoint")
		return nil, err
	}
	buyer, err := q.userRepository.FindUser(
		ctx,
		models.NewUserFilter().
			WithUserIDs(response.UserID),
	)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindUser")
		return nil, err
	}
	response.SetBuyer(buyer)
	if response.TransactionID != nil {
		transaction, err := q.transactionRepository.FindTransaction(
			ctx,
			models.NewTransactionFilter().
				WithTransactionIDs(*response.TransactionID),
		)
		if err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindTransaction")
			return nil, err
		}
		response.TransactionReferenceNumber = &transaction.ReferenceNumber
	}
	return response, nil
}
