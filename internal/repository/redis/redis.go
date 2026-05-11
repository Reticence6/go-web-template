package redis

import (
	"context"
	"fmt"
	"web_template/internal/config"

	"github.com/redis/go-redis/v9"
)

var rdb *redis.Client

// 初始化连接
func Init(cfg *config.RedisConfig) (err error) {
	rdb = redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%d", cfg.Host, cfg.Port),
		Password: cfg.Password,
		DB:       cfg.DB,
		PoolSize: cfg.PoolSize, // 连接池大小
	})

	_, err = rdb.Ping(context.Background()).Result()
	return
}

func Close() {
	_ = rdb.Close()
}
