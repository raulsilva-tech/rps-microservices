package service

import (
	"context"
	"database/sql"
	"fmt"
	"rps-microservices/services/stock/internal/domain"
	"time"
)

type StockProductService struct {
	repo domain.StockProductRepository
}

func NewStockProductService(repo domain.StockProductRepository) *StockProductService {
	return &StockProductService{
		repo: repo,
	}
}

func (s *StockProductService) CreateStockProduct(ctx context.Context, stockProduct *domain.StockProduct) (*domain.StockProduct, error) {

	if stockProduct.StockID == 0 {
		return nil, fmt.Errorf("stock id is required")
	}
	if stockProduct.ProductID == 0 {
		return nil, fmt.Errorf("product id is required")
	}
	if stockProduct.CreatedAt.IsZero() {
		stockProduct.CreatedAt = time.Now()
	}
	if stockProduct.UpdatedAt.IsZero() {
		stockProduct.UpdatedAt = time.Now()
	}

	return s.repo.CreateStockProduct(ctx, stockProduct)
}

func (s *StockProductService) GetStockProductByID(ctx context.Context, productId, stockId int64) (*domain.StockProduct, error) {

	if stockId == 0 {
		return nil, fmt.Errorf("stock id is required")
	}
	if productId == 0 {
		return nil, fmt.Errorf("product id is required")
	}

	sp, err := s.repo.GetStockProductByID(ctx, productId, stockId)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("stockId %d + productId %d not found", stockId, productId)
	}
	return sp, err
}

func (s *StockProductService) UpdateStockProduct(ctx context.Context, stockProduct *domain.StockProduct) error {
	if stockProduct.StockID == 0 {
		return fmt.Errorf("stock id is required")
	}
	if stockProduct.ProductID == 0 {
		return fmt.Errorf("product id is required")
	}
	if stockProduct.UpdatedAt.IsZero() {
		stockProduct.UpdatedAt = time.Now()
	}
	return s.repo.UpdateStockProduct(ctx, stockProduct)
}
