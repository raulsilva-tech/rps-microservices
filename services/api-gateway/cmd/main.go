package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"rps-microservices/services/api-gateway/internal/grpc_clients"
	"rps-microservices/services/api-gateway/internal/webserver"
	"rps-microservices/shared/env"
	"syscall"
	"time"
)

var (
	httpAddr = env.GetString("HTTP_ADDR", ":8081")
)

func main() {

	
	pGRPC, err := grpc_clients.NewProductServiceClient()
	if err != nil {
		panic(err)
	}
	sGRPC, err := grpc_clients.NewStockServiceClient()
	if err != nil {
		panic(err)
	}
	spGRPC, err := grpc_clients.NewStockProductServiceClient()
	if err != nil {
		panic(err)
	}

	pHandler := webserver.NewProductHandler(pGRPC)
	sHandler := webserver.NewStockHandler(sGRPC)
	spHandler := webserver.NewStockProductHandler(spGRPC)

	mux := http.NewServeMux()

	mux.HandleFunc("POST /products", pHandler.CreateProduct)
	mux.HandleFunc("GET /products/{id}", pHandler.GetProductById)
	mux.HandleFunc("PUT /products", pHandler.UpdateProduct)

	mux.HandleFunc("POST /stocks", sHandler.CreateStock)
	mux.HandleFunc("GET /stocks/{id}", sHandler.GetStockById)
	mux.HandleFunc("PUT /stocks", sHandler.UpdateStock)

	mux.HandleFunc("POST /stock_products", spHandler.CreateStockProduct)
	mux.HandleFunc("GET /stock_products/{stock_id}/{product_id}", spHandler.GetStockProductById)
	mux.HandleFunc("PUT /stock_products", spHandler.UpdateStockProduct)

	server := &http.Server{
		Addr:    httpAddr,
		Handler: mux,
	}

	serverErrors := make(chan error, 1)
	go func() {
		log.Println("Starting API WebServer")
		serverErrors <- server.ListenAndServe()
	}()

	shutdown := make(chan os.Signal, 1)
	signal.Notify(shutdown, os.Interrupt, syscall.SIGTERM)

	select {

	case err := <-serverErrors:
		log.Println("server error: ", err.Error())

	case sig := <-shutdown:

		log.Printf("Server is shutting down due to %v signal", sig)

		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(ctx); err != nil {
			log.Println("could not shutdown gracefully", err.Error())
			server.Close()
		}
	}
}
