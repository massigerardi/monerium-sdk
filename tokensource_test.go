package monerium

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"golang.org/x/oauth2"
)

// countingTokenSource returns a fresh token from newToken on every call and
// counts the calls.
type countingTokenSource struct {
	calls    atomic.Int32
	newToken func() *oauth2.Token
}

func (s *countingTokenSource) Token() (*oauth2.Token, error) {
	s.calls.Add(1)
	return s.newToken(), nil
}

// failingTokenSource returns err from every call.
type failingTokenSource struct {
	err error
}

func (s failingTokenSource) Token() (*oauth2.Token, error) {
	return nil, s.err
}

// staticSource returns a source that always returns accessToken.
func staticSource(accessToken string) oauth2.TokenSource {
	return oauth2.StaticTokenSource(&oauth2.Token{AccessToken: accessToken})
}

// startTokenSourceClient starts a partnerServer whose token endpoint must
// never be called, and a client for it that uses source.
func startTokenSourceClient(t *testing.T, source oauth2.TokenSource) (*partnerServer, *Client) {
	t.Helper()
	ps := startPartnerServer(t, "", respond(http.StatusInternalServerError, "text/plain", "unexpected"))
	return ps, newServerClient(t, ps.URL, WithTokenSource(source))
}

// assertNoTokenRequests checks that the server's /auth/token received nothing.
func assertNoTokenRequests(t *testing.T, ps *partnerServer) {
	t.Helper()
	if got := len(ps.receivedTokenRequests()); got != 0 {
		t.Errorf("token requests = %d, want 0", got)
	}
}

func TestTokenSourceSendsToken(t *testing.T) {
	ps, client := startTokenSourceClient(t, staticSource("custom-tok"))
	doOrders(t, t.Context(), client)
	assertAuthorizations(t, ps, "Bearer custom-tok")
	assertNoTokenRequests(t, ps)
}

func TestTokenSourceReusesValidToken(t *testing.T) {
	source := &countingTokenSource{newToken: func() *oauth2.Token {
		return &oauth2.Token{AccessToken: "tok-1", Expiry: time.Now().Add(time.Hour)}
	}}
	ps, client := startTokenSourceClient(t, source)
	for range 3 {
		doOrders(t, t.Context(), client)
	}
	var wg sync.WaitGroup
	for range 10 {
		wg.Go(func() {
			if err := client.do(t.Context(), http.MethodGet, "/orders", nil, nil, nil); err != nil {
				t.Errorf("do error = %v", err)
			}
		})
	}
	wg.Wait()

	if got := source.calls.Load(); got != 1 {
		t.Errorf("Token calls = %d, want 1", got)
	}
	want := make([]string, 13)
	for i := range want {
		want[i] = "Bearer tok-1"
	}
	assertAuthorizations(t, ps, want...)
	assertNoTokenRequests(t, ps)
}

func TestTokenSourceFetchesAfterExpiry(t *testing.T) {
	source := &countingTokenSource{newToken: func() *oauth2.Token {
		return &oauth2.Token{AccessToken: "expired-tok", Expiry: time.Now().Add(-time.Minute)}
	}}
	ps, client := startTokenSourceClient(t, source)
	doOrders(t, t.Context(), client)
	doOrders(t, t.Context(), client)
	if got := source.calls.Load(); got != 2 {
		t.Errorf("Token calls = %d, want 2", got)
	}
	assertAuthorizations(t, ps, "Bearer expired-tok", "Bearer expired-tok")
}

func TestTokenSourceErrorFailsCall(t *testing.T) {
	sentinel := errors.New("token unavailable")
	ps, client := startTokenSourceClient(t, failingTokenSource{err: sentinel})
	err := client.do(t.Context(), http.MethodGet, "/orders", nil, nil, nil)
	if !errors.Is(err, sentinel) {
		t.Fatalf("error = %v, want one matching %v", err, sentinel)
	}
	if want := "monerium: GET /orders: "; !strings.HasPrefix(err.Error(), want) {
		t.Errorf("error %q does not start with %q", err, want)
	}
	var apiErr *APIError
	if errors.As(err, &apiErr) {
		t.Errorf("error = %v, want no *APIError", err)
	}
	if got := ps.apiAuthorizations(); len(got) != 0 {
		t.Errorf("API endpoint reached %d times, want 0", len(got))
	}
}

