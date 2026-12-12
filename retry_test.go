package monerium

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync/atomic"
	"testing"
)

// startStatusServer starts a server that answers every request with status
// and a Retry-After of one second, and counts the requests it receives.
func startStatusServer(t *testing.T, status int) (*httptest.Server, *atomic.Int32) {
	t.Helper()
	var requests atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		_, _ = io.Copy(io.Discard, r.Body)
		w.Header().Set("Retry-After", "1")
		w.WriteHeader(status)
	}))
	t.Cleanup(srv.Close)
	return srv, &requests
}

// assertCount checks that counter holds want.
func assertCount(t *testing.T, name string, counter *atomic.Int32, want int32) {
	t.Helper()
	if got := counter.Load(); got != want {
		t.Errorf("%s = %d, want %d", name, got, want)
	}
}

func TestNoRetryOnErrorStatus(t *testing.T) {
	statuses := []int{
		http.StatusTooManyRequests, http.StatusInternalServerError, http.StatusBadGateway,
		http.StatusServiceUnavailable, http.StatusGatewayTimeout,
	}
	for _, method := range []string{http.MethodGet, http.MethodPost} {
		for _, status := range statuses {
			t.Run(method+" "+strconv.Itoa(status), func(t *testing.T) {
				srv, requests := startStatusServer(t, status)
				client := newServerClient(t, srv.URL)
				var body any
				if method == http.MethodPost {
					body = map[string]string{"amount": "1"}
				}
				err := client.do(t.Context(), method, "/orders", nil, body, nil)
				var apiErr *APIError
				if !errors.As(err, &apiErr) || apiErr.StatusCode != status {
					t.Errorf("error = %v, want an *APIError with status %d", err, status)
				}
				assertCount(t, "requests", requests, 1)
			})
		}
	}
}

func TestNoRetryOnDroppedConnection(t *testing.T) {
	var requests atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		requests.Add(1)
		conn, _, err := http.NewResponseController(w).Hijack()
		if err != nil {
			t.Errorf("Hijack error = %v", err)
			return
		}
		_ = conn.Close()
	}))
	t.Cleanup(srv.Close)
	client := newServerClient(t, srv.URL)

	err := client.do(t.Context(), http.MethodGet, "/orders", nil, nil, nil)
	var apiErr *APIError
	if err == nil || errors.As(err, &apiErr) {
		t.Errorf("error = %v, want a transport error", err)
	}
	assertCount(t, "requests", &requests, 1)
}

func TestNoRetryOfPostOnReusedConnection(t *testing.T) {
	var gets, posts atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
		if r.Method == http.MethodPost {
			posts.Add(1)
		} else {
			gets.Add(1)
		}
		_, _ = io.WriteString(w, "{}")
	}))
	t.Cleanup(srv.Close)
	client := newServerClient(t, srv.URL)

	doOrders(t, t.Context(), client)
	if err := client.do(t.Context(), http.MethodPost, "/orders", nil, map[string]string{"amount": "1"}, nil); err != nil {
		t.Fatalf("POST error = %v", err)
	}
	assertCount(t, "GET requests", &gets, 1)
	assertCount(t, "POST requests", &posts, 1)
}

func TestNoRetryAfterUnauthorized(t *testing.T) {
	var tokenRequests, apiRequests atomic.Int32
	issue := issueTokens(3600, "tok-1", "tok-2")
	mux := http.NewServeMux()
	mux.HandleFunc(tokenPath, func(w http.ResponseWriter, r *http.Request) {
		tokenRequests.Add(1)
		issue(w, r)
	})
	mux.HandleFunc("/orders", func(w http.ResponseWriter, _ *http.Request) {
		apiRequests.Add(1)
		w.WriteHeader(http.StatusUnauthorized)
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	client := newServerClient(t, srv.URL, WithCredentials(testCredentials))

	for call := int32(1); call <= 2; call++ {
		err := client.do(t.Context(), http.MethodGet, "/orders", nil, nil, nil)
		if !errors.Is(err, ErrUnauthorized) {
			t.Errorf("call %d error = %v, want one matching ErrUnauthorized", call, err)
		}
		assertCount(t, "token requests", &tokenRequests, 1)
		assertCount(t, "API requests", &apiRequests, call)
	}
}

func TestNoRetryOfTokenRequest(t *testing.T) {
	ps := startPartnerServer(t, "", respond(http.StatusServiceUnavailable, "text/plain", "unavailable"))
	client := newServerClient(t, ps.URL, WithCredentials(testCredentials))

	for call := 1; call <= 2; call++ {
		err := client.do(t.Context(), http.MethodGet, "/orders", nil, nil, nil)
		var apiErr *APIError
		if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusServiceUnavailable || apiErr.Path != tokenPath {
			t.Errorf("call %d error = %v, want an *APIError with status 503 for %s", call, err, tokenPath)
		}
		if got := len(ps.receivedTokenRequests()); got != call {
			t.Errorf("after call %d token requests = %d, want %d", call, got, call)
		}
	}
	if got := ps.apiAuthorizations(); len(got) != 0 {
		t.Errorf("API endpoint reached %d times, want 0", len(got))
	}
}
