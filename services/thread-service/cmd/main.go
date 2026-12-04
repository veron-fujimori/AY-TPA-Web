package main

import (
	"os"
	"os/signal"
	"syscall"

	"github.com/Acad600-TPA/WEB-VM-242/services/thread-service/config"
	"github.com/Acad600-TPA/WEB-VM-242/services/thread-service/internal/database"
	"github.com/Acad600-TPA/WEB-VM-242/services/thread-service/internal/handler"
	"github.com/Acad600-TPA/WEB-VM-242/services/thread-service/internal/repository"
	"github.com/Acad600-TPA/WEB-VM-242/services/thread-service/internal/server"
	redisClient "github.com/go-redis/redis/v8"
	"github.com/sirupsen/logrus"
)

func main() {
	// Initialize logger first
	config.InitLogger()

	config.LogStartup("thread-service", "starting", logrus.Fields{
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

	var rdb *redisClient.Client
	// rdb, err = redis.InitRedis(cfg)
	// if err != nil {
	// 	config.LogWarn("redis_initialization_failed", logrus.Fields{
	// 		"error": err.Error(),
	// 		"message": "Service will run without caching",
	// 	})
	// 	rdb = nil
	// }
	rdb = nil
	config.LogInfo("redis_disabled", logrus.Fields{
		"message": "Service running without Redis caching",
	})

	if err := database.Migrate(db); err != nil {
		config.LogFatal("database_migration_failed", logrus.Fields{
			"error": err.Error(),
		})
	}
	database.Seed(db)
	threadRepo := repository.NewThreadRepository(db, rdb)
	categoryRepo := repository.NewCategoryRepository(db, rdb)
	pollRepo := repository.NewPollRepository(db, rdb)

	config.LogInfo("repositories_initialized", logrus.Fields{
		"repositories": []string{"thread", "category", "poll"},
	})

	threadHandler := handler.NewThreadHandler(threadRepo, categoryRepo, pollRepo)
	config.LogInfo("grpc_handler_initialized", logrus.Fields{
		"handler": "thread_handler",
	})

	grpcServer, err := server.StartGRPCServer(cfg.ServerPort, threadHandler)
	if err != nil {
		config.LogFatal("grpc_server_start_failed", logrus.Fields{
			"error": err.Error(),
			"port":  cfg.ServerPort,
		})
	}

	config.LogStartup("grpc_server", "success", logrus.Fields{
		"port": cfg.ServerPort,
	})

	// threadScheduler := scheduler.NewThreadScheduler(threadRepo)
	// threadScheduler.Start()
	// config.LogInfo("scheduler_worker_started", logrus.Fields{
	// 	"scheduler": "thread_scheduler",
	// })

	// pollCloser := scheduler.NewPollCloserWorker(pollRepo)
	// pollCloser.Start()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	sig := <-quit

	config.LogInfo("shutdown_signal_received", logrus.Fields{
		"signal": sig.String(),
	})

	// pollCloser.Stop()
	// threadScheduler.Stop()

	grpcServer.GracefulStop()
	config.LogInfo("grpc_server_stopped", nil)

	if rdb != nil {
		if err := rdb.Close(); err != nil {
			config.LogError(err, nil, "redis_connection_close_failed")
		} else {
			config.LogInfo("redis_connection_closed", nil)
		}
	}

	config.LogInfo("thread_service_shutdown_completed", nil)
}
