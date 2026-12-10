package server

import "net/http"

type HTTPStatusCodeError interface {
	error
	StatusCode() int
}

func WriteHttpStatusCode(w http.ResponseWriter, err error, defaultStatus int) {
	status := defaultStatus
	if errStatus, ok := err.(HTTPStatusCodeError); ok {
		status = errStatus.StatusCode()
	}
	w.WriteHeader(status)
}
