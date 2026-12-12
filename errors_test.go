package monerium

import (
	"context"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"golang.org/x/oauth2"
)

// startHeaderServer starts a server that answers every request with status,
// header and responseBody, and returns a client for it.
func startHeaderServer(t *testing.T, status int, header http.Header, responseBody string) *Client {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		maps.Copy(w.Header(), header)
		w.WriteHeader(status)
		_, _ = io.WriteString(w, responseBody)
	}))
	t.Cleanup(srv.Close)
	return newServerClient(t, srv.URL)
}

// doAPIError calls do and returns the *APIError its error must hold.
func doAPIError(t *testing.T, client *Client, method, path string, query url.Values) (*APIError, error) {
	t.Helper()
	err := client.do(t.Context(), method, path, query, nil, nil)
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("error = %v, want an *APIError", err)
	}
	return apiErr, err
}

func TestAPIErrorJSONValidation(t *testing.T) {
	body := `{"code":400,"status":"Bad Request","message":"Validation failed","errors":{"amount":"must be positive"}}`
	client := startHeaderServer(t, http.StatusBadRequest, http.Header{"Content-Type": {"application/json"}}, body)
	apiErr, err := doAPIError(t, client, http.MethodPost, "/orders", nil)
	if apiErr.StatusCode != 400 || apiErr.Code != 400 || apiErr.Status != "Bad Request" || apiErr.Message != "Validation failed" {
		t.Errorf("APIError = %+v, want status 400, code 400, Bad Request, Validation failed", apiErr)
	}
	if len(apiErr.Errors) != 1 || apiErr.Errors["amount"] != "must be positive" {
		t.Errorf("Errors = %v, want amount: must be positive", apiErr.Errors)
	}
	if apiErr.Body != "" {
		t.Errorf("Body = %q, want empty", apiErr.Body)
	}
	if want := "monerium: POST /orders: 400 Bad Request: Validation failed"; err.Error() != want {
		t.Errorf("error = %q, want %q", err, want)
	}
}

func TestAPIErrorServerErrorShape(t *testing.T) {
	srv, _ := startCaptureServer(t, http.StatusInternalServerError, `{"code":500,"status":"Internal Server Error"}`)
	apiErr, err := doAPIError(t, newServerClient(t, srv.URL), http.MethodGet, "/orders", nil)
	if apiErr.Code != 500 || apiErr.Message != "" || apiErr.Body != "" {
		t.Errorf("APIError = %+v, want code 500, no message and no body", apiErr)
	}
	if want := "monerium: GET /orders: 500 Internal Server Error"; err.Error() != want {
		t.Errorf("error = %q, want %q", err, want)
	}
}

func TestAPIErrorNonJSONBodies(t *testing.T) {
	html := "<html><body><h1>502 Bad Gateway</h1></body></html>"
	tests := []struct {
		name      string
		status    int
		header    http.Header
		body      string
		wantError string
	}{
		{"HTML", http.StatusBadGateway, http.Header{"Content-Type": {"text/html"}}, html, "monerium: GET /orders: 502 Bad Gateway"},
		{"empty", http.StatusServiceUnavailable, nil, "", "monerium: GET /orders: 503 Service Unavailable"},
		{"plain text", http.StatusInternalServerError, nil, "oops", "monerium: GET /orders: 500 Internal Server Error"},
		{"malformed JSON", http.StatusBadRequest, nil, "{not json", "monerium: GET /orders: 400 Bad Request"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := startHeaderServer(t, tt.status, tt.header, tt.body)
			apiErr, err := doAPIError(t, client, http.MethodGet, "/orders", nil)
			if apiErr.StatusCode != tt.status || apiErr.Code != 0 || apiErr.Status != "" || apiErr.Message != "" {
				t.Errorf("APIError = %+v, want status %d and no Monerium fields", apiErr, tt.status)
			}
			if apiErr.Body != tt.body {
				t.Errorf("Body = %q, want %q", apiErr.Body, tt.body)
			}
			if err.Error() != tt.wantError {
				t.Errorf("error = %q, want %q", err, tt.wantError)
			}
		})
	}
}

func TestAPIErrorTruncatesBody(t *testing.T) {
	srv, _ := startCaptureServer(t, http.StatusBadGateway, "<html>"+strings.Repeat("x", 600))
	apiErr, _ := doAPIError(t, newServerClient(t, srv.URL), http.MethodGet, "/orders", nil)
	if len(apiErr.Body) != 512 {
		t.Errorf("len(Body) = %d, want 512", len(apiErr.Body))
	}
}

func TestAPIErrorRetryAfter(t *testing.T) {
	tests := []struct {
		name   string
		header http.Header
		want   time.Duration
	}{
		{"seconds", http.Header{"Retry-After": {"30"}}, 30 * time.Second},
		{"absent", nil, 0},
		{"garbage", http.Header{"Retry-After": {"soon"}}, 0},
		{"negative", http.Header{"Retry-After": {"-5"}}, 0},
		{"HTTP-date", http.Header{"Retry-After": {"Wed, 21 Oct 2026 07:28:00 GMT"}}, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := startHeaderServer(t, http.StatusTooManyRequests, tt.header, "")
			apiErr, err := doAPIError(t, client, http.MethodGet, "/orders", nil)
			if apiErr.RetryAfter != tt.want {
				t.Errorf("RetryAfter = %v, want %v", apiErr.RetryAfter, tt.want)
			}
			if !errors.Is(err, ErrRateLimited) {
				t.Errorf("errors.Is(%v, ErrRateLimited) = false, want true", err)
			}
		})
	}
}

