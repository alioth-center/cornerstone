package mysql

import (
	"fmt"
	"net/url"
	"time"
)

const DriverName = "mysql"

type Option struct {
	MaxIdleConnections    int
	MaxOpenConnections    int
	MaxConnectionLifeTime time.Duration
	ReadSource            DataSource
	WriteSource           DataSource
}

type DataSource struct {
	Host     string
	UserName string
	Password string
	Database string
	Charset  string
	Location string
}

func (o *DataSource) dsn() string {
	location := o.Location
	if decoded, decodeErr := url.PathUnescape(location); decodeErr == nil {
		location = decoded
	}

	return fmt.Sprintf("%s:%s@tcp(%s)/%s?charset=%s&parseTime=True&loc=%s", o.UserName, o.Password, o.Host, o.Database, o.Charset, url.QueryEscape(location))
}
