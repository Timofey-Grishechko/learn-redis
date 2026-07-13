package core_redis

import (
	"context"
	"errors"
	"fmt"

	"github.com/redis/go-redis/v9"
)

func CheckPromo(ctx context.Context, rds *redis.Client, promo string) (int, error) {
	val, err := rds.Get(ctx, promo).Int()
	if errors.Is(err, redis.Nil) {
		return 0, fmt.Errorf("promo %s is not found: %w", promo, err)
	}

	if err != nil {
		return 0, fmt.Errorf("Check promo: %w", err)
	}

	return val, nil
}
