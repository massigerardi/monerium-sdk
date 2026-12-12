package monerium

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"golang.org/x/oauth2"
)

// respond returns a handler that answers with status, contentType and body.
func respond(status int, contentType, body string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", contentType)
		w.WriteHeader(status)
		_, _ = io.WriteString(w, body)
	}
}

// redirectTo returns a handler that redirects to location with status.
func redirectTo(location string, status int) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, location, status)
	}
}

// startCountingServer starts a server that counts the requests it receives.
func startCountingServer(t *testing.T) (*httptest.Server, *atomic.Int32) {
	t.Helper()
	var requests atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		requests.Add(1)
	}))
	t.Cleanup(srv.Close)
	return srv, &requests
}

// doPartnerError calls GET /orders on a partner client for ps and returns
// the error, failing the test when there is none or the API was reached.
func doPartnerError(t *testing.T, ps *partnerServer) error {
	t.Helper()
	client := newServerClient(t, ps.URL, WithCredentials(testCredentials))
	err := client.do(t.Context(), http.MethodGet, "/orders", nil, nil, nil)
	if err == nil {
		t.Fatal("error = nil, want an error")
	}
	if got := ps.apiAuthorizations(); len(got) != 0 {
		t.Errorf("API endpoint reached %d times, want 0", len(got))
	}
	return err
}

func TestPartnerAuthTokenErrorIsAPIError(t *testing.T) {
	body := `{"code":400,"status":"Bad Request","message":"Invalid client"}`
	ps := startPartnerServer(t, "", respond(http.StatusBadRequest, "application/json", body))
	err := doPartnerError(t, ps)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("error = %v, want an *APIError", err)
	}
	if apiErr.StatusCode != 400 || apiErr.Code != 400 || apiErr.Message != "Invalid client" {
		t.Errorf("APIError = %+v, want status 400, code 400 and message %q", apiErr, "Invalid client")
	}
	if apiErr.Method != http.MethodPost || apiErr.Path != "/auth/token" {
		t.Errorf("APIError request = %s %s, want POST /auth/token", apiErr.Method, apiErr.Path)
	}
	if !errors.Is(err, ErrValidation) {
		t.Errorf("errors.Is(%v, ErrValidation) = false, want true", err)
	}
	var retrieveErr *oauth2.RetrieveError
	if !errors.As(err, &retrieveErr) {
		t.Errorf("error = %v, want one holding an *oauth2.RetrieveError", err)
	}
	if want := "monerium: POST /auth/token: 400 Bad Request: Invalid client"; err.Error() != want {
		t.Errorf("error = %q, want %q", err, want)
	}
}

func TestPartnerAuthTokenUnauthorized(t *testing.T) {
	body := `{"code":401,"status":"Unauthorized","message":"Invalid credentials"}`
	ps := startPartnerServer(t, "", respond(http.StatusUnauthorized, "application/json", body))
	err := doPartnerError(t, ps)
	if !errors.Is(err, ErrUnauthorized) {
		t.Errorf("errors.Is(%v, ErrUnauthorized) = false, want true", err)
	}
}

func TestPartnerAuthTokenErrorHidesEchoedForm(t *testing.T) {
	echo := func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("ParseForm error = %v", err)
		}
		respond(http.StatusBadRequest, "text/plain", "rejected "+r.PostForm.Encode())(w, r)
	}
	ps := startPartnerServer(t, "", echo)
	err := doPartnerError(t, ps)
	if !errors.Is(err, ErrValidation) {
		t.Errorf("errors.Is(%v, ErrValidation) = false, want true", err)
	}
	if text := err.Error(); strings.Contains(text, "secret") || strings.Contains(text, "Response:") {
		t.Errorf("error %q contains the token response body", text)
	}
}

