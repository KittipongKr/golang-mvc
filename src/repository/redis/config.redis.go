package redis

import (
	"go-mvc/pkg/cache"
	cfg "go-mvc/src/configs"

	"github.com/mediocregopher/radix/v3"
)

func Connect(cfg *cfg.RedisCfg, size int) error {
	pool, err := radix.NewPool(
		"tcp",
		cfg.RedisHost+":"+cfg.RedisPort,
		size,
	)
	if err != nil {
		return err
	}
	cache.Rcache = &cache.RedisClient{
		Pool: pool,
	}
	return nil
}