func TestTokenSourceRetrieveErrorIsAPIError(t *testing.T) {
	tokenURL, err := url.Parse("https://auth.example.com/auth/token")
	if err != nil {
		t.Fatalf("url.Parse error = %v", err)
	}
	form := "client_secret=hidden"
	request := &http.Request{
		Method: http.MethodPost, URL: tokenURL, Header: http.Header{"Content-Type": {"application/x-www-form-urlencoded"}},
		Body:    io.NopCloser(strings.NewReader(form)),
		GetBody: func() (io.ReadCloser, error) { return io.NopCloser(strings.NewReader(form)), nil },
	}
	retrieveErr := &oauth2.RetrieveError{
		Response: &http.Response{StatusCode: http.StatusUnauthorized, Status: "401 Unauthorized", Request: request},
		Body:     []byte(`{"code":401,"status":"Unauthorized","message":"Invalid token"}`),
	}
	ps, client := startTokenSourceClient(t, failingTokenSource{err: retrieveErr})
	callErr := client.do(t.Context(), http.MethodGet, "/orders", nil, nil, nil)

	var apiErr *APIError
	if !errors.As(callErr, &apiErr) || apiErr.StatusCode != http.StatusUnauthorized {
		t.Fatalf("error = %v, want an *APIError with status 401", callErr)
	}
	if !errors.Is(callErr, ErrUnauthorized) {
		t.Errorf("errors.Is(%v, ErrUnauthorized) = false, want true", callErr)
	}
	var reached *oauth2.RetrieveError
	if !errors.As(callErr, &reached) {
		t.Fatalf("error = %v, want one holding an *oauth2.RetrieveError", callErr)
	}
	assertStrippedRequest(t, reached.Response.Request)
	if got := ps.apiAuthorizations(); len(got) != 0 {
		t.Errorf("API endpoint reached %d times, want 0", len(got))
	}
}

func TestWithTokenSourceRejectsNil(t *testing.T) {
	assertRejected(t, WithTokenSource(nil), "")
}

func TestWithTokenSourceExcludesCredentials(t *testing.T) {
	tests := []struct {
		name string
		opts []Option
	}{
		{"credentials first", []Option{WithCredentials(testCredentials), WithTokenSource(staticSource("tok"))}},
		{"token source first", []Option{WithTokenSource(staticSource("tok")), WithCredentials(testCredentials)}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, err := NewClient(Sandbox, tt.opts...)
			if client != nil {
				t.Errorf("client = %+v, want nil", client)
			}
			if err == nil {
				t.Fatal("error = nil, want an error")
			}
			text := err.Error()
			if !strings.HasPrefix(text, "monerium: ") {
				t.Errorf("error %q does not start with %q", text, "monerium: ")
			}
			if !strings.Contains(text, "WithCredentials") || !strings.Contains(text, "WithTokenSource") {
				t.Errorf("error %q does not name both options", text)
			}
			if strings.Contains(text, "secret") || strings.Contains(text, `"id"`) || strings.Contains(text, " id ") {
				t.Errorf("error %q contains the client ID or secret", text)
			}
		})
	}
}

func TestWithTokenSourceLastOneWins(t *testing.T) {
	ps := startPartnerServer(t, "", respond(http.StatusInternalServerError, "text/plain", "unexpected"))
	client := newServerClient(t, ps.URL, WithTokenSource(staticSource("first-tok")), WithTokenSource(staticSource("second-tok")))
	doOrders(t, t.Context(), client)
	assertAuthorizations(t, ps, "Bearer second-tok")
}

