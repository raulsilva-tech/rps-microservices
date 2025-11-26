package service

import (
	"context"
	"database/sql"
	"fmt"
	"rps-microservices/services/stock/internal/domain"
	"time"
)

type ProductService struct {
	repo domain.ProductRepository
}

func NewProductService(repo domain.ProductRepository) *ProductService {
	return &ProductService{
		repo: repo,
	}
}

func (s *ProductService) CreateProduct(ctx context.Context, product *domain.Product) (*domain.Product, error) {

	if product.Name == "" {
		return nil, fmt.Errorf("name is required")
	}
	if product.CreatedAt.IsZero() {
		product.CreatedAt = time.Now()
	}
	if product.UpdatedAt.IsZero() {
		product.UpdatedAt = time.Now()
	}

	return s.repo.CreateProduct(ctx, product)
}

func (s *ProductService) GetProductByID(ctx context.Context, id int64) (*domain.Product, error) {

	if id == 0 {
		return nil, fmt.Errorf("id is required")
	}

	p, err := s.repo.GetProductByID(ctx, id)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("id %d not found", id)
	}

	return p, err
}

func (s *ProductService) UpdateProduct(ctx context.Context, product *domain.Product) error {
	if product.Name == "" {
		return fmt.Errorf("name is required")
	}
	if product.UpdatedAt.IsZero() {
		product.UpdatedAt = time.Now()
	}
	return s.repo.UpdateProduct(ctx, product)
}
