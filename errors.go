package midjourney

import (
	"fmt"
	"net/http"
)

// APIError is returned for a non-2xx upstream response. Use errors.As to read
// the status code and decide whether to retry.
type APIError struct {
	// StatusCode is the HTTP status of the upstream response.
	StatusCode int
	// Body is the start of the response body, truncated to 512 bytes.
	Body string
}

// Error implements error.
func (e *APIError) Error() string {
	return fmt.Sprintf("midjourney: unexpected status %d: %s", e.StatusCode, e.Body)
}

// Temporary reports whether retrying the same request may succeed:
// rate limiting (429) and server errors (5xx). Other 4xx responses mean the
// request itself is wrong and retrying will not help.
func (e *APIError) Temporary() bool {
	return e.StatusCode == http.StatusTooManyRequests || e.StatusCode >= 500
}
