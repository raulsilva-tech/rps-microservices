package domain

import (
	"context"
	"fmt"
	"time"
)

type Product struct {
	ID        int64
	Name      string
	CreatedAt time.Time
	UpdatedAt time.Time
}

func NewProduct(id int64, name string) (*Product, error) {

	if name == "" {
		return nil, fmt.Errorf("name is required")
	}

	return &Product{
		ID:        id,
		Name:      name,
		UpdatedAt: time.Now(),
		CreatedAt: time.Now(),
	}, nil
}

type ProductRepository interface {
	CreateProduct(ctx context.Context, product *Product) (*Product, error)
	GetProductByID(ctx context.Context, id int64) (*Product, error)
	UpdateProduct(ctx context.Context, product *Product) error
}

type ProductService interface {
	CreateProduct(ctx context.Context, product *Product) (*Product, error)
	GetProductByID(ctx context.Context, id int64) (*Product, error)
	UpdateProduct(ctx context.Context, product *Product) error
}
