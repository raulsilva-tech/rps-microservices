package grpc

import (
	"context"
	"rps-microservices/services/stock/internal/domain"
	pb "rps-microservices/shared/proto/stock"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type StockHandler struct {
	pb.UnimplementedStockServiceServer
	service domain.StockService
}

func NewStockHandler(server *grpc.Server, svc domain.StockService) *StockHandler {

	h := &StockHandler{
		service: svc,
	}

	pb.RegisterStockServiceServer(server, h)

	return h
}

func (h *StockHandler) CreateStock(ctx context.Context, req *pb.StockRequest) (*pb.StockResponse, error) {

	p, err := h.service.CreateStock(ctx, &domain.Stock{ID: req.Id, Name: req.Name})
	if err != nil {
		return nil, status.Errorf(codes.Internal, "error: %s", err.Error())
	}

	return &pb.StockResponse{
		Id:        p.ID,
		Name:      p.Name,
		CreatedAt: timestamppb.New(p.CreatedAt),
		UpdatedAt: timestamppb.New(p.UpdatedAt),
	}, nil
}

func (h *StockHandler) GetStockById(ctx context.Context, req *pb.GetStockByIdRequest) (*pb.StockResponse, error) {

	p, err := h.service.GetStockByID(ctx, req.Id)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "error: %s", err.Error())
	}

	return &pb.StockResponse{
		Id:        p.ID,
		Name:      p.Name,
		CreatedAt: timestamppb.New(p.CreatedAt),
		UpdatedAt: timestamppb.New(p.UpdatedAt),
	}, nil
}

func (h *StockHandler) UpdateStock(ctx context.Context, req *pb.StockRequest) (*pb.StockResponse, error) {

	err := h.service.UpdateStock(ctx, &domain.Stock{ID: req.Id, Name: req.Name})
	if err != nil {
		return nil, status.Errorf(codes.Internal, "error: %s", err.Error())
	}

	return h.GetStockById(ctx, &pb.GetStockByIdRequest{Id: req.Id})
}
