package monerium

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func newTestServer(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.NotFoundHandler())
	t.Cleanup(srv.Close)
	return srv
}

func TestNewClientDerivesURLs(t *testing.T) {
	srv := newTestServer(t)
	tests := []struct {
		name         string
		env          Environment
		wantBaseURL  string
		wantTokenURL string
	}{
		{"sandbox", Sandbox, "https://api.monerium.dev", "https://api.monerium.dev/auth/token"},
		{"production", Production, "https://api.monerium.app", "https://api.monerium.app/auth/token"},
		{"httptest server", Environment(srv.URL), srv.URL, srv.URL + "/auth/token"},
		{"trailing slash trimmed", Environment(srv.URL + "/"), srv.URL, srv.URL + "/auth/token"},
		{"repeated trailing slashes trimmed", Environment(srv.URL + "///"), srv.URL, srv.URL + "/auth/token"},
		{
			"path prefix kept",
			"https://proxy.example.com/monerium/",
			"https://proxy.example.com/monerium",
			"https://proxy.example.com/monerium/auth/token",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, err := NewClient(tt.env)
			if err != nil {
				t.Fatalf("NewClient(%q) error = %v", tt.env, err)
			}
			if client.baseURL != tt.wantBaseURL {
				t.Errorf("baseURL = %q, want %q", client.baseURL, tt.wantBaseURL)
			}
			if client.tokenURL != tt.wantTokenURL {
				t.Errorf("tokenURL = %q, want %q", client.tokenURL, tt.wantTokenURL)
			}
		})
	}
}

func TestNewClientAcceptsLoopbackHTTP(t *testing.T) {
	srv := newTestServer(t)
	tests := []struct {
		name string
		env  Environment
	}{
		{"ipv4 loopback", "http://127.0.0.1:8080"},
		{"localhost", "http://localhost:8080"},
		{"ipv6 loopback", "http://[::1]:8080"},
		{"httptest server", Environment(srv.URL)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, err := NewClient(tt.env)
			if err != nil {
				t.Fatalf("NewClient(%q) error = %v", tt.env, err)
			}
			if client.baseURL != string(tt.env) {
				t.Errorf("baseURL = %q, want %q", client.baseURL, tt.env)
			}
		})
	}
}

func TestNewClientRejectsInvalidEnvironment(t *testing.T) {
	tests := []struct {
		name string
		env  Environment
	}{
		{"empty", ""},
		{"no scheme", "api.monerium.dev"},
		{"ftp scheme", "ftp://api.monerium.dev"},
		{"plain http to remote host", "http://api.example.com"},
		{"no host", "https://"},
		{"query string", "https://api.example.com?x=1"},
		{"fragment", "https://api.example.com#frag"},
		{"user info", "https://user:secret@api.example.com"},
		{"unparsable", "https://api.example.com/%zz"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, err := NewClient(tt.env)
			if client != nil {
				t.Errorf("client = %+v, want nil", client)
			}
			if err == nil {
				t.Fatal("error = nil, want an error")
			}
			if !strings.HasPrefix(err.Error(), "monerium: ") {
				t.Errorf("error %q does not start with %q", err, "monerium: ")
			}
			if tt.env != "" && strings.Contains(err.Error(), string(tt.env)) {
				t.Errorf("error %q echoes the environment", err)
			}
			if strings.Contains(err.Error(), "secret") {
				t.Errorf("error %q leaks user info", err)
			}
		})
	}
}

func TestNewClientAppliesOptionsInOrder(t *testing.T) {
	var calls []string
	record := func(name string) Option {
		return func(*clientConfig) error {
			calls = append(calls, name)
			return nil
		}
	}
	if _, err := NewClient(Sandbox, record("first"), record("second")); err != nil {
		t.Fatalf("NewClient error = %v", err)
	}
	if got := strings.Join(calls, ","); got != "first,second" {
		t.Errorf("options ran as %q, want %q", got, "first,second")
	}
}

func TestNewClientWrapsOptionError(t *testing.T) {
	sentinel := errors.New("option failed")
	secondCalled := false
	failing := func(*clientConfig) error { return sentinel }
	second := func(*clientConfig) error {
		secondCalled = true
		return nil
	}
	client, err := NewClient(Sandbox, failing, second)
	if client != nil {
		t.Errorf("client = %+v, want nil", client)
	}
	if !errors.Is(err, sentinel) {
		t.Fatalf("error = %v, want it to wrap %v", err, sentinel)
	}
	if !strings.HasPrefix(err.Error(), "monerium: ") {
		t.Errorf("error %q does not start with %q", err, "monerium: ")
	}
	if secondCalled {
		t.Error("option after the failing one ran")
	}
}

func TestNewClientSkipsOptionsForInvalidEnvironment(t *testing.T) {
	tests := []struct {
		name string
		env  Environment
	}{
		{"empty", ""},
		{"plain http to remote host", "http://api.example.com"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			called := false
			option := func(*clientConfig) error {
				called = true
				return nil
			}
			if _, err := NewClient(tt.env, option); err == nil {
				t.Fatal("error = nil, want an error")
			}
			if called {
				t.Error("option ran for an invalid environment")
			}
		})
	}
}
