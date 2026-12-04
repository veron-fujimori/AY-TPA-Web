package main

import (
	"os"
	"os/signal"
	"syscall"

	"github.com/Acad600-TPA/WEB-VM-242/services/user-service/config"
	"github.com/Acad600-TPA/WEB-VM-242/services/user-service/internal/database"
	"github.com/Acad600-TPA/WEB-VM-242/services/user-service/internal/handler"
	"github.com/Acad600-TPA/WEB-VM-242/services/user-service/internal/redis"
	"github.com/Acad600-TPA/WEB-VM-242/services/user-service/internal/repository"
	"github.com/Acad600-TPA/WEB-VM-242/services/user-service/internal/server"
	"github.com/sirupsen/logrus"
)

func main() {
	// Initialize logger first
	config.InitLogger()

	config.LogStartup("user-service", "starting", logrus.Fields{
		"version": "1.0.0",
	})

	cfg := config.NewConfig()

	db, err := database.InitDB(cfg.DatabaseDSN)
	if err != nil {
		config.LogFatal("database_initialization_failed", logrus.Fields{
			"error": err.Error(),
			"dsn":   cfg.DatabaseDSN,
		})
	}
	config.LogStartup("database", "success", logrus.Fields{
		"driver": "postgres",
	})

	database.Migrate(db)
	database.Seed(db)

	redisClient, err := redis.InitRedis(&cfg.Redis)
	if err != nil {
		config.LogWarn("redis_initialization_failed", logrus.Fields{
			"error":   err.Error(),
			"message": "Redis features will be disabled",
		})
	} else {
		config.LogStartup("redis", "success", logrus.Fields{
			"addr": cfg.Redis.Addr,
			"db":   cfg.Redis.DB,
		})
		defer func() {
			config.LogInfo("closing_redis_connection", nil)
			if err := redisClient.Close(); err != nil {
				config.LogError(err, nil, "redis_connection_close_failed")
			} else {
				config.LogInfo("redis_connection_closed", nil)
			}
		}()
	}
	userRepo := repository.NewUserRepository(db)
	followRepo := repository.NewFollowRepository(db)
	premiumRequestRepo := repository.NewPremiumRequestRepository(db)
	blockRepo := repository.NewBlockRepository(db)
	reportRepo := repository.NewReportRepository(db)

	config.LogInfo("repositories_initialized", logrus.Fields{
		"repositories": []string{"user", "follow", "premium_request", "block", "report"},
	})

	userHandler := handler.NewUserHandler(userRepo, followRepo, premiumRequestRepo, blockRepo, reportRepo, cfg, redisClient)

	grpcServer, err := server.StartGRPCServer(cfg.ServerPort, userHandler)
	if err != nil {
		config.LogFatal("grpc_server_start_failed", logrus.Fields{
			"error": err.Error(),
			"port":  cfg.ServerPort,
		})
	}

	config.LogStartup("grpc_server", "success", logrus.Fields{
		"port": cfg.ServerPort,
	})

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	sig := <-quit

	config.LogInfo("shutdown_signal_received", logrus.Fields{
		"signal": sig.String(),
	})

	grpcServer.GracefulStop()
	config.LogInfo("grpc_server_stopped", nil)

	config.LogInfo("user_service_shutdown_completed", nil)
}
