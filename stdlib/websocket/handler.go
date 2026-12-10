package websocket

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/pkg/errors"

	"github.com/yourheropaul/proxy-demo/stdlib/model"

	"github.com/gorilla/websocket"
)

const (
	OpSetAuthToken   = "set-auth-token"
	OpUnsetAuthToken = "unset-auth-token"
	OpShowOperations = "show-operations"
)

var (
	AllowAllOrigins          = func(r *http.Request) bool { return true }
	ErrUnexpectedMessageType = errors.New("unexpected message type")
)

type (
	JSONMessage[T any] struct {
		Op        string `json:"op"`
		RequestID any    `json:"request_id,omitempty"`
		Args      T      `json:"args,omitempty"`
	}

	RawJSONMessage = JSONMessage[json.RawMessage]

	Errors struct {
		Error     string `json:"error"`
		ErrorCode int    `json:"http_status,omitempty"`
	}

	JSONError struct {
		Op        string `json:"op,omitempty"`
		Args      Errors `json:"args,omitempty"`
		RequestID any    `json:"request_id,omitempty"`
	}

	StatusCoder interface {
		StatusCode() int
	}

	HandlerFunc        func(context.Context, *websocket.Conn, RawJSONMessage)
	SessionHandlerFunc func(context.Context, *websocket.Conn, *Session)

	OperationDocumentation struct {
		Name     string `json:"name,omitempty"`
		Args     any    `json:"args,omitempty"`
		Response any    `json:"response,omitempty"`
	}

	Handler struct {
		upgrader          websocket.Upgrader
		sessionOperations map[string]sessionOperation
		operations        map[string]HandlerFunc
		docs              []OperationDocumentation
		middleware        []SessionHandlerFunc
		onConnectFns      []SessionHandlerFunc
		onDisconnectFns   []SessionHandlerFunc
	}

	QueryResolverFunc[I, O any] func(context.Context, I) (O, error)
	MiddlewareFunc[O any]       func(context.Context, *Session) (O, bool, error)
)

func NewHandler() *Handler {
	h := &Handler{
		sessionOperations: map[string]sessionOperation{
			OpSetAuthToken:   setSessionAuthToken,
			OpUnsetAuthToken: unsetSessionAuthToken,
		},
		operations: map[string]HandlerFunc{},
	}
	h.upgrader.CheckOrigin = AllowAllOrigins
	h.sessionOperations[OpShowOperations] = h.writeDocumentation
	return h
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	c, err := h.upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	// nolint
	defer c.Close()

	session := NewSession(r.Context())

	for _, fn := range h.onConnectFns {
		fn(session.Context(), c, session)
	}

	for {
		var message RawJSONMessage
		if err := c.ReadJSON(&message); err != nil {
			if _, ok := err.(*websocket.CloseError); ok {
				for _, fn := range h.onDisconnectFns {
					fn(session.Context(), c, session)
				}
				break
			}
			writeError(c, nil, errors.Wrap(err, "can't parse JSON"))
			continue
		}

		for _, fn := range h.middleware {
			fn(session.Context(), c, session)
		}

		if handler, exists := h.sessionOperations[message.Op]; exists {
			handler(session, c, message)
			continue
		}

		handler, exists := h.operations[message.Op]
		if !exists {
			writeError(c, message.RequestID, fmt.Errorf("unknown operation '%s'", message.Op))
			continue
		}

		handler(session.Context(), c, message)
	}
}

func (h *Handler) writeDocumentation(session *Session, conn *websocket.Conn, msg RawJSONMessage) {
	_ = conn.WriteJSON(
		JSONMessage[[]OperationDocumentation]{
			Op:        OpShowOperations,
			Args:      h.docs,
			RequestID: msg.RequestID,
		},
	)
}

func (h *Handler) Docs() []OperationDocumentation {
	return h.docs
}

func (h *Handler) OnConnect(fn SessionHandlerFunc) {
	h.onConnectFns = append(h.onConnectFns, fn)
}

func (h *Handler) OnDisconnect(fn SessionHandlerFunc) {
	h.onDisconnectFns = append(h.onConnectFns, fn)
}

func statusCode(err error) int {
	sc, ok := err.(StatusCoder)
	if !ok {
		return 0
	}
	return sc.StatusCode()
}

func writeError(c *websocket.Conn, requestId any, err error) {
	_ = c.WriteJSON(
		JSONError{
			Args: Errors{
				Error:     err.Error(),
				ErrorCode: statusCode(err),
			},
			RequestID: requestId,
		},
	)
}

func writeOpError(c *websocket.Conn, op string, requestId any, err error) {
	_ = c.WriteJSON(
		JSONError{
			Op: op,
			Args: Errors{
				Error:     err.Error(),
				ErrorCode: statusCode(err),
			},
			RequestID: requestId,
		},
	)
}

func Handle[I, O any](h *Handler, name string, fn QueryResolverFunc[I, O]) {
	h.docs = append(
		h.docs,
		OperationDocumentation{
			Name:     name,
			Args:     inst[I](),
			Response: inst[O](),
		},
	)

	h.operations[name] = func(
		ctx context.Context,
		conn *websocket.Conn,
		msg RawJSONMessage,
	) {
		var input I

		if len(msg.Args) > 0 {
			if err := json.Unmarshal(msg.Args, &input); err != nil {
				writeOpError(conn, msg.Op, nil, err)
				return
			}
		}

		if err := model.Validate(input); err != nil {
			writeOpError(conn, msg.Op, msg.RequestID, err)
			return
		}

		output, err := fn(ctx, input)
		if err != nil {
			writeOpError(conn, msg.Op, msg.RequestID, err)
			return
		}

		var message JSONMessage[O]
		message.Op = msg.Op
		message.Args = output
		message.RequestID = msg.RequestID

		_ = conn.WriteJSON(message)
	}
}

func Middleware[T any](h *Handler, opName string, fn MiddlewareFunc[T]) {
	h.middleware = append(
		h.middleware,
		func(
			ctx context.Context,
			conn *websocket.Conn,
			session *Session,
		) {
			output, sendMessage, err := fn(ctx, session)
			if err != nil {
				return
			}

			if sendMessage {
				var message JSONMessage[T]
				message.Op = opName
				message.Args = output

				_ = conn.WriteJSON(message)
			}
		},
	)
}

func inst[T any]() T {
	var input T
	return input
}
