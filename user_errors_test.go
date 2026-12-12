package monerium

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"golang.org/x/oauth2"
)

// echoedRefreshToken is a refresh token whose query-escaped form differs
// from it.
const echoedRefreshToken = "rt+/=old"

// doUserError calls GET /orders on user and fails the test when it returns
// no error.
func doUserError(t *testing.T, user *Client) error {
	t.Helper()
	err := user.do(t.Context(), http.MethodGet, "/orders", nil, nil, nil)
	if err == nil {
		t.Fatal("error = nil, want an error")
	}
	return err
}

// assertNothingSent checks that ps received no token or API request and that
// recorder was never called.
func assertNothingSent(t *testing.T, ps *partnerServer, recorder *refreshRecorder) {
	t.Helper()
	if tokens, api := len(ps.receivedTokenRequests()), len(ps.apiAuthorizations()); tokens != 0 || api != 0 {
		t.Errorf("token requests = %d and API requests = %d, want 0 and 0", tokens, api)
	}
	if got := len(recorder.received()); got != 0 {
		t.Errorf("callback calls = %d, want 0", got)
	}
}

func TestForUserRejectedRefreshRequiresReauthorization(t *testing.T) {
	tests := []struct {
		status   int
		body     string
		sentinel error
	}{
		{http.StatusBadRequest, `{"code":400,"status":"Bad Request","message":"Invalid refresh token"}`, ErrValidation},
		{http.StatusUnauthorized, `{"code":401,"status":"Unauthorized","message":"Invalid refresh token"}`, ErrUnauthorized},
	}
	for _, tt := range tests {
		t.Run(http.StatusText(tt.status), func(t *testing.T) {
			recorder := &refreshRecorder{}
			ps, user := startUserClient(t, respond(tt.status, "application/json", tt.body), expiredUserToken(), recorder)
			err := doUserError(t, user)
			if !errors.Is(err, ErrReauthorizationRequired) || !errors.Is(err, tt.sentinel) {
				t.Errorf("error = %v, want one matching ErrReauthorizationRequired and %v", err, tt.sentinel)
			}
			var apiErr *APIError
			var retrieveErr *oauth2.RetrieveError
			if !errors.As(err, &apiErr) || !errors.As(err, &retrieveErr) {
				t.Fatalf("error = %v, want an *APIError holding an *oauth2.RetrieveError", err)
			}
			if apiErr.StatusCode != tt.status || apiErr.Method != http.MethodPost || apiErr.Path != tokenPath {
				t.Errorf("APIError = %d %s %s, want %d POST %s", apiErr.StatusCode, apiErr.Method, apiErr.Path, tt.status, tokenPath)
			}
			if !apiErr.Is(ErrReauthorizationRequired) {
				t.Error("APIError.Is(ErrReauthorizationRequired) = false, want true")
			}
			if got := len(ps.apiAuthorizations()); got != 0 {
				t.Errorf("API requests = %d, want 0", got)
			}
			if got := len(recorder.received()); got != 0 {
				t.Errorf("callback calls = %d, want 0", got)
			}
		})
	}
}

func TestForUserOtherFailuresAreNotReauthorization(t *testing.T) {
	tests := []struct {
		name string
		call func(t *testing.T) error
	}{
		{"refresh answered with 500", func(t *testing.T) error {
			_, user := startUserClient(t, respond(http.StatusInternalServerError, "text/plain", "down"), expiredUserToken(), &refreshRecorder{})
			return doUserError(t, user)
		}},
		{"API 401 on a valid user token", func(t *testing.T) error {
			srv, _ := startCaptureServer(t, http.StatusUnauthorized, "")
			client := newServerClient(t, srv.URL, WithCredentials(testCredentials))
			return doUserError(t, client.ForUser(validUserToken(), (&refreshRecorder{}).onRefresh))
		}},
		{"partner token answered with 400", func(t *testing.T) error {
			return doPartnerError(t, startPartnerServer(t, "", respond(http.StatusBadRequest, "application/json", `{"code":400}`)))
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.call(t); errors.Is(err, ErrReauthorizationRequired) {
				t.Errorf("error = %v, want one not matching ErrReauthorizationRequired", err)
			}
		})
	}
}

func TestForUserWithoutRefreshTokenRequiresReauthorization(t *testing.T) {
	tests := []struct {
		name  string
		token *oauth2.Token
	}{
		{"nil token", nil},
		{"expired without refresh token", &oauth2.Token{AccessToken: "at-old", Expiry: time.Now().Add(-time.Minute)}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			recorder := &refreshRecorder{}
			ps, user := startUserClient(t, issueTokens(3600, "unexpected"), tt.token, recorder)
			if err := doUserError(t, user); !errors.Is(err, ErrReauthorizationRequired) {
				t.Errorf("error = %v, want one matching ErrReauthorizationRequired", err)
			}
			assertNothingSent(t, ps, recorder)
		})
	}
}

