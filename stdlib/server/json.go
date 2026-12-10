package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/go-viper/mapstructure/v2"
	"github.com/yourheropaul/proxy-demo/stdlib/model"
)

type QueryResolverFunc[I, O any] func(context.Context, I) (O, error)

var ErrExpectedPostRequest = errors.New("expected POST method with body")
var ErrExpectedPutRequest = errors.New("expected PUT method with body")
var ErrExpectedGetRequest = errors.New("expected GET method")
var ErrExpectedGetOrHeadRequest = errors.New("expected GET or HEAD method")

func HandleJSONPost[I, O any](fn QueryResolverFunc[I, O]) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		var input I

		if r.Method != http.MethodPost || r.Body == nil {
			w.WriteHeader(http.StatusBadRequest)
			WriteJSONError(w, ErrExpectedPostRequest)
			return
		}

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

		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			WriteJSONError(w, fmt.Errorf("failed to decode request: %w", err))
			return
		}

		if err := model.Validate(input); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			WriteJSONError(w, fmt.Errorf("request validation failed: %w", err))
			return
		}

		output, err := fn(r.Context(), input)
		if err != nil {
			WriteHttpStatusCode(w, err, http.StatusInternalServerError)
			WriteJSONError(w, err)
			return
		}

		if err := json.NewEncoder(w).Encode(output); err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			WriteJSONError(w, fmt.Errorf("failed to encode response: %w", err))
			return
		}
	}
}

func HandleJSONPut[I, O any](fn QueryResolverFunc[I, O]) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		var input I

		if r.Method != http.MethodPut || r.Body == nil {
			w.WriteHeader(http.StatusBadRequest)
			WriteJSONError(w, ErrExpectedPutRequest)
			return
		}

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

		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			WriteJSONError(w, fmt.Errorf("failed to decode request: %w", err))
			return
		}

		if err := model.Validate(input); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			WriteJSONError(w, fmt.Errorf("request validation failed: %w", err))
			return
		}

		output, err := fn(r.Context(), input)
		if err != nil {
			WriteHttpStatusCode(w, err, http.StatusInternalServerError)
			WriteJSONError(w, err)
			return
		}

		if err := json.NewEncoder(w).Encode(output); err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			WriteJSONError(w, fmt.Errorf("failed to encode response: %w", err))
			return
		}
	}
}

func HandleJSONGet[I, O any](fn QueryResolverFunc[I, O]) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		if r.Method != http.MethodGet {
			w.WriteHeader(http.StatusBadRequest)
			WriteJSONError(w, ErrExpectedGetRequest)
			return
		}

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

		if err := globalSchemaDecoder.Decode(&input, r.URL.Query()); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			WriteJSONError(w, fmt.Errorf("failed to decode request: %w", err))
			return
		}

		if err := model.Validate(input); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			WriteJSONError(w, fmt.Errorf("request validation failed: %w", err))
			return
		}

		output, err := fn(r.Context(), input)
		if err != nil {
			WriteHttpStatusCode(w, err, http.StatusInternalServerError)
			WriteJSONError(w, err)
			return
		}

		if err := json.NewEncoder(w).Encode(output); err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			WriteJSONError(w, fmt.Errorf("failed to encode response: %w", err))
			return
		}
	}
}

