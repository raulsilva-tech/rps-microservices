package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net"
	"rps-microservices/services/stock/internal/infra/grpc"
	"rps-microservices/services/stock/internal/infra/repository"
	"rps-microservices/services/stock/internal/service"
	"rps-microservices/shared/env"

	_ "github.com/lib/pq"
	grpcserver "google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

var (
	GRPCAddr = ":9093"
	// GRPCAddr       = ":50051"
	DBPort         = env.GetString("DB_Port", "5432")
	DBDriver       = env.GetString("DB_DRIVER", "postgres")
	DBUser         = env.GetString("DB_USER", "myuser")
	DBPassword     = env.GetString("DB_PASSWORD", "mypassword")
	DBHost         = env.GetString("DB_HOST", "localhost")
	DBDatabaseName = env.GetString("DB_NAME", "stockdb")
)

func main() {

	dbAddr := fmt.Sprintf("host=%s port=%v user=%s password=%s dbname=%s sslmode=disable", DBHost, DBPort, DBUser, DBPassword, DBDatabaseName)

	db, err := sql.Open(DBDriver, dbAddr)
	if err != nil {
		panic(err)
	}
	defer db.Close()

	pRepo := repository.NewProductRepository(db)
	pSvc := service.NewProductService(pRepo)
	sRepo := repository.NewStockRepository(db)
	sSvc := service.NewStockService(sRepo)
	spRepo := repository.NewStockProductRepository(db)
	spSvc := service.NewStockProductService(spRepo)

	lis, err := net.Listen("tcp", GRPCAddr)
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	grpcServer := grpcserver.NewServer()

	grpc.NewProductHandler(grpcServer, pSvc)
	grpc.NewStockHandler(grpcServer, sSvc)
	grpc.NewStockProductHandler(grpcServer, spSvc)

	reflection.Register(grpcServer)

	log.Printf("Staring gRPC Server on port %s", lis.Addr())

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go func() {
		if err := grpcServer.Serve(lis); err != nil {
			log.Printf("failed to serve %v", err)
			cancel()
		}
	}()

	<-ctx.Done()

}
