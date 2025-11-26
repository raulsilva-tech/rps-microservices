package repository

import (
	"context"
	"database/sql"
	"rps-microservices/services/stock/internal/domain"
)

type stockProductRepository struct {
	db      *sql.DB
	Queries *Queries
}

func NewStockProductRepository(dbConn *sql.DB) *stockProductRepository {
	return &stockProductRepository{
		db:      dbConn,
		Queries: New(dbConn),
	}
}

func (r *stockProductRepository) CreateStockProduct(ctx context.Context, stockProduct *domain.StockProduct) (*domain.StockProduct, error) {

	balanceStr, err := domain.NumericToString(stockProduct.Balance)
	if err != nil {
		return nil, err
	}
	p, err := r.Queries.CreateStockProduct(ctx, CreateStockProductParams{
		StockID:   stockProduct.StockID,
		ProductID: stockProduct.ProductID,
		Balance:   balanceStr,
		UpdatedAt: sql.NullTime{Time: stockProduct.UpdatedAt, Valid: true},
		CreatedAt: sql.NullTime{Time: stockProduct.CreatedAt, Valid: true},
	})

	if err != nil {
		return nil, err
	}

	numeric, err := domain.ConvertToPGTypeNumeric(p.Balance)
	if err != nil {
		return nil, err
	}

	return &domain.StockProduct{
		StockID:   p.StockID,
		ProductID: p.ProductID,
		Balance:   numeric,
		UpdatedAt: p.UpdatedAt.Time,
		CreatedAt: p.CreatedAt.Time,
	}, nil

}

func (r *stockProductRepository) GetStockProductByID(ctx context.Context, productId, stockId int64) (*domain.StockProduct, error) {

	p, err := r.Queries.GetStockProduct(ctx, GetStockProductParams{StockID: stockId, ProductID: productId})

	if err != nil {
		return nil, err
	}

	numeric, err := domain.ConvertToPGTypeNumeric(p.Balance)
	if err != nil {
		return nil, err
	}

	return &domain.StockProduct{
		StockID:   p.StockID,
		ProductID: p.ProductID,
		Balance:   numeric,
		UpdatedAt: p.UpdatedAt.Time,
		CreatedAt: p.CreatedAt.Time,
	}, nil

}
func (r *stockProductRepository) UpdateStockProduct(ctx context.Context, stockProduct *domain.StockProduct) error {

	balanceStr, err := domain.NumericToString(stockProduct.Balance)
	if err != nil {
		return err
	}

	return r.Queries.UpdateStockProduct(ctx, UpdateStockProductParams{
		StockID:   stockProduct.StockID,
		ProductID: stockProduct.ProductID,
		Balance:   balanceStr,
		UpdatedAt: sql.NullTime{Time: stockProduct.UpdatedAt, Valid: true},
	})
}
