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

type VoucherService interface {
	FindVouchers(
		ctx context.Context,
		request *models.VoucherFilter,
	) ([]*models.Voucher, *models.Pagination, error)
	FindVoucher(
		ctx context.Context,
		request *models.VoucherFilter,
	) (*models.Voucher, error)
	CreateVoucher(
		ctx context.Context,
		tx pgx.Tx,
		request *models.Voucher,
	) (*models.Voucher, error)
	UpdateVoucher(
		ctx context.Context,
		tx pgx.Tx,
		request *models.Voucher,
	) (*models.Voucher, error)
	ReplacePhoto(
		ctx context.Context,
		tx pgx.Tx,
		oldPhoto,
		newPhoto string,
	) error
	// ReplaceExcludedProducts makes the voucher's excluded products those of request.ExcludedProductIDs, which must
	// be active products; request.ExcludedProductsCount is saved with the voucher
	ReplaceExcludedProducts(
		ctx context.Context,
		tx pgx.Tx,
		request *models.Voucher,
		now models.NanoTime,
	) error
	// FindExcludedProductIDs fills the vouchers' ExcludedProductIDs ([] when none), in one query
	FindExcludedProductIDs(
		ctx context.Context,
		vouchers []*models.Voucher,
	) error
	// FindExcludedProducts fills the voucher's ExcludedProductIDs and ExcludedProducts
	FindExcludedProducts(
		ctx context.Context,
		voucher *models.Voucher,
	) error
}

type voucherService struct {
	voucherRepository                repositories.VoucherRepository
	voucherExcludedProductRepository repositories.VoucherExcludedProductRepository
	productRepository                repositories.ProductRepository
}

func NewVoucherService(
	voucherRepository repositories.VoucherRepository,
	voucherExcludedProductRepository repositories.VoucherExcludedProductRepository,
	productRepository repositories.ProductRepository,
) VoucherService {
	return &voucherService{
		voucherRepository:                voucherRepository,
		voucherExcludedProductRepository: voucherExcludedProductRepository,
		productRepository:                productRepository,
	}
}

func (q *voucherService) FindVouchers(
	ctx context.Context,
	request *models.VoucherFilter,
) ([]*models.Voucher, *models.Pagination, error) {
	ctxt := "VoucherService-FindVouchers"
	vouchers, total, pages, err := q.voucherRepository.FindVouchers(ctx, request)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindVouchers")
		return nil, nil, err
	}
	n := len(vouchers)
	rows := make([]*models.Voucher, n)
	if n > 0 {
		copy(rows, vouchers)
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

func (q *voucherService) FindVoucher(
	ctx context.Context,
	request *models.VoucherFilter,
) (*models.Voucher, error) {
	ctxt := "VoucherService-FindVoucher"
	response, err := q.voucherRepository.FindVoucher(ctx, request)
	if errors.Is(err, models.ErrVoucherNotFound) {
		return nil, err
	}
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindVoucher")
	}
	return response, err
}

func (q *voucherService) CreateVoucher(
	ctx context.Context,
	tx pgx.Tx,
	request *models.Voucher,
) (*models.Voucher, error) {
	ctxt := "VoucherService-CreateVoucher"
	response, err := q.voucherRepository.CreateVoucher(ctx, tx, request)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCreateVoucher")
	}
	return response, err
}
func (q *voucherService) UpdateVoucher(
	ctx context.Context,
	tx pgx.Tx,
	request *models.Voucher,
) (*models.Voucher, error) {
	ctxt := "VoucherService-UpdateVoucher"
	response, err := q.voucherRepository.UpdateVoucher(ctx, tx, request)
	if errors.Is(err, models.ErrVoucherNotFound) {
		return nil, err
	}
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrUpdateVoucher")
	}
	return response, err
}

func (q *voucherService) ReplacePhoto(
	ctx context.Context,
	tx pgx.Tx,
	oldPhoto,
	newPhoto string,
) error {
	ctxt := "VoucherService-ReplacePhoto"
	err := q.voucherRepository.ReplacePhoto(ctx, tx, oldPhoto, newPhoto)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrReplacePhoto")
	}
	return err
}

