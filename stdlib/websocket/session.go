package websocket

import (
	"context"

	"github.com/yourheropaul/proxy-demo/stdlib/auth"
)

type Session struct {
	authToken string
	context   context.Context
}

func NewSession(ctx context.Context) *Session {
	return &Session{
		context: ctx,
	}
}

func (s *Session) Context() context.Context {
	ctx := s.context

	if s.authToken != "" {
		ctx = auth.AddTokenToContext(ctx, s.authToken)
	}

	return ctx
}

func (s *Session) SetAuthToken(token string) {
	s.authToken = token
}