func TestTokenSourceUsesCallerHTTPClient(t *testing.T) {
	ps := startPartnerServer(t, "", respond(http.StatusInternalServerError, "text/plain", "unexpected"))
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatalf("cookiejar.New error = %v", err)
	}
	transport := &recordingTransport{}
	checkRedirect := func(*http.Request, []*http.Request) error { return nil }
	caller := &http.Client{Transport: transport, CheckRedirect: checkRedirect, Jar: jar, Timeout: 7 * time.Second}

	client := newServerClient(t, ps.URL, WithHTTPClient(caller), WithTokenSource(staticSource("custom-tok")))
	doOrders(t, t.Context(), client)

	if got := transport.requests.Load(); got != 1 {
		t.Errorf("caller transport saw %d requests, want 1 (the API call)", got)
	}
	if caller.Transport != transport || caller.Jar != jar || caller.Timeout != 7*time.Second {
		t.Errorf("caller client changed: %+v", *caller)
	}
	if reflect.ValueOf(caller.CheckRedirect).Pointer() != reflect.ValueOf(checkRedirect).Pointer() {
		t.Error("caller CheckRedirect changed")
	}
	if _, ok := caller.Transport.(*oauth2.Transport); ok {
		t.Error("caller Transport is an *oauth2.Transport")
	}
	assertAuthorizations(t, ps, "Bearer custom-tok")
}

func TestTokenSourceRefusesCrossHostRedirect(t *testing.T) {
	for _, status := range []int{http.StatusFound, http.StatusTemporaryRedirect} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			other, otherRequests := startCountingServer(t)
			srv := httptest.NewServer(redirectTo(other.URL+"/orders?leak=1", status))
			t.Cleanup(srv.Close)
			client := newServerClient(t, srv.URL, WithTokenSource(staticSource("custom-tok")))
			assertRedirectRefused(t, client, otherRequests)
		})
	}
}

func TestTokenSourceSendsAcceptAndUserAgent(t *testing.T) {
	srv, captured := startCaptureServer(t, http.StatusOK, "{}")
	client := newServerClient(t, srv.URL, WithTokenSource(staticSource("custom-tok")))
	doOrders(t, t.Context(), client)
	got := <-captured
	assertHeader(t, got.header, "Accept", acceptHeaderV2)
	assertHeader(t, got.header, "Authorization", "Bearer custom-tok")
	if userAgent := got.header.Get("User-Agent"); !strings.HasPrefix(userAgent, "monerium-sdk-go/") {
		t.Errorf("User-Agent = %q, want it to start with %q", userAgent, "monerium-sdk-go/")
	}
}

func TestTokenSourcePreCancelledContext(t *testing.T) {
	ps, client := startTokenSourceClient(t, staticSource("custom-tok"))
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	err := client.do(ctx, http.MethodGet, "/orders", nil, nil, nil)
	assertContextError(t, err, context.Canceled, "monerium: GET /orders: ")
	if got := ps.apiAuthorizations(); len(got) != 0 {
		t.Errorf("API handler called %d times, want 0", len(got))
	}
}

func TestTokenSourceForUserSendsUserToken(t *testing.T) {
	ps, client := startTokenSourceClient(t, staticSource("custom-tok"))
	user := client.ForUser(&oauth2.Token{AccessToken: "user-tok", Expiry: time.Now().Add(time.Hour)},
		(&refreshRecorder{}).onRefresh)
	doOrders(t, t.Context(), user)
	assertAuthorizations(t, ps, "Bearer user-tok")
	assertNoTokenRequests(t, ps)
}

func TestTokenSourceKeepsTokenOutOfClientFormat(t *testing.T) {
	_, client := startTokenSourceClient(t, staticSource("custom-tok"))
	doOrders(t, t.Context(), client)
	for _, formatted := range []string{fmt.Sprintf("%+v", client), fmt.Sprintf("%#v", *client)} {
		if strings.Contains(formatted, "custom-tok") {
			t.Errorf("formatted client %q contains the access token", formatted)
		}
	}
}