func (q *voucherService) ReplaceExcludedProducts(
	ctx context.Context,
	tx pgx.Tx,
	request *models.Voucher,
	now models.NanoTime,
) error {
	ctxt := "VoucherService-ReplaceExcludedProducts"
	// a newly excluded product must be active; one excluded already stays even if deleted since
	mapExcludedProductIDs, err := q.voucherExcludedProductRepository.FindExcludedProductIDs(
		ctx,
		[]uuid.UUID{request.ID},
	)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindExcludedProductIDs")
		return err
	}
	excludedProductIDs := make(map[uuid.UUID]struct{}, len(mapExcludedProductIDs[request.ID]))
	for _, productID := range mapExcludedProductIDs[request.ID] {
		excludedProductIDs[productID] = struct{}{}
	}
	var newProductIDs []uuid.UUID
	for _, productID := range request.ExcludedProductIDs {
		if _, ok := excludedProductIDs[productID]; !ok {
			newProductIDs = append(newProductIDs, productID)
		}
	}
	if len(newProductIDs) > 0 {
		products, _, _, err := q.productRepository.FindProducts(
			ctx,
			models.NewProductFilter().
				WithRecordStatuses(models.RecordStatusActive).
				WithProductIDs(newProductIDs...),
		)
		if err != nil {
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindProducts")
			return err
		}
		if len(products) != len(newProductIDs) {
			return models.ErrVoucherExcludedProductNotFound
		}
	}
	if err = q.voucherExcludedProductRepository.ReplaceExcludedProducts(
		ctx,
		tx,
		request.ID,
		request.ExcludedProductIDs,
		now,
	); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrReplaceExcludedProducts")
		return err
	}
	return nil
}

func (q *voucherService) FindExcludedProducts(
	ctx context.Context,
	voucher *models.Voucher,
) error {
	ctxt := "VoucherService-FindExcludedProducts"
	voucher.ExcludedProductIDs = []uuid.UUID{}
	voucher.ExcludedProducts = []*models.VoucherExcludedProduct{}
	if voucher.ExcludedProductsCount == 0 {
		return nil
	}
	mapExcludedProductIDs, err := q.voucherExcludedProductRepository.FindExcludedProductIDs(
		ctx,
		[]uuid.UUID{voucher.ID},
	)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindExcludedProductIDs")
		return err
	}
	productIDs := mapExcludedProductIDs[voucher.ID]
	if len(productIDs) == 0 {
		return nil
	}
	// any record status: a product deleted after it was excluded still shows
	products, _, _, err := q.productRepository.FindProducts(
		ctx,
		models.NewProductFilter().
			WithProductIDs(productIDs...),
	)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindProducts")
		return err
	}
	mapProducts := make(map[uuid.UUID]*models.Product, len(products))
	for _, product := range products {
		mapProducts[product.ID] = product
	}
	for _, productID := range productIDs {
		product, ok := mapProducts[productID]
		if !ok {
			continue
		}
		voucher.ExcludedProductIDs = append(voucher.ExcludedProductIDs, productID)
		voucher.ExcludedProducts = append(voucher.ExcludedProducts, &models.VoucherExcludedProduct{
			ProductID:           product.ID,
			ProductName:         product.Name,
			ProductPhoto:        product.Photo,
			ProductRecordStatus: product.RecordStatus,
		})
	}
	return nil
}

func (q *voucherService) FindExcludedProductIDs(
	ctx context.Context,
	vouchers []*models.Voucher,
) error {
	ctxt := "VoucherService-FindExcludedProductIDs"
	var voucherIDs []uuid.UUID
	for _, voucher := range vouchers {
		voucher.ExcludedProductIDs = []uuid.UUID{}
		if voucher.ExcludedProductsCount > 0 {
			voucherIDs = append(voucherIDs, voucher.ID)
		}
	}
	if len(voucherIDs) == 0 {
		return nil
	}
	mapExcludedProductIDs, err := q.voucherExcludedProductRepository.FindExcludedProductIDs(ctx, voucherIDs)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrFindExcludedProductIDs")
		return err
	}
	for _, voucher := range vouchers {
		if productIDs, ok := mapExcludedProductIDs[voucher.ID]; ok {
			voucher.ExcludedProductIDs = productIDs
		}
	}
	return nil
}
