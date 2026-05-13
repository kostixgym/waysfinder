package cache

import (
	"context"
	"errors"
	"fmt"

	"github.com/redis/go-redis/v9"
)

var ErrMiss = errors.New("cache miss")

type Cache struct {
	Rdb *redis.Client
}

func New(addr string) *Cache {
	return &Cache{
		Rdb: redis.NewClient(&redis.Options{Addr: addr}),
	}
}

func Key(from, to, date string) string {
	return fmt.Sprintf("routes:%s:%s:%s", from, to, date)
}

func (c *Cache) Get(ctx context.Context, key string) ([]byte, error) {
	v, err := c.Rdb.Get(ctx, key).Bytes()
	if errors.Is(err, redis.Nil) {
		return nil, ErrMiss
	}
	return v, err
}
