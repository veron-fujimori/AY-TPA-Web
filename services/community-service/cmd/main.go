package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/Acad600-TPA/WEB-VM-242/services/community-service/config"
	"github.com/Acad600-TPA/WEB-VM-242/services/community-service/internal/database"
	"github.com/Acad600-TPA/WEB-VM-242/services/community-service/internal/handler"
	"github.com/Acad600-TPA/WEB-VM-242/services/community-service/internal/repository"
	"github.com/Acad600-TPA/WEB-VM-242/services/community-service/server"
)

func main() {
	log.SetFlags(log.LstdFlags | log.Lshortfile)
	log.Println("Initializing Community Service...")

	cfg := config.NewConfig()

	db, err := database.InitDB(cfg.DatabaseDSN)
	if err != nil {
		log.Fatalf("FATAL: DB Init failed: %v", err)
	}
	log.Println("GORM DB initialized successfully.")
	if err := database.Migrate(db); err != nil {
		log.Fatalf("FATAL: Database migration failed: %v", err)
	}
	database.Seed(db)

	communityRepo := repository.NewCommunityRepository(db)
	communityMemberRepo := repository.NewCommunityMemberRepository(db)
	communityCategoryRepo := repository.NewCommunityCategoryRepository(db)
	communityHandler := handler.NewCommunityHandler(communityRepo, communityMemberRepo, communityCategoryRepo)

	grpcServer, err := server.StartGRPCServer(cfg.ServerPort, communityHandler)
	if err != nil {
		log.Fatalf("FATAL: Could not start gRPC server: %v", err)
	}

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	sig := <-quit
	log.Printf("Received signal %v. Shutting down gracefully...", sig)

	grpcServer.GracefulStop()
	log.Println("gRPC server stopped.")

	log.Println("Community Service shut down completed.")
}
