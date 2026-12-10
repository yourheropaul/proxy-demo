package server

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/broothie/option"
	"github.com/broothie/qst"
	"github.com/stretchr/testify/require"
)

type mockInput struct {
	A int
}

type mockOutput struct {
	B int
}

const mockBadGatewayErrorMessage = "bad gateway"

var errMockBadGatewayError = NewHTTPError(http.StatusBadGateway, mockBadGatewayErrorMessage)

func mockErrorThrowingResolverFunction(_ context.Context, i mockInput) (mockOutput, error) {
	return mockOutput{}, errMockBadGatewayError
}

func mockDuplicatingResolverFunc(_ context.Context, i mockInput) (mockOutput, error) {
	return mockOutput{
		B: i.A,
	}, nil
}

func bodyReadCloser[T any](t *testing.T, input T) io.ReadCloser {
	body := bytes.Buffer{}

	require.NoError(
		t,
		json.NewEncoder(&body).Encode(input),
	)

	return io.NopCloser(&body)
}

func readFromResult[T any](t *testing.T, input io.Reader) (output T) {
	require.NoError(t, json.NewDecoder(input).Decode(&output))
	return
}

func requireReadToBeEqual[T any](t *testing.T, expected T, input io.Reader) {
	got := readFromResult[T](t, input)
	require.Equal(t, expected, got)
}

func Test_AJsonPOSTHandlerCanParseInputAndCallItsFunction(t *testing.T) {
	for _, test := range []struct {
		name       string
		function   func(context.Context, mockInput) (mockOutput, error)
		input      io.ReadCloser
		output     mockOutput
		error      JSONError
		statusCode int
	}{
		{
			name:       "no body -> 400",
			function:   mockDuplicatingResolverFunc,
			error:      WrapJSONError(ErrExpectedPostRequest),
			statusCode: http.StatusBadRequest,
		},
		{
			name:       "error message -> 502",
			function:   mockErrorThrowingResolverFunction,
			input:      bodyReadCloser(t, mockInput{A: 1}),
			error:      WrapJSONError(errMockBadGatewayError),
			statusCode: http.StatusBadGateway,
		},
		{
			name:       "valid body-> 200",
			function:   mockDuplicatingResolverFunc,
			input:      bodyReadCloser(t, mockInput{A: 1}),
			output:     mockOutput{B: 1},
			statusCode: http.StatusOK,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			options := []option.Option[*http.Request]{}

			if test.input != nil {
				options = append(options, qst.WithBodyReader(test.input))
			}

			req, err := qst.New(
				http.MethodPost,
				"https://ritualstudio.net/service",
				options...,
			)
			require.NoError(t, err)

			writer := httptest.NewRecorder()

			handler := HandleJSONPost(test.function)
			handler(writer, req)

			result := writer.Result()
			require.Equal(t, test.statusCode, result.StatusCode)

			if test.output != (mockOutput{}) {
				requireReadToBeEqual(t, test.output, result.Body)
			}

			if test.error != (JSONError{}) {
				requireReadToBeEqual(t, test.error, result.Body)
			}
		})
	}
}

func Test_AJsonGETHandlerCanParseInputAndCallItsFunction(t *testing.T) {
	for _, test := range []struct {
		name       string
		function   func(context.Context, mockInput) (mockOutput, error)
		query      string
		output     mockOutput
		error      JSONError
		statusCode int
	}{
		{
			name:       "error message -> 502",
			function:   mockErrorThrowingResolverFunction,
			error:      WrapJSONError(errMockBadGatewayError),
			statusCode: http.StatusBadGateway,
		},
		{
			name:       "valid body-> 200",
			function:   mockDuplicatingResolverFunc,
			query:      "?a=1",
			output:     mockOutput{B: 1},
			statusCode: http.StatusOK,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			req, err := qst.New(
				http.MethodGet,
				"https://ritualstudio.net/service"+test.query,
			)
			require.NoError(t, err)

			writer := httptest.NewRecorder()

			handler := HandleJSONGet(test.function)
			handler(writer, req)

			result := writer.Result()
			require.Equal(t, test.statusCode, result.StatusCode)

			if test.output != (mockOutput{}) {
				requireReadToBeEqual(t, test.output, result.Body)
			}

			if test.error != (JSONError{}) {
				requireReadToBeEqual(t, test.error, result.Body)
			}
		})
	}
}
