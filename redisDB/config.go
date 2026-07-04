package redisdb

import (
	"context"

	"github.com/redis/go-redis/v9"
)

type RedisConn struct {
	RdbClient *redis.Client
	RdbCtx    context.Context
}

func ConnectToRdb() *RedisConn {
	rdb := redis.NewClient(&redis.Options{
		Addr:     "localhost:6379",
		Password: "",
		DB:       0,
		Protocol: 2,
	})

	ctx := context.Background()

	conn := RedisConn{
		RdbClient: rdb,
		RdbCtx:    ctx,
	}

	return &conn
}
