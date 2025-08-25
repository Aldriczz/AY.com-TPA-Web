package handlers

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/redis/go-redis/v9"
)

type RedisService struct {
	client *redis.Client
	ctx    context.Context
}

func NewRedisService(addr, password string, db int) *RedisService {
	rdb := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: password,
		DB:       db,
	})

	err := rdb.FlushAll(context.Background()).Err()
	if err != nil {
		log.Fatalf("Failed to flush Redis database: %v", err)
	}

	return &RedisService{
		client: rdb,
		ctx:    context.Background(),
	}
}

func (r *RedisService) Set(key string, value interface{}, expiration time.Duration) error {
	return r.client.Set(r.ctx, key, value, expiration).Err()
}

func (r *RedisService) Get(key string) (string, error) {
	return r.client.Get(r.ctx, key).Result()
}

func (r *RedisService) Del(keys ...string) error {
	return r.client.Del(r.ctx, keys...).Err()
}

func (r *RedisService) Exists(key string) (bool, error) {
	if r.client == nil {
		return false, fmt.Errorf("redis client is not initialized")
	}
	res, err := r.client.Exists(r.ctx, key).Result()
	if err != nil {
		return false, err
	}
	return res > 0, nil
}
