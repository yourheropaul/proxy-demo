package main

import (
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/yourheropaul/proxy-demo/services/proxy"
	"github.com/yourheropaul/proxy-demo/stdlib/log"
	"github.com/yourheropaul/proxy-demo/stdlib/runtime"
	"github.com/yourheropaul/proxy-demo/stdlib/server"
	"github.com/yourheropaul/proxy-demo/stdlib/version"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "version" {
		fmt.Printf("%s\n", version.Tag)
		return
	}

	configSource, cfgChan, errChan, err := proxy.ReadConfig()
	if err != nil {
		usage(err.Error())
		return
	}

	// Load the initial config
	var cfg *proxy.Config
	select {
	case cfg = <-cfgChan:
		// Loaded

	case err := <-errChan:
		usage(err.Error())
		return
	}

	logger := log.NewStdioLogger(os.Stdout, os.Stderr)
	if cfg.Log.Verbosity != log.Silent {
		logger.Trace("Using", configSource, "| log verbosity:", cfg.Log.Verbosity)
	}

	logger.Verbosity = cfg.Log.Verbosity

	router := server.NewHTTPRouter()

	proxy.ApplyConfig(logger, router, cfg)

	go func() {
		for {
			select {
			case cfg = <-cfgChan:
				logger.Infof("config updated from %s", configSource)
				proxy.ApplyConfig(logger, router, cfg)

			case err := <-errChan:
				logger.Errorf("failed to load config: %s", err.Error())
			}
		}
	}()

	_, serverShutdown := runtime.RequireHTTPServer(
		logger,
		"API",
		cfg.PortString(),
		router,
	)
	defer serverShutdown()

	fmt.Println("!", cfg.PortString())

	_, healthShutdown := runtime.RequireHTTPServer(
		logger,
		"health check",
		cfg.HealthCheckPortString(),
		http.HandlerFunc(server.HTTPHealthCheckHandler),
	)
	defer healthShutdown()

	interrupChan := make(chan os.Signal, 1)
	signal.Notify(interrupChan, syscall.SIGINT, syscall.SIGTERM)

	x := <-interrupChan
	logger.Trace("\nServer Exit:", x)
}

func usage(err string) {
	if len(err) > 0 {
		fmt.Fprintf(os.Stderr, "\nERROR: %s\n", err)
	}
	fmt.Fprintf(os.Stderr, "\nUsage: proxy <path/to/config.yaml> [-v <log verbosity (1-4)]\n")
}
