package grpc_clients

import (
	pb "rps-microservices/shared/proto/stock_product"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type StockProductServiceClient struct {
	Client pb.StockProductServiceClient
	conn   *grpc.ClientConn
}

func NewStockProductServiceClient() (*StockProductServiceClient, error) {

	dialOptions := grpc.WithTransportCredentials(insecure.NewCredentials())
	conn, err := grpc.NewClient(stockServiceURL, dialOptions)
	if err != nil {
		return nil, err
	}

	client := pb.NewStockProductServiceClient(conn)

	return &StockProductServiceClient{
		Client: client,
		conn:   conn,
	}, nil
}

func (c *StockProductServiceClient) Close() {

	if c.conn != nil {
		if err := c.conn.Close(); err != nil {
			return
		}
	}
}