func HandleJSONFormPost[I, O any](fn QueryResolverFunc[I, O]) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		var input I

		if r.Method != http.MethodPost || r.Body == nil {
			w.WriteHeader(http.StatusBadRequest)
			WriteJSONError(w, ErrExpectedPostRequest)
			return
		}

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

		// FIXME: 200mb is too small?
		if err := r.ParseMultipartForm(999 << 20); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			WriteJSONError(w, err)
			return
		}

		ms := map[string]any{}

		for key, header := range r.MultipartForm.File {
			file, _, err := r.FormFile(key)
			if err != nil {
				w.WriteHeader(http.StatusBadRequest)
				WriteJSONError(w, err)
			}

			ms[key] = file
			ms[key+"Header"] = header[0]
		}

		decoder, err := mapstructure.NewDecoder(&mapstructure.DecoderConfig{
			WeaklyTypedInput: true,
			Result:           &input,
		})
		if err != nil {
			WriteHttpStatusCode(w, err, http.StatusInternalServerError)
			WriteJSONError(w, err)
			return
		}

		if err := decoder.Decode(ms); err != nil {
			WriteHttpStatusCode(w, err, http.StatusInternalServerError)
			WriteJSONError(w, err)
			return
		}

		output, err := fn(r.Context(), input)
		if err != nil {
			WriteHttpStatusCode(w, err, http.StatusInternalServerError)
			WriteJSONError(w, err)
			return
		}

		if err := json.NewEncoder(w).Encode(output); err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			WriteJSONError(w, fmt.Errorf("failed to encode response: %w", err))
			return
		}
	}
}

func HandleJSONFormPut[I, O any](fn QueryResolverFunc[I, O]) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		var input I

		if r.Method != http.MethodPut || r.Body == nil {
			w.WriteHeader(http.StatusBadRequest)
			WriteJSONError(w, ErrExpectedPostRequest)
			return
		}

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

		// FIXME: 200mb is too small?
		if err := r.ParseMultipartForm(999 << 20); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			WriteJSONError(w, err)
			return
		}

		ms := map[string]any{}

		for key, header := range r.MultipartForm.File {
			file, _, err := r.FormFile(key)
			if err != nil {
				w.WriteHeader(http.StatusBadRequest)
				WriteJSONError(w, err)
			}

			ms[key] = file
			ms[key+"Header"] = header[0]
		}

		decoder, err := mapstructure.NewDecoder(&mapstructure.DecoderConfig{
			WeaklyTypedInput: true,
			Result:           &input,
		})
		if err != nil {
			WriteHttpStatusCode(w, err, http.StatusInternalServerError)
			WriteJSONError(w, err)
			return
		}

		if err := decoder.Decode(ms); err != nil {
			WriteHttpStatusCode(w, err, http.StatusInternalServerError)
			WriteJSONError(w, err)
			return
		}

		output, err := fn(r.Context(), input)
		if err != nil {
			WriteHttpStatusCode(w, err, http.StatusInternalServerError)
			WriteJSONError(w, err)
			return
		}

		if err := json.NewEncoder(w).Encode(output); err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			WriteJSONError(w, fmt.Errorf("failed to encode response: %w", err))
			return
		}
	}
}

func HandleJSONRawPost[I, O any](fn QueryResolverFunc[I, O]) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		var input I

		if r.Method != http.MethodPost || r.Body == nil {
			w.WriteHeader(http.StatusBadRequest)
			WriteJSONError(w, ErrExpectedPostRequest)
			return
		}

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

		decoder, err := mapstructure.NewDecoder(&mapstructure.DecoderConfig{
			WeaklyTypedInput: true,
			Result:           &input,
		})
		if err != nil {
			WriteHttpStatusCode(w, err, http.StatusInternalServerError)
			WriteJSONError(w, err)
			return
		}

		// nolint
		defer r.Body.Close()

		headers := map[string]string{}
		for k := range r.Header {
			headers[k] = r.Header.Get(k)
		}

		if err := decoder.Decode(headers); err != nil {
			WriteHttpStatusCode(w, err, http.StatusInternalServerError)
			WriteJSONError(w, err)
			return
		}

		data := map[string]io.Reader{"body": r.Body}
		if err := decoder.Decode(data); err != nil {
			WriteHttpStatusCode(w, err, http.StatusInternalServerError)
			WriteJSONError(w, err)
			return
		}

		output, err := fn(r.Context(), input)
		if err != nil {
			WriteHttpStatusCode(w, err, http.StatusInternalServerError)
			WriteJSONError(w, err)
			return
		}

		w.WriteHeader(http.StatusAccepted)
		if err := json.NewEncoder(w).Encode(output); err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			WriteJSONError(w, fmt.Errorf("failed to encode response: %w", err))
			return
		}
	}
}
