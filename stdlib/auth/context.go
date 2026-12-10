package auth

import (
	"context"
	"net/http"
	"strings"
)

type authContextKey struct{}

func TokenMiddleware(next http.Handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(
			w,
			r.WithContext(AddHTTPAuthTokenToContext(r)),
		)
	}
}

func AddHTTPAuthTokenToContext(r *http.Request) context.Context {
	ctx := r.Context()

	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		return ctx
	}
	authHeader = strings.TrimPrefix(authHeader, "Bearer ")

	return AddTokenToContext(ctx, authHeader)
}

func AddTokenToContext(ctx context.Context, token string) context.Context {
	return context.WithValue(ctx, authContextKey{}, token)
}

func TokenFromContext(ctx context.Context) (value string, exists bool) {
	value, exists = ctx.Value(authContextKey{}).(string)
	return
}
