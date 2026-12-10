package server

import (
	"bytes"
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"hash"
	"net/http"
	"strings"
)

type EtagHandler struct {
	httpResponseWriter http.ResponseWriter
	hash               hash.Hash
	buf                *bytes.Buffer
	status             int
	len                int
}

func NewEtagHandler(w http.ResponseWriter) *EtagHandler {
	return &EtagHandler{
		httpResponseWriter: w,
		hash:               md5.New(),
		buf:                &bytes.Buffer{},
		status:             http.StatusOK,
	}
}

func (e *EtagHandler) Header() http.Header {
	return e.httpResponseWriter.Header()
}

func (e *EtagHandler) Write(b []byte) (int, error) {
	if _, err := e.buf.Write(b); err != nil {
		return 0, err
	}

	l, err := e.hash.Write(b)
	e.len += l
	return l, err
}

func (e *EtagHandler) WriteHeader(status int) {
	e.status = status
}

func (e *EtagHandler) String() string {
	return fmt.Sprintf("%d-%s", e.len, hex.EncodeToString(e.hash.Sum(nil)))
}

func (e *EtagHandler) write(to http.ResponseWriter) {
	to.WriteHeader(e.status)
	// nolint
	to.Write(e.buf.Bytes())
}

func HandleEtag(handler http.Handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		etag := NewEtagHandler(w)
		handler.ServeHTTP(etag, r)

		value := etag.String()

		if match := r.Header.Get("If-None-Match"); match != "" {
			if strings.Contains(match, value) {
				w.WriteHeader(http.StatusNotModified)
				return
			}
		}

		headers := etag.Header()
		headers.Set("Etag", value)
		etag.write(w)
	}
}
