package monerium

import (
	"bytes"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"sync/atomic"
	"testing"

	"golang.org/x/oauth2"
)

// authCodeCredentials are credentials with a redirect URL for the
// authorization-code tests.
var authCodeCredentials = Credentials{ClientID: "id", ClientSecret: "s3cr3t", RedirectURL: "https://app.example.com/callback"}

// verifierPattern matches an RFC 7636 code verifier.
var verifierPattern = regexp.MustCompile(`^[A-Za-z0-9._~-]{43,128}$`)

// buildAuthCode calls AuthCodeURL on client and parses the returned URL.
func buildAuthCode(t *testing.T, client *Client, opts AuthCodeOptions) (AuthCodeRequest, *url.URL) {
	t.Helper()
	req, err := client.AuthCodeURL(opts)
	if err != nil {
		t.Fatalf("AuthCodeURL error = %v", err)
	}
	parsed, err := url.Parse(req.URL)
	if err != nil {
		t.Fatalf("url.Parse(%q) error = %v", req.URL, err)
	}
	return req, parsed
}

func TestAuthCodeURLWithWalletLinking(t *testing.T) {
	client := newTestClient(t, WithCredentials(authCodeCredentials))
	opts := AuthCodeOptions{Address: "0xabc", Signature: "0xsig", Chain: ChainSepolia}
	req, parsed := buildAuthCode(t, client, opts)
	if parsed.Scheme != "https" || parsed.Host != "api.monerium.dev" || parsed.Path != "/auth" {
		t.Errorf("URL = %s://%s%s, want https://api.monerium.dev/auth", parsed.Scheme, parsed.Host, parsed.Path)
	}
	want := url.Values{
		"response_type":         {"code"},
		"client_id":             {"id"},
		"redirect_uri":          {"https://app.example.com/callback"},
		"state":                 {req.State},
		"code_challenge":        {oauth2.S256ChallengeFromVerifier(req.Verifier)},
		"code_challenge_method": {"S256"},
		"address":               {"0xabc"},
		"signature":             {"0xsig"},
		"chain":                 {"sepolia"},
	}
	if got := parsed.Query(); got.Encode() != want.Encode() {
		t.Errorf("query = %v, want %v", got, want)
	}
}

func TestAuthCodeURLLeavesOutEmptyOptions(t *testing.T) {
	tests := []struct {
		name    string
		opts    AuthCodeOptions
		present []string
		absent  []string
	}{
		{"no options", AuthCodeOptions{}, nil, []string{"email", "address", "signature", "chain", "scope"}},
		{"email only", AuthCodeOptions{Email: "user@example.com"}, []string{"email"}, []string{"address", "signature", "chain", "scope"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := newTestClient(t, WithCredentials(authCodeCredentials))
			req, parsed := buildAuthCode(t, client, tt.opts)
			query := parsed.Query()
			for _, key := range tt.present {
				if !query.Has(key) {
					t.Errorf("query %v has no %q", query, key)
				}
			}
			for _, key := range tt.absent {
				if query.Has(key) {
					t.Errorf("query %v has %q, want it left out", query, key)
				}
			}
			assertNoAuthCodeSecrets(t, req, query)
		})
	}
}

// assertNoAuthCodeSecrets checks that req.URL holds neither the client
// secret nor the verifier, and that query has no secret keys.
func assertNoAuthCodeSecrets(t *testing.T, req AuthCodeRequest, query url.Values) {
	t.Helper()
	secret := authCodeCredentials.ClientSecret
	for _, hidden := range []string{secret, url.QueryEscape(secret), req.Verifier} {
		if strings.Contains(req.URL, hidden) {
			t.Errorf("URL %q contains the secret or verifier", req.URL)
		}
	}
	for _, key := range []string{"client_secret", "code_verifier"} {
		if query.Has(key) {
			t.Errorf("query %v has %q", query, key)
		}
	}
}

