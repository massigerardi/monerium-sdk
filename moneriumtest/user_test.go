package moneriumtest_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"golang.org/x/oauth2"

	"github.com/massigerardi/monerium-sdk"
	"github.com/massigerardi/monerium-sdk/moneriumtest"
)

// newAppClient returns a client for srv configured for the
// authorization-code flow.
func newAppClient(t *testing.T, srv *moneriumtest.Server) *monerium.Client {
	t.Helper()
	client, err := monerium.NewClient(srv.Environment(), monerium.WithCredentials(monerium.Credentials{
		ClientID: "id", ClientSecret: "secret", RedirectURL: "https://app.example.com/callback",
	}))
	if err != nil {
		t.Fatalf("NewClient error = %v", err)
	}
	return client
}

// exchangeToken exchanges a code at srv's default token endpoint and checks
// that the token has an access and a refresh token.
func exchangeToken(t *testing.T, client *monerium.Client) *oauth2.Token {
	t.Helper()
	token, err := client.Exchange(context.Background(), "code", "verifier")
	if err != nil {
		t.Fatalf("Exchange error = %v", err)
	}
	if token.AccessToken == "" || token.RefreshToken == "" {
		t.Fatal("Exchange token has an empty access or refresh token")
	}
	return token
}

// storeToken is a RefreshFunc that records the last refreshed token.
func storeToken(stored **oauth2.Token) monerium.RefreshFunc {
	return func(_ context.Context, tok *oauth2.Token) error {
		*stored = tok
		return nil
	}
}

func TestExchangeThenForUser(t *testing.T) {
	srv := startServer(t)
	client := newAppClient(t, srv)
	token := exchangeToken(t, client)
	srv.Respond(http.MethodGet, "/orders/o1", http.StatusOK, sampleOrder("o1"))
	var refreshed *oauth2.Token
	got, err := client.ForUser(token, storeToken(&refreshed)).GetOrder(context.Background(), "o1")
	if err != nil {
		t.Fatalf("user GetOrder error = %v", err)
	}
	if got.ID != "o1" {
		t.Errorf("ID = %q, want %q", got.ID, "o1")
	}
}

func TestForUserRefreshesExpiredToken(t *testing.T) {
	srv := startServer(t)
	client := newAppClient(t, srv)
	expired := exchangeToken(t, client)
	expired.Expiry = time.Now().Add(-time.Hour)
	srv.Respond(http.MethodGet, "/orders/o1", http.StatusOK, sampleOrder("o1"))
	var refreshed *oauth2.Token
	if _, err := client.ForUser(expired, storeToken(&refreshed)).GetOrder(context.Background(), "o1"); err != nil {
		t.Fatalf("user GetOrder error = %v", err)
	}
	if refreshed == nil || !refreshed.Valid() {
		t.Error("RefreshFunc got no valid token, want the refreshed one")
	}
}
