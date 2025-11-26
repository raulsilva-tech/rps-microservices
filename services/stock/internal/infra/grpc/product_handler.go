package grpc

import (
	"context"
	"rps-microservices/services/stock/internal/domain"
	pb "rps-microservices/shared/proto/product"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type ProductHandler struct {
	pb.UnimplementedProductServiceServer
	service domain.ProductService
}

func NewProductHandler(server *grpc.Server, svc domain.ProductService) *ProductHandler {

	h := &ProductHandler{
		service: svc,
	}

	pb.RegisterProductServiceServer(server, h)

	return h
}

func (h *ProductHandler) CreateProduct(ctx context.Context, req *pb.ProductRequest) (*pb.ProductResponse, error) {

	p, err := h.service.CreateProduct(ctx, &domain.Product{ID: req.Id, Name: req.Name})
	if err != nil {
		return nil, status.Errorf(codes.Internal, "error: %s", err.Error())
	}

	return &pb.ProductResponse{
		Id:        p.ID,
		Name:      p.Name,
		CreatedAt: timestamppb.New(p.CreatedAt),
		UpdatedAt: timestamppb.New(p.UpdatedAt),
	}, nil
}

func (h *ProductHandler) GetProductById(ctx context.Context, req *pb.GetProductByIdRequest) (*pb.ProductResponse, error) {

	p, err := h.service.GetProductByID(ctx, req.Id)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "error: %s", err.Error())
	}

	return &pb.ProductResponse{
		Id:        p.ID,
		Name:      p.Name,
		CreatedAt: timestamppb.New(p.CreatedAt),
		UpdatedAt: timestamppb.New(p.UpdatedAt),
	}, nil
}

func (h *ProductHandler) UpdateProduct(ctx context.Context, req *pb.ProductRequest) (*pb.ProductResponse, error) {

	err := h.service.UpdateProduct(ctx, &domain.Product{ID: req.Id, Name: req.Name})
	if err != nil {
		return nil, status.Errorf(codes.Internal, "error: %s", err.Error())
	}

	return h.GetProductById(ctx, &pb.GetProductByIdRequest{Id: req.Id})
}
