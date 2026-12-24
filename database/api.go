package database

import (
	"context"

	"gorm.io/gorm"
)

type RWDatabase interface {
	// ReadConn returns a gorm.DB read only connection
	ReadConn(ctx context.Context) (db *gorm.DB)

	// WriteConn returns a gorm.DB read and write connection
	WriteConn(ctx context.Context) (db *gorm.DB)

	// Close closes the database connection
	Close() error
}

type Database interface {
	// Conn returns a readable and writable gorm.DB connection
	Conn(ctx context.Context) (db *gorm.DB)

	// Close closes the database connection
	Close() error
}