func TestPartnerAuthTokenWithoutAccessTokenStaysWrapped(t *testing.T) {
	ps := startPartnerServer(t, "", respond(http.StatusOK, "application/json", `{"token_type":"Bearer"}`))
	err := doPartnerError(t, ps)
	var apiErr *APIError
	if errors.As(err, &apiErr) {
		t.Errorf("error = %v, want no *APIError", err)
	}
	if want := "monerium: GET /orders: "; !strings.HasPrefix(err.Error(), want) {
		t.Errorf("error %q does not start with %q", err, want)
	}
}

func TestPartnerAuthRefusesCrossHostRedirect(t *testing.T) {
	for _, status := range []int{http.StatusFound, http.StatusTemporaryRedirect} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			other, otherRequests := startCountingServer(t)
			mux := http.NewServeMux()
			mux.HandleFunc(tokenPath, issueTokens(3600, "tok-1"))
			mux.HandleFunc("/orders", redirectTo(other.URL+"/orders?leak=1", status))
			srv := httptest.NewServer(mux)
			t.Cleanup(srv.Close)
			client := newServerClient(t, srv.URL, WithCredentials(testCredentials))
			assertRedirectRefused(t, client, otherRequests)
		})
	}
}

func TestPartnerAuthRefusesCrossHostTokenRedirect(t *testing.T) {
	other, otherRequests := startCountingServer(t)
	ps := startPartnerServer(t, "", redirectTo(other.URL+"/auth/token?leak=1", http.StatusTemporaryRedirect))
	client := newServerClient(t, ps.URL, WithCredentials(testCredentials))
	assertRedirectRefused(t, client, otherRequests)
	if got := ps.apiAuthorizations(); len(got) != 0 {
		t.Errorf("API endpoint reached %d times, want 0", len(got))
	}
}

// assertRedirectRefused checks that GET /orders on client fails without
// reaching the redirect target and without the target's query string.
func assertRedirectRefused(t *testing.T, client *Client, otherRequests *atomic.Int32) {
	t.Helper()
	err := client.do(t.Context(), http.MethodGet, "/orders", nil, nil, nil)
	if !errors.Is(err, errRedirectRefused) {
		t.Fatalf("error = %v, want one matching %v", err, errRedirectRefused)
	}
	if strings.Contains(err.Error(), "leak") {
		t.Errorf("error %q contains the redirect query string", err)
	}
	if got := otherRequests.Load(); got != 0 {
		t.Errorf("redirect target received %d requests, want 0", got)
	}
}

func TestPartnerAuthFollowsSameHostRedirect(t *testing.T) {
	ps := startPartnerServer(t, "", issueTokens(3600, "tok-1"))
	var checkRedirectCalls atomic.Int32
	caller := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error {
		checkRedirectCalls.Add(1)
		return nil
	}}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/old" {
			http.Redirect(w, r, "/orders", http.StatusFound)
			return
		}
		ps.Config.Handler.ServeHTTP(w, r)
	}))
	t.Cleanup(srv.Close)
	client := newServerClient(t, srv.URL, WithHTTPClient(caller), WithCredentials(testCredentials))

	if err := client.do(t.Context(), http.MethodGet, "/old", nil, nil, nil); err != nil {
		t.Fatalf("do error = %v", err)
	}
	assertAuthorizations(t, ps, "Bearer tok-1")
	if got := checkRedirectCalls.Load(); got != 1 {
		t.Errorf("caller CheckRedirect called %d times, want 1", got)
	}
}

func TestPartnerAuthStopsSameHostRedirectLoop(t *testing.T) {
	ps := startPartnerServer(t, "", issueTokens(3600, "tok-1"))
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/auth/token" {
			ps.Config.Handler.ServeHTTP(w, r)
			return
		}
		http.Redirect(w, r, "/loop", http.StatusFound)
	}))
	t.Cleanup(srv.Close)
	client := newServerClient(t, srv.URL, WithCredentials(testCredentials))
	err := client.do(t.Context(), http.MethodGet, "/loop", nil, nil, nil)
	if want := "monerium: GET /loop: stopped after 10 redirects"; err == nil || err.Error() != want {
		t.Errorf("error = %v, want %q", err, want)
	}
}
