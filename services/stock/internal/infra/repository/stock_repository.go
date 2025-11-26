package repository

import (
	"context"
	"database/sql"
	"rps-microservices/services/stock/internal/domain"
)

type StockRepository struct {
	db      *sql.DB
	Queries *Queries
}

func NewStockRepository(dbConn *sql.DB) *StockRepository {
	return &StockRepository{
		db:      dbConn,
		Queries: New(dbConn),
	}
}

func (r *StockRepository) CreateStock(ctx context.Context, stock *domain.Stock) (*domain.Stock, error) {

	p, err := r.Queries.CreateStock(ctx, CreateStockParams{
		Name:      stock.Name,
		UpdatedAt: sql.NullTime{Time: stock.UpdatedAt, Valid: true},
		CreatedAt: sql.NullTime{Time: stock.CreatedAt, Valid: true},
	})

	if err != nil {
		return nil, err
	}

	return &domain.Stock{
		ID:        p.ID,
		Name:      p.Name,
		UpdatedAt: p.UpdatedAt.Time,
		CreatedAt: p.CreatedAt.Time,
	}, nil

}

func (r *StockRepository) GetStockByID(ctx context.Context, id int64) (*domain.Stock, error) {

	p, err := r.Queries.GetStock(ctx, id)

	if err != nil {
		return nil, err
	}

	return &domain.Stock{
		ID:        p.ID,
		Name:      p.Name,
		UpdatedAt: p.UpdatedAt.Time,
		CreatedAt: p.CreatedAt.Time,
	}, nil

}
func (r *StockRepository) UpdateStock(ctx context.Context, stock *domain.Stock) error {

	return r.Queries.UpdateStock(ctx, UpdateStockParams{
		Name:      stock.Name,
		UpdatedAt: sql.NullTime{Time: stock.UpdatedAt, Valid: true},
		ID:        stock.ID,
	})

}
