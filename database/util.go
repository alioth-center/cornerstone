package database

import (
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// CloseGormDB close the given gorm.DB connection
func CloseGormDB(db *gorm.DB) error {
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}

	return sqlDB.Close()
}

// DialectGormDB opens a gorm.DB connection with the given dialector and applies general options
func DialectGormDB(dialector gorm.Dialector, logger logger.Interface, maxIdleConn, maxOpenConn int, maxLifeTime time.Duration) (db *gorm.DB, err error) {
	conn, dialErr := gorm.Open(dialector)
	if dialErr != nil {
		return nil, dialErr
	}
	conn.Logger = logger
	rawDB, patchErr := conn.DB()
	if patchErr != nil {
		return nil, patchErr
	}

	rawDB.SetMaxIdleConns(maxIdleConn)
	rawDB.SetMaxOpenConns(maxOpenConn)
	rawDB.SetConnMaxLifetime(maxLifeTime)

	return conn, nil
}
