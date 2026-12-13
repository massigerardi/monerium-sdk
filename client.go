package monerium

import (
	"net/http"
	"time"
)

const (
	// tokenPath is the OAuth token endpoint, relative to the base URL.
	tokenPath = "/auth/token"
	// authorizePath is the OAuth authorization endpoint, relative to the base
	// URL.
	authorizePath = "/auth"
	// version is the SDK version sent in the User-Agent header.
	version = "0.1.1"
	// userAgentPrefix is the SDK's product token in the User-Agent header.
	userAgentPrefix = "monerium-sdk-go/" + version
	// defaultTimeout is the timeout of the client's own *http.Client.
	defaultTimeout = 30 * time.Second
)

// Client is a Monerium API client. Its configuration is fixed at creation,
// and it is safe for concurrent use.
type Client struct {
	baseURL      string
	tokenURL     string
	authorizeURL string
	clientID     string
	redirectURL  string
	httpClient   *http.Client
	// baseHTTPClient is the caller's client, or the default one, before any
	// authentication is added. User clients build their own on it.
	baseHTTPClient *http.Client
	// tokenHTTPClient sends authorization-code exchanges and user token
	// refreshes. It adds no partner token and refuses redirects to another
	// scheme or host.
	tokenHTTPClient *http.Client
	userAgent       string
}

// NewClient returns a client for env, configured by opts.
//
// env is required: pass [Sandbox], [Production] or a custom absolute base
// URL. It must use https, except for loopback hosts, and must not contain
// user info, a query string or a fragment. The token and authorize URLs are
// derived from env.
// NewClient does no network I/O.
func NewClient(env Environment, opts ...Option) (*Client, error) {
	baseURL, err := normalizeEnvironment(env)
	if err != nil {
		return nil, err
	}
	var cfg clientConfig
	if err := applyOptions(&cfg, opts); err != nil {
		return nil, err
	}
	if err := checkAuthentication(cfg); err != nil {
		return nil, err
	}
	tokenURL := baseURL + tokenPath
	httpClient := resolveHTTPClient(cfg.httpClient)
	return &Client{
		baseURL:         baseURL,
		tokenURL:        tokenURL,
		authorizeURL:    baseURL + authorizePath,
		clientID:        cfg.credentials.ClientID,
		redirectURL:     cfg.credentials.RedirectURL,
		httpClient:      authenticateHTTPClient(httpClient, cfg, tokenURL),
		baseHTTPClient:  httpClient,
		tokenHTTPClient: withSameOriginRedirects(httpClient),
		userAgent:       resolveUserAgent(cfg.userAgent),
	}, nil
}

// resolveHTTPClient returns configured, or a new client with the default
// timeout when no client was configured.
func resolveHTTPClient(configured *http.Client) *http.Client {
	if configured != nil {
		return configured
	}
	return &http.Client{Timeout: defaultTimeout}
}

// authenticateHTTPClient returns a copy of base that sends a token from the
// custom token source or, failing that, authenticates as the partner. It
// returns base unchanged when cfg configures neither.
func authenticateHTTPClient(base *http.Client, cfg clientConfig, tokenURL string) *http.Client {
	switch {
	case cfg.tokenSource != nil:
		return newTokenSourceHTTPClient(base, cfg.tokenSource)
	case cfg.credentials != (Credentials{}):
		return newPartnerHTTPClient(base, cfg.credentials, tokenURL)
	default:
		return base
	}
}

// resolveUserAgent returns the SDK token, followed by custom if it is set.
func resolveUserAgent(custom string) string {
	if custom == "" {
		return userAgentPrefix
	}
	return userAgentPrefix + " " + custom
}
