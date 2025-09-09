package cache

import (
	"context"
	"encoding/json"
	"os"
	"time"

	"github.com/go-redis/redis/v8"
)

// RedisClient wraps the Redis client for caching operations
type RedisClient struct {
	client *redis.Client
}

// NewRedisClient creates a new Redis client
func NewRedisClient() (*RedisClient, error) {
	// Get Redis connection details from environment variables
	addr := os.Getenv("REDIS_ADDR")
	if addr == "" {
		addr = "localhost:6379"
	}

	password := os.Getenv("REDIS_PASSWORD")
	db := 0

	// Create Redis client
	client := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: password,
		DB:       db,
	})

	// Test connection
	ctx := context.Background()
	if err := client.Ping(ctx).Err(); err != nil {
		return nil, err
	}

	return &RedisClient{
		client: client,
	}, nil
}

// Set stores a value in the cache with an expiration time
func (r *RedisClient) Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error {
	// Convert value to JSON
	jsonValue, err := json.Marshal(value)
	if err != nil {
		return err
	}

	// Store in Redis
	return r.client.Set(ctx, key, jsonValue, expiration).Err()
}

// Get retrieves a value from the cache
func (r *RedisClient) Get(ctx context.Context, key string, dest interface{}) error {
	// Get from Redis
	val, err := r.client.Get(ctx, key).Result()
	if err != nil {
		return err
	}

	// Parse JSON
	return json.Unmarshal([]byte(val), dest)
}

// Delete removes a value from the cache
func (r *RedisClient) Delete(ctx context.Context, key string) error {
	return r.client.Del(ctx, key).Err()
}

// Close closes the Redis client connection
func (r *RedisClient) Close() error {
	return r.client.Close()
}