package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/yourheropaul/proxy-demo/stdlib/log"
	"github.com/yourheropaul/proxy-demo/stdlib/proxytest"
	"github.com/yourheropaul/proxy-demo/stdlib/runtime"
	"github.com/yourheropaul/proxy-demo/stdlib/server"
	"github.com/yourheropaul/proxy-demo/stdlib/websocket"
	sync_map "github.com/zolstein/sync-map"
)

type (
	CreateProxyRequest struct {
		Source string `json:"source"`
	}

	CreateProxyResponse struct {
		URL string `json:"url"`
	}
)

func main() {
	logger := log.NewStdioLogger(os.Stdout, os.Stderr)
	router := server.NewHTTPRouter()
	wsHandler := websocket.NewHandler()

	proxyServers := sync_map.Map[string, *proxytest.ProxyServer]{}

	createProxy := func(ctx context.Context, input CreateProxyRequest) (output CreateProxyResponse, _ error) {
		if input.Source == "" {
			return output, fmt.Errorf("source is required")
		}

		s, exists := proxyServers.Load(input.Source)
		if exists {
			parts := strings.Split(s.URL, ":")
			output.URL = "/tryitout/p/" + parts[len(parts)-1]
			return
		}

		fileStore, err := proxytest.NewDocsFileStore()
		if err != nil {
			return output, err
		}

		origins := proxytest.NewProxyOrigins()

		config, err := proxytest.EnsureOriginsForProxyConfig(fileStore, origins, input.Source)
		if err != nil {
			return output, err
		}

		server, err := proxytest.NewProxyServerWithConfigString(logger, config)
		if err != nil {
			return output, err
		}

		proxyServers.Store(input.Source, server)

		parts := strings.Split(server.URL, ":")
		output.URL = "/tryitout/p/" + parts[len(parts)-1]

		return
	}

	websocket.Handle(
		wsHandler,
		"create-proxy",
		createProxy,
	)

	router.Handle("GET", "/api/ws", wsHandler)
	router.Handle("POST", "/api/create-proxy", server.HandleJSONPost(createProxy))

	_, serverShutdown := runtime.RequireHTTPServer(
		logger,
		"API",
		":8003",
		router,
	)
	defer serverShutdown()

	_, healthShutdown := runtime.RequireHTTPServer(
		logger,
		"health check",
		":8004",
		http.HandlerFunc(server.HTTPHealthCheckHandler),
	)
	defer healthShutdown()

	interrupChan := make(chan os.Signal, 1)
	signal.Notify(interrupChan, syscall.SIGINT, syscall.SIGTERM)

	x := <-interrupChan
	logger.Trace("\nServer Exit:", x)
}
