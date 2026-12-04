package redis

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/Acad600-TPA/WEB-VM-242/services/user-service/config"
	"github.com/go-redis/redis/v8"
)

func InitRedis(cfg *config.RedisConfig) (*redis.Client, error) {
	if cfg == nil || cfg.Addr == "" || cfg.Addr == ":" {
		log.Println("INFO: Redis address not configured or invalid, skipping Redis connection.")
		return nil, nil
	}

	log.Printf("Connecting to Redis at %s (DB: %d)...", cfg.Addr, cfg.DB)
	redisClient := redis.NewClient(&redis.Options{
		Addr:     cfg.Addr,
		Password: cfg.Password,
		DB:       cfg.DB,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if status := redisClient.Ping(ctx); status.Err() != nil {
		pingErr := status.Err()
		log.Printf("WARNING: Could not connect to Redis server at %s (DB: %d): %v. Disabling Redis client.", cfg.Addr, cfg.DB, pingErr)

		if closeErr := redisClient.Close(); closeErr != nil {
			log.Printf("Error closing failed Redis client after ping failure: %v", closeErr)
		}
		return nil, fmt.Errorf("redis connection ping failed: %w", pingErr)
	}

	log.Println("Redis connection successful.")
	return redisClient, nil
}
