package monerium

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

// authContextBody is a /auth/context response shaped like the OpenAPI
// UserContext example, with one personal and one corporate profile.
const authContextBody = `{
	"userId": "4f079ef8-6d26-11eb-9bc8-acde48001122",
	"email": "user@example.com",
	"name": "Jane Doe",
	"roles": ["admin"],
	"auth": {"method": "password", "subject": "user@example.com", "verified": true},
	"defaultProfile": "4f079ef8-6d26-11eb-9bc8-acde48001122",
	"profiles": [
		{"id": "4f079ef8-6d26-11eb-9bc8-acde48001122", "kind": "personal", "name": "Jane Doe", "state": "approved"},
		{"id": "9d5a8c2e-1b3f-11ef-8a4c-0242ac120002", "kind": "corporate", "name": "Acme Ltd", "state": "pending"}
	]
}`

// wantAuthContext is authContextBody decoded.
var wantAuthContext = &AuthContext{
	UserID:         "4f079ef8-6d26-11eb-9bc8-acde48001122",
	Email:          "user@example.com",
	Name:           "Jane Doe",
	Roles:          []Role{RoleAdmin},
	Auth:           AuthDetails{Method: AuthMethodPassword, Subject: "user@example.com", Verified: true},
	DefaultProfile: "4f079ef8-6d26-11eb-9bc8-acde48001122",
	Profiles: []ProfileSummary{
		{ID: "4f079ef8-6d26-11eb-9bc8-acde48001122", Kind: ProfileKindPersonal, Name: "Jane Doe", State: ProfileStateApproved},
		{ID: "9d5a8c2e-1b3f-11ef-8a4c-0242ac120002", Kind: ProfileKindCorporate, Name: "Acme Ltd", State: ProfileStatePending},
	},
}

// startAuthContextServer starts a partnerServer whose token endpoint
// answers with tokenHandler and whose /auth/context answers with
// contextHandler. It records what both endpoints received.
func startAuthContextServer(t *testing.T, tokenHandler, contextHandler http.HandlerFunc) *partnerServer {
	t.Helper()
	ps := &partnerServer{}
	mux := http.NewServeMux()
	mux.HandleFunc(tokenPath, func(w http.ResponseWriter, r *http.Request) {
		ps.mu.Lock()
		ps.tokenRequests = append(ps.tokenRequests, capturedRequest{method: r.Method, url: r.URL, header: r.Header.Clone()})
		ps.mu.Unlock()
		tokenHandler(w, r)
	})
	mux.HandleFunc("/auth/context", func(w http.ResponseWriter, r *http.Request) {
		ps.mu.Lock()
		ps.authorizations = append(ps.authorizations, r.Header.Get("Authorization"))
		ps.mu.Unlock()
		contextHandler(w, r)
	})
	ps.Server = httptest.NewServer(mux)
	t.Cleanup(ps.Close)
	return ps
}

// fixtureHandler answers with authContextBody.
var fixtureHandler = respond(http.StatusOK, "application/json", authContextBody)

// getAuthContext calls AuthContext on client and fails the test on an error.
func getAuthContext(t *testing.T, client *Client) *AuthContext {
	t.Helper()
	got, err := client.AuthContext(t.Context())
	if err != nil {
		t.Fatalf("AuthContext error = %v", err)
	}
	return got
}

// assertAuthContext checks that got equals want.
func assertAuthContext(t *testing.T, got, want *AuthContext) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Errorf("AuthContext = %+v, want %+v", got, want)
	}
}

func TestAuthContextDecodesFixture(t *testing.T) {
	ps := startAuthContextServer(t, issueTokens(3600, "tok-1"), fixtureHandler)
	client := newServerClient(t, ps.URL, WithCredentials(testCredentials))
	assertAuthContext(t, getAuthContext(t, client), wantAuthContext)
}

func TestAuthContextReusesPartnerToken(t *testing.T) {
	ps := startAuthContextServer(t, issueTokens(3600, "tok-1", "tok-2"), fixtureHandler)
	client := newServerClient(t, ps.URL, WithCredentials(testCredentials))
	getAuthContext(t, client)
	getAuthContext(t, client)
	if got := ps.onlyTokenRequest(t).url.Path; got != tokenPath {
		t.Errorf("token path = %q, want %q", got, tokenPath)
	}
	assertAuthorizations(t, ps, "Bearer tok-1", "Bearer tok-1")
}

func TestAuthContextRequestShape(t *testing.T) {
	srv, captured := startCaptureServer(t, http.StatusOK, authContextBody)
	client := newServerClient(t, srv.URL)
	getAuthContext(t, client)

	got := <-captured
	if got.method != http.MethodGet || got.url.Path != "/auth/context" {
		t.Errorf("request = %s %s, want GET /auth/context", got.method, got.url.Path)
	}
	if got.url.RawQuery != "" || got.body != "" {
		t.Errorf("query = %q, body = %q, want both empty", got.url.RawQuery, got.body)
	}
	assertHeader(t, got.header, "Accept", acceptHeaderV2)
	if userAgent := got.header.Get("User-Agent"); !strings.HasPrefix(userAgent, "monerium-sdk-go/") {
		t.Errorf("User-Agent = %q, want one starting with monerium-sdk-go/", userAgent)
	}
}

