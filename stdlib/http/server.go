package http

import (
	"context"
	"log"
	"net"
	"net/http"
	"sync"
	"time"
)

type Handler = http.Handler
type HandlerFunc = http.HandlerFunc

type Server struct {
	server *http.Server
	wg     *sync.WaitGroup
}

func NewServer(addr string, handler http.Handler) *Server {
	return newWithServer(
		&http.Server{
			Addr:    addr,
			Handler: handler,
		},
	)
}

func NewServerWithTimeouts(
	addr string,
	handler http.Handler,
	readTimeout time.Duration,
	writeTimeout time.Duration,
	idleTimeout time.Duration,
) *Server {
	return newWithServer(
		&http.Server{
			Addr:         addr,
			Handler:      handler,
			ReadTimeout:  readTimeout,
			WriteTimeout: writeTimeout,
			IdleTimeout:  idleTimeout,
		},
	)
}

func newWithServer(server *http.Server) *Server {
	return &Server{
		server: server,
		wg:     &sync.WaitGroup{},
	}
}

func (h *Server) Start() error {
	listener, err := net.Listen("tcp", h.server.Addr)
	if err != nil {
		return err
	}

	return h.StartWithListener(listener)
}

func (h *Server) StartWithListener(listener net.Listener) error {
	h.wg.Add(1)

	go func() {
		defer h.wg.Done()
		if err := h.server.Serve(listener); err != http.ErrServerClosed {
			log.Fatalf("Serve: %v", err)
		}
	}()

	return nil
}

func (h *Server) Stop() error {
	if h.server == nil {
		return nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Second*30)
	defer cancel()

	if err := h.server.Shutdown(ctx); err != nil {
		return err
	}

	// Wait until ListenAndServe completes
	h.wg.Wait()

	return nil
}