func TestAPIErrorRequestID(t *testing.T) {
	client := startHeaderServer(t, http.StatusNotFound, http.Header{"X-Request-Id": {"req-123"}}, "")
	apiErr, _ := doAPIError(t, client, http.MethodGet, "/orders", nil)
	if apiErr.RequestID != "req-123" {
		t.Errorf("RequestID = %q, want %q", apiErr.RequestID, "req-123")
	}
}

func TestAPIErrorMethodAndPathWithoutQuery(t *testing.T) {
	srv, _ := startCaptureServer(t, http.StatusNotFound, "")
	query := url.Values{"secret": {"x"}}
	apiErr, err := doAPIError(t, newServerClient(t, srv.URL), http.MethodGet, "/orders/abc", query)
	if apiErr.Method != http.MethodGet || apiErr.Path != "/orders/abc" {
		t.Errorf("Method, Path = %q, %q, want GET, /orders/abc", apiErr.Method, apiErr.Path)
	}
	for _, text := range []string{err.Error(), fmt.Sprintf("%+v", apiErr)} {
		if strings.Contains(text, "secret=x") {
			t.Errorf("%q contains the query string", text)
		}
	}
}

func TestAPIErrorSentinels(t *testing.T) {
	sentinels := []error{ErrNotFound, ErrUnauthorized, ErrRateLimited, ErrValidation}
	tests := []struct {
		status int
		want   error
	}{
		{http.StatusUnauthorized, ErrUnauthorized},
		{http.StatusNotFound, ErrNotFound},
		{http.StatusTooManyRequests, ErrRateLimited},
		{http.StatusBadRequest, ErrValidation},
		{http.StatusUnprocessableEntity, ErrValidation},
		{http.StatusInternalServerError, nil},
	}
	for _, tt := range tests {
		t.Run(http.StatusText(tt.status), func(t *testing.T) {
			srv, _ := startCaptureServer(t, tt.status, "")
			_, err := doAPIError(t, newServerClient(t, srv.URL), http.MethodGet, "/orders", nil)
			wrapped := fmt.Errorf("outer: %w", err)
			var apiErr *APIError
			if !errors.As(wrapped, &apiErr) || apiErr.StatusCode != tt.status {
				t.Errorf("errors.As(%v) did not yield status %d", wrapped, tt.status)
			}
			for _, sentinel := range sentinels {
				want := sentinel == tt.want
				if got := errors.Is(err, sentinel); got != want {
					t.Errorf("errors.Is(%v, %v) = %v, want %v", err, sentinel, got, want)
				}
				if got := errors.Is(wrapped, sentinel); got != want {
					t.Errorf("errors.Is(%v, %v) = %v, want %v", wrapped, sentinel, got, want)
				}
			}
		})
	}
}

func TestNewAPIErrorReadFailure(t *testing.T) {
	client, _ := startBlockingServer(t, func(w http.ResponseWriter) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = io.WriteString(w, `{"code":`)
		w.(http.Flusher).Flush()
	})
	ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer cancel()

	err := client.do(ctx, http.MethodGet, "/orders", nil, nil, nil)
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusInternalServerError {
		t.Fatalf("error = %v, want an *APIError with status 500", err)
	}
	assertContextError(t, err, context.DeadlineExceeded, "monerium: GET /orders: 500 Internal Server Error: read body: ")
}

func TestDoLeavesOutOnErrorResponse(t *testing.T) {
	srv, _ := startCaptureServer(t, http.StatusBadRequest, `{"code":400,"status":"Bad Request","message":"Validation failed"}`)
	client := newServerClient(t, srv.URL)
	var out map[string]any
	if err := client.do(t.Context(), http.MethodGet, "/orders", nil, nil, &out); err == nil {
		t.Fatal("error = nil, want an *APIError")
	}
	if out != nil {
		t.Errorf("out = %v, want nil", out)
	}
}

// nilRequestTransport answers every request with an empty-bodied response
// of status that, unlike one from http.Transport, carries no Request.
type nilRequestTransport struct {
	status int
}

func (rt nilRequestTransport) RoundTrip(*http.Request) (*http.Response, error) {
	return &http.Response{StatusCode: rt.status, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(""))}, nil
}

func TestAPIErrorResponseWithoutRequest(t *testing.T) {
	httpClient := &http.Client{Transport: nilRequestTransport{status: http.StatusInternalServerError}}
	client := newServerClient(t, "https://api.example.com", WithHTTPClient(httpClient))
	apiErr, _ := doAPIError(t, client, http.MethodGet, "/orders", nil)
	if apiErr.StatusCode != http.StatusInternalServerError || apiErr.Method != http.MethodGet || apiErr.Path != "/orders" {
		t.Errorf("APIError = %+v, want status 500, GET and /orders", apiErr)
	}
}

func TestTokenAPIErrorResponseWithoutRequest(t *testing.T) {
	retrieveErr := &oauth2.RetrieveError{Response: &http.Response{StatusCode: http.StatusUnauthorized}}
	_, client := startTokenSourceClient(t, failingTokenSource{err: retrieveErr})
	apiErr, err := doAPIError(t, client, http.MethodGet, "/orders", nil)
	if apiErr.StatusCode != http.StatusUnauthorized || apiErr.Method != "" || apiErr.Path != "" {
		t.Errorf("APIError = %+v, want status 401 with no method and no path", apiErr)
	}
	if !errors.Is(err, ErrUnauthorized) {
		t.Errorf("errors.Is(%v, ErrUnauthorized) = false, want true", err)
	}
	var reached *oauth2.RetrieveError
	if !errors.As(err, &reached) {
		t.Errorf("error = %v, want one holding an *oauth2.RetrieveError", err)
	}
}
