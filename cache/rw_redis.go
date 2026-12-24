package cache

import (
	"context"
	"errors"

	"github.com/alioth-center/cornerstone/utils/values"
	"github.com/redis/go-redis/v9"
	"golang.org/x/sync/errgroup"
)

type rwRedisCache struct {
	readConn  *redis.Client
	writeConn *redis.Client
}

func (r *rwRedisCache) ReadConn() *redis.Client {
	return r.readConn
}

func (r *rwRedisCache) WriteConn() *redis.Client {
	return r.writeConn
}

func (r *rwRedisCache) Close() error {
	eg := errgroup.Group{}
	eg.Go(func() error { return r.readConn.Close() })
	eg.Go(func() error { return r.writeConn.Close() })

	return eg.Wait()
}

// NewRWRedisCache creates a new redis cache instance with read/write separation
func NewRWRedisCache(readOption, writeOption Option) (c RWCache, err error) {
	eg := errgroup.Group{}
	var readConn, writeConn *redis.Client
	eg.Go(func() error {
		readConn = redis.NewClient(&redis.Options{
			Addr:         readOption.Address,
			Password:     readOption.Password,
			DB:           readOption.DB,
			PoolSize:     readOption.PoolSize,
			MinIdleConns: readOption.MinIdleConns,
			MaxRetries:   readOption.MaxRetries,
			DialTimeout:  readOption.DialTimeout,
			ReadTimeout:  readOption.ReadTimeout,
			WriteTimeout: readOption.WriteTimeout,
		})
		if readConn == nil {
			return errors.New("readConn is nil")
		}

		return readConn.Ping(context.Background()).Err()
	})
	eg.Go(func() error {
		writeConn = redis.NewClient(&redis.Options{
			Addr:         writeOption.Address,
			Password:     writeOption.Password,
			DB:           writeOption.DB,
			PoolSize:     writeOption.PoolSize,
			MinIdleConns: writeOption.MinIdleConns,
			MaxRetries:   writeOption.MaxRetries,
			DialTimeout:  writeOption.DialTimeout,
			ReadTimeout:  writeOption.ReadTimeout,
			WriteTimeout: writeOption.WriteTimeout,
		})
		if writeConn == nil {
			return errors.New("writeConn is nil")
		}

		return writeConn.Ping(context.Background()).Err()
	})
	if err = eg.Wait(); err != nil {
		if readConn != nil {
			values.IgnoreError(readConn.Close())
		}
		if writeConn != nil {
			values.IgnoreError(writeConn.Close())
		}

		return nil, err
	}

	return &rwRedisCache{readConn: readConn, writeConn: writeConn}, nil
}
