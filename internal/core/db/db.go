package db

import (
	"database/sql"
	"sync"


    _ "github.com/lib/pq"
)

var (
	database *sql.DB
	once     sync.Once
)

func Init(dsn string) error {
	var err error
	once.Do(func() {
		var openErr error
		database, openErr = sql.Open("postgres", dsn)
		if openErr != nil {
			err = openErr
			return
		}
		if pingErr := database.Ping(); pingErr != nil {
			err = pingErr
			return
		}
	})
	return err
}

func Client() *sql.DB {
	return database
}

func Close() error {
	if database == nil {
		return nil
	}
	return database.Close()
}
