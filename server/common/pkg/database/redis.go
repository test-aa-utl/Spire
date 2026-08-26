package database

import (
	"context"
	"fmt"
	"time"

	"github.com/go-redis/redis/v8"
	configs "github.com/test-aa-utl/Spire/common/configs"
	"github.com/test-aa-utl/Spire/common/pkg/logger"
)

var RedisClient *redis.Client
var Ctx = context.Background()

func InitRedis() {
	cfg := configs.AppConfig.Redis
	RedisClient = redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%s", cfg.Host, cfg.Port),
		Password: cfg.Password,
		DB:       cfg.DB,
	})

	_, err := RedisClient.Ping(Ctx).Result()
	if err != nil {
		logger.Error("Redis 连接失败，服务将继续运行，但缓存功能不可用", "host", cfg.Host, "error", err)
		RedisClient = nil
		return
	}

	logger.Info("Redis 连接成功", "host", cfg.Host)
}

// StoreRefreshToken 存储 RefreshToken 到 Redis。如果 Redis 不可用则返回 nil。
func StoreRefreshToken(userID uint, refreshToken string, expiration time.Duration) error {
	if RedisClient == nil {
		logger.Warn("Redis 不可用，跳过存储 refresh_token", "user_id", userID)
		return nil
	}
	key := fmt.Sprintf("refresh_token:%d", userID)
	return RedisClient.Set(Ctx, key, refreshToken, expiration).Err()
}

// GetRefreshToken 从 Redis 获取 RefreshToken。如果 Redis 不可用则返回错误。
func GetRefreshToken(userID uint) (string, error) {
	if RedisClient == nil {
		logger.Warn("Redis 不可用，无法获取 refresh_token", "user_id", userID)
		return "", fmt.Errorf("redis 不可用")
	}
	key := fmt.Sprintf("refresh_token:%d", userID)
	return RedisClient.Get(Ctx, key).Result()
}

// DeleteRefreshToken 从 Redis 删除 RefreshToken。如果 Redis 不可用则返回 nil。
func DeleteRefreshToken(userID uint) error {
	if RedisClient == nil {
		logger.Warn("Redis 不可用，跳过删除 refresh_token", "user_id", userID)
		return nil
	}
	key := fmt.Sprintf("refresh_token:%d", userID)
	return RedisClient.Del(Ctx, key).Err()
}
