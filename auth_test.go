package monerium

import (
	"context"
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

// testCredentials are the partner credentials the fake token endpoint expects.
var testCredentials = Credentials{ClientID: "id", ClientSecret: "secret"}

// partnerServer is a fake Monerium server with a token endpoint and an API
// endpoint at /orders. It records what both endpoints received.
type partnerServer struct {
	*httptest.Server
	mu             sync.Mutex
	tokenRequests  []capturedRequest
	authorizations []string
}

// startPartnerServer starts a partnerServer under prefix whose token
// endpoint answers with tokenHandler.
func startPartnerServer(t *testing.T, prefix string, tokenHandler http.HandlerFunc) *partnerServer {
	t.Helper()
	ps := &partnerServer{}
	mux := http.NewServeMux()
	mux.HandleFunc(prefix+tokenPath, func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Errorf("read token request body error = %v", err)
		}
		ps.mu.Lock()
		ps.tokenRequests = append(ps.tokenRequests, capturedRequest{method: r.Method, url: r.URL, header: r.Header.Clone(), body: string(body)})
		ps.mu.Unlock()
		tokenHandler(w, r)
	})
	mux.HandleFunc(prefix+"/orders", func(w http.ResponseWriter, r *http.Request) {
		ps.mu.Lock()
		ps.authorizations = append(ps.authorizations, r.Header.Get("Authorization"))
		ps.mu.Unlock()
		_, _ = io.WriteString(w, "{}")
	})
	ps.Server = httptest.NewServer(mux)
	t.Cleanup(ps.Close)
	return ps
}

// receivedTokenRequests returns the token requests the server received.
func (ps *partnerServer) receivedTokenRequests() []capturedRequest {
	ps.mu.Lock()
	defer ps.mu.Unlock()
	return append([]capturedRequest(nil), ps.tokenRequests...)
}

// onlyTokenRequest returns the single token request the server received.
func (ps *partnerServer) onlyTokenRequest(t *testing.T) capturedRequest {
	t.Helper()
	requests := ps.receivedTokenRequests()
	if len(requests) != 1 {
		t.Fatalf("token requests = %d, want 1", len(requests))
	}
	return requests[0]
}

// apiAuthorizations returns the Authorization headers the API endpoint saw.
func (ps *partnerServer) apiAuthorizations() []string {
	ps.mu.Lock()
	defer ps.mu.Unlock()
	return append([]string(nil), ps.authorizations...)
}

// issueTokens returns a token handler that answers the nth request with the
// nth of tokens, repeating the last one, each valid for expiresIn seconds.
func issueTokens(expiresIn int, tokens ...string) http.HandlerFunc {
	var issued atomic.Int32
	return func(w http.ResponseWriter, _ *http.Request) {
		token := tokens[min(int(issued.Add(1))-1, len(tokens)-1)]
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprintf(w, `{"access_token":%q,"token_type":"Bearer","expires_in":%d}`, token, expiresIn)
	}
}

// doOrders calls GET /orders on client and fails the test on an error.
func doOrders(t *testing.T, ctx context.Context, client *Client) {
	t.Helper()
	if err := client.do(ctx, http.MethodGet, "/orders", nil, nil, nil); err != nil {
		t.Fatalf("do error = %v", err)
	}
}

// assertAuthorizations checks that the API endpoint saw exactly want.
func assertAuthorizations(t *testing.T, ps *partnerServer, want ...string) {
	t.Helper()
	if got := ps.apiAuthorizations(); !reflect.DeepEqual(got, want) {
		t.Errorf("API Authorization headers = %q, want %q", got, want)
	}
}

func TestPartnerAuthReusesToken(t *testing.T) {
	ps := startPartnerServer(t, "", issueTokens(3600, "tok-1"))
	client := newServerClient(t, ps.URL, WithCredentials(testCredentials))
	for range 3 {
		doOrders(t, t.Context(), client)
	}
	assertAuthorizations(t, ps, "Bearer tok-1", "Bearer tok-1", "Bearer tok-1")
	ps.onlyTokenRequest(t)
}

func TestPartnerAuthTokenRequestShape(t *testing.T) {
	ps := startPartnerServer(t, "", issueTokens(3600, "tok-1"))
	client := newServerClient(t, ps.URL, WithCredentials(testCredentials))
	doOrders(t, t.Context(), client)

	got := ps.onlyTokenRequest(t)
	if got.method != http.MethodPost || got.url.Path != "/auth/token" {
		t.Errorf("token request = %s %s, want POST /auth/token", got.method, got.url.Path)
	}
	assertHeader(t, got.header, "Content-Type", "application/x-www-form-urlencoded")
	assertHeader(t, got.header, "Authorization", "")
	form, err := url.ParseQuery(got.body)
	if err != nil {
		t.Fatalf("ParseQuery(%q) error = %v", got.body, err)
	}
	want := url.Values{"grant_type": {"client_credentials"}, "client_id": {"id"}, "client_secret": {"secret"}}
	if !reflect.DeepEqual(form, want) {
		t.Errorf("token form = %v, want %v", form, want)
	}
}

func TestPartnerAuthTokenURLKeepsPathPrefix(t *testing.T) {
	ps := startPartnerServer(t, "/prefix", issueTokens(3600, "tok-1"))
	client := newServerClient(t, ps.URL+"/prefix", WithCredentials(testCredentials))
	doOrders(t, t.Context(), client)
	if got := ps.onlyTokenRequest(t).url.Path; got != "/prefix/auth/token" {
		t.Errorf("token path = %q, want %q", got, "/prefix/auth/token")
	}
	assertAuthorizations(t, ps, "Bearer tok-1")
}

