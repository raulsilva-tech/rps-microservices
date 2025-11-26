package service

import (
	"context"
	"database/sql"
	"fmt"
	"rps-microservices/services/stock/internal/domain"
	"time"
)

type StockService struct {
	repo domain.StockRepository
}

func NewStockService(repo domain.StockRepository) *StockService {
	return &StockService{
		repo: repo,
	}
}

func (s *StockService) CreateStock(ctx context.Context, stock *domain.Stock) (*domain.Stock, error) {

	if stock.Name == "" {
		return nil, fmt.Errorf("name is required")
	}
	if stock.CreatedAt.IsZero() {
		stock.CreatedAt = time.Now()
	}
	if stock.UpdatedAt.IsZero() {
		stock.UpdatedAt = time.Now()
	}

	return s.repo.CreateStock(ctx, stock)
}

func (s *StockService) GetStockByID(ctx context.Context, id int64) (*domain.Stock, error) {

	if id == 0 {
		return nil, fmt.Errorf("id is required")
	}

	stock, err := s.repo.GetStockByID(ctx, id)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("id %d not found", id)
	}

	return stock, err
}

func (s *StockService) UpdateStock(ctx context.Context, stock *domain.Stock) error {
	if stock.Name == "" {
		return fmt.Errorf("name is required")
	}
	if stock.UpdatedAt.IsZero() {
		stock.UpdatedAt = time.Now()
	}
	return s.repo.UpdateStock(ctx, stock)
}
