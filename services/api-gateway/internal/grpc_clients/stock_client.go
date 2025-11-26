package grpc_clients

import (
	pb "rps-microservices/shared/proto/stock"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type StockServiceClient struct {
	Client pb.StockServiceClient
	conn   *grpc.ClientConn
}

func NewStockServiceClient() (*StockServiceClient, error) {

	dialOptions := grpc.WithTransportCredentials(insecure.NewCredentials())
	conn, err := grpc.NewClient(stockServiceURL, dialOptions)
	if err != nil {
		return nil, err
	}

	client := pb.NewStockServiceClient(conn)

	return &StockServiceClient{
		Client: client,
		conn:   conn,
	}, nil
}

func (c *StockServiceClient) Close() {

	if c.conn != nil {
		if err := c.conn.Close(); err != nil {
			return
		}
	}
}
