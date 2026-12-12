package monerium

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"

	"golang.org/x/oauth2"
)

const (
	// maxErrorBodyBytes bounds how much of an error response body is read.
	maxErrorBodyBytes = 64 << 10
	// maxErrorBodyExcerpt is how much of a non-JSON error body APIError keeps.
	maxErrorBodyExcerpt = 512
)

var (
	// ErrNotFound matches an *APIError for a 404 Not Found response.
	ErrNotFound = errors.New("monerium: not found")
	// ErrUnauthorized matches an *APIError for a 401 Unauthorized response.
	ErrUnauthorized = errors.New("monerium: unauthorized")
	// ErrRateLimited matches an *APIError for a 429 Too Many Requests
	// response. The SDK never retries; see [APIError.RetryAfter].
	ErrRateLimited = errors.New("monerium: rate limited")
	// ErrValidation matches an *APIError for a 400 Bad Request or a
	// 422 Unprocessable Entity response.
	ErrValidation = errors.New("monerium: validation failed")
	// ErrReauthorizationRequired matches the error of a call on a
	// [Client.ForUser] client whose token can no longer be refreshed: it has
	// no refresh token, or Monerium rejected the refresh token with a 400 or
	// 401. The user must authorize the app again through
	// [Client.AuthCodeURL] and [Client.Exchange].
	ErrReauthorizationRequired = errors.New("monerium: reauthorization required")
)

// APIError is the error returned for an HTTP response outside 200-299.
// Use [errors.As] to read its fields and [errors.Is] to match it against
// [ErrNotFound], [ErrUnauthorized], [ErrRateLimited], [ErrValidation] and
// [ErrReauthorizationRequired].
type APIError struct {
	// StatusCode is the HTTP status of the response, never taken from the body.
	StatusCode int
	// Code is Monerium's code from a JSON error body, or 0.
	Code int
	// Status is Monerium's status from a JSON error body, or "".
	Status string
	// Message is Monerium's message from a JSON error body, or "".
	Message string
	// Errors maps field names to messages from a JSON error body's errors
	// object, as received. It is nil when the body has none.
	Errors map[string]string
	// RetryAfter is the Retry-After response header when it is a
	// non-negative number of seconds, and 0 otherwise.
	RetryAfter time.Duration
	// Method is the request method. It is empty when the response carries
	// no request, such as a token-source error whose response has none.
	Method string
	// Path is the request URL path, without the query string. It is empty
	// when the response carries no request, like Method.
	Path string
	// RequestID is the X-Request-Id response header, or "".
	RequestID string
	// Body holds the first 512 bytes of a body that is not a Monerium JSON
	// error, such as an HTML page or plain text. It is empty when the body
	// was empty or decoded as JSON.
	Body string

	// cause is the error the response was reported through, such as an
	// *oauth2.RetrieveError from the token endpoint, or nil.
	cause error
	// reauthorizationRequired reports a rejected user token refresh, which
	// matches ErrReauthorizationRequired.
	reauthorizationRequired bool
}

// errorBody is the JSON shape of a Monerium error response.
type errorBody struct {
	Code    int               `json:"code"`
	Status  string            `json:"status"`
	Message string            `json:"message"`
	Errors  map[string]string `json:"errors"`
}

// Error returns the method, path, status code, status and message, with
// every control character replaced by a space. It never includes Body,
// Errors, headers or the query string.
func (e *APIError) Error() string {
	text := fmt.Sprintf("monerium: %s %s: %d", e.Method, e.Path, e.StatusCode)
	if status := e.statusText(); status != "" {
		text += " " + status
	}
	if e.Message != "" {
		text += ": " + e.Message
	}
	return strings.Map(replaceControlCharacter, text)
}

// replaceControlCharacter returns a space for an ASCII control character
// and r otherwise.
func replaceControlCharacter(r rune) rune {
	if isControlCharacter(r) {
		return ' '
	}
	return r
}

