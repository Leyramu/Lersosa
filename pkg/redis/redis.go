package redis

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/redis/go-redis/extra/redisotel/v9"
	"github.com/redis/go-redis/v9"
)

// RedisClient Redis 客户端封装.
type RedisClient struct {
	client *redis.Client
	once   sync.Once
	err    error
}

// InitRedisClient 初始化全局 Redis 客户端.
func (r *RedisClient) InitRedisClient(addr, password string, readTimeout, writeTimeout time.Duration) error {
	r.once.Do(func() {
		r.client = redis.NewClient(&redis.Options{
			Addr:         addr,
			Password:     password,
			ReadTimeout:  readTimeout,
			WriteTimeout: writeTimeout,
			DialTimeout:  time.Second * 2,
			PoolSize:     10,
		})

		timeout, cancelFunc := context.WithTimeout(context.Background(), time.Second*2)
		defer cancelFunc()

		r.err = r.client.Ping(timeout).Err()
		if r.err != nil {
			r.err = fmt.Errorf("redis ping %s: %w", addr, r.err)
			return
		}

		// 使用 InstrumentTracing 启用追踪
		if err := redisotel.InstrumentTracing(r.client); err != nil {
			r.err = err
			return
		}

		// 使用 InstrumentMetrics 启用指标
		if err := redisotel.InstrumentMetrics(r.client); err != nil {
			r.err = err
			return
		}
	})

	return r.err
}

// GetRedisClient 获取全局 Redis 客户端.
func (r *RedisClient) GetRedisClient() *redis.Client {
	if r.client == nil {
		panic("Redis 客户端初始化失败")
	}
	return r.client
}

var redisClientSingleton = &RedisClient{}

// InitRedisClient 初始化 Redis 客户端.
func InitRedisClient(addr, password string, readTimeout, writeTimeout time.Duration) error {
	return redisClientSingleton.InitRedisClient(addr, password, readTimeout, writeTimeout)
}

// GetRedisClient 获取 Redis 客户端.
func GetRedisClient() *redis.Client {
	return redisClientSingleton.GetRedisClient()
}
