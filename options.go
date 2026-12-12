package monerium

import (
	"errors"
	"fmt"
	"net/http"
	"strings"

	"golang.org/x/oauth2"
)

// Option configures a [Client] in [NewClient]. Options run in the order
// given; the first one that returns an error stops client creation.
type Option func(*clientConfig) error

// clientConfig collects the settings options apply before the client is built.
type clientConfig struct {
	httpClient  *http.Client
	userAgent   string
	credentials Credentials
	tokenSource oauth2.TokenSource
}

// WithHTTPClient makes the client send requests through c.
//
// The SDK keeps its own shallow copy of c and never modifies the caller's
// client. The caller's Transport, Timeout, Jar and CheckRedirect are used as
// given, so this is the hook for proxies, custom timeouts and instrumentation.
// With [WithCredentials] or [WithTokenSource], redirects to another scheme or
// host are refused before CheckRedirect is called.
// Without this option, the client uses its own *http.Client with a 30-second
// timeout. A nil c is rejected.
func WithHTTPClient(c *http.Client) Option {
	return func(cfg *clientConfig) error {
		if c == nil {
			return errors.New("http client is nil")
		}
		copied := *c
		cfg.httpClient = &copied
		return nil
	}
}

// WithUserAgent appends userAgent to the User-Agent the client sends, after
// the SDK's own monerium-sdk-go/<version> token. Empty or whitespace-only
// values and values containing control characters are rejected.
func WithUserAgent(userAgent string) Option {
	return func(cfg *clientConfig) error {
		if strings.TrimSpace(userAgent) == "" {
			return errors.New("user agent is empty")
		}
		if strings.ContainsFunc(userAgent, isControlCharacter) {
			return errors.New("user agent contains a control character")
		}
		cfg.userAgent = userAgent
		return nil
	}
}

// isControlCharacter reports whether r is an ASCII control character.
func isControlCharacter(r rune) bool {
	return r < 0x20 || r == 0x7f
}

// applyOptions runs opts in order on cfg and wraps the first error.
func applyOptions(cfg *clientConfig, opts []Option) error {
	for _, opt := range opts {
		if err := opt(cfg); err != nil {
			return fmt.Errorf("monerium: invalid option: %w", err)
		}
	}
	return nil
}
