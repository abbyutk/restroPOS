package redis

import (
	"context"
	"sync"

	goredis "github.com/redis/go-redis/v9"
)

var (
	client *goredis.Client
	once   sync.Once
)

func Init(addr string) error {
	var err error
	once.Do(func() {
		c := goredis.NewClient(&goredis.Options{Addr: addr, DB: 0})
		if pingErr := c.Ping(context.Background()).Err(); pingErr != nil {
			err = pingErr
			return
		}
		client = c
	})
	return err
}

func Client() *goredis.Client {
	return client
}

func Close() error {
	if client == nil {
		return nil
	}
	return client.Close()
}