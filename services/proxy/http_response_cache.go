package proxy

import (
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"net/http"
	"strings"
)

type HTTPResponseCache struct {
	Body       []byte
	StatusCode int
	Headers    http.Header
	Etag       string
}

func NewHTTPResponseCache() *HTTPResponseCache {
	return &HTTPResponseCache{
		Body:    []byte{},
		Headers: http.Header{},
	}
}

func (h *HTTPResponseCache) Header() http.Header {
	return h.Headers
}

func (h *HTTPResponseCache) Write(data []byte) (int, error) {
	h.Body = append(h.Body, data...)
	return len(data), nil
}

func (h *HTTPResponseCache) WriteHeader(code int) {
	h.StatusCode = code
}

func (h *HTTPResponseCache) GenerateEtag() {
	if h.Headers.Get("Etag") != "" {
		return
	}

	hash := md5.Sum(h.Body)
	h.Etag = hex.EncodeToString(hash[:])
}

func (h *HTTPResponseCache) WriteResponse(w http.ResponseWriter, r *http.Request, age, ttl int) {
	if match := r.Header.Get("If-None-Match"); match != "" {
		if strings.Contains(match, h.Etag) {
			w.WriteHeader(http.StatusNotModified)
			return
		}
	}

	for k, vs := range h.Headers {
		for _, v := range vs {
			w.Header().Set(k, v)
		}
	}

	if ttl == 0 && h.Etag != "" {
		w.Header().Set("Cache-Control", "public")
		w.Header().Set("Etag", h.Etag)
	} else {
		w.Header().Set("Age", fmt.Sprintf("%d", age))
		w.Header().Set("Cache-Control", fmt.Sprintf("max-age=%d, must-revalidate", ttl))
	}

	w.WriteHeader(h.StatusCode)
	//nolint
	w.Write(h.Body)
}
