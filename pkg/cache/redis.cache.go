package cache

import (
	"github.com/mediocregopher/radix/v3"
)

type RedisClient struct {
	Pool *radix.Pool
}

var Rcache *RedisClient

func (r RedisClient) Set(key, value string) error {
	return r.Pool.Do(radix.Cmd(nil, "SET", key, value))
}
