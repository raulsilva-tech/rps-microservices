package webserver

import (
	"encoding/json"
	"log"
	"net/http"
	"rps-microservices/services/api-gateway/internal/grpc_clients"
	"rps-microservices/shared/contracts"
	pb "rps-microservices/shared/proto/stock_product"
	"strconv"
)

type CreateStockProductRequest struct {
	ProductID int64   `json:"product_id"`
	StockId   int64   `json:"stock_id"`
	Balance   float64 `json:"balance"`
}

func (cpr *CreateStockProductRequest) toProto() *pb.StockProductRequest {
	return &pb.StockProductRequest{
		ProductID: cpr.ProductID,
		StockID:   cpr.StockId,
		Balance:   cpr.Balance,
	}
}

type StockProductHandler struct {
	grpcClient *grpc_clients.StockProductServiceClient
}

func NewStockProductHandler(grpcClient *grpc_clients.StockProductServiceClient) *StockProductHandler {
	return &StockProductHandler{
		grpcClient: grpcClient,
	}
}

func (h *StockProductHandler) CreateStockProduct(w http.ResponseWriter, r *http.Request) {

	var reqBody CreateStockProductRequest
	if err := json.NewDecoder(r.Body).Decode(&reqBody); err != nil {
		http.Error(w, "failed to parse JSON data", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	if reqBody.ProductID == 0 || reqBody.StockId == 0 {
		http.Error(w, "product and stock ids are required", http.StatusBadRequest)
		return
	}

	resp, err := h.grpcClient.Client.CreateStockProduct(r.Context(), reqBody.toProto())
	if err != nil {
		log.Printf("Failed to create a StockProduct: %v", err)
		http.Error(w, "Failed to create a StockProduct: "+err.Error(), http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusCreated, contracts.APIResponse{Data: resp})
}

func (h *StockProductHandler) GetStockProductById(w http.ResponseWriter, r *http.Request) {

	productIdStr := r.PathValue("product_id")
	if productIdStr == "" {
		http.Error(w, "product id is required", http.StatusBadRequest)
		return
	}

	stockIdStr := r.PathValue("stock_id")
	if stockIdStr == "" {
		http.Error(w, "stock id is required", http.StatusBadRequest)
		return
	}

	productId, err := strconv.Atoi(productIdStr)
	if err != nil {
		http.Error(w, "invalid product id. error: "+err.Error(), http.StatusBadRequest)
		return
	}

	stockId, err := strconv.Atoi(stockIdStr)
	if err != nil {
		http.Error(w, "invalid stock id. error: "+err.Error(), http.StatusBadRequest)
		return
	}

	resp, err := h.grpcClient.Client.GetStockProductById(r.Context(), &pb.GetStockProductByIdRequest{StockID: int64(stockId), ProductID: int64(productId)})
	if err != nil {
		log.Printf("Failed to get StockProduct: %v", err)
		http.Error(w, "Failed to get StockProduct: "+err.Error(), http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, contracts.APIResponse{Data: resp})
}

func (h *StockProductHandler) UpdateStockProduct(w http.ResponseWriter, r *http.Request) {

	var reqBody CreateStockProductRequest
	if err := json.NewDecoder(r.Body).Decode(&reqBody); err != nil {
		http.Error(w, "failed to parse JSON data", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	if reqBody.ProductID == 0 || reqBody.StockId == 0 {
		http.Error(w, "product and stock ids are required", http.StatusBadRequest)
		return
	}

	resp, err := h.grpcClient.Client.UpdateStockProduct(r.Context(), reqBody.toProto())
	if err != nil {
		log.Printf("Failed to update a StockProduct: %v", err)
		http.Error(w, "Failed to update a StockProduct: "+err.Error(), http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, contracts.APIResponse{Data: resp})
}
