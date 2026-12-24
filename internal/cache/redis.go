package cache

import (
	"context"
	"errors"
	"time"

	"github.com/redis/go-redis/v9"
)

type Redis struct {
	client *redis.Client
}

func NewRedis(client *redis.Client) *Redis {
	return &Redis{client: client}
}

func (r *Redis) Get(ctx context.Context, code string) (string, error) {
	value, err := r.client.Get(ctx, "link:"+code).Result()

	if errors.Is(err, redis.Nil) {
		return "", nil
	}

	return value, err
}

func (r *Redis) Set(ctx context.Context, code, originalURL string) error {
	return r.client.Set(
		ctx,
		"link:"+code,
		originalURL,
		time.Hour,
	).Err()
}