func TestAuthCodeURLFreshPerCall(t *testing.T) {
	client := newTestClient(t, WithCredentials(authCodeCredentials))
	first, _ := buildAuthCode(t, client, AuthCodeOptions{})
	second, _ := buildAuthCode(t, client, AuthCodeOptions{})
	if first.State == second.State || first.Verifier == second.Verifier {
		t.Errorf("two calls returned the same state or verifier: %#v, %#v", first, second)
	}
	for _, req := range []AuthCodeRequest{first, second} {
		if req.State == "" || req.State == req.Verifier {
			t.Errorf("State = %q, want non-empty and different from the verifier", req.State)
		}
		if !verifierPattern.MatchString(req.Verifier) {
			t.Errorf("Verifier of length %d is not an RFC 7636 verifier", len(req.Verifier))
		}
	}
}

func TestAuthCodeURLDerivedFromEnvironment(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	t.Cleanup(srv.Close)
	tests := []struct {
		env  Environment
		want string
	}{
		{Production, "https://api.monerium.app/auth"},
		{"https://proxy.example.com/monerium/", "https://proxy.example.com/monerium/auth"},
		{Environment(srv.URL), srv.URL + "/auth"},
	}
	for _, tt := range tests {
		t.Run(string(tt.env), func(t *testing.T) {
			client := newServerClient(t, string(tt.env), WithCredentials(authCodeCredentials))
			_, parsed := buildAuthCode(t, client, AuthCodeOptions{})
			if got := parsed.Scheme + "://" + parsed.Host + parsed.Path; got != tt.want {
				t.Errorf("authorize URL = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestAuthCodeURLRejectsMissingConfig(t *testing.T) {
	tests := []struct {
		name string
		opts []Option
	}{
		{"no credentials", nil},
		{"empty redirect URL", []Option{WithCredentials(Credentials{ClientID: "id", ClientSecret: "s3cr3t"})}},
		{"whitespace redirect URL", []Option{WithCredentials(Credentials{ClientID: "id", ClientSecret: "s3cr3t", RedirectURL: " \t "})}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req, err := newTestClient(t, tt.opts...).AuthCodeURL(AuthCodeOptions{})
			if err == nil {
				t.Fatalf("error = nil, want an error; request = %#v", req)
			}
			if !strings.HasPrefix(err.Error(), "monerium: ") || strings.Contains(err.Error(), "s3cr3t") {
				t.Errorf("error = %q, want the monerium: prefix and no secret", err)
			}
		})
	}
}

func TestAuthCodeURLSendsNoRequest(t *testing.T) {
	var requests atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { requests.Add(1) }))
	t.Cleanup(srv.Close)
	client := newServerClient(t, srv.URL, WithCredentials(authCodeCredentials))
	buildAuthCode(t, client, AuthCodeOptions{Email: "user@example.com"})
	if got := requests.Load(); got != 0 {
		t.Errorf("server got %d requests, want 0", got)
	}
}

func TestAuthCodeRequestRedactsVerifier(t *testing.T) {
	req, _ := buildAuthCode(t, newTestClient(t, WithCredentials(authCodeCredentials)), AuthCodeOptions{})
	formatted := map[string]string{
		"%v":  fmt.Sprintf("%v", req),
		"%+v": fmt.Sprintf("%+v", req),
		"%#v": fmt.Sprintf("%#v", req),
	}
	for name, newHandler := range map[string]func(*bytes.Buffer) slog.Handler{
		"text log": func(b *bytes.Buffer) slog.Handler { return slog.NewTextHandler(b, nil) },
		"json log": func(b *bytes.Buffer) slog.Handler { return slog.NewJSONHandler(b, nil) },
	} {
		var buf bytes.Buffer
		slog.New(newHandler(&buf)).Info("authorize", slog.Any("request", req))
		formatted[name] = buf.String()
	}
	for name, text := range formatted {
		assertRedacted(t, name, text, req.State, req.Verifier)
	}
}
