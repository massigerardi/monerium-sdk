package monerium

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"golang.org/x/oauth2"
)

const (
	// userTokenBody is a token response for the authorization_code grant.
	userTokenBody = `{"access_token":"user-at","refresh_token":"user-rt","token_type":"Bearer","expires_in":3600}`
	// testCode and testVerifier are the code and verifier the exchange tests send.
	testCode     = "the-code"
	testVerifier = "dBjftJeZ4CVP-mB92K27uhbUJU1p1r_wW1gFWFOEjXk"
	// echoedCode and echoedVerifier change when query-escaped.
	echoedCode     = "c0de+/="
	echoedVerifier = "v3r1f13r+/="
)

// doExchangeError calls Exchange on client with code and verifier and fails
// the test when it returns no error.
func doExchangeError(t *testing.T, ctx context.Context, client *Client, code, verifier string) error {
	t.Helper()
	_, err := client.Exchange(ctx, code, verifier)
	if err == nil {
		t.Fatal("error = nil, want an error")
	}
	return err
}

// startExchangeClient starts a partnerServer under prefix whose token
// endpoint answers with tokenHandler, and a client for it with authCodeCredentials.
func startExchangeClient(t *testing.T, prefix string, tokenHandler http.HandlerFunc) (*partnerServer, *Client) {
	t.Helper()
	ps := startPartnerServer(t, prefix, tokenHandler)
	return ps, newServerClient(t, ps.URL+prefix, WithCredentials(authCodeCredentials))
}

// assertNotAPIError checks that err is no *APIError and starts with prefix.
func assertNotAPIError(t *testing.T, err error, prefix string) {
	t.Helper()
	var apiErr *APIError
	if errors.As(err, &apiErr) {
		t.Errorf("error = %v, want no *APIError", err)
	}
	if !strings.HasPrefix(err.Error(), prefix) {
		t.Errorf("error %q does not start with %q", err, prefix)
	}
}

func TestExchangeReturnsUserTokens(t *testing.T) {
	_, client := startExchangeClient(t, "", respond(http.StatusOK, "application/json", userTokenBody))
	token, err := client.Exchange(t.Context(), testCode, testVerifier)
	if err != nil {
		t.Fatalf("Exchange error = %v", err)
	}
	if token.AccessToken != "user-at" || token.RefreshToken != "user-rt" || token.TokenType != "Bearer" {
		t.Errorf("token = %q %q %q, want user-at user-rt Bearer", token.AccessToken, token.RefreshToken, token.TokenType)
	}
	if remaining := time.Until(token.Expiry); remaining < 59*time.Minute || remaining > time.Hour {
		t.Errorf("token expires in %v, want about one hour", remaining)
	}
}

func TestExchangeRequestShape(t *testing.T) {
	ps, client := startExchangeClient(t, "", respond(http.StatusOK, "application/json", userTokenBody))
	if _, err := client.Exchange(t.Context(), testCode, testVerifier); err != nil {
		t.Fatalf("Exchange error = %v", err)
	}
	got := ps.onlyTokenRequest(t)
	if got.method != http.MethodPost || got.url.Path != tokenPath {
		t.Errorf("token request = %s %s, want POST %s", got.method, got.url.Path, tokenPath)
	}
	assertHeader(t, got.header, "Content-Type", "application/x-www-form-urlencoded")
	if value, ok := got.header["Authorization"]; ok {
		t.Errorf("Authorization = %q, want no header", value)
	}
	form, err := url.ParseQuery(got.body)
	if err != nil {
		t.Fatalf("ParseQuery(%q) error = %v", got.body, err)
	}
	want := url.Values{
		"grant_type":    {"authorization_code"},
		"code":          {testCode},
		"code_verifier": {testVerifier},
		"redirect_uri":  {"https://app.example.com/callback"},
		"client_id":     {"id"},
	}
	if !reflect.DeepEqual(form, want) {
		t.Errorf("token form = %v, want %v", form, want)
	}
}

func TestExchangeVerifierMatchesAuthCodeURLChallenge(t *testing.T) {
	ps, client := startExchangeClient(t, "", respond(http.StatusOK, "application/json", userTokenBody))
	req, parsed := buildAuthCode(t, client, AuthCodeOptions{})
	if _, err := client.Exchange(t.Context(), testCode, req.Verifier); err != nil {
		t.Fatalf("Exchange error = %v", err)
	}
	form, err := url.ParseQuery(ps.onlyTokenRequest(t).body)
	if err != nil {
		t.Fatalf("ParseQuery error = %v", err)
	}
	challenge := oauth2.S256ChallengeFromVerifier(form.Get("code_verifier"))
	if want := parsed.Query().Get("code_challenge"); challenge != want {
		t.Errorf("challenge of code_verifier = %q, want code_challenge %q", challenge, want)
	}
}

