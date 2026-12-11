package monerium

import (
	"net/http"
	"net/http/cookiejar"
	"strings"
	"testing"
	"time"
)

func newTestClient(t *testing.T, opts ...Option) *Client {
	t.Helper()
	client, err := NewClient(Sandbox, opts...)
	if err != nil {
		t.Fatalf("NewClient error = %v", err)
	}
	return client
}

func TestWithHTTPClientDoesNotMutateCaller(t *testing.T) {
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatalf("cookiejar.New error = %v", err)
	}
	transport := &http.Transport{}
	caller := &http.Client{
		Transport:     transport,
		Jar:           jar,
		CheckRedirect: func(*http.Request, []*http.Request) error { return nil },
		Timeout:       7 * time.Second,
	}
	before := *caller

	client := newTestClient(t, WithHTTPClient(caller))

	if caller.Transport != before.Transport || caller.Jar != before.Jar ||
		caller.Timeout != before.Timeout || caller.CheckRedirect == nil {
		t.Errorf("caller client changed: got %+v, want %+v", *caller, before)
	}
	if client.httpClient == caller {
		t.Fatal("httpClient is the caller's pointer, want a copy")
	}
	if client.httpClient.Transport != caller.Transport {
		t.Errorf("Transport = %v, want the caller's", client.httpClient.Transport)
	}
	if client.httpClient.Jar != caller.Jar {
		t.Errorf("Jar = %v, want the caller's", client.httpClient.Jar)
	}
	if client.httpClient.Timeout != caller.Timeout {
		t.Errorf("Timeout = %v, want %v", client.httpClient.Timeout, caller.Timeout)
	}
	if client.httpClient.CheckRedirect == nil {
		t.Error("CheckRedirect = nil, want the caller's")
	}

	client.httpClient.Timeout = time.Minute
	if caller.Timeout != before.Timeout {
		t.Errorf("caller Timeout = %v after changing the copy, want %v", caller.Timeout, before.Timeout)
	}
}

func TestWithHTTPClientKeepsFieldsAsGiven(t *testing.T) {
	caller := &http.Client{}
	client := newTestClient(t, WithHTTPClient(caller))
	if client.httpClient.Transport != nil {
		t.Errorf("Transport = %v, want nil", client.httpClient.Transport)
	}
	if client.httpClient.Timeout != 0 {
		t.Errorf("Timeout = %v, want 0", client.httpClient.Timeout)
	}
}

func TestWithHTTPClientLastOneWins(t *testing.T) {
	first := &http.Client{Timeout: time.Second}
	last := &http.Client{Timeout: 2 * time.Second}
	client := newTestClient(t, WithHTTPClient(first), WithHTTPClient(last))
	if client.httpClient.Timeout != last.Timeout {
		t.Errorf("Timeout = %v, want %v from the last option", client.httpClient.Timeout, last.Timeout)
	}
}

func TestNewClientDefaultHTTPClient(t *testing.T) {
	client := newTestClient(t)
	if client.httpClient == nil {
		t.Fatal("httpClient = nil, want a default client")
	}
	if client.httpClient.Timeout != 30*time.Second {
		t.Errorf("Timeout = %v, want %v", client.httpClient.Timeout, 30*time.Second)
	}
	if client.httpClient == http.DefaultClient {
		t.Error("httpClient is http.DefaultClient, want a client of its own")
	}
	other := newTestClient(t)
	if client.httpClient == other.httpClient {
		t.Error("two clients share one *http.Client, want one each")
	}
}

func TestNewClientDefaultUserAgent(t *testing.T) {
	client := newTestClient(t)
	if want := "monerium-sdk-go/" + version; client.userAgent != want {
		t.Errorf("userAgent = %q, want %q", client.userAgent, want)
	}
}

func TestWithUserAgentAppends(t *testing.T) {
	client := newTestClient(t, WithUserAgent("blinx/1.0"))
	if want := "monerium-sdk-go/" + version + " blinx/1.0"; client.userAgent != want {
		t.Errorf("userAgent = %q, want %q", client.userAgent, want)
	}
}

func TestWithUserAgentLastOneWins(t *testing.T) {
	client := newTestClient(t, WithUserAgent("first/1.0"), WithUserAgent("last/2.0"))
	if want := "monerium-sdk-go/" + version + " last/2.0"; client.userAgent != want {
		t.Errorf("userAgent = %q, want %q", client.userAgent, want)
	}
}

func TestWithHTTPClientRejectsNil(t *testing.T) {
	assertRejected(t, WithHTTPClient(nil), "")
}

func TestWithUserAgentRejectsInvalid(t *testing.T) {
	tests := []struct {
		name      string
		userAgent string
		mustHide  string
	}{
		{"empty", "", ""},
		{"whitespace only", "   ", ""},
		{"CR LF injection", "a\r\nX-Injected: 1", "X-Injected"},
		{"NUL byte", "a\x00b", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertRejected(t, WithUserAgent(tt.userAgent), tt.mustHide)
		})
	}
}

// assertRejected checks that NewClient fails with opt, returns no client and
// gives an error that does not contain mustHide, when mustHide is set.
func assertRejected(t *testing.T, opt Option, mustHide string) {
	t.Helper()
	client, err := NewClient(Sandbox, opt)
	if client != nil {
		t.Errorf("client = %+v, want nil", client)
	}
	if err == nil {
		t.Fatal("error = nil, want an error")
	}
	if !strings.HasPrefix(err.Error(), "monerium: ") {
		t.Errorf("error %q does not start with %q", err, "monerium: ")
	}
	if mustHide != "" && strings.Contains(err.Error(), mustHide) {
		t.Errorf("error %q echoes the rejected value", err)
	}
}
