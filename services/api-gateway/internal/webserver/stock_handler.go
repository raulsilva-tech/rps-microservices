package webserver

import (
	"encoding/json"
	"log"
	"net/http"
	"rps-microservices/services/api-gateway/internal/grpc_clients"
	"rps-microservices/shared/contracts"
	pb "rps-microservices/shared/proto/stock"
	"strconv"
)

type CreateStockRequest struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

func (cpr *CreateStockRequest) toProto() *pb.StockRequest {
	return &pb.StockRequest{
		Id:   cpr.ID,
		Name: cpr.Name,
	}
}

type StockHandler struct {
	grpcClient *grpc_clients.StockServiceClient
}

func NewStockHandler(grpcClient *grpc_clients.StockServiceClient) *StockHandler {
	return &StockHandler{
		grpcClient: grpcClient,
	}
}

func (h *StockHandler) CreateStock(w http.ResponseWriter, r *http.Request) {

	var reqBody CreateStockRequest
	if err := json.NewDecoder(r.Body).Decode(&reqBody); err != nil {
		http.Error(w, "failed to parse JSON data", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	if reqBody.Name == "" {
		http.Error(w, "name is required", http.StatusBadRequest)
		return
	}

	resp, err := h.grpcClient.Client.CreateStock(r.Context(), reqBody.toProto())
	if err != nil {
		log.Printf("Failed to create a stock: %v", err)
		http.Error(w, "Failed to create a stock: "+err.Error(), http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusCreated, contracts.APIResponse{Data: resp})
}

func (h *StockHandler) GetStockById(w http.ResponseWriter, r *http.Request) {

	idStr := r.PathValue("id")
	if idStr == "" {
		http.Error(w, "id is required", http.StatusBadRequest)
		return
	}

	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "invalid id. error: "+err.Error(), http.StatusBadRequest)
		return
	}

	resp, err := h.grpcClient.Client.GetStockById(r.Context(), &pb.GetStockByIdRequest{Id: int64(id)})
	if err != nil {
		log.Printf("Failed to get stock: %v", err)
		http.Error(w, "Failed to get stock: "+err.Error(), http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, contracts.APIResponse{Data: resp})
}

func (h *StockHandler) UpdateStock(w http.ResponseWriter, r *http.Request) {

	var reqBody CreateStockRequest
	if err := json.NewDecoder(r.Body).Decode(&reqBody); err != nil {
		http.Error(w, "failed to parse JSON data", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	if reqBody.ID == 0 {
		http.Error(w, "id is required", http.StatusBadRequest)
		return
	}

	if reqBody.Name == "" {
		http.Error(w, "name is required", http.StatusBadRequest)
		return
	}

	resp, err := h.grpcClient.Client.UpdateStock(r.Context(), reqBody.toProto())
	if err != nil {
		log.Printf("Failed to update the stock: %v", err)
		http.Error(w, "Failed to update the stock: "+err.Error(), http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, contracts.APIResponse{Data: resp})
}
