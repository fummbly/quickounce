// Package errors for declaring custom errors for the server
package errors

import "errors"

var (
	ErrFailedToCreateUser     = errors.New("failed to create user")
	ErrInvalidUserCredentials = errors.New("invalid user credentials")
)
