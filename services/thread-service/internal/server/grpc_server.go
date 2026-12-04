package server

import (
	"fmt"
	"log"
	"net"
	"time"

	pb "github.com/Acad600-TPA/WEB-VM-242/services/thread-service/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func StartGRPCServer(port string, threadHandler pb.ThreadServiceServer) (*grpc.Server, error) {
	address := fmt.Sprintf(":%s", port)
	lis, err := net.Listen("tcp", address)
	if err != nil {
		log.Printf("ERROR: Failed to listen on port %s: %v", port, err)
		return nil, fmt.Errorf("failed to listen: %w", err)
	}

	grpcServer := grpc.NewServer()

	pb.RegisterThreadServiceServer(grpcServer, threadHandler)
	log.Printf("gRPC server registered ThreadService")

	reflection.Register(grpcServer)
	log.Printf("gRPC reflection registered")
	log.Printf("Starting gRPC server for Thread Service on %s", address)
	go func() {
		if err := grpcServer.Serve(lis); err != nil {

			if err != grpc.ErrServerStopped {
				log.Fatalf("FATAL: gRPC server failed to serve: %v", err)
			} else {
				log.Println("gRPC server stopped serving normally.")
			}
		}
	}()

	time.Sleep(2 * time.Second)
	log.Println("Thread Service gRPC server is ready to accept connections.")

	return grpcServer, nil
}
