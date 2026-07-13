package core_redis

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

func AddProm(ctx context.Context, rds *redis.Client, promo string, percent int) error {
	if err := rds.Set(ctx, promo, percent, 1*time.Hour).Err(); err != nil {
		return fmt.Errorf("Set to redis: %v", err)
	}
	return nil
}
