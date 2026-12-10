package server

import (
	"context"
	"net/http"

	"github.com/go-viper/mapstructure/v2"
)

type HTTPResolverFunc[I any] func(context.Context, I, http.ResponseWriter, *http.Request) error

func HandleHTTP[I any](fn HTTPResolverFunc[I]) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var input I

		if queryArgs, exists := ArgsFromContext(r.Context()); exists {
			decoder, err := mapstructure.NewDecoder(&mapstructure.DecoderConfig{
				WeaklyTypedInput: true,
				Result:           &input,
			})
			if err != nil {
				WriteHttpStatusCode(w, err, http.StatusInternalServerError)
				WriteJSONError(w, err)
				return
			}

			if err := decoder.Decode(queryArgs); err != nil {
				WriteHttpStatusCode(w, err, http.StatusInternalServerError)
				WriteJSONError(w, err)
				return
			}
		}

		if err := fn(r.Context(), input, w, r); err != nil {
			WriteHttpStatusCode(w, err, http.StatusInternalServerError)
			WriteJSONError(w, err)
			return
		}
	}
}
