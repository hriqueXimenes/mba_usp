package grpcbench

import (
	"context"

	"hriqueXimenes/mba_usp/internal/pingpb"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type Client struct {
	conn   *grpc.ClientConn
	client pingpb.PingServiceClient
}

func NewClient(addr string) *Client {
	conn, err := grpc.Dial(
		addr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		panic(err)
	}

	return &Client{
		conn:   conn,
		client: pingpb.NewPingServiceClient(conn),
	}
}

func (c *Client) Call(ctx context.Context) error {
	_, err := c.client.Ping(ctx, &pingpb.PingRequest{
		Message: "ping",
	})
	return err
}

func (c *Client) Close() {
	_ = c.conn.Close()
}
