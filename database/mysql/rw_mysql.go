package mysql

import (
	"context"
	"errors"

	"golang.org/x/sync/errgroup"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/alioth-center/cornerstone/database"
)

type rwMysqlDatabase struct {
	readConn  *gorm.DB
	writeConn *gorm.DB
}

func (m *rwMysqlDatabase) ReadConn(ctx context.Context) (db *gorm.DB) {
	return m.readConn.WithContext(ctx)
}

func (m *rwMysqlDatabase) WriteConn(ctx context.Context) (db *gorm.DB) {
	return m.writeConn.WithContext(ctx)
}

func (m *rwMysqlDatabase) Close() error {
	eg := errgroup.Group{}
	eg.Go(func() error { return database.CloseGormDB(m.writeConn) })
	eg.Go(func() error { return database.CloseGormDB(m.readConn) })

	return eg.Wait()
}

// NewRwMysqlDatabase creates a new mysql database instance with the given option and logger
func NewRwMysqlDatabase(option Option, logger logger.Interface) (dbi database.RWDatabase, err error) {
	eg := errgroup.Group{}
	var readConn, writeConn *gorm.DB
	eg.Go(func() error {
		conn, dialErr := database.DialectGormDB(
			mysql.New(mysql.Config{DriverName: DriverName, DSN: option.ReadSource.dsn()}),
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
			mysql.New(mysql.Config{DriverName: DriverName, DSN: option.WriteSource.dsn()}),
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

	return &rwMysqlDatabase{readConn: readConn, writeConn: writeConn}, nil
}
