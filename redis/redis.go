package redis

import (
	"context"

	"github.com/naman/r2d2/config"
	"github.com/redis/go-redis/v9"
)

func NewRedisClient(cfg *config.Config) (*redis.Client, error) {

	redis := redis.NewClient(
		&redis.Options{
			Addr: cfg.RedisURL,
		},
	)

	_, err := redis.Ping(context.Background()).Result()

	if err != nil {
		return nil, err
	}

	return redis, nil
}
