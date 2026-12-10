package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	gws "github.com/gorilla/websocket"
	"github.com/yourheropaul/proxy-demo/stdlib/log"
	"github.com/yourheropaul/proxy-demo/stdlib/runtime"
	"github.com/yourheropaul/proxy-demo/stdlib/server"
	"github.com/yourheropaul/proxy-demo/stdlib/websocket"
)

type (
	ChatNotification struct {
		Time    time.Time `json:"time"`
		From    string    `json:"from"`
		Message string    `json:"message"`
	}
)

func main() {
	logger := log.NewStdioLogger(os.Stdout, os.Stderr)
	router := server.NewHTTPRouter()
	wsHandler := websocket.NewHandler()
	chatHandler := NewChatChandler()

	wsHandler.OnConnect(chatHandler.OnConnect)
	wsHandler.OnDisconnect(chatHandler.OnDisconnect)

	websocket.Handle(
		wsHandler,
		"chat-post-message",
		func(ctx context.Context, input ChatNotification) (bool, error) {
			chatHandler.Broadcast(input)
			return true, nil
		},
	)

	router.Handle("GET", "/api/ws", wsHandler)

	_, serverShutdown := runtime.RequireHTTPServer(
		logger,
		"API",
		":4000",
		router,
	)
	defer serverShutdown()

	_, healthShutdown := runtime.RequireHTTPServer(
		logger,
		"health check",
		":4001",
		http.HandlerFunc(server.HTTPHealthCheckHandler),
	)
	defer healthShutdown()

	interrupChan := make(chan os.Signal, 1)
	signal.Notify(interrupChan, syscall.SIGINT, syscall.SIGTERM)

	x := <-interrupChan
	logger.Trace("\nServer Exit:", x)
}

type ChatHandler struct {
	connections map[*gws.Conn]*websocket.Session
}

func NewChatChandler() *ChatHandler {
	return &ChatHandler{
		connections: map[*gws.Conn]*websocket.Session{},
	}
}

func (c *ChatHandler) OnConnect(ctx context.Context, conn *gws.Conn, session *websocket.Session) {
	c.connections[conn] = session
}

func (c *ChatHandler) OnDisconnect(_ context.Context, conn *gws.Conn, _ *websocket.Session) {
	delete(c.connections, conn)
}

func (c *ChatHandler) Broadcast(notification ChatNotification) {
	notification.Time = time.Now()
	msg := websocket.JSONMessage[ChatNotification]{
		Op:   "chat-notification",
		Args: notification,
	}

	for conn := range c.connections {
		// nolint
		conn.WriteJSON(msg)
	}
}
