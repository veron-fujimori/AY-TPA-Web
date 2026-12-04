package server

import (
	"fmt"
	"log"
	"net"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	"github.com/Acad600-TPA/WEB-VM-242/services/chat-service/config"
	"github.com/Acad600-TPA/WEB-VM-242/services/chat-service/internal/domain"
	"github.com/Acad600-TPA/WEB-VM-242/services/chat-service/internal/handler"
	pb "github.com/Acad600-TPA/WEB-VM-242/services/chat-service/proto"
)

func StartGRPCServer(chatRepo domain.ChatRepository, messageRepo domain.MessageRepository, wsManager *handler.WebSocketManager) (*grpc.Server, error) {
	lis, err := net.Listen("tcp", ":"+config.GRPCPort)
	if err != nil {
		log.Printf("Failed to listen on port %s: %v", config.GRPCPort, err)
		return nil, fmt.Errorf("failed to listen: %w", err)
	}

	chatHandler := handler.NewChatHandler(chatRepo, messageRepo, wsManager)

	s := grpc.NewServer()
	pb.RegisterChatServiceServer(s, chatHandler)

	reflection.Register(s)

	log.Printf("gRPC server listening on port %s", config.GRPCPort)
	go func() {
		if err := s.Serve(lis); err != nil {
			if err != grpc.ErrServerStopped {
				log.Fatalf("Failed to serve: %v", err)
			} else {
				log.Println("gRPC server stopped serving normally.")
			}
		}
	}()

	return s, nil
}
