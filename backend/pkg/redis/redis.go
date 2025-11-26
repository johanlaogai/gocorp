package redis

import (
	"context"
	"fmt"
	"time"

	"b2b-website/internal/config"

	"github.com/go-redis/redis/v8"
)

var Client *redis.Client
var Ctx = context.Background()

// InitRedis 初始化Redis连接
func InitRedis(cfg *config.RedisConfig) (*redis.Client, error) {
	client := redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%s", cfg.Host, cfg.Port),
		Password: cfg.Password,
		DB:       cfg.DB,
	})

	// 测试连接
	_, err := client.Ping(Ctx).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to connect redis: %w", err)
	}

	Client = client
	return client, nil
}

// Set 设置缓存
func Set(key string, value interface{}, expiration time.Duration) error {
	return Client.Set(Ctx, key, value, expiration).Err()
}

// Get 获取缓存
func Get(key string) (string, error) {
	return Client.Get(Ctx, key).Result()
}

// Del 删除缓存
func Del(keys ...string) error {
	return Client.Del(Ctx, keys...).Err()
}

// Exists 检查键是否存在
func Exists(key string) bool {
	result, _ := Client.Exists(Ctx, key).Result()
	return result > 0
}

// Incr 自增
func Incr(key string) (int64, error) {
	return Client.Incr(Ctx, key).Result()
}

// SetNX 设置（如果不存在）
func SetNX(key string, value interface{}, expiration time.Duration) (bool, error) {
	return Client.SetNX(Ctx, key, value, expiration).Result()
}
