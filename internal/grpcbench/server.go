package grpcbench

import (
	"context"
	"hriqueXimenes/mba_usp/internal/pingpb"
	"log"
	"net"
	"time"

	"google.golang.org/grpc"
)

type TestServer struct {
	srv *grpc.Server
	lis net.Listener
}

// Implementa o serviço definido no proto
type server struct {
	pingpb.UnimplementedPingServiceServer
}

func (s *server) Ping(ctx context.Context, req *pingpb.PingRequest) (*pingpb.PingResponse, error) {
	return &pingpb.PingResponse{
		Message: "ok",
	}, nil
}

func StartServer(addr string) *TestServer {
	lis, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	grpcServer := grpc.NewServer()

	// Registra o serviço
	pingpb.RegisterPingServiceServer(grpcServer, &server{})

	go func() {
		if err := grpcServer.Serve(lis); err != nil {
			log.Fatalf("gRPC server error: %v", err)
		}
	}()

	// mesmo padrão do HTTP
	time.Sleep(100 * time.Millisecond)

	return &TestServer{
		srv: grpcServer,
		lis: lis,
	}
}

func (s *TestServer) Shutdown() {
	done := make(chan struct{})

	go func() {
		s.srv.GracefulStop()
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(5 * time.Second):
		s.srv.Stop()
	}
}
