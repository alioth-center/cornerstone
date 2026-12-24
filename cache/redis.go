package cache

import (
	"context"
	"errors"

	"github.com/alioth-center/cornerstone/utils/values"
	"github.com/redis/go-redis/v9"
)

type redisCache struct {
	conn *redis.Client
}

func (r *redisCache) Conn() *redis.Client {
	return r.conn
}

func (r *redisCache) Close() error {
	return r.conn.Close()
}

// NewRedisCache creates a new redis cache instance with the given option
func NewRedisCache(option Option) (c Cache, err error) {
	client := redis.NewClient(&redis.Options{
		Addr:         option.Address,
		Password:     option.Password,
		DB:           option.DB,
		PoolSize:     option.PoolSize,
		MinIdleConns: option.MinIdleConns,
		MaxRetries:   option.MaxRetries,
		DialTimeout:  option.DialTimeout,
		ReadTimeout:  option.ReadTimeout,
		WriteTimeout: option.WriteTimeout,
	})
	if client == nil {
		return nil, errors.New("redis client is nil")
	}
	if err = client.Ping(context.Background()).Err(); err != nil {
		values.IgnoreError(client.Close())

		return nil, err
	}

	return &redisCache{conn: client}, nil
}
