package domain

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

type StockProduct struct {
	StockID   int64
	ProductID int64
	Balance   pgtype.Numeric
	CreatedAt time.Time
	UpdatedAt time.Time
}

func NewStockProduct(productId, stockId int64, balance pgtype.Numeric) (*StockProduct, error) {

	if productId == 0 || stockId == 0 {
		return nil, fmt.Errorf("product and stock id are required")
	}

	return &StockProduct{
		ProductID: productId,
		StockID:   stockId,
		UpdatedAt: time.Now(),
		CreatedAt: time.Now(),
	}, nil
}

type StockProductRepository interface {
	CreateStockProduct(ctx context.Context, StockProduct *StockProduct) (*StockProduct, error)
	GetStockProductByID(ctx context.Context, productId, stockId int64) (*StockProduct, error)
	UpdateStockProduct(ctx context.Context, StockProduct *StockProduct) error
}

type StockProductService interface {
	CreateStockProduct(ctx context.Context, StockProduct *StockProduct) (*StockProduct, error)
	GetStockProductByID(ctx context.Context, productId, stockId int64) (*StockProduct, error)
	UpdateStockProduct(ctx context.Context, StockProduct *StockProduct) error
}

func ConvertToPGTypeNumeric(s any) (pgtype.Numeric, error) {
	var n pgtype.Numeric

	switch v := s.(type) {
	case float32:
		return convertString(fmt.Sprintf("%f", v))
	case float64:
		// Remove trailing zeros para ficar "bonito"
		str := strconv.FormatFloat(v, 'f', -1, 64)
		return convertString(str)
	default:
		// Para string, int64 e outros suportados
		if err := n.Scan(s); err != nil {
			return n, err
		}
		return n, nil
	}
}

func convertString(str string) (pgtype.Numeric, error) {
	var n pgtype.Numeric
	err := n.Scan(str)
	return n, err
}

func NumericToString(n pgtype.Numeric) (string, error) {
	v, err := n.Value()
	if err != nil {
		return "", err
	}
	if v == nil {
		return "", nil
	}
	return v.(string), nil
}
