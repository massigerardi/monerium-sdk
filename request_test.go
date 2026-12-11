package monerium

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// capturedRequest is what a capture server received.
type capturedRequest struct {
	method string
	url    *url.URL
	header http.Header
	body   string
}

// startCaptureServer starts a server that sends each request it receives on
// the returned channel and answers with status and responseBody.
func startCaptureServer(t *testing.T, status int, responseBody string) (*httptest.Server, <-chan capturedRequest) {
	t.Helper()
	captured := make(chan capturedRequest, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Errorf("read request body error = %v", err)
		}
		captured <- capturedRequest{method: r.Method, url: r.URL, header: r.Header.Clone(), body: string(body)}
		w.WriteHeader(status)
		_, _ = io.WriteString(w, responseBody)
	}))
	t.Cleanup(srv.Close)
	return srv, captured
}

// newServerClient returns a client for the environment at baseURL.
func newServerClient(t *testing.T, baseURL string, opts ...Option) *Client {
	t.Helper()
	client, err := NewClient(Environment(baseURL), opts...)
	if err != nil {
		t.Fatalf("NewClient error = %v", err)
	}
	return client
}

// startBlockingServer starts a server whose handler signals reached, runs
// beforeBlock, then blocks until the request is cancelled or the test ends.
func startBlockingServer(t *testing.T, beforeBlock func(http.ResponseWriter)) (*Client, <-chan struct{}) {
	t.Helper()
	reached := make(chan struct{}, 1)
	testDone := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reached <- struct{}{}
		beforeBlock(w)
		select {
		case <-r.Context().Done():
		case <-testDone:
		}
	}))
	t.Cleanup(srv.Close)
	t.Cleanup(func() { close(testDone) })
	return newServerClient(t, srv.URL), reached
}

func TestDoSendsAcceptAndUserAgent(t *testing.T) {
	tests := []struct {
		name          string
		method        string
		body          any
		opts          []Option
		wantUserAgent string
	}{
		{"GET without body", http.MethodGet, nil, nil, "monerium-sdk-go/" + version},
		{"POST with body", http.MethodPost, map[string]string{"a": "b"}, nil, "monerium-sdk-go/" + version},
		{
			"custom user agent", http.MethodGet, nil, []Option{WithUserAgent("blinx/1.0")},
			"monerium-sdk-go/" + version + " blinx/1.0",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv, captured := startCaptureServer(t, http.StatusOK, "{}")
			client := newServerClient(t, srv.URL, tt.opts...)
			if err := client.do(t.Context(), tt.method, "/orders", nil, tt.body, nil); err != nil {
				t.Fatalf("do error = %v", err)
			}
			got := <-captured
			assertHeader(t, got.header, "Accept", acceptHeaderV2)
			assertHeader(t, got.header, "User-Agent", tt.wantUserAgent)
		})
	}
}

func TestSendSetsHeadersOnRequestBuiltElsewhere(t *testing.T) {
	tests := []struct {
		name   string
		preset http.Header
	}{
		{"no headers", http.Header{}},
		{"other Accept and User-Agent", http.Header{"Accept": {"application/json"}, "User-Agent": {"other/1.0"}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv, captured := startCaptureServer(t, http.StatusOK, "")
			client := newServerClient(t, srv.URL)
			req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, srv.URL+"/files", nil)
			if err != nil {
				t.Fatalf("NewRequestWithContext error = %v", err)
			}
			req.Header = tt.preset
			resp, err := client.send(req)
			if err != nil {
				t.Fatalf("send error = %v", err)
			}
			drainAndClose(resp.Body)
			got := <-captured
			assertHeader(t, got.header, "Accept", acceptHeaderV2)
			assertHeader(t, got.header, "User-Agent", "monerium-sdk-go/"+version)
		})
	}
}

// recordingTransport counts the requests it passes to http.DefaultTransport.
type recordingTransport struct {
	requests atomic.Int32
}

func (rt *recordingTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	rt.requests.Add(1)
	return http.DefaultTransport.RoundTrip(req)
}

func TestDoUsesCustomHTTPClient(t *testing.T) {
	srv, captured := startCaptureServer(t, http.StatusOK, "{}")
	transport := &recordingTransport{}
	client := newServerClient(t, srv.URL, WithHTTPClient(&http.Client{Transport: transport}))
	if err := client.do(t.Context(), http.MethodGet, "/orders", nil, nil, nil); err != nil {
		t.Fatalf("do error = %v", err)
	}
	if got := transport.requests.Load(); got != 1 {
		t.Errorf("transport saw %d requests, want 1", got)
	}
	assertHeader(t, (<-captured).header, "Accept", acceptHeaderV2)
}

func TestDoPreCancelledContext(t *testing.T) {
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		calls.Add(1)
	}))
	t.Cleanup(srv.Close)
	client := newServerClient(t, srv.URL)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	err := client.do(ctx, http.MethodGet, "/orders", nil, nil, nil)
	assertContextError(t, err, context.Canceled, "monerium: GET /orders: ")
	if got := calls.Load(); got != 0 {
		t.Errorf("handler called %d times, want 0", got)
	}
}

func TestDoCancelWhileWaitingForHeaders(t *testing.T) {
	client, reached := startBlockingServer(t, func(http.ResponseWriter) {})
	ctx, cancel := context.WithCancel(t.Context())
	go func() {
		<-reached
		cancel()
	}()

	err := client.do(ctx, http.MethodGet, "/orders", nil, nil, nil)
	assertContextError(t, err, context.Canceled, "monerium: GET /orders: ")
}

func TestDoDeadlineWhileWaitingForHeaders(t *testing.T) {
	client, _ := startBlockingServer(t, func(http.ResponseWriter) {})
	ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer cancel()

	query := url.Values{"secret": {"x"}}
	err := client.do(ctx, http.MethodGet, "/orders", query, nil, nil)
	assertContextError(t, err, context.DeadlineExceeded, "monerium: GET /orders: ")
	if strings.Contains(err.Error(), "secret=x") {
		t.Errorf("error %q contains the query string", err)
	}
}

func TestDoDeadlineWhileReadingBody(t *testing.T) {
	client, _ := startBlockingServer(t, func(w http.ResponseWriter) {
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, `{"id":`)
		w.(http.Flusher).Flush()
	})
	ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer cancel()

	var out map[string]any
	query := url.Values{"secret": {"x"}}
	err := client.do(ctx, http.MethodGet, "/orders", query, nil, &out)
	assertContextError(t, err, context.DeadlineExceeded, "monerium: GET /orders: decode response: ")
	if strings.Contains(err.Error(), "secret=x") {
		t.Errorf("error %q contains the query string", err)
	}
}

// assertHeader checks that header has want as its value for key.
func assertHeader(t *testing.T, header http.Header, key, want string) {
	t.Helper()
	if got := header.Get(key); got != want {
		t.Errorf("%s = %q, want %q", key, got, want)
	}
}

// assertContextError checks that err matches target and starts with prefix.
func assertContextError(t *testing.T, err, target error, prefix string) {
	t.Helper()
	if !errors.Is(err, target) {
		t.Fatalf("error = %v, want one matching %v", err, target)
	}
	if !strings.HasPrefix(err.Error(), prefix) {
		t.Errorf("error %q does not start with %q", err, prefix)
	}
}
