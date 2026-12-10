package proxytest

import (
	"net/http/httptest"

	"github.com/stretchr/testify/assert/yaml"
	"github.com/yourheropaul/proxy-demo/services/proxy"
	"github.com/yourheropaul/proxy-demo/stdlib/log"
	"github.com/yourheropaul/proxy-demo/stdlib/server"
)

type ProxyServer struct {
	*httptest.Server
}

func NewProxyServerWithConfigString(logger log.Logger, configString []byte) (*ProxyServer, error) {
	var cfg proxy.Config
	if err := yaml.Unmarshal(configString, &cfg); err != nil {
		return nil, err
	}

	router := server.NewHTTPRouter()
	proxy.ApplyConfig(logger, router, &cfg)

	return &ProxyServer{
		Server: httptest.NewServer(router),
	}, nil
}

func (p *ProxyServer) Deconstruct() error {
	p.Close()
	return nil
}