func TestAuthContextForUser(t *testing.T) {
	ps := startAuthContextServer(t, issueTokens(3600, "partner-tok"), fixtureHandler)
	partner := newServerClient(t, ps.URL, WithCredentials(testCredentials))
	user := partner.ForUser(validUserToken(), (&refreshRecorder{}).onRefresh)
	assertAuthContext(t, getAuthContext(t, user), wantAuthContext)
	assertAuthorizations(t, ps, "Bearer at-old")
	assertNoTokenRequests(t, ps)
}

func TestAuthContextWithTokenSource(t *testing.T) {
	ps := startAuthContextServer(t, respond(http.StatusInternalServerError, "text/plain", "unexpected"), fixtureHandler)
	client := newServerClient(t, ps.URL, WithTokenSource(staticSource("custom-tok")))
	assertAuthContext(t, getAuthContext(t, client), wantAuthContext)
	assertAuthorizations(t, ps, "Bearer custom-tok")
	assertNoTokenRequests(t, ps)
}

func TestAuthContextLenientDecoding(t *testing.T) {
	tests := []struct {
		name string
		body string
		want *AuthContext
	}{
		{
			"unknown values and field",
			`{"userId":"u1","roles":["owner"],"auth":{"method":"passkey","subject":"s","verified":false},
			"profiles":[{"id":"p1","kind":"trust","name":"T","state":"frozen","perms":["read"]}],"invited":true}`,
			&AuthContext{
				UserID:   "u1",
				Roles:    []Role{"owner"},
				Auth:     AuthDetails{Method: "passkey", Subject: "s"},
				Profiles: []ProfileSummary{{ID: "p1", Kind: "trust", Name: "T", State: "frozen"}},
			},
		},
		{
			"no roles or profiles",
			`{"userId":"u1","auth":{"method":"bearer","subject":"client-id","verified":true},"defaultProfile":"p1"}`,
			&AuthContext{
				UserID:         "u1",
				Auth:           AuthDetails{Method: AuthMethodBearer, Subject: "client-id", Verified: true},
				DefaultProfile: "p1",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv, _ := startCaptureServer(t, http.StatusOK, tt.body)
			assertAuthContext(t, getAuthContext(t, newServerClient(t, srv.URL)), tt.want)
		})
	}
}

func TestAuthContextUnauthorized(t *testing.T) {
	body := `{"code":401,"status":"Unauthorized","message":"Not authenticated"}`
	ps := startAuthContextServer(t, issueTokens(3600, "tok-1"), respond(http.StatusUnauthorized, "application/json", body))
	client := newServerClient(t, ps.URL, WithCredentials(testCredentials))

	got, err := client.AuthContext(t.Context())
	assertNilAuthContext(t, got)
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("error = %v, want an *APIError", err)
	}
	if apiErr.StatusCode != http.StatusUnauthorized || apiErr.Method != http.MethodGet || apiErr.Path != "/auth/context" {
		t.Errorf("APIError = %d %s %s, want 401 GET /auth/context", apiErr.StatusCode, apiErr.Method, apiErr.Path)
	}
	if !errors.Is(err, ErrUnauthorized) {
		t.Errorf("error = %v, want one matching ErrUnauthorized", err)
	}
	assertAuthorizations(t, ps, "Bearer tok-1")
}

func TestAuthContextTokenFailure(t *testing.T) {
	body := `{"code":400,"status":"Bad Request","message":"Invalid client"}`
	ps := startAuthContextServer(t, respond(http.StatusBadRequest, "application/json", body), fixtureHandler)
	client := newServerClient(t, ps.URL, WithCredentials(testCredentials))

	got, err := client.AuthContext(t.Context())
	assertNilAuthContext(t, got)
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusBadRequest || apiErr.Path != tokenPath {
		t.Fatalf("error = %v, want an *APIError with status 400 for %s", err, tokenPath)
	}
	ps.onlyTokenRequest(t)
	assertAuthorizations(t, ps)
}

func TestAuthContextPreCancelledContext(t *testing.T) {
	srv, requests := startCountingServer(t)
	client := newServerClient(t, srv.URL)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	got, err := client.AuthContext(ctx)
	assertNilAuthContext(t, got)
	assertContextError(t, err, context.Canceled, "monerium: GET /auth/context: ")
	if calls := requests.Load(); calls != 0 {
		t.Errorf("handler called %d times, want 0", calls)
	}
}

func TestAuthContextMalformedBody(t *testing.T) {
	srv, _ := startCaptureServer(t, http.StatusOK, "not json")
	client := newServerClient(t, srv.URL)

	got, err := client.AuthContext(t.Context())
	assertNilAuthContext(t, got)
	prefix := "monerium: GET /auth/context: decode response: "
	if err == nil || !strings.HasPrefix(err.Error(), prefix) {
		t.Errorf("error = %v, want one starting with %q", err, prefix)
	}
}

// assertNilAuthContext checks that a failed call returned no result.
func assertNilAuthContext(t *testing.T, got *AuthContext) {
	t.Helper()
	if got != nil {
		t.Errorf("AuthContext = %+v, want nil", got)
	}
}
