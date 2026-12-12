package monerium

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"golang.org/x/oauth2"
)

// refreshedTokenBody is a refresh_token grant response that rotates the
// refresh token.
const refreshedTokenBody = `{"access_token":"at-new","refresh_token":"rt-new","token_type":"Bearer","expires_in":3600}`

// expiredUserToken returns a stored user token that expired a minute ago.
func expiredUserToken() *oauth2.Token {
	return &oauth2.Token{AccessToken: "at-old", RefreshToken: "rt-old", Expiry: time.Now().Add(-time.Minute)}
}

// validUserToken returns a stored user token valid for another hour.
func validUserToken() *oauth2.Token {
	return &oauth2.Token{AccessToken: "at-old", RefreshToken: "rt-old", Expiry: time.Now().Add(time.Hour)}
}

// refreshRecorder is a RefreshFunc that records the tokens it receives. Its
// nth call returns the nth of results, and nil once results run out.
type refreshRecorder struct {
	mu      sync.Mutex
	tokens  []oauth2.Token
	results []error
	// before, when set, runs at the start of every call.
	before func(ctx context.Context)
}

// onRefresh records tok and returns the result for this call.
func (r *refreshRecorder) onRefresh(ctx context.Context, tok *oauth2.Token) error {
	if r.before != nil {
		r.before(ctx)
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.tokens = append(r.tokens, *tok)
	if len(r.tokens) <= len(r.results) {
		return r.results[len(r.tokens)-1]
	}
	return nil
}

// received returns the tokens the recorder was called with.
func (r *refreshRecorder) received() []oauth2.Token {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]oauth2.Token(nil), r.tokens...)
}

// startUserClient starts a partnerServer whose token endpoint answers with
// tokenHandler, and a user client for it from token that reports refreshes
// to recorder.
func startUserClient(t *testing.T, tokenHandler http.HandlerFunc, token *oauth2.Token, recorder *refreshRecorder) (*partnerServer, *Client) {
	t.Helper()
	ps := startPartnerServer(t, "", tokenHandler)
	client := newServerClient(t, ps.URL, WithCredentials(testCredentials))
	return ps, client.ForUser(token, recorder.onRefresh)
}

func TestForUserRefreshesExpiredToken(t *testing.T) {
	recorder := &refreshRecorder{}
	ps, user := startUserClient(t, respond(http.StatusOK, "application/json", refreshedTokenBody), expiredUserToken(), recorder)
	doOrders(t, t.Context(), user)
	doOrders(t, t.Context(), user)

	assertAuthorizations(t, ps, "Bearer at-new", "Bearer at-new")
	ps.onlyTokenRequest(t)
	got := recorder.received()
	if len(got) != 1 {
		t.Fatalf("callback calls = %d, want 1", len(got))
	}
	if got[0].AccessToken != "at-new" || got[0].RefreshToken != "rt-new" {
		t.Errorf("callback token = %s/%s, want at-new/rt-new", got[0].AccessToken, got[0].RefreshToken)
	}
	if until := time.Until(got[0].Expiry); until < 59*time.Minute || until > time.Hour {
		t.Errorf("callback token expires in %v, want about one hour", until)
	}
}

func TestForUserRefreshRequestShape(t *testing.T) {
	ps, user := startUserClient(t, respond(http.StatusOK, "application/json", refreshedTokenBody), expiredUserToken(), &refreshRecorder{})
	doOrders(t, t.Context(), user)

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
	want := url.Values{"grant_type": {"refresh_token"}, "refresh_token": {"rt-old"}, "client_id": {"id"}}
	if !reflect.DeepEqual(form, want) {
		t.Errorf("token form = %v, want %v", form, want)
	}
}

func TestForUserUsesValidTokenAsIs(t *testing.T) {
	recorder := &refreshRecorder{}
	ps, user := startUserClient(t, issueTokens(3600, "partner-tok"), validUserToken(), recorder)
	doOrders(t, t.Context(), user)
	assertAuthorizations(t, ps, "Bearer at-old")
	if got := len(ps.receivedTokenRequests()); got != 0 {
		t.Errorf("token requests = %d, want 0", got)
	}
	if got := len(recorder.received()); got != 0 {
		t.Errorf("callback calls = %d, want 0", got)
	}
}

func TestForUserKeepsRefreshTokenWhenNotRotated(t *testing.T) {
	body := `{"access_token":"at-new","token_type":"Bearer","expires_in":3600}`
	recorder := &refreshRecorder{}
	_, user := startUserClient(t, respond(http.StatusOK, "application/json", body), expiredUserToken(), recorder)
	doOrders(t, t.Context(), user)
	if got := recorder.received(); len(got) != 1 || got[0].RefreshToken != "rt-old" {
		t.Errorf("callback tokens = %d, want one with refresh token rt-old", len(got))
	}
}

