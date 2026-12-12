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

func TestDoEmptySuccessBody(t *testing.T) {
	for _, status := range []int{http.StatusOK, http.StatusCreated, http.StatusAccepted, http.StatusNoContent} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			client := startHeaderServer(t, status, nil, "")
			var out map[string]any
			if err := client.do(t.Context(), http.MethodPost, "/x", nil, nil, &out); err != nil {
				t.Fatalf("do error = %v, want nil", err)
			}
			if out != nil {
				t.Errorf("out = %v, want nil", out)
			}
		})
	}
}

func TestDoStatusReportsSuccessStatus(t *testing.T) {
	for _, status := range []int{http.StatusOK, http.StatusCreated, http.StatusAccepted, http.StatusNoContent} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			client := startHeaderServer(t, status, nil, "")
			got, err := client.doStatus(t.Context(), http.MethodPost, "/x", nil, nil, nil)
			if err != nil {
				t.Fatalf("doStatus error = %v, want nil", err)
			}
			if got != status {
				t.Errorf("doStatus status = %d, want %d", got, status)
			}
		})
	}
}

func TestDoStatusReportsStatusOnDecodeError(t *testing.T) {
	client := startHeaderServer(t, http.StatusOK, nil, "<html>not JSON</html>")
	var out map[string]any
	got, err := client.doStatus(t.Context(), http.MethodPost, "/x", nil, nil, &out)
	if prefix := "monerium: POST /x: decode response: "; err == nil || !strings.HasPrefix(err.Error(), prefix) {
		t.Errorf("doStatus error = %v, want one starting with %q", err, prefix)
	}
	if got != http.StatusOK {
		t.Errorf("doStatus status = %d, want %d", got, http.StatusOK)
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
