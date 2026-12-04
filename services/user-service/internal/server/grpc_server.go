package server

import (
	"fmt"
	"log"
	"net"
	"time"

	pb "github.com/Acad600-TPA/WEB-VM-242/services/user-service/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func StartGRPCServer(port string, userHandler pb.UserServiceServer) (*grpc.Server, error) {
	if port == "" {
		log.Println("INFO: SERVER_PORT not set, using default port 9002")
		port = "9002"
	}

	listenAddr := fmt.Sprintf(":%s", port)
	lis, err := net.Listen("tcp", listenAddr)
	if err != nil {
		return nil, fmt.Errorf("failed to listen on %s: %w", listenAddr, err)
	}
	log.Printf("gRPC server attempting to listen on %s...", listenAddr)

	grpcServer := grpc.NewServer()

	if userHandler == nil {
		lis.Close()
		return nil, fmt.Errorf("userHandler cannot be nil when starting gRPC server")
	}

	pb.RegisterUserServiceServer(grpcServer, userHandler)
	log.Println("User Service registered with gRPC server.")

	reflection.Register(grpcServer)
	log.Println("gRPC reflection service registered.")

	go func() {
		log.Printf("User Service gRPC server started, listening on %s.", lis.Addr().String())
		if err := grpcServer.Serve(lis); err != nil {
			log.Printf("gRPC server Serve() error: %v", err)
		}
		log.Println("gRPC server stopped serving.")
	}()

	time.Sleep(2 * time.Second)
	log.Println("gRPC server is ready to accept connections.")

	return grpcServer, nil
}
