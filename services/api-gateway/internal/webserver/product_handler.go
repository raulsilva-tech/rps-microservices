package webserver

import (
	"encoding/json"
	"log"
	"net/http"
	"rps-microservices/services/api-gateway/internal/grpc_clients"
	"rps-microservices/shared/contracts"
	pb "rps-microservices/shared/proto/product"
	"strconv"
)

type CreateProductRequest struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

func (cpr *CreateProductRequest) toProto() *pb.ProductRequest {
	return &pb.ProductRequest{
		Id:   cpr.ID,
		Name: cpr.Name,
	}
}

type ProductHandler struct {
	grpcClient *grpc_clients.ProductServiceClient
}

func NewProductHandler(grpcClient *grpc_clients.ProductServiceClient) *ProductHandler {
	return &ProductHandler{
		grpcClient: grpcClient,
	}
}

func (h *ProductHandler) CreateProduct(w http.ResponseWriter, r *http.Request) {

	var reqBody CreateProductRequest
	if err := json.NewDecoder(r.Body).Decode(&reqBody); err != nil {
		http.Error(w, "failed to parse JSON data", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	if reqBody.Name == "" {
		http.Error(w, "name is required", http.StatusBadRequest)
		return
	}

	resp, err := h.grpcClient.Client.CreateProduct(r.Context(), reqBody.toProto())
	if err != nil {
		log.Printf("Failed to create a product: %v", err)
		http.Error(w, "Failed to create a product: "+err.Error(), http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusCreated, contracts.APIResponse{Data: resp})
}

func (h *ProductHandler) GetProductById(w http.ResponseWriter, r *http.Request) {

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

	resp, err := h.grpcClient.Client.GetProductById(r.Context(), &pb.GetProductByIdRequest{Id: int64(id)})
	if err != nil {
		log.Printf("Failed to get product: %v", err)
		http.Error(w, "Failed to get product: "+err.Error(), http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, contracts.APIResponse{Data: resp})
}

func (h *ProductHandler) UpdateProduct(w http.ResponseWriter, r *http.Request) {

	var reqBody CreateProductRequest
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

	resp, err := h.grpcClient.Client.UpdateProduct(r.Context(), reqBody.toProto())
	if err != nil {
		log.Printf("Failed to update the product: %v", err)
		http.Error(w, "Failed to update the product: "+err.Error(), http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, contracts.APIResponse{Data: resp})
}
