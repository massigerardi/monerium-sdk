package monerium

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"testing"
)

// captureToken is the access token startCaptureClient authenticates with.
const captureToken = "capture-tok"

// capturedRequest is what a capture server received.
type capturedRequest struct {
	method string
	url    *url.URL
	header http.Header
	body   string
}

// wantRequest is the request shape assertRequest expects. An empty
// authorization or contentType means the header is absent, a nil query means
// no query, and an empty body means no body; any other body is JSON.
type wantRequest struct {
	method        string
	path          string
	query         url.Values
	authorization string
	contentType   string
	body          string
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

// startCaptureClient starts a capture server and returns a client for it that
// authenticates with the bearer token captureToken.
func startCaptureClient(t *testing.T, status int, responseBody string) (*Client, <-chan capturedRequest) {
	t.Helper()
	srv, captured := startCaptureServer(t, status, responseBody)
	return newServerClient(t, srv.URL, WithTokenSource(staticSource(captureToken))), captured
}

// assertRequest checks that got has the method, path, query, headers and
// body of want, plus the SDK's Accept and User-Agent headers.
func assertRequest(t *testing.T, got capturedRequest, want wantRequest) {
	t.Helper()
	if got.method != want.method {
		t.Errorf("method = %q, want %q", got.method, want.method)
	}
	if got.url.Path != want.path {
		t.Errorf("path = %q, want %q", got.url.Path, want.path)
	}
	assertQuery(t, got.url, want.query)
	assertHeader(t, got.header, "Accept", acceptHeaderV2)
	assertHeader(t, got.header, "User-Agent", userAgentPrefix)
	assertOptionalHeader(t, got.header, "Authorization", want.authorization)
	assertOptionalHeader(t, got.header, "Content-Type", want.contentType)
	assertJSONBody(t, got.body, want.body)
}

// assertQuery checks that the query of u parses to want; a nil want means
// u has no query.
func assertQuery(t *testing.T, u *url.URL, want url.Values) {
	t.Helper()
	if want == nil {
		if u.RawQuery != "" || u.ForceQuery {
			t.Errorf("query = %q, want none", u.RawQuery)
		}
		return
	}
	got, err := url.ParseQuery(u.RawQuery)
	if err != nil {
		t.Fatalf("parse query %q error = %v", u.RawQuery, err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("query = %v, want %v", got, want)
	}
}

// assertHeader checks that header has want as its value for key.
func assertHeader(t *testing.T, header http.Header, key, want string) {
	t.Helper()
	if got := header.Get(key); got != want {
		t.Errorf("%s = %q, want %q", key, got, want)
	}
}

// assertOptionalHeader checks that header has want as its value for key, or
// that key is absent when want is empty.
func assertOptionalHeader(t *testing.T, header http.Header, key, want string) {
	t.Helper()
	if want == "" {
		if values := header.Values(key); len(values) != 0 {
			t.Errorf("%s = %q, want none", key, values)
		}
		return
	}
	assertHeader(t, header, key, want)
}

// assertJSONBody checks that got is empty when want is empty, and otherwise
// that got and want are the same JSON value.
func assertJSONBody(t *testing.T, got, want string) {
	t.Helper()
	if want == "" {
		if got != "" {
			t.Errorf("body = %q, want empty", got)
		}
		return
	}
	var gotValue, wantValue any
	if err := json.Unmarshal([]byte(got), &gotValue); err != nil {
		t.Fatalf("body %q is not JSON: %v", got, err)
	}
	if err := json.Unmarshal([]byte(want), &wantValue); err != nil {
		t.Fatalf("want body %q is not JSON: %v", want, err)
	}
	if !reflect.DeepEqual(gotValue, wantValue) {
		t.Errorf("body = %s, want %s", got, want)
	}
}
