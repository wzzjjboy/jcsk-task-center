package database

import (
	"context"
	"fmt"
	"time"

	"task-center/internal/config"

	"github.com/redis/go-redis/v9"
	"github.com/zeromicro/go-zero/core/logx"
)

// RedisConnection Redis连接管理器
type RedisConnection struct {
	client *redis.Client
	config config.RedisConfig
}

// NewRedisConnection 创建Redis连接
func NewRedisConnection(cfg config.RedisConfig) (*RedisConnection, error) {
	client := redis.NewClient(&redis.Options{
		Addr:         cfg.Addr,
		Password:     cfg.Password,
		DB:           cfg.DB,
		PoolSize:     cfg.PoolSize,
		MinIdleConns: cfg.MinIdleConns,
		DialTimeout:  cfg.DialTimeout,
		ReadTimeout:  cfg.ReadTimeout,
		WriteTimeout: cfg.WriteTimeout,
	})

	// 测试连接
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		client.Close()
		return nil, fmt.Errorf("failed to ping Redis: %w", err)
	}

	logx.Infof("Redis connection established successfully")
	return &RedisConnection{
		client: client,
		config: cfg,
	}, nil
}

// GetClient 获取Redis客户端
func (r *RedisConnection) GetClient() *redis.Client {
	return r.client
}

// Close 关闭Redis连接
func (r *RedisConnection) Close() error {
	if r.client != nil {
		logx.Info("Closing Redis connection")
		return r.client.Close()
	}
	return nil
}

// Ping 检查Redis连接状态
func (r *RedisConnection) Ping(ctx context.Context) error {
	return r.client.Ping(ctx).Err()
}

// IsHealthy 检查Redis是否健康
func (r *RedisConnection) IsHealthy() bool {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := r.client.Ping(ctx).Err(); err != nil {
		logx.Errorf("Redis health check failed: %v", err)
		return false
	}

	return true
}

// GetInfo 获取Redis信息
func (r *RedisConnection) GetInfo(ctx context.Context) (map[string]interface{}, error) {
	info, err := r.client.Info(ctx).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to get Redis info: %w", err)
	}

	stats := r.client.PoolStats()
	
	return map[string]interface{}{
		"addr":            r.config.Addr,
		"db":              r.config.DB,
		"pool_size":       r.config.PoolSize,
		"min_idle_conns":  r.config.MinIdleConns,
		"hits":            stats.Hits,
		"misses":          stats.Misses,
		"timeouts":        stats.Timeouts,
		"total_conns":     stats.TotalConns,
		"idle_conns":      stats.IdleConns,
		"stale_conns":     stats.StaleConns,
		"info":            info,
	}, nil
}

// Set 设置键值对
func (r *RedisConnection) Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error {
	return r.client.Set(ctx, key, value, expiration).Err()
}

// Get 获取值
func (r *RedisConnection) Get(ctx context.Context, key string) (string, error) {
	return r.client.Get(ctx, key).Result()
}

// Del 删除键
func (r *RedisConnection) Del(ctx context.Context, keys ...string) error {
	return r.client.Del(ctx, keys...).Err()
}

// Exists 检查键是否存在
func (r *RedisConnection) Exists(ctx context.Context, keys ...string) (int64, error) {
	return r.client.Exists(ctx, keys...).Result()
}

// TTL 获取键的过期时间
func (r *RedisConnection) TTL(ctx context.Context, key string) (time.Duration, error) {
	return r.client.TTL(ctx, key).Result()
}

// Keys 获取匹配模式的键
func (r *RedisConnection) Keys(ctx context.Context, pattern string) ([]string, error) {
	return r.client.Keys(ctx, pattern).Result()
}

// FlushDB 清空当前数据库
func (r *RedisConnection) FlushDB(ctx context.Context) error {
	return r.client.FlushDB(ctx).Err()
}

// GetConnectionInfo 获取连接信息
func (r *RedisConnection) GetConnectionInfo() map[string]interface{} {
	stats := r.client.PoolStats()
	return map[string]interface{}{
		"addr":           r.config.Addr,
		"db":             r.config.DB,
		"pool_size":      r.config.PoolSize,
		"min_idle_conns": r.config.MinIdleConns,
		"hits":           stats.Hits,
		"misses":         stats.Misses,
		"timeouts":       stats.Timeouts,
		"total_conns":    stats.TotalConns,
		"idle_conns":     stats.IdleConns,
		"stale_conns":    stats.StaleConns,
	}
}
