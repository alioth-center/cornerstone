package sqlite

import (
	"context"
	"errors"
	"time"

	"golang.org/x/sync/errgroup"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/alioth-center/cornerstone/database"
	"github.com/glebarez/sqlite"
)

type rwSqliteDatabase struct {
	readConn  *gorm.DB
	writeConn *gorm.DB
}

func (s *rwSqliteDatabase) ReadConn(ctx context.Context) (db *gorm.DB) {
	return s.readConn.WithContext(ctx)
}

func (s *rwSqliteDatabase) WriteConn(ctx context.Context) (db *gorm.DB) {
	return s.writeConn.WithContext(ctx)
}

func (s *rwSqliteDatabase) Close() error {
	eg := errgroup.Group{}
	eg.Go(func() error { return database.CloseGormDB(s.writeConn) })
	eg.Go(func() error { return database.CloseGormDB(s.readConn) })

	return eg.Wait()
}

// RwOption represents the option for read/write separated SQLite database
type RwOption struct {
	MaxIdleConnections    int
	MaxOpenConnections    int
	MaxConnectionLifeTime time.Duration
	ReadSource            DataSource
	WriteSource           DataSource
}

// NewRwSqliteDatabase creates a new sqlite database instance with the given option and logger
func NewRwSqliteDatabase(option RwOption, logger logger.Interface) (dbi database.RWDatabase, err error) {
	eg := errgroup.Group{}
	var readConn, writeConn *gorm.DB
	eg.Go(func() error {
		conn, dialErr := database.DialectGormDB(
			sqlite.Open((&option.ReadSource).dsn()),
			logger,
			option.MaxIdleConnections,
			option.MaxOpenConnections,
			option.MaxConnectionLifeTime,
		)
		if dialErr != nil {
			return dialErr
		}
		if conn == nil {
			return errors.New("readConn is nil")
		}
		readConn = conn

		return nil
	})
	eg.Go(func() error {
		conn, dialErr := database.DialectGormDB(
			sqlite.Open((&option.WriteSource).dsn()),
			logger,
			option.MaxIdleConnections,
			option.MaxOpenConnections,
			option.MaxConnectionLifeTime,
		)
		if dialErr != nil {
			return dialErr
		}
		if conn == nil {
			return errors.New("writeConn is nil")
		}
		writeConn = conn

		return nil
	})
	if execErr := eg.Wait(); execErr != nil {
		return nil, execErr
	}

	return &rwSqliteDatabase{readConn: readConn, writeConn: writeConn}, nil
}
