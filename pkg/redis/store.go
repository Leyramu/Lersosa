package redis

import (
	"context"
	"fmt"
	"time"

	goRedis "github.com/redis/go-redis/v9"
)

// Store 提供基于 Redis 的通用字符串键值存储能力。
type Store struct {
	client goRedis.Cmdable
}

// NewStore 创建 Redis 存储适配器。
func NewStore(client goRedis.Cmdable) *Store {
	return &Store{client: client}
}

// Get 获取字符串值。
func (store *Store) Get(ctx context.Context, key string) (string, bool, error) {
	if store == nil || store.client == nil {
		return "", false, nil
	}
	result, err := store.client.Get(ctx, key).Result()
	if err == goRedis.Nil {
		return "", false, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("redis get %s: %w", key, err)
	}
	return result, true, nil
}

// SetIfAbsent 仅当键不存在时写入字符串值。
func (store *Store) SetIfAbsent(ctx context.Context, key, value string, ttl time.Duration) (bool, error) {
	if store == nil || store.client == nil {
		return false, nil
	}
	locked, err := store.client.SetNX(ctx, key, value, ttl).Result()
	if err != nil {
		return false, fmt.Errorf("redis setnx %s: %w", key, err)
	}
	return locked, nil
}

// Set 写入字符串值。
func (store *Store) Set(ctx context.Context, key, value string, ttl time.Duration) error {
	if store == nil || store.client == nil {
		return nil
	}
	if err := store.client.Set(ctx, key, value, ttl).Err(); err != nil {
		return fmt.Errorf("redis set %s: %w", key, err)
	}
	return nil
}

// Delete 删除键。
func (store *Store) Delete(ctx context.Context, key string) error {
	if store == nil || store.client == nil {
		return nil
	}
	if err := store.client.Del(ctx, key).Err(); err != nil {
		return fmt.Errorf("redis delete %s: %w", key, err)
	}
	return nil
}
