package redis

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/Acad600-TPA/WEB-VM-242/services/thread-service/config"
	"github.com/go-redis/redis/v8"
)

func InitRedis(cfg *config.Config) (*redis.Client, error) {
	log.Println("Thread Service: Connecting to Redis...")
	if cfg.RedisAddr == "" {
		log.Println("Thread Service: Redis address not configured. Skipping Redis initialization.")
		return nil, nil
	}

	rdb := redis.NewClient(&redis.Options{
		Addr:     cfg.RedisAddr,
		Password: cfg.RedisPassword,
		DB:       cfg.RedisDB,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := rdb.Ping(ctx).Result()
	if err != nil {
		log.Printf("ERROR: Thread Service failed to connect to Redis at %s: %v", cfg.RedisAddr, err)

		return nil, fmt.Errorf("koneksi Redis gagal: %w", err)
	}

	log.Printf("Thread Service: Successfully connected to Redis at %s (DB %d)", cfg.RedisAddr, cfg.RedisDB)
	return rdb, nil
}