func TestForUserConfigurationErrorsSendNothing(t *testing.T) {
	recorder := &refreshRecorder{}
	ps := startPartnerServer(t, "", issueTokens(3600, "unexpected"))
	withoutCredentials := newServerClient(t, ps.URL)
	tests := []struct {
		name     string
		user     *Client
		contains string
	}{
		{"expired token without WithCredentials", withoutCredentials.ForUser(expiredUserToken(), recorder.onRefresh), "WithCredentials"},
		{"nil callback", newServerClient(t, ps.URL, WithCredentials(testCredentials)).ForUser(validUserToken(), nil), "refresh callback is required"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := doUserError(t, tt.user)
			if !strings.HasPrefix(err.Error(), "monerium: ") || !strings.Contains(err.Error(), tt.contains) {
				t.Errorf("error = %q, want it to start with %q and contain %q", err, "monerium: ", tt.contains)
			}
			if errors.Is(err, ErrReauthorizationRequired) {
				t.Errorf("error = %v, want one not matching ErrReauthorizationRequired", err)
			}
			assertNothingSent(t, ps, recorder)
		})
	}
}

func TestForUserValidTokenWithoutCredentials(t *testing.T) {
	ps := startPartnerServer(t, "", issueTokens(3600, "unexpected"))
	user := newServerClient(t, ps.URL).ForUser(validUserToken(), (&refreshRecorder{}).onRefresh)
	doOrders(t, t.Context(), user)
	assertAuthorizations(t, ps, "Bearer at-old")
}

func TestForUserScrubsRefreshToken(t *testing.T) {
	jsonBody := `{"code":400,"status":"Bad Request","message":"bad refresh_token ` + echoedRefreshToken + `"}`
	tests := []struct {
		name    string
		handler http.HandlerFunc
	}{
		{"echoed form", echoForm},
		{"JSON message", respond(http.StatusBadRequest, "application/json", jsonBody)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// The handler needs the unread request body, so it gets its own server.
			mux := http.NewServeMux()
			mux.HandleFunc(tokenPath, tt.handler)
			srv := httptest.NewServer(mux)
			t.Cleanup(srv.Close)
			stored := &oauth2.Token{AccessToken: "at-old", RefreshToken: echoedRefreshToken, Expiry: time.Now().Add(-time.Minute)}
			client := newServerClient(t, srv.URL, WithCredentials(testCredentials))
			err := doUserError(t, client.ForUser(stored, (&refreshRecorder{}).onRefresh))
			var apiErr *APIError
			var retrieveErr *oauth2.RetrieveError
			if !errors.As(err, &apiErr) || !errors.As(err, &retrieveErr) {
				t.Fatalf("error = %v, want an *APIError holding an *oauth2.RetrieveError", err)
			}
			texts := map[string]string{
				"err.Error()": err.Error(), "%+v": fmt.Sprintf("%+v", err), "Message": apiErr.Message,
				"Body": apiErr.Body, "RetrieveError.Error()": retrieveErr.Error(),
				"RetrieveError.Body": string(retrieveErr.Body), "ErrorDescription": retrieveErr.ErrorDescription,
			}
			for name, text := range texts {
				if strings.Contains(text, echoedRefreshToken) || strings.Contains(text, "rt%2B%2F%3Dold") {
					t.Errorf("%s = %q contains the refresh token", name, text)
				}
			}
			if !strings.Contains(string(retrieveErr.Body), redacted) {
				t.Errorf("RetrieveError.Body = %q, want it to contain %s", retrieveErr.Body, redacted)
			}
			assertStrippedRequest(t, retrieveErr.Response.Request)
		})
	}
}

func TestForUserRefusesCrossHostTokenRedirect(t *testing.T) {
	other, otherRequests := startCountingServer(t)
	_, user := startUserClient(t, redirectTo(other.URL+"/auth/token?leak=1", http.StatusTemporaryRedirect), expiredUserToken(), &refreshRecorder{})
	assertRedirectRefused(t, user, otherRequests)
}

func TestForUserRefusesCrossHostRedirect(t *testing.T) {
	other, otherRequests := startCountingServer(t)
	srv := httptest.NewServer(redirectTo(other.URL+"/orders?leak=1", http.StatusTemporaryRedirect))
	t.Cleanup(srv.Close)
	client := newServerClient(t, srv.URL, WithCredentials(testCredentials))
	assertRedirectRefused(t, client.ForUser(validUserToken(), (&refreshRecorder{}).onRefresh), otherRequests)
}

func TestForUserRefreshSentOnce(t *testing.T) {
	ps, user := startUserClient(t, respond(http.StatusInternalServerError, "text/plain", "down"), expiredUserToken(), &refreshRecorder{})
	for call := 1; call <= 2; call++ {
		var apiErr *APIError
		if err := doUserError(t, user); !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusInternalServerError {
			t.Errorf("call %d error = %v, want the 500 token response", call, err)
		}
		if got := len(ps.receivedTokenRequests()); got != call {
			t.Errorf("token requests after call %d = %d, want %d", call, got, call)
		}
	}
}