func TestExchangeTokenURLKeepsPathPrefix(t *testing.T) {
	ps, client := startExchangeClient(t, "/prefix", respond(http.StatusOK, "application/json", userTokenBody))
	if _, err := client.Exchange(t.Context(), testCode, testVerifier); err != nil {
		t.Fatalf("Exchange error = %v", err)
	}
	if got := ps.onlyTokenRequest(t).url.Path; got != "/prefix/auth/token" {
		t.Errorf("token path = %q, want %q", got, "/prefix/auth/token")
	}
}

func TestExchangeRejectsMissingInput(t *testing.T) {
	authCode := []Option{WithCredentials(authCodeCredentials)}
	noRedirect := []Option{WithCredentials(Credentials{ClientID: "id", ClientSecret: "s3cr3t"})}
	tests := []struct {
		name     string
		opts     []Option
		code     string
		verifier string
	}{
		{"empty code", authCode, "", testVerifier},
		{"whitespace code", authCode, " \t ", testVerifier},
		{"empty verifier", authCode, testCode, ""},
		{"whitespace verifier", authCode, testCode, " \n "},
		{"no credentials", nil, testCode, testVerifier},
		{"empty redirect URL", noRedirect, testCode, testVerifier},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv, requests := startCountingServer(t)
			err := doExchangeError(t, t.Context(), newServerClient(t, srv.URL, tt.opts...), tt.code, tt.verifier)
			text := err.Error()
			if !strings.HasPrefix(text, "monerium: ") || strings.Contains(text, "s3cr3t") ||
				strings.Contains(text, testCode) || strings.Contains(text, testVerifier) {
				t.Errorf("error = %q, want the monerium: prefix and no secret, code or verifier", text)
			}
			if got := requests.Load(); got != 0 {
				t.Errorf("server got %d requests, want 0", got)
			}
		})
	}
}

func TestExchangeTokenErrorIsAPIError(t *testing.T) {
	body := `{"code":400,"status":"Bad Request","message":"Invalid code"}`
	_, client := startExchangeClient(t, "", respond(http.StatusBadRequest, "application/json", body))
	err := doExchangeError(t, t.Context(), client, testCode, testVerifier)
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("error = %v, want an *APIError", err)
	}
	if apiErr.StatusCode != http.StatusBadRequest || apiErr.Method != http.MethodPost || apiErr.Path != tokenPath ||
		apiErr.Message != "Invalid code" {
		t.Errorf("APIError = %+v, want 400 POST %s with message %q", apiErr, tokenPath, "Invalid code")
	}
	if !errors.Is(err, ErrValidation) {
		t.Errorf("errors.Is(%v, ErrValidation) = false, want true", err)
	}
	var retrieveErr *oauth2.RetrieveError
	if !errors.As(err, &retrieveErr) {
		t.Errorf("error = %v, want one holding an *oauth2.RetrieveError", err)
	}
}

func TestExchangeTokenUnauthorized(t *testing.T) {
	_, client := startExchangeClient(t, "", respond(http.StatusUnauthorized, "application/json", `{"code":401}`))
	if err := doExchangeError(t, t.Context(), client, testCode, testVerifier); !errors.Is(err, ErrUnauthorized) {
		t.Errorf("errors.Is(%v, ErrUnauthorized) = false, want true", err)
	}
}

// assertNoCodeOrVerifier checks that none of texts contains echoedCode or
// echoedVerifier, raw or query-escaped.
func assertNoCodeOrVerifier(t *testing.T, texts map[string]string) {
	t.Helper()
	hidden := []string{echoedCode, url.QueryEscape(echoedCode), echoedVerifier, url.QueryEscape(echoedVerifier)}
	for name, text := range texts {
		for _, secret := range hidden {
			if strings.Contains(text, secret) {
				t.Errorf("%s = %q contains %q", name, text, secret)
			}
		}
	}
}

