package server

import (
	"io"
	"log"
	"net/http"
)

func HTTPHealthCheckHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	if _, err := io.WriteString(w, "{ \"success\": true }"); err != nil {
		log.Printf("io.WriteString failed: %s", err)
	}
}
