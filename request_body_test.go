package monerium

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
)

func TestNewRequestBuildsURL(t *testing.T) {
	tests := []struct {
		name    string
		env     Environment
		query   url.Values
		wantURL string
	}{
		{"nil query", Sandbox, nil, "https://api.monerium.dev/orders"},
		{"empty query", Sandbox, url.Values{}, "https://api.monerium.dev/orders"},
		{"encoded query", Sandbox, url.Values{"address": {"0x1 2"}}, "https://api.monerium.dev/orders?address=0x1+2"},
		{"path prefix kept", "https://proxy.example.com/monerium", nil, "https://proxy.example.com/monerium/orders"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, err := NewClient(tt.env)
			if err != nil {
				t.Fatalf("NewClient error = %v", err)
			}
			req, err := client.newRequest(t.Context(), http.MethodGet, "/orders", tt.query, nil)
			if err != nil {
				t.Fatalf("newRequest error = %v", err)
			}
			if got := req.URL.String(); got != tt.wantURL {
				t.Errorf("URL = %q, want %q", got, tt.wantURL)
			}
		})
	}
}

func TestNewRequestRejectsUnencodableBody(t *testing.T) {
	client := newTestClient(t)
	_, err := client.newRequest(t.Context(), http.MethodPost, "/orders", nil, make(chan int))
	if err == nil {
		t.Fatal("error = nil, want an encode error")
	}
	if want := "monerium: POST /orders: encode request: "; !strings.HasPrefix(err.Error(), want) {
		t.Errorf("error %q does not start with %q", err, want)
	}
}

func TestNewRequestRejectsPathWithoutLeadingSlash(t *testing.T) {
	srv, captured := startCaptureServer(t, http.StatusOK, "{}")
	client := newServerClient(t, srv.URL)
	if _, err := client.newRequest(t.Context(), http.MethodGet, "orders", nil, nil); err == nil ||
		!strings.HasPrefix(err.Error(), "monerium: ") {
		t.Errorf("newRequest error = %v, want one starting with %q", err, "monerium: ")
	}
	if err := client.do(t.Context(), http.MethodGet, "orders", nil, nil, nil); err == nil {
		t.Error("do error = nil, want an error")
	}
	select {
	case got := <-captured:
		t.Errorf("server received %s %s, want no request", got.method, got.url)
	default:
	}
}

func TestDoSendsMethodPathAndQuery(t *testing.T) {
	srv, captured := startCaptureServer(t, http.StatusOK, "{}")
	client := newServerClient(t, srv.URL)
	query := url.Values{"chain": {"gnosis"}, "state": {"processed"}}
	if err := client.do(t.Context(), http.MethodPatch, "/orders/abc", query, nil, nil); err != nil {
		t.Fatalf("do error = %v", err)
	}
	got := <-captured
	if got.method != http.MethodPatch {
		t.Errorf("method = %q, want %q", got.method, http.MethodPatch)
	}
	if got.url.Path != "/orders/abc" {
		t.Errorf("path = %q, want %q", got.url.Path, "/orders/abc")
	}
	if got.url.RawQuery != query.Encode() {
		t.Errorf("query = %q, want %q", got.url.RawQuery, query.Encode())
	}
}

func TestDoKeepsEnvironmentPathPrefix(t *testing.T) {
	srv, captured := startCaptureServer(t, http.StatusOK, "{}")
	client := newServerClient(t, srv.URL+"/prefix")
	if err := client.do(t.Context(), http.MethodGet, "/orders", nil, nil, nil); err != nil {
		t.Fatalf("do error = %v", err)
	}
	got := <-captured
	if got.url.Path != "/prefix/orders" {
		t.Errorf("path = %q, want %q", got.url.Path, "/prefix/orders")
	}
	if got.url.RawQuery != "" || got.url.ForceQuery {
		t.Errorf("query = %q, want none", got.url.RawQuery)
	}
}