func TestExchangeScrubsCodeAndVerifier(t *testing.T) {
	jsonBody := `{"code":400,"status":"Bad Request","message":"bad code ` + echoedCode + ` for ` + echoedVerifier + `"}`
	tests := []struct {
		name    string
		handler http.HandlerFunc
	}{
		{"echoed form", echoForm},
		{"JSON message", respond(http.StatusBadRequest, "application/json", jsonBody)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mux := http.NewServeMux()
			mux.HandleFunc(tokenPath, tt.handler)
			srv := httptest.NewServer(mux)
			t.Cleanup(srv.Close)
			client := newServerClient(t, srv.URL, WithCredentials(authCodeCredentials))
			err := doExchangeError(t, t.Context(), client, echoedCode, echoedVerifier)
			var apiErr *APIError
			var retrieveErr *oauth2.RetrieveError
			if !errors.As(err, &apiErr) || !errors.As(err, &retrieveErr) {
				t.Fatalf("error = %v, want an *APIError holding an *oauth2.RetrieveError", err)
			}
			assertNoCodeOrVerifier(t, map[string]string{
				"err.Error()": err.Error(), "%+v": fmt.Sprintf("%+v", err), "%#v": fmt.Sprintf("%#v", *apiErr),
				"Message": apiErr.Message, "Body": apiErr.Body, "RetrieveError.Error()": retrieveErr.Error(),
				"RetrieveError.Body": string(retrieveErr.Body), "ErrorDescription": retrieveErr.ErrorDescription,
			})
			if !strings.Contains(string(retrieveErr.Body), redacted) {
				t.Errorf("RetrieveError.Body = %q, want it to contain %s", retrieveErr.Body, redacted)
			}
			assertStrippedRequest(t, retrieveErr.Response.Request)
		})
	}
}

func TestExchangeCancelledContext(t *testing.T) {
	_, client := startExchangeClient(t, "", respond(http.StatusOK, "application/json", userTokenBody))
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	err := doExchangeError(t, ctx, client, testCode, testVerifier)
	if !errors.Is(err, context.Canceled) {
		t.Errorf("errors.Is(%v, context.Canceled) = false, want true", err)
	}
	assertNotAPIError(t, err, "monerium: POST /auth/token: ")
}

func TestExchangeWithoutAccessTokenStaysWrapped(t *testing.T) {
	_, client := startExchangeClient(t, "", respond(http.StatusOK, "application/json", `{"token_type":"Bearer"}`))
	err := doExchangeError(t, t.Context(), client, testCode, testVerifier)
	assertNotAPIError(t, err, "monerium: POST /auth/token: ")
}

func TestExchangeSentOnce(t *testing.T) {
	ps, client := startExchangeClient(t, "", respond(http.StatusInternalServerError, "text/plain", "boom"))
	var apiErr *APIError
	if err := doExchangeError(t, t.Context(), client, testCode, testVerifier); !errors.As(err, &apiErr) {
		t.Errorf("error = %v, want an *APIError", err)
	}
	ps.onlyTokenRequest(t)
}

func TestExchangeRefusesCrossHostRedirect(t *testing.T) {
	other, otherRequests := startCountingServer(t)
	_, client := startExchangeClient(t, "", redirectTo(other.URL+tokenPath, http.StatusTemporaryRedirect))
	err := doExchangeError(t, t.Context(), client, testCode, testVerifier)
	if !errors.Is(err, errRedirectRefused) {
		t.Errorf("error = %v, want one matching %v", err, errRedirectRefused)
	}
	if got := otherRequests.Load(); got != 0 {
		t.Errorf("redirect target received %d requests, want 0", got)
	}
}

func TestExchangeFollowsSameHostRedirectWithCallerPolicy(t *testing.T) {
	var checkRedirectCalls atomic.Int32
	caller := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error {
		checkRedirectCalls.Add(1)
		return nil
	}}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == tokenPath {
			http.Redirect(w, r, "/moved", http.StatusTemporaryRedirect)
			return
		}
		respond(http.StatusOK, "application/json", userTokenBody)(w, r)
	}))
	t.Cleanup(srv.Close)
	client := newServerClient(t, srv.URL, WithHTTPClient(caller), WithCredentials(authCodeCredentials))
	if _, err := client.Exchange(t.Context(), testCode, testVerifier); err != nil {
		t.Fatalf("Exchange error = %v", err)
	}
	if got := checkRedirectCalls.Load(); got != 1 {
		t.Errorf("caller CheckRedirect called %d times, want 1", got)
	}
}
