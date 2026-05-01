// Package domain defines canonical sentinel errors for the entire application.
// Using errors.New (rather than typed structs) lets callers use errors.Is
// across package boundaries without importing concrete error types.
package domain

import "errors"

var (
	ErrNotFound            = errors.New("not found")
	ErrAlreadyExists       = errors.New("already exists")
	ErrInvalidInput        = errors.New("invalid input")
	ErrUnauthorized        = errors.New("unauthorized")
	ErrForbidden           = errors.New("forbidden")
	ErrProviderError       = errors.New("provider error")
	ErrNoProviderAvailable = errors.New("no provider available")
	ErrIdempotencyConflict = errors.New("idempotency key conflict")
	ErrRateLimitExceeded   = errors.New("rate limit exceeded")
)
