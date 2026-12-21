package redis

import (
	"context"
	"fmt"
	"restro-pos/internal/core/logger"
	"sync"
	"time"

	goredis "github.com/redis/go-redis/v9"
)

var (
	client *goredis.Client
	once   sync.Once
)

type RedisValue struct {
	IsExists bool
	TTL      time.Duration
	Value    any
}

func GetRedisKey(module string, key string) string {
	return fmt.Sprintf("%s#%s", module, key)
}

func GetValueAndTTL(context context.Context, key string) RedisValue {
	redisPipe := Client().Pipeline()
	getCmd := redisPipe.Get(context, key)
	ttlCmd := redisPipe.TTL(context, key)
	_, redisCmdError := redisPipe.Exec(context)
	if redisCmdError != nil {
		logger.Error("Redis utility :: Unable to get TTL and value of the key : ", key, " :: Error : ", redisCmdError)
		return RedisValue{
			IsExists: false,
			TTL:      -1,
			Value:    "",
		}
	}
	value := getCmd.Val()
	ttl := ttlCmd.Val()

	return RedisValue{
		IsExists: true,
		TTL:      ttl,
		Value:    value,
	}

}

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
