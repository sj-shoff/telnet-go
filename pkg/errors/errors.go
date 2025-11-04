package errors

import "errors"

var (
	ErrInvalidConfig  = errors.New("invalid config")
	ErrInvalidTimeout = errors.New("invalid timeout")
)
