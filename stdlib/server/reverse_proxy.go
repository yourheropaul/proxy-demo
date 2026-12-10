package server

import (
	"context"
	"net/http"
	"net/http/httputil"
	"net/url"

	"github.com/go-viper/mapstructure/v2"
	"github.com/gorilla/websocket"
	"github.com/tomakado/websocketproxy"
)

type ReverseResolverFunc[I any] func(context.Context, I) (path string, _ error)

func HandleReverseProxy[I any](fn ReverseResolverFunc[I]) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		reportErr := func(status int, err error) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(status)
			WriteJSONError(w, err)
		}

		var input I

		decoder, err := mapstructure.NewDecoder(&mapstructure.DecoderConfig{
			WeaklyTypedInput: true,
			Result:           &input,
		})
		if err != nil {
			reportErr(http.StatusInternalServerError, err)
			return
		}

		if queryArgs, exists := ArgsFromContext(r.Context()); exists {
			if err := decoder.Decode(queryArgs); err != nil {
				reportErr(http.StatusInternalServerError, err)
				return
			}
		}

		if rq := r.URL.Query(); len(rq) != 0 {
			if err := decoder.Decode(map[string]string{
				"query": "?" + r.URL.Query().Encode(),
			}); err != nil {
				reportErr(http.StatusInternalServerError, err)
				return
			}
		}

		urlString, err := fn(r.Context(), input)
		if err != nil {
			reportErr(http.StatusInternalServerError, err)
			return
		}

		parsedURL, err := url.Parse(urlString)
		if err != nil {
			reportErr(http.StatusInternalServerError, err)
			return
		}

		proxy := &httputil.ReverseProxy{
			Rewrite: func(r *httputil.ProxyRequest) {
				r.Out.URL = parsedURL
			},
		}
		proxy.ServeHTTP(w, r)
	}
}

func HandleWebsocketReverseProxy[I any](fn ReverseResolverFunc[I]) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		reportErr := func(status int, err error) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(status)
			WriteJSONError(w, err)
		}

		var input I

		decoder, err := mapstructure.NewDecoder(&mapstructure.DecoderConfig{
			WeaklyTypedInput: true,
			Result:           &input,
		})
		if err != nil {
			reportErr(http.StatusInternalServerError, err)
			return
		}

		if queryArgs, exists := ArgsFromContext(r.Context()); exists {
			if err := decoder.Decode(queryArgs); err != nil {
				reportErr(http.StatusInternalServerError, err)
				return
			}
		}

		if rq := r.URL.Query(); len(rq) != 0 {
			if err := decoder.Decode(map[string]string{
				"query": "?" + r.URL.Query().Encode(),
			}); err != nil {
				reportErr(http.StatusInternalServerError, err)
				return
			}
		}

		urlString, err := fn(r.Context(), input)
		if err != nil {
			reportErr(http.StatusInternalServerError, err)
			return
		}

		parsedURL, err := url.Parse(urlString)
		if err != nil {
			reportErr(http.StatusInternalServerError, err)
			return
		}

		proxy := websocketproxy.NewProxy(parsedURL)
		proxy.Backend = func(req *http.Request) *url.URL {
			req.Host = parsedURL.Host
			req.URL = parsedURL
			return parsedURL
		}

		proxy.Upgrader = &websocket.Upgrader{
			ReadBufferSize:  1024,
			WriteBufferSize: 1024,
		}
		proxy.Upgrader.CheckOrigin = func(r *http.Request) bool { return true }

		proxy.ServeHTTP(w, r)
	}
}
