package proxytest

import (
	"fmt"
	"regexp"

	"github.com/stretchr/testify/assert/yaml"
	"github.com/yourheropaul/proxy-demo/stdlib/test"
)

type ProxyOrigins map[string]*test.HTTPServer

func NewProxyOrigins() ProxyOrigins {
	return ProxyOrigins{}
}

func testHttpServerConfigFromYaml(input []byte) (output test.HTTPServerConfig, err error) {
	if err = yaml.Unmarshal(input, &output); err != nil {
		return output, err
	}

	if output.Name == "" {
		output.Name = "default"
	}

	return output, nil
}

func (p ProxyOrigins) EnsureOriginFromConfig(raw []byte) (*test.HTTPServer, error) {
	config, err := testHttpServerConfigFromYaml(raw)
	if err != nil {
		return nil, err
	}

	s, exists := p[config.Name]
	if exists {
		return s, nil
	}

	p[config.Name] = test.NewHTTPServer(config)

	return p[config.Name], nil
}

func (p ProxyOrigins) Exists(key string) (exists bool) {
	_, exists = p[key]
	return
}

func (p ProxyOrigins) Deconstruct() error {
	for _, v := range p {
		// nolint
		v.Deconstruct()
	}
	return nil
}

var originPathRegexp = regexp.MustCompile(`http://origin\.from\.([^/\s]+)`)

func EnsureOriginsForProxyConfig(
	fileStore FileStore,
	origins ProxyOrigins,
	proxyConfigPath string,
) ([]byte, error) {
	config, err := fileStore.Get(proxyConfigPath)
	if err != nil {
		return config, err
	}

	outputChan := make(chan []byte)
	errChan := make(chan error)

	go func() {
		outputChan <- []byte(originPathRegexp.ReplaceAllStringFunc(
			string(config),
			func(match string) string {
				parts := originPathRegexp.FindStringSubmatch(match)
				fname := parts[1]

				originCfg, err := fileStore.Get(fname)
				if err != nil {
					errChan <- fmt.Errorf("ensureOriginsForProxyConfig: failed to load origin config: %s", err.Error())
					return match
				}

				s, err := origins.EnsureOriginFromConfig(originCfg)
				if err != nil {
					errChan <- fmt.Errorf("ensureOriginsForProxyConfig: failed to create server with config %s: %s", fname, err.Error())
					return match
				}

				return s.URL
			},
		))
	}()

	select {
	case output := <-outputChan:
		return output, nil

	case err := <-errChan:
		return nil, err
	}
}
