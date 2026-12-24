package mysql

import (
	"context"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/alioth-center/cornerstone/database"
)

type mysqlDatabase struct {
	conn *gorm.DB
}

func (m *mysqlDatabase) Conn(ctx context.Context) (db *gorm.DB) {
	return m.conn.WithContext(ctx)
}

func (m *mysqlDatabase) Close() error {
	return database.CloseGormDB(m.conn)
}

func NewMysqlDatabase(option Option, logger logger.Interface) (dbi database.Database, err error) {
	conn, dialErr := database.DialectGormDB(
		mysql.New(mysql.Config{DriverName: DriverName, DSN: option.WriteSource.dsn()}),
		logger,
		option.MaxIdleConnections,
		option.MaxOpenConnections,
		option.MaxConnectionLifeTime,
	)
	if dialErr != nil {
		return nil, dialErr
	}

	return &mysqlDatabase{conn: conn}, nil
}
