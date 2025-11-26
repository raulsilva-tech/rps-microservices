package repository

import (
	"context"
	"database/sql"
	"rps-microservices/services/stock/internal/domain"
)

type ProductRepository struct {
	db      *sql.DB
	Queries *Queries
}

func NewProductRepository(dbConn *sql.DB) *ProductRepository {
	return &ProductRepository{
		db:      dbConn,
		Queries: New(dbConn),
	}
}

func (r *ProductRepository) CreateProduct(ctx context.Context, product *domain.Product) (*domain.Product, error) {

	p, err := r.Queries.CreateProduct(ctx, CreateProductParams{
		Name:      product.Name,
		UpdatedAt: sql.NullTime{Time: product.UpdatedAt, Valid: true},
		CreatedAt: sql.NullTime{Time: product.CreatedAt, Valid: true},
	})

	if err != nil {
		return nil, err
	}

	return &domain.Product{
		ID:        p.ID,
		Name:      p.Name,
		UpdatedAt: p.UpdatedAt.Time,
		CreatedAt: p.CreatedAt.Time,
	}, nil

}

func (r *ProductRepository) GetProductByID(ctx context.Context, id int64) (*domain.Product, error) {

	p, err := r.Queries.GetProduct(ctx, id)

	if err != nil {
		return nil, err
	}

	return &domain.Product{
		ID:        p.ID,
		Name:      p.Name,
		UpdatedAt: p.UpdatedAt.Time,
		CreatedAt: p.CreatedAt.Time,
	}, nil

}
func (r *ProductRepository) UpdateProduct(ctx context.Context, product *domain.Product) error {

	return r.Queries.UpdateProduct(ctx, UpdateProductParams{
		Name:      product.Name,
		UpdatedAt: sql.NullTime{Time: product.UpdatedAt, Valid: true},
		ID:        product.ID,
	})
}
