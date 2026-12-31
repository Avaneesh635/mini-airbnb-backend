package main

import (
	"context"
	"errors"
	"os"
	"time"

	"github.com/redis/go-redis/v9"
)

func connectRedis() (*redis.Client, error) {

	url := os.Getenv("REDIS_URL")
	if url == "" {
		return nil, errors.New("missing REDIS_URL")
	}

	parse, err := redis.ParseURL(url)
	if err != nil {
		return nil, errors.New("invalid REDIS_URL")
	}

	client := redis.NewClient(parse)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		client.Close()
		return nil, errors.New("unable to ping Redis")
	}

	return client, nil
}
