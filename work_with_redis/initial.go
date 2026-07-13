package core_redis

import (
	"context"
	"fmt"

	"github.com/kelseyhightower/envconfig"
	"github.com/redis/go-redis/v9"
)

type RedisAtribut struct {
	Addr     string `envconfig:"ADDR" required:true`
	Password string `envconfig:"PASSWORD" required:true`
	Version  int    `envconfig:"VERSION" required:true`
}

func NewConnectionRedis(ctx context.Context) (*redis.Client, error) {
	var atribut RedisAtribut

	if err := envconfig.Process("REDIS", &atribut); err != nil {
		return nil, fmt.Errorf("Can't read enviroment: %w", err)
	}

	rds := redis.NewClient(&redis.Options{
		Addr:     atribut.Addr,
		Password: atribut.Password,
		DB:       atribut.Version,
	})

	if _, err := rds.Ping(ctx).Result(); err != nil {
		return nil, fmt.Errorf("Connecting with redis: %w", err)
	}

	return rds, nil
}
