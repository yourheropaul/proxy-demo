package cache

import (
	"context"
	"encoding/json"
	"time"

	"github.com/go-redis/redis/v8"
)

type Redis[T any] struct {
	*redis.Client
	prefix string
}

func NewRedis[T any](client *redis.Client, prefix string) *Redis[T] {
	return &Redis[T]{
		Client: client,
		prefix: prefix,
	}
}

func (r *Redis[T]) Get(ctx context.Context, key string) (v *T, age int, err error) {
	result, err := r.Client.Get(ctx, r.prefix+key).Bytes()
	if err != nil {
		if err == redis.Nil {
			return nil, 0, nil
		}
		return nil, 0, err
	}

	var container item[T]
	if err := json.Unmarshal(result, &container); err != nil {
		return nil, 0, err
	}

	age = int(time.Now().Unix() - container.CreatedAt)
	v = &container.Value

	return
}

func (r *Redis[T]) Set(ctx context.Context, key string, value T, ttl int) error {
	payload := item[T]{
		Value:     value,
		TTL:       ttl,
		CreatedAt: time.Now().Unix(),
	}

	jsn, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	_, err = r.Client.Set(ctx, r.prefix+key, string(jsn), time.Duration(ttl)*time.Second).Result()

	return err
}
