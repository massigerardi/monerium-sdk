package monerium

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/clientcredentials"
)

// maxRedirects is the redirect limit of Go's default redirect policy.
const maxRedirects = 10

// errRedirectRefused is returned for a redirect to a different scheme or
// host once the client sends credentials.
var errRedirectRefused = errors.New("redirect to a different scheme or host refused")

// Credentials are a partner's OAuth2 client credentials, issued by Monerium.
type Credentials struct {
	// ClientID is the partner's OAuth2 client ID.
	ClientID string
	// ClientSecret is the partner's OAuth2 client secret. It is left out of
	// encoding/json output, and decoding JSON ignores it.
	ClientSecret string `json:"-"`
	// RedirectURL is the redirect URI registered with Monerium for the
	// authorization-code flow. It is required by [Client.AuthCodeURL] and
	// may be empty otherwise.
	RedirectURL string
}

// WithCredentials makes the client authenticate as a partner with the
// OAuth2 client_credentials grant.
//
// The client fetches an access token from the environment's /auth/token on
// the first request, caches it and fetches a new one when it expires. Empty
// or whitespace-only values are rejected, and the error never contains them.
// It cannot be combined with [WithTokenSource].
func WithCredentials(c Credentials) Option {
	return func(cfg *clientConfig) error {
		if strings.TrimSpace(c.ClientID) == "" {
			return errors.New("client ID is empty")
		}
		if strings.TrimSpace(c.ClientSecret) == "" {
			return errors.New("client secret is empty")
		}
		cfg.credentials = c
		return nil
	}
}

// WithTokenSource makes the client send a token from source, an
// [oauth2.TokenSource] that obtains tokens elsewhere, instead of using the
// built-in flows. It cannot be combined with [WithCredentials].
//
// The source is wrapped so a token is reused until it expires; a token with
// a zero Expiry is reused forever. Token is called without the call's
// context, so cancelling a call does not cancel a token fetch in progress.
// The token is sent as a bearer token, only to the environment's host. An
// error from the source fails the call, and nothing is retried. A nil
// source is rejected.
func WithTokenSource(source oauth2.TokenSource) Option {
	return func(cfg *clientConfig) error {
		if source == nil {
			return errors.New("token source is nil")
		}
		cfg.tokenSource = source
		return nil
	}
}

// checkAuthentication returns an error when cfg sets both partner
// credentials and a custom token source.
func checkAuthentication(cfg clientConfig) error {
	if cfg.tokenSource != nil && cfg.credentials != (Credentials{}) {
		return errors.New("monerium: invalid option: WithCredentials and WithTokenSource cannot be combined")
	}
	return nil
}

// newTokenSourceHTTPClient returns a copy of base that adds a token from
// source, reused until it expires, to every request.
func newTokenSourceHTTPClient(base *http.Client, source oauth2.TokenSource) *http.Client {
	return newAuthorizedHTTPClient(base, redactingTokenSource{source: oauth2.ReuseTokenSource(nil, source)})
}

// newPartnerHTTPClient returns a copy of base that adds a partner access
// token, fetched from tokenURL with credentials, to every request.
func newPartnerHTTPClient(base *http.Client, credentials Credentials, tokenURL string) *http.Client {
	config := clientcredentials.Config{
		ClientID:     credentials.ClientID,
		ClientSecret: credentials.ClientSecret,
		TokenURL:     tokenURL,
		AuthStyle:    oauth2.AuthStyleInParams,
	}
	tokenContext := context.WithValue(context.Background(), oauth2.HTTPClient, withSameOriginRedirects(base))
	source := redactingTokenSource{source: config.TokenSource(tokenContext), secret: credentials.ClientSecret}
	return newAuthorizedHTTPClient(base, source)
}

// newAuthorizedHTTPClient returns a copy of base whose transport adds a
// token from source to every request.
func newAuthorizedHTTPClient(base *http.Client, source oauth2.TokenSource) *http.Client {
	client := withSameOriginRedirects(base)
	client.Transport = &oauth2.Transport{Source: source, Base: base.Transport}
	return client
}

// withSameOriginRedirects returns a copy of base that refuses redirects to
// a different scheme or host than the original request.
func withSameOriginRedirects(base *http.Client) *http.Client {
	copied := *base
	copied.CheckRedirect = sameOriginRedirectPolicy(base.CheckRedirect)
	return &copied
}

// sameOriginRedirectPolicy refuses a redirect to a different scheme or host
// than the original request. Other redirects go to next, or to Go's default
// policy when next is nil.
func sameOriginRedirectPolicy(next func(*http.Request, []*http.Request) error) func(*http.Request, []*http.Request) error {
	return func(req *http.Request, via []*http.Request) error {
		original := via[0].URL
		if req.URL.Scheme != original.Scheme || req.URL.Host != original.Host {
			return errRedirectRefused
		}
		if next != nil {
			return next(req, via)
		}
		if len(via) >= maxRedirects {
			return errors.New("stopped after 10 redirects")
		}
		return nil
	}
}
