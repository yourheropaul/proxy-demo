package auth

import "github.com/yourheropaul/proxy-demo/stdlib/server"

var (
	ErrUserAlreadyRegistered       = server.NewDuplicateError("email is already registered")
	ErrNoAuthToken                 = server.NewBadRequestError("no auth token provided")
	ErrInvalidAuthToken            = server.NewBadRequestError("invalid auth token")
	ErrAuthTokenVerificationFailed = server.NewBadRequestError("auth token verification failed")
	ErrAuthTokenNotFound           = server.NewBadRequestError("auth token not found")
	ErrAuthTokenExpired            = server.NewRetryableCredentialsExpiredError("auth token expired")
	ErrLoginTokenNotFound          = server.NewBadRequestError("login token not found")
	ErrLoginTokenExpired           = server.NewUnretryableCredentialsExpiredError("login token expired")
	ErrUserNotFound                = server.NewBadRequestError("user not found")
	ErrNotAuthorised               = server.NewUnauthorizedError("not authorised")
	ErrTooManyLoginRequests        = server.NewTooManyRequestsError("too many login requests")
	ErrCodeNotFound                = server.NewBadRequestError("code not found")
	ErrCodeNotConfirmed            = server.NewBadRequestError("code not confirmed")
)

func NoValidAuthToken(err error) bool {
	switch err {
	case ErrNoAuthToken, ErrAuthTokenNotFound, ErrInvalidAuthToken, ErrAuthTokenVerificationFailed, ErrAuthTokenExpired:
		return true

	default:
		return false
	}
}
