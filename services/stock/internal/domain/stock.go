package domain

import (
	"context"
	"fmt"
	"time"
)

type Stock struct {
	ID        int64
	Name      string
	CreatedAt time.Time
	UpdatedAt time.Time
}

func NewStock(id int64, name string) (*Stock, error) {

	if name == "" {
		return nil, fmt.Errorf("name is required")
	}

	return &Stock{
		ID:        id,
		Name:      name,
		UpdatedAt: time.Now(),
		CreatedAt: time.Now(),
	}, nil
}

type StockRepository interface {
	CreateStock(ctx context.Context, Stock *Stock) (*Stock, error)
	GetStockByID(ctx context.Context, id int64) (*Stock, error)
	UpdateStock(ctx context.Context, Stock *Stock) error
}

type StockService interface {
	CreateStock(ctx context.Context, Stock *Stock) (*Stock, error)
	GetStockByID(ctx context.Context, id int64) (*Stock, error)
	UpdateStock(ctx context.Context, Stock *Stock) error
}
