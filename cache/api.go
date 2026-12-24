package cache

import (
	"github.com/redis/go-redis/v9"
)

type RWCache interface {
	// ReadConn returns a redis.Client read only connection
	ReadConn() *redis.Client

	// WriteConn returns a redis.Client read and write connection
	WriteConn() *redis.Client

	// Close closes the cache connection
	Close() error
}

type Cache interface {
	// Conn returns a readable and writable redis.Client connection
	Conn() *redis.Client

	// Close closes the cache connection
	Close() error
}
