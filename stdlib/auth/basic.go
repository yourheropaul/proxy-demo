package auth

import (
	"net/http"
)

type BasicConfig struct {
	Username string `yaml:"username" env:"BASIC_AUTH_USERNAME" env-default:"username"`
	Password string `yaml:"password" env:"BASIC_AUTH_PASSWORD" env-default:"password"`
}

func BasicAuthMiddleware(next http.Handler, username, password string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		ok := checkBasicAuth(r, username, password)
		if !ok {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte("401 Unauthorized\n"))
			return
		}

		next.ServeHTTP(w, r)
	}
}

func checkBasicAuth(r *http.Request, username, password string) bool {
	u, p, ok := r.BasicAuth()
	if !ok {
		return false
	}
	return u == username && p == password
}
