package sqlite

import (
	"context"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/alioth-center/cornerstone/database"
)

type sqliteDatabase struct {
	conn *gorm.DB
}

func (s *sqliteDatabase) Conn(ctx context.Context) (db *gorm.DB) {
	return s.conn.WithContext(ctx)
}

func (s *sqliteDatabase) Close() error {
	return database.CloseGormDB(s.conn)
}

func NewSqliteDatabase(option Option, logger logger.Interface) (dbi database.Database, err error) {
	dsn := (&DataSource{
		FilePath:    option.FilePath,
		JournalMode: option.JournalMode,
		BusyTimeout: option.BusyTimeout,
	}).dsn()

	conn, dialErr := database.DialectGormDB(
		sqlite.Open(dsn),
		logger,
		option.MaxIdleConnections,
		option.MaxOpenConnections,
		option.MaxConnectionLifeTime,
	)
	if dialErr != nil {
		return nil, dialErr
	}

	return &sqliteDatabase{conn: conn}, nil
}
