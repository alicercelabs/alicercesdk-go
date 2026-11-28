package alicercelabs

import (
	"errors"
	"fmt"
	"net"
)

// APIError is returned for every non-2xx response from the API. The
// message always comes from the API's own JSON error envelope
// ({"success": false, "error": "..."}) — even the endpoints whose success
// response is raw bytes (QRCode, Imagem.Transform, Templating.Invoice,
// Functions.Invoke) still report errors this way.
type APIError struct {
	StatusCode int
	Message    string
	RequestID  string
	// RetryAfter is the value of the Retry-After header, in seconds, when
	// the response had one: 429 (quota window) and 503 (the API's
	// rate-limit backend is down and an expensive route is refusing
	// requests until it comes back). Zero when absent.
	RetryAfter int
}

func (e *APIError) Error() string {
	return fmt.Sprintf("alicercelabs: %d %s", e.StatusCode, e.Message)
}

// ConnectionError is returned when the request never got an HTTP answer:
// DNS failure, connection refused, TLS error, timeout, or the connection
// dropped while reading the body. Err is the underlying error from
// net/http.
type ConnectionError struct {
	Err error
}

func (e *ConnectionError) Error() string {
	return "alicercelabs: request failed: " + e.Err.Error()
}

func (e *ConnectionError) Unwrap() error { return e.Err }

// Timeout reports whether the failure was a timeout (the http.Client's
// own Timeout or a dial/read deadline).
func (e *ConnectionError) Timeout() bool {
	var ne net.Error
	return errors.As(e.Err, &ne) && ne.Timeout()
}

// IsNotFound, IsAuthenticationError, IsRateLimit and the other Is*
// helpers are convenience checks for the status codes callers most often
// branch on, equivalent to checking apiErr.StatusCode directly after an
// errors.As(err, &apiErr), but reads better at the call site.

func IsNotFound(err error) bool { return statusIs(err, 404) }

func IsAuthenticationError(err error) bool { return statusIs(err, 401) }

// IsForbidden is 403: the credential is valid but lacks the role, e.g.
// Cron.WorkerStart/WorkerStop called without admin.
func IsForbidden(err error) bool { return statusIs(err, 403) }

func IsRateLimit(err error) bool { return statusIs(err, 429) }

func IsValidationError(err error) bool { return statusIs(err, 400) }

// IsQuotaExceeded is 413: the account's storage quota is used up (KV 32
// MB, Queue 64 MB summed across queues) or it already has the maximum
// number of queues. Delete data before writing more.
func IsQuotaExceeded(err error) bool { return statusIs(err, 413) }

// IsServiceUnavailable is 503. When the API's rate-limit backend is down,
// the expensive routes answer 503 with Retry-After; APIError.RetryAfter
// carries it.
func IsServiceUnavailable(err error) bool { return statusIs(err, 503) }

func statusIs(err error, code int) bool {
	var apiErr *APIError
	if errors.As(err, &apiErr) {
		return apiErr.StatusCode == code
	}
	return false
}
