package grpc

import (
	"context"
	"log"
	"rps-microservices/services/stock/internal/domain"
	pb "rps-microservices/shared/proto/stock_product"
	"strconv"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type StockProductHandler struct {
	pb.UnimplementedStockProductServiceServer
	service domain.StockProductService
}

func NewStockProductHandler(server *grpc.Server, svc domain.StockProductService) *StockProductHandler {

	h := &StockProductHandler{
		service: svc,
	}

	pb.RegisterStockProductServiceServer(server, h)

	return h
}

func (h *StockProductHandler) CreateStockProduct(ctx context.Context, req *pb.StockProductRequest) (*pb.StockProductResponse, error) {

	balance, err := domain.ConvertToPGTypeNumeric(req.Balance)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "error: %s", err.Error())
	}

	pr := &domain.StockProduct{ProductID: req.ProductID, StockID: req.StockID, Balance: balance}
	log.Println(pr)
	p, err := h.service.CreateStockProduct(ctx, pr)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "error: %s", err.Error())
	}

	return &pb.StockProductResponse{
		StockID:   p.StockID,
		ProductID: p.ProductID,
		Balance:   float64(p.Balance.InfinityModifier),
		CreatedAt: timestamppb.New(p.CreatedAt),
		UpdatedAt: timestamppb.New(p.UpdatedAt),
	}, nil
}

func (h *StockProductHandler) GetStockProductById(ctx context.Context, req *pb.GetStockProductByIdRequest) (*pb.StockProductResponse, error) {

	p, err := h.service.GetStockProductByID(ctx, req.ProductID, req.StockID)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "error: %s", err.Error())
	}

	balanceStr, err := domain.NumericToString(p.Balance)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "error: %s", err.Error())
	}

	balanceFl, err := strconv.ParseFloat(balanceStr, 64)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "error: %s", err.Error())
	}
	return &pb.StockProductResponse{
		StockID:   p.StockID,
		ProductID: p.ProductID,
		Balance:   balanceFl,
		CreatedAt: timestamppb.New(p.CreatedAt),
		UpdatedAt: timestamppb.New(p.UpdatedAt),
	}, nil
}

func (h *StockProductHandler) UpdateStockProduct(ctx context.Context, req *pb.StockProductRequest) (*pb.StockProductResponse, error) {

	balance, err := domain.ConvertToPGTypeNumeric(req.Balance)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "error: %s", err.Error())
	}
	p := &domain.StockProduct{ProductID: req.ProductID, StockID: req.StockID, Balance: balance}
	log.Println(p)
	err = h.service.UpdateStockProduct(ctx, p)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "error: %s", err.Error())
	}

	return h.GetStockProductById(ctx, &pb.GetStockProductByIdRequest{ProductID: req.ProductID, StockID: req.StockID})
}
