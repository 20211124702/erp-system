package redis

import (
	"context"
	"fmt"

	"erp-backend/pkg/config"

	"github.com/redis/go-redis/v9"
)

var client *redis.Client
var ctx = context.Background()

func Init() {
	host := config.GetString("redis.host")
	port := config.GetString("redis.port")
	password := config.GetString("redis.password")
	db := config.GetInt("redis.db")

	client = redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%s", host, port),
		Password: password,
		DB:       db,
	})

	// Redis连接改为可选，不影响主服务启动
	if err := client.Ping(ctx).Err(); err != nil {
		fmt.Printf("Warning: failed to connect redis: %v\n", err)
		fmt.Println("Warning: Redis is optional, continuing without cache...")
		client = nil
	} else {
		fmt.Println("Redis connected successfully")
	}
}

func GetClient() *redis.Client {
	return client
}
