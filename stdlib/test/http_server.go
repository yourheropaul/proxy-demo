package test

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"

	"github.com/yourheropaul/proxy-demo/stdlib/server"
)

type HTTPServerEndpoint struct {
	Method   string `yaml:"method"`
	Path     string `yaml:"path"`
	Response struct {
		Status  int               `yaml:"status"`
		Headers map[string]string `yaml:"headers"`
		Body    string            `yaml:"body"`
	} `yaml:"response"`
}

type HTTPServerConfig struct {
	Name      string               `yaml:"name"`
	Endpoints []HTTPServerEndpoint `yaml:"endpoints"`
}

type HTTPServer struct {
	*httptest.Server
	config HTTPServerConfig
}

func NewHTTPServer(config HTTPServerConfig) *HTTPServer {
	router := server.NewHTTPRouter()

	for _, endpoint := range config.Endpoints {
		router.Handle(
			endpoint.Method,
			endpoint.Path,
			HTTPServerHandlerFunc(endpoint),
		)
	}

	return &HTTPServer{
		Server: httptest.NewServer(router),
		config: config,
	}
}

func (h *HTTPServer) Deconstruct() error {
	h.Close()
	return nil
}

func (h *HTTPServer) VerifyResponse(method, path string, resp *http.Response) error {
	endpoint := HTTPServerEndpoint{}
	found := false

	for _, e := range h.config.Endpoints {
		if e.Method == method && e.Path == path {
			endpoint = e
			found = true
			break
		}
	}
	if !found {
		return fmt.Errorf("no match for %s %s", method, path)
	}

	if endpoint.Response.Status > 0 && resp.StatusCode != endpoint.Response.Status {
		return fmt.Errorf("expected HTTP status %d, got %d", endpoint.Response.Status, resp.StatusCode)
	}

	for k, v := range endpoint.Response.Headers {
		if got := resp.Header.Get(k); got != v {
			return fmt.Errorf("expected HTTP header %s=%s, got %s", k, v, got)
		}
	}

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to ready response body: %w", err)
	}
	defer func() {
		resp.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
	}()

	if !bytes.Equal([]byte(endpoint.Response.Body), bodyBytes) {
		return fmt.Errorf("expected HTTP body %s, got %s", endpoint.Response.Body, string(bodyBytes))
	}

	return nil
}

func HTTPServerHandlerFunc(endpoint HTTPServerEndpoint) http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		for k, v := range endpoint.Response.Headers {
			w.Header().Set(k, v)
		}

		if endpoint.Response.Status != 0 {
			w.WriteHeader(endpoint.Response.Status)
		}

		// nolint
		w.Write([]byte(endpoint.Response.Body))
	})
}
