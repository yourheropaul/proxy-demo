package server

import (
	"fmt"
	"net/http"

	"github.com/pkg/errors"
)

const (
	HTTPStatusCredentialsExpiredRetryable   = 419
	HTTPStatusCredentialsExpiredUnretryable = 420
)

type HTTPError struct {
	statusCode int
	message    string
}

func NewHTTPError(statusCode int, format string, args ...any) *HTTPError {
	return &HTTPError{
		statusCode: statusCode,
		message:    fmt.Sprintf(format, args...),
	}
}

func NewNotFoundError(format string, args ...any) *HTTPError {
	return NewHTTPError(http.StatusNotFound, format, args...)
}

func NewBadRequestError(format string, args ...any) *HTTPError {
	return NewHTTPError(http.StatusBadRequest, format, args...)
}

func NewRetryableCredentialsExpiredError(format string, args ...any) *HTTPError {
	return NewHTTPError(HTTPStatusCredentialsExpiredRetryable, format, args...)
}

func NewUnretryableCredentialsExpiredError(format string, args ...any) *HTTPError {
	return NewHTTPError(HTTPStatusCredentialsExpiredUnretryable, format, args...)
}

func NewUnauthorizedError(format string, args ...any) *HTTPError {
	return NewHTTPError(http.StatusUnauthorized, format, args...)
}

func NewTooManyRequestsError(format string, args ...any) *HTTPError {
	return NewHTTPError(http.StatusTooManyRequests, format, args...)
}

func NewDuplicateError(format string, args ...any) *HTTPError {
	return NewHTTPError(http.StatusConflict, format, args...)
}

func NewConflictError(format string, args ...any) *HTTPError {
	return NewHTTPError(http.StatusConflict, format, args...)
}

func NewInternalServerError(format string, args ...any) *HTTPError {
	return NewHTTPError(http.StatusInternalServerError, format, args...)
}

func (h HTTPError) Error() string {
	return h.message
}

func (h HTTPError) StatusCode() int {
	return h.statusCode
}

func WrapHTTPError(err error, desc string) error {
	he, ok := err.(*HTTPError)
	if !ok {
		return errors.Wrap(err, desc)
	}

	return NewHTTPError(he.StatusCode(), "%s: %s", desc, he.Error())
}

type HTTPErrorSet string

func NewHTTPErrorSet(s string) HTTPErrorSet {
	return HTTPErrorSet(s)
}

func (s HTTPErrorSet) Wrap(err error) error {
	return WrapHTTPError(err, string(s))
}
