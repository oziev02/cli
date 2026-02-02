package domain

import "errors"

var (
	ErrQuorumNotReached  = errors.New("quorum not reached")
	ErrInvalidPattern    = errors.New("invalid pattern")
	ErrServerUnavailable = errors.New("server unavailable")
	ErrInvalidResponse   = errors.New("invalid response from server")
)
