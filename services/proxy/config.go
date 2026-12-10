package proxy

import (
	"flag"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/yourheropaul/proxy-demo/stdlib/config"
	"github.com/yourheropaul/proxy-demo/stdlib/log"
)

type (
	HTTPCacheConfig struct {
		KeyValueStoreID string        `yaml:"key-value-store" env-default:"default"`
		TTL             time.Duration `yaml:"ttl"`
	}

	HTTPProxyConfig struct {
		Methods    []string        `yaml:"methods"`
		Match      string          `yaml:"match"`
		Origin     string          `yaml:"origin"`
		Cache      HTTPCacheConfig `yaml:"cache"`
		AuthMethod string          `yaml:"auth-method"`
	}

	WebsocketProxyConfig struct {
		Path   string `yaml:"path"`
		Origin string `yaml:"origin"`
	}

	Config struct {
		Server struct {
			Port           int `yaml:"port" env:"PORT" env-default:"4000" env-description:"HTTP port on which to run the server"`
			HeathCheckPort int `yaml:"healthcheck_port" env:"HEALTHCHECK_PORT" env-default:"4001" env-description:"HTTP port on which to run the healthcheck server"`
		} `yaml:"server"`

		Log struct {
			Verbosity log.Verbosity `yaml:"verbosity" env:"LOG_VERBOSITY" env-default:"silent" env-description:"Logging verbosity level"`
		} `yaml:"log"`

		KeyValueStores []CacheConfig `yaml:"key-value-stores"`

		TokenGenerators []TokenGeneratorConfig `yaml:"token-generators"`

		EmailSenders []EmailSenderConfig `yaml:"email-senders"`

		AccessGroups []AccessGroupConfig `yaml:"access-groups"`

		AuthMethods []AuthMethodConfig `yaml:"auth-methods"`

		Proxy struct {
			HTTP       []HTTPProxyConfig      `yaml:"http"`
			Websockets []WebsocketProxyConfig `yaml:"websocket"`
		} `yaml:"proxy"`
	}
)

func (c Config) PortString() string {
	return ":" + strconv.Itoa(c.Server.Port)
}

func (c Config) HealthCheckPortString() string {
	return ":" + strconv.Itoa(c.Server.HeathCheckPort)
}

func ReadConfig() (
	source string,
	_ <-chan *Config,
	_ <-chan error,
	err error,
) {
	flag.Parse()

	path := "proxy.yaml"
	if len(os.Args) > 1 {
		path = os.Args[1]
	}

	source = fmt.Sprintf("config file %s", path)

	cfgChan, errChan, err := config.Stream[Config](path)
	if err != nil {
		return
	}

	return source, cfgChan, errChan, err
}
