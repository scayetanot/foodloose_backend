package redis

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/redis/go-redis/v9"
)

var client *redis.Client
var ctx = context.Background()

// Connect establishes a connection to Redis
func Connect(redisURL string) (*redis.Client, error) {
	opt, err := redis.ParseURL(redisURL)
	if err != nil {
		return nil, fmt.Errorf("failed to parse Redis URL: %w", err)
	}

	client = redis.NewClient(opt)

	// Test connection
	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("failed to connect to Redis: %w", err)
	}

	log.Println("Redis connection established")
	return client, nil
}

// GetClient returns the Redis client instance
func GetClient() *redis.Client {
	return client
}

// Close closes the Redis connection
func Close() error {
	if client != nil {
		return client.Close()
	}
	return nil
}

// Set sets a key-value pair with expiration
func Set(key string, value interface{}, expiration time.Duration) error {
	return client.Set(ctx, key, value, expiration).Err()
}

// Get retrieves a value by key
func Get(key string) (string, error) {
	return client.Get(ctx, key).Result()
}

// Delete deletes a key
func Delete(key string) error {
	return client.Del(ctx, key).Err()
}

// Exists checks if a key exists
func Exists(key string) (bool, error) {
	result, err := client.Exists(ctx, key).Result()
	return result > 0, err
}

// Increment increments a counter
func Increment(key string) (int64, error) {
	return client.Incr(ctx, key).Result()
}

// Expire sets expiration on a key
func Expire(key string, expiration time.Duration) error {
	return client.Expire(ctx, key, expiration).Err()
}

// ZAdd adds a member to a sorted set
func ZAdd(key string, score float64, member interface{}) error {
	return client.ZAdd(ctx, key, redis.Z{
		Score:  score,
		Member: member,
	}).Err()
}

// ZRevRange retrieves members from a sorted set in reverse order
func ZRevRange(key string, start, stop int64) ([]string, error) {
	return client.ZRevRange(ctx, key, start, stop).Result()
}

// ZRemRangeByScore removes members from a sorted set by score range
func ZRemRangeByScore(key string, min, max string) error {
	return client.ZRemRangeByScore(ctx, key, min, max).Err()
}

// SAdd adds members to a set
func SAdd(key string, members ...interface{}) error {
	return client.SAdd(ctx, key, members...).Err()
}

// SMembers retrieves all members of a set
func SMembers(key string) ([]string, error) {
	return client.SMembers(ctx, key).Result()
}

// SIsMember checks if a member exists in a set
func SIsMember(key string, member interface{}) (bool, error) {
	return client.SIsMember(ctx, key, member).Result()
}

// SRem removes members from a set
func SRem(key string, members ...interface{}) error {
	return client.SRem(ctx, key, members...).Err()
}

// HSet sets a field in a hash
func HSet(key string, field string, value interface{}) error {
	return client.HSet(ctx, key, field, value).Err()
}

// HGet retrieves a field from a hash
func HGet(key string, field string) (string, error) {
	return client.HGet(ctx, key, field).Result()
}

// HGetAll retrieves all fields from a hash
func HGetAll(key string) (map[string]string, error) {
	return client.HGetAll(ctx, key).Result()
}

// HDel deletes fields from a hash
func HDel(key string, fields ...string) error {
	return client.HDel(ctx, key, fields...).Err()
}

