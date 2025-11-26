package grpc_clients

import (
	"rps-microservices/shared/env"
	pb "rps-microservices/shared/proto/product"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

var (
	stockServiceURL = env.GetString("STOCK_SERVICE_URL", "stock-service:9092")
)

type ProductServiceClient struct {
	Client pb.ProductServiceClient
	conn   *grpc.ClientConn
}


func NewProductServiceClient() (*ProductServiceClient, error) {

	dialOptions := grpc.WithTransportCredentials(insecure.NewCredentials())
	conn, err := grpc.NewClient(stockServiceURL, dialOptions)
	if err != nil {
		return nil, err
	}

	client := pb.NewProductServiceClient(conn)

	return &ProductServiceClient{
		Client: client,
		conn:   conn,
	}, nil
}

func (c *ProductServiceClient) Close() {

	if c.conn != nil {
		if err := c.conn.Close(); err != nil {
			return
		}
	}
}
