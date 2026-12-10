package runtime

import (
	"fmt"
	"os"
	"time"

	"github.com/yourheropaul/proxy-demo/stdlib/http"
	"github.com/yourheropaul/proxy-demo/stdlib/log"
)

func RequireHTTPServer(
	log log.Logger,
	name, address string,
	handler http.Handler,
) (svr *http.Server, shutdown func()) {
	svr = http.NewServer(address, handler)
	Require(log, fmt.Sprintf("%s server startup", name), svr.Start())

	log.Info(fmt.Sprintf("%s server started on", name), address)

	return svr, func() {
		log.Trace(fmt.Sprintf("%s server shutting down", name))
		Assert(log, fmt.Sprintf("%s server shutdown", name), svr.Stop())
	}
}

func RequireHTTPServerWithTimeouts(
	log log.Logger,
	name, address string,
	handler http.Handler,
	readTimeout time.Duration,
	writeTimeout time.Duration,
	idleTimeout time.Duration,
) (svr *http.Server, shutdown func()) {

	svr = http.NewServerWithTimeouts(
		address,
		handler,
		readTimeout,
		writeTimeout,
		idleTimeout,
	)
	Require(log, fmt.Sprintf("%s server startup", name), svr.Start())

	log.Info(fmt.Sprintf("%s server started on", name), address)

	return svr, func() {
		log.Trace(fmt.Sprintf("%s server shutting down", name))
		Assert(log, fmt.Sprintf("%s server shutdown", name), svr.Stop())
	}
}

func Require(log log.Logger, desc string, err error) {
	if err != nil {
		log.Error(fmt.Sprintf("%s: %s", desc, err))
		os.Exit(1)
	}
}

func Assert(log log.Logger, desc string, err error) {
	if err != nil {
		log.Error(fmt.Sprintf("%s: %s", desc, err))
	}
}
