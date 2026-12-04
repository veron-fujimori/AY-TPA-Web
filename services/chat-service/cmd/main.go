package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/Acad600-TPA/WEB-VM-242/services/chat-service/config"
	"github.com/Acad600-TPA/WEB-VM-242/services/chat-service/internal/database"
	"github.com/Acad600-TPA/WEB-VM-242/services/chat-service/internal/handler"
	"github.com/Acad600-TPA/WEB-VM-242/services/chat-service/internal/repository"
	"github.com/Acad600-TPA/WEB-VM-242/services/chat-service/internal/server"
)

func main() {
	config.LoadConfig()

	database.InitDB()

	chatRepo := repository.NewChatRepository(database.DB)
	messageRepo := repository.NewMessageRepository(database.DB)

	wsManager := handler.NewWebSocketManager()
	go wsManager.Run()

	go server.StartWebSocketServer(wsManager)

	log.Println("Starting Chat Service...")
	grpcServer, err := server.StartGRPCServer(chatRepo, messageRepo, wsManager)
	if err != nil {
		log.Fatalf("Failed to start gRPC server: %v", err)
	}

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	sig := <-quit
	log.Printf("Received signal %v. Shutting down gracefully...", sig)

	grpcServer.GracefulStop()
	log.Println("gRPC server stopped.")

	log.Println("Chat Service shut down completed.")
}
