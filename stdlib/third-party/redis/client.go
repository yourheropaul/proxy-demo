package redis

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/go-redis/redis/v8"
)

var ErrConnectionTimeout = errors.New("timed out waiting for initial server ping")

type Client = redis.Client

func NewClient(config ClientConfig) (*Client, error) {
	options, err := redis.ParseURL(config.URL)
	if err != nil {
		return nil, fmt.Errorf("failed to create redis store: %w", err)
	}

	client := redis.NewClient(options)

	if !config.SkipInitialPing {
		if err = PingTimeout(client, config.InitialPingTimeout); err != nil {
			return nil, err
		}
	}

	return client, nil
}

func PingTimeout(client *Client, timeout time.Duration) error {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		return ErrConnectionTimeout
	}

	return nil
}