func TestPartnerAuthConcurrentReuse(t *testing.T) {
	ps := startPartnerServer(t, "", issueTokens(3600, "tok-1"))
	client := newServerClient(t, ps.URL, WithCredentials(testCredentials))
	var wg sync.WaitGroup
	for range 20 {
		wg.Go(func() {
			if err := client.do(t.Context(), http.MethodGet, "/orders", nil, nil, nil); err != nil {
				t.Errorf("do error = %v", err)
			}
		})
	}
	wg.Wait()
	want := make([]string, 20)
	for i := range want {
		want[i] = "Bearer tok-1"
	}
	assertAuthorizations(t, ps, want...)
	ps.onlyTokenRequest(t)
}

func TestPartnerAuthRefreshesExpiredToken(t *testing.T) {
	// A token valid for 5 seconds is inside oauth2's 10-second expiry
	// margin, so it counts as expired as soon as it is fetched.
	ps := startPartnerServer(t, "", issueTokens(5, "tok-1", "tok-2"))
	client := newServerClient(t, ps.URL, WithCredentials(testCredentials))
	doOrders(t, t.Context(), client)
	doOrders(t, t.Context(), client)
	assertAuthorizations(t, ps, "Bearer tok-1", "Bearer tok-2")
	if got := len(ps.receivedTokenRequests()); got != 2 {
		t.Errorf("token requests = %d, want 2", got)
	}
}

func TestPartnerAuthTokenSourceOutlivesCallContext(t *testing.T) {
	ps := startPartnerServer(t, "", issueTokens(5, "tok-1", "tok-2"))
	client := newServerClient(t, ps.URL, WithCredentials(testCredentials))
	firstContext, cancel := context.WithCancel(t.Context())
	doOrders(t, firstContext, client)
	cancel()

	doOrders(t, t.Context(), client)
	assertAuthorizations(t, ps, "Bearer tok-1", "Bearer tok-2")
}

func TestPartnerAuthUsesCallerHTTPClient(t *testing.T) {
	ps := startPartnerServer(t, "", issueTokens(3600, "tok-1"))
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatalf("cookiejar.New error = %v", err)
	}
	transport := &recordingTransport{}
	checkRedirect := func(*http.Request, []*http.Request) error { return nil }
	caller := &http.Client{Transport: transport, CheckRedirect: checkRedirect, Jar: jar, Timeout: 7 * time.Second}

	client := newServerClient(t, ps.URL, WithHTTPClient(caller), WithCredentials(testCredentials))
	doOrders(t, t.Context(), client)

	if got := transport.requests.Load(); got != 2 {
		t.Errorf("caller transport saw %d requests, want 2 (token and API)", got)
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
	assertAuthorizations(t, ps, "Bearer tok-1")
}

func TestPartnerAuthAbsentWithoutCredentials(t *testing.T) {
	srv, captured := startCaptureServer(t, http.StatusOK, "{}")
	client := newServerClient(t, srv.URL)
	doOrders(t, t.Context(), client)
	if got, ok := (<-captured).header["Authorization"]; ok {
		t.Errorf("Authorization = %q, want no header", got)
	}
}

func TestPartnerAuthKeepsCredentialsOutOfClientFormat(t *testing.T) {
	ps := startPartnerServer(t, "", issueTokens(3600, "tok-1"))
	client := newServerClient(t, ps.URL, WithCredentials(testCredentials))
	doOrders(t, t.Context(), client)
	for _, formatted := range []string{fmt.Sprintf("%+v", client), fmt.Sprintf("%#v", *client)} {
		if strings.Contains(formatted, "secret") || strings.Contains(formatted, "tok-1") {
			t.Errorf("formatted client %q contains the secret or the token", formatted)
		}
	}
}

func TestWithCredentialsRejectsInvalid(t *testing.T) {
	tests := []struct {
		name        string
		credentials Credentials
		mustHide    string
	}{
		{"both empty", Credentials{}, ""},
		{"empty ID", Credentials{ClientSecret: "s3cr3t"}, "s3cr3t"},
		{"whitespace ID", Credentials{ClientID: " \t ", ClientSecret: "s3cr3t"}, "s3cr3t"},
		{"empty secret", Credentials{ClientID: "  my-id  "}, "my-id"},
		{"whitespace secret", Credentials{ClientID: "  my-id  ", ClientSecret: "   "}, "my-id"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertRejected(t, WithCredentials(tt.credentials), tt.mustHide)
		})
	}
}

func TestWithCredentialsLastOneWins(t *testing.T) {
	ps := startPartnerServer(t, "", issueTokens(3600, "tok-1"))
	client := newServerClient(t, ps.URL,
		WithCredentials(Credentials{ClientID: "first-id", ClientSecret: "first-secret"}),
		WithCredentials(Credentials{ClientID: "second-id", ClientSecret: "second-secret"}),
	)
	doOrders(t, t.Context(), client)
	form, err := url.ParseQuery(ps.onlyTokenRequest(t).body)
	if err != nil {
		t.Fatalf("ParseQuery error = %v", err)
	}
	if got := form.Get("client_id"); got != "second-id" {
		t.Errorf("client_id = %q, want %q", got, "second-id")
	}
}