func TestDoSendsJSONBody(t *testing.T) {
	srv, captured := startCaptureServer(t, http.StatusOK, "{}")
	client := newServerClient(t, srv.URL)
	body := map[string]any{"amount": "10", "chain": "gnosis"}
	if err := client.do(t.Context(), http.MethodPost, "/orders", nil, body, nil); err != nil {
		t.Fatalf("do error = %v", err)
	}
	got := <-captured
	assertHeader(t, got.header, "Content-Type", "application/json")
	if want := `{"amount":"10","chain":"gnosis"}`; got.body != want {
		t.Errorf("body = %q, want %q", got.body, want)
	}
}

func TestDoSendsNoBodyWithoutInput(t *testing.T) {
	srv, captured := startCaptureServer(t, http.StatusOK, "{}")
	client := newServerClient(t, srv.URL)
	if err := client.do(t.Context(), http.MethodGet, "/orders", nil, nil, nil); err != nil {
		t.Fatalf("do error = %v", err)
	}
	got := <-captured
	if _, ok := got.header["Content-Type"]; ok {
		t.Errorf("Content-Type = %q, want none", got.header.Get("Content-Type"))
	}
	if got.body != "" {
		t.Errorf("body = %q, want empty", got.body)
	}
}

func TestDoDecodesResponse(t *testing.T) {
	srv, _ := startCaptureServer(t, http.StatusOK, `{"id":"abc","amount":"10"}`)
	client := newServerClient(t, srv.URL)
	var out struct {
		ID     string `json:"id"`
		Amount string `json:"amount"`
	}
	if err := client.do(t.Context(), http.MethodGet, "/orders/abc", nil, nil, &out); err != nil {
		t.Fatalf("do error = %v", err)
	}
	if out.ID != "abc" || out.Amount != "10" {
		t.Errorf("out = %+v, want id abc and amount 10", out)
	}
}

func TestDoNilOutIgnoresBody(t *testing.T) {
	srv, _ := startCaptureServer(t, http.StatusAccepted, "not json")
	client := newServerClient(t, srv.URL)
	if err := client.do(t.Context(), http.MethodPost, "/orders", nil, nil, nil); err != nil {
		t.Errorf("do error = %v, want nil", err)
	}
}

func TestDoRejectsInvalidJSON(t *testing.T) {
	for name, responseBody := range map[string]string{"invalid": "{not json", "empty": ""} {
		t.Run(name, func(t *testing.T) {
			srv, _ := startCaptureServer(t, http.StatusOK, responseBody)
			client := newServerClient(t, srv.URL)
			var out map[string]any
			err := client.do(t.Context(), http.MethodGet, "/orders", nil, nil, &out)
			if err == nil {
				t.Fatal("error = nil, want a decode error")
			}
			if want := "monerium: GET /orders: decode response: "; !strings.HasPrefix(err.Error(), want) {
				t.Errorf("error %q does not start with %q", err, want)
			}
		})
	}
}

func TestDoRejectsNon2xx(t *testing.T) {
	srv, _ := startCaptureServer(t, http.StatusNotFound, "order body-secret not found")
	client := newServerClient(t, srv.URL)
	var out map[string]any
	query := url.Values{"secret": {"x"}}
	err := client.do(t.Context(), http.MethodGet, "/orders/abc", query, nil, &out)
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("error = %v, want an *APIError", err)
	}
	if apiErr.StatusCode != http.StatusNotFound {
		t.Errorf("StatusCode = %d, want %d", apiErr.StatusCode, http.StatusNotFound)
	}
	for _, hidden := range []string{"body-secret", "secret=x"} {
		if strings.Contains(err.Error(), hidden) {
			t.Errorf("error %q contains %q", err, hidden)
		}
	}
	if out != nil {
		t.Errorf("out = %v, want nil", out)
	}
}

func TestDoSendsOnceOnServerError(t *testing.T) {
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.WriteHeader(http.StatusInternalServerError)
	}))
	t.Cleanup(srv.Close)
	client := newServerClient(t, srv.URL)
	for attempt := 1; attempt <= 2; attempt++ {
		if err := client.do(t.Context(), http.MethodGet, "/orders", nil, nil, nil); err == nil {
			t.Fatal("error = nil, want a status error")
		}
		if got := calls.Load(); got != int32(attempt) {
			t.Errorf("after %d calls handler ran %d times, want %d", attempt, got, attempt)
		}
	}
}