// Is reports whether target is the sentinel matching e's status code, or
// ErrReauthorizationRequired for a rejected user token refresh.
func (e *APIError) Is(target error) bool {
	switch target {
	case ErrNotFound:
		return e.StatusCode == http.StatusNotFound
	case ErrUnauthorized:
		return e.StatusCode == http.StatusUnauthorized
	case ErrRateLimited:
		return e.StatusCode == http.StatusTooManyRequests
	case ErrValidation:
		return e.StatusCode == http.StatusBadRequest || e.StatusCode == http.StatusUnprocessableEntity
	case ErrReauthorizationRequired:
		return e.reauthorizationRequired
	}
	return false
}

// Unwrap returns the underlying error for a token-endpoint failure, an
// *oauth2.RetrieveError, so [errors.As] can reach it. It returns nil for
// other responses.
func (e *APIError) Unwrap() error {
	return e.cause
}

// statusText returns Status, or the standard text for StatusCode when the
// body carried no status.
func (e *APIError) statusText() string {
	if e.Status != "" {
		return e.Status
	}
	return http.StatusText(e.StatusCode)
}

// newAPIError builds the error for a non-2xx response to req from its
// status, headers and at most maxErrorBodyBytes of its body. It does not
// close the body. A failed body read is returned wrapped with the
// *APIError built from what was read.
func newAPIError(req *http.Request, resp *http.Response) error {
	data, readErr := io.ReadAll(io.LimitReader(resp.Body, maxErrorBodyBytes))
	apiErr := newAPIErrorFromBody(req, resp, data)
	if readErr != nil {
		return fmt.Errorf("%w: read body: %w", apiErr, readErr)
	}
	return apiErr
}

// newAPIErrorFromBody builds the error for a non-2xx response to req from
// its status, headers and data, its already-read body. A nil req falls back
// to resp.Request.
func newAPIErrorFromBody(req *http.Request, resp *http.Response, data []byte) *APIError {
	if req == nil {
		req = resp.Request
	}
	apiErr := &APIError{
		StatusCode: resp.StatusCode,
		RetryAfter: parseRetryAfter(resp.Header.Get("Retry-After")),
		RequestID:  resp.Header.Get("X-Request-Id"),
	}
	apiErr.setRequest(req)
	apiErr.setBody(data)
	return apiErr
}

// setRequest fills Method and Path from req, and leaves them empty when req
// or its URL is nil.
func (e *APIError) setRequest(req *http.Request) {
	if req == nil {
		return
	}
	e.Method = req.Method
	if req.URL != nil {
		e.Path = req.URL.Path
	}
}

// newTokenAPIError returns err when it is an *APIError, such as one a user
// token source built, and otherwise the *APIError for the token-endpoint
// response in err, keeping err's *oauth2.RetrieveError as its cause. It
// returns nil when err holds no *oauth2.RetrieveError with a response.
func newTokenAPIError(err error) *APIError {
	if apiErr, ok := err.(*APIError); ok {
		return apiErr
	}
	var retrieveErr *oauth2.RetrieveError
	if !errors.As(err, &retrieveErr) || retrieveErr.Response == nil {
		return nil
	}
	apiErr := newAPIErrorFromBody(nil, retrieveErr.Response, retrieveErr.Body)
	apiErr.cause = retrieveErr
	return apiErr
}

// setBody fills the Monerium fields from data when it decodes as a JSON
// error, and keeps an excerpt of data in Body when it does not.
func (e *APIError) setBody(data []byte) {
	var decoded errorBody
	if err := json.Unmarshal(data, &decoded); err != nil {
		e.Body = string(data[:min(len(data), maxErrorBodyExcerpt)])
		return
	}
	e.Code = decoded.Code
	e.Status = decoded.Status
	e.Message = decoded.Message
	e.Errors = decoded.Errors
}

// parseRetryAfter returns value as a duration when it is a non-negative
// number of seconds that fits in a time.Duration, and 0 otherwise.
func parseRetryAfter(value string) time.Duration {
	seconds, err := strconv.ParseInt(value, 10, 64)
	if err != nil || seconds < 0 || seconds > math.MaxInt64/int64(time.Second) {
		return 0
	}
	return time.Duration(seconds) * time.Second
}
