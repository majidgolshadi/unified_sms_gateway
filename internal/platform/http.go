package platform

import (
	"net/http"
	"time"

	"github.com/hashicorp/go-retryablehttp"
)

// NewHTTPClient returns a retryable HTTP client suitable for provider API calls.
// Retries up to 3 times with exponential backoff on 5xx and connection errors.
func NewHTTPClient() *http.Client {
	retryClient := retryablehttp.NewClient()
	retryClient.RetryMax = 3
	retryClient.RetryWaitMin = 500 * time.Millisecond
	retryClient.RetryWaitMax = 5 * time.Second
	retryClient.Logger = nil // silence default logger; callers use slog

	std := retryClient.StandardClient()
	std.Timeout = 30 * time.Second
	return std
}
