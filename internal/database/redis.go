package database

import (
	"context"
	"finalProject/internal/config"
	"fmt"
	"log"

	"github.com/redis/go-redis/v9"
)

var Redis *redis.Client

func ConnectRedis(cfg config.RedisConfig) *redis.Client {
	Redis = redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%s", cfg.Host, cfg.Port),
		Password: cfg.Password,
		DB:       cfg.DB,
	})

	if err := Redis.Ping(context.Background()).Err(); err != nil {
		log.Println("Redis is not connected:", err)
		return Redis
	}
	log.Println("Redis is connected")
	return Redis
}
