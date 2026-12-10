package server

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"

	"github.com/go-viper/mapstructure/v2"
)

type Renderer interface {
	Render(io.Writer) error
}

type HTMLResolverFunc[I any] func(context.Context, I) (Renderer, error)

func HandleHTML[I any](fn HTMLResolverFunc[I]) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")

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

		output, err := fn(r.Context(), input)
		if err != nil {
			WriteHttpStatusCode(w, err, http.StatusInternalServerError)
			WriteJSONError(w, err)
			return
		}

		if err := output.Render(w); err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			WriteJSONError(w, fmt.Errorf("failed to encode response: %w", err))
			return
		}
	}
}

type DynamicPageResolverFunc[Args, Meta any] func(context.Context, Args) (
	outer Renderer,
	inner Renderer,
	meta Meta,
	err error,
)

func HandleDynamicPageHTML[Args, Meta any](fn DynamicPageResolverFunc[Args, Meta]) http.HandlerFunc {
	return HandleHTML(func(ctx context.Context, args Args) (Renderer, error) {
		renderer, _, _, err := fn(ctx, args)
		return renderer, err
	})
}

func HandleDynamicEtaggedPageHTML[Args, Meta any](fn DynamicPageResolverFunc[Args, Meta]) http.HandlerFunc {
	return HandleEtag(HandleDynamicPageHTML(fn))
}

type StaticPageResolverFunc[T any] func(context.Context) (
	outer Renderer,
	inner Renderer,
	meta T,
	err error,
)

func HandleStaticPageHTML[T any](fn StaticPageResolverFunc[T]) http.HandlerFunc {
	return HandleHTML(func(ctx context.Context, _ struct{}) (Renderer, error) {
		renderer, _, _, err := fn(ctx)
		return renderer, err
	})
}

func HandleStaticEtaggedPageHTML[T any](fn StaticPageResolverFunc[T]) http.HandlerFunc {
	return HandleEtag(HandleStaticPageHTML(fn))
}

type VariadicPageResolverFunc[Args, Meta any] func(context.Context, Args) (
	outer Renderer,
	inner Renderer,
	meta Meta,
	err error,
)

func HandleVariadicPageHTML[Args, Meta any](fn VariadicPageResolverFunc[Args, Meta]) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")

		ctx := r.Context()

		args, exists := ArgsFromContext(ctx)
		if !exists {
			err := fmt.Errorf("no args in context")
			WriteHttpStatusCode(w, err, http.StatusInternalServerError)
			WriteJSONError(w, err)
			return
		}

		var argsType Args
		decoder, err := mapstructure.NewDecoder(&mapstructure.DecoderConfig{
			WeaklyTypedInput: true,
			Result:           &argsType,
		})
		if err != nil {
			WriteHttpStatusCode(w, err, http.StatusInternalServerError)
			WriteJSONError(w, err)
			return
		}

		if err := decoder.Decode(args); err != nil {
			WriteHttpStatusCode(w, err, http.StatusInternalServerError)
			WriteJSONError(w, err)
			return
		}

		output, _, _, err := fn(ctx, argsType)
		if err != nil {
			WriteHttpStatusCode(w, err, http.StatusInternalServerError)
			WriteJSONError(w, err)
			return
		}

		if err := output.Render(w); err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			WriteJSONError(w, fmt.Errorf("failed to encode response: %w", err))
			return
		}
	}
}

func HandleVariadicEtaggedPageHTML[Args, Meta any](fn VariadicPageResolverFunc[Args, Meta]) http.HandlerFunc {
	return HandleEtag(HandleVariadicPageHTML(fn))
}

type StaticJSONResponse[T any] struct {
	Metadata T      `json:"metadata"`
	Body     string `json:"body"`
}

func HandleStaticJSON[T any](fn StaticPageResolverFunc[T]) http.HandlerFunc {
	return HandleJSONGet(func(ctx context.Context, _ T) (*StaticJSONResponse[T], error) {
		_, inner, jsn, err := fn(ctx)
		if err != nil {
			return nil, err
		}

		buf := bytes.Buffer{}
		if err := inner.Render(&buf); err != nil {
			return nil, err
		}

		return &StaticJSONResponse[T]{
			Metadata: jsn,
			Body:     buf.String(),
		}, nil
	})
}

func HandleDynamicJSON[Args, Meta any](fn DynamicPageResolverFunc[Args, Meta]) http.HandlerFunc {
	return HandleJSONGet(func(ctx context.Context, args Args) (*StaticJSONResponse[Meta], error) {
		_, inner, jsn, err := fn(ctx, args)
		if err != nil {
			return nil, err
		}

		buf := bytes.Buffer{}
		if err := inner.Render(&buf); err != nil {
			return nil, err
		}

		return &StaticJSONResponse[Meta]{
			Metadata: jsn,
			Body:     buf.String(),
		}, nil
	})
}

func HandleStaticEtaggedJSON[T any](fn StaticPageResolverFunc[T]) http.HandlerFunc {
	return HandleEtag(HandleStaticJSON(fn))
}

func HandleDynamicEtaggedJSON[Args, Meta any](fn DynamicPageResolverFunc[Args, Meta]) http.HandlerFunc {
	return HandleEtag(HandleDynamicJSON(fn))
}
