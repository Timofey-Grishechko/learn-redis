package main

import (
	"context"
	"errors"
	"fmt"
	core_redis "leart_redis/redis/work_with_redis"
	"log"

	"github.com/joho/godotenv"
	"github.com/redis/go-redis/v9"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Fatal(err)
	}

	ctx := context.Background()

	rds, err := core_redis.NewConnectionRedis(ctx)
	if err != nil {
		log.Fatal(err)
	}

	promo := "Aboba"
	val, err := core_redis.CheckPromo(ctx, rds, promo)
	if errors.Is(err, redis.Nil) {
		fmt.Printf("Check promo: %w. Creating new", err)
		if err := core_redis.AddProm(ctx, rds, promo, 50); err != nil {
			log.Fatal(err)
		}
		fmt.Println("Promo has created with discount 50 percent")
		return
	} else if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("You have %d percent discount", val)
}
