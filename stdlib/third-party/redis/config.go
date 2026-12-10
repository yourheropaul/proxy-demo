package redis

import "time"

type ClientConfig struct {
	URL                string        `yaml:"url" env:"REDIS_URL" env-description:"Address of Redis server"`
	InitialPingTimeout time.Duration `yaml:"initial_ping_timeout" env:"REDIS_INITIAL_PING_TIMEOUT" env-description:"Initial ping timeout" env-default:"10s"`
	SkipInitialPing    bool          `yaml:"skip_initial_ping" env:"REDIS_SKIP_INITIAL_PING" env-description:"Optionally skip the initial ping" env-default:"false"`
}