func TestForUserCallbackRunsBeforeRequest(t *testing.T) {
	type callKey struct{}
	var apiRequestsSeen []int
	var contextValues []any
	recorder := &refreshRecorder{}
	ps, user := startUserClient(t, respond(http.StatusOK, "application/json", refreshedTokenBody), expiredUserToken(), recorder)
	recorder.before = func(ctx context.Context) {
		apiRequestsSeen = append(apiRequestsSeen, len(ps.apiAuthorizations()))
		contextValues = append(contextValues, ctx.Value(callKey{}))
	}
	doOrders(t, context.WithValue(t.Context(), callKey{}, "call"), user)
	if !reflect.DeepEqual(apiRequestsSeen, []int{0}) {
		t.Errorf("API requests seen by the callback = %v, want [0]", apiRequestsSeen)
	}
	if !reflect.DeepEqual(contextValues, []any{nil}) {
		t.Errorf("callback context values = %v, want [<nil>] (a background context)", contextValues)
	}
}

func TestForUserCallbackFailureKeepsToken(t *testing.T) {
	errPersist := errors.New("persist failed")
	recorder := &refreshRecorder{results: []error{errPersist}}
	ps, user := startUserClient(t, respond(http.StatusOK, "application/json", refreshedTokenBody), expiredUserToken(), recorder)

	err := user.do(t.Context(), http.MethodGet, "/orders", nil, nil, nil)
	if !errors.Is(err, errPersist) {
		t.Fatalf("error = %v, want one matching errPersist", err)
	}
	assertNotAPIError(t, err, "monerium: GET /orders: ")
	if got := len(ps.apiAuthorizations()); got != 0 {
		t.Errorf("API requests after the failed callback = %d, want 0", got)
	}

	doOrders(t, t.Context(), user)
	assertAuthorizations(t, ps, "Bearer at-new")
	got := recorder.received()
	if len(got) != 2 || got[0].AccessToken != "at-new" || got[1].AccessToken != "at-new" {
		t.Errorf("callback calls = %d, want two with at-new", len(got))
	}
	ps.onlyTokenRequest(t)
}

func TestForUserConcurrentCallsRefreshOnce(t *testing.T) {
	recorder := &refreshRecorder{}
	ps, user := startUserClient(t, respond(http.StatusOK, "application/json", refreshedTokenBody), expiredUserToken(), recorder)
	var wg sync.WaitGroup
	for range 10 {
		wg.Go(func() {
			if err := user.do(t.Context(), http.MethodGet, "/orders", nil, nil, nil); err != nil {
				t.Errorf("do error = %v", err)
			}
		})
	}
	wg.Wait()
	want := make([]string, 10)
	for i := range want {
		want[i] = "Bearer at-new"
	}
	assertAuthorizations(t, ps, want...)
	ps.onlyTokenRequest(t)
	if got := len(recorder.received()); got != 1 {
		t.Errorf("callback calls = %d, want 1", got)
	}
}

func TestForUserKeepsPartnerTokenSeparate(t *testing.T) {
	ps := startPartnerServer(t, "", issueTokens(3600, "partner-tok"))
	partner := newServerClient(t, ps.URL, WithCredentials(testCredentials))
	doOrders(t, t.Context(), partner)
	user := partner.ForUser(validUserToken(), (&refreshRecorder{}).onRefresh)
	doOrders(t, t.Context(), partner)
	doOrders(t, t.Context(), user)

	assertAuthorizations(t, ps, "Bearer partner-tok", "Bearer partner-tok", "Bearer at-old")
	if form, err := url.ParseQuery(ps.onlyTokenRequest(t).body); err != nil || form.Get("grant_type") != "client_credentials" {
		t.Errorf("token request form = %v (error %v), want the client_credentials grant", form, err)
	}
	for _, formatted := range []string{fmt.Sprintf("%+v", user), fmt.Sprintf("%#v", *user)} {
		for _, secret := range []string{"at-old", "rt-old", testCredentials.ClientSecret} {
			if strings.Contains(formatted, secret) {
				t.Errorf("formatted user client %q contains %q", formatted, secret)
			}
		}
	}
}

func TestForUserLeavesCallerTokenUnchanged(t *testing.T) {
	stored := expiredUserToken()
	original := *stored
	_, user := startUserClient(t, respond(http.StatusOK, "application/json", refreshedTokenBody), stored, &refreshRecorder{})
	doOrders(t, t.Context(), user)
	if stored.AccessToken != "at-old" || stored.RefreshToken != "rt-old" || !stored.Expiry.Equal(original.Expiry) {
		t.Errorf("caller token = %s/%s/%v, want at-old/rt-old/%v",
			stored.AccessToken, stored.RefreshToken, stored.Expiry, original.Expiry)
	}
}
