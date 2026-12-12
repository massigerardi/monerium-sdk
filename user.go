package monerium

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"sync"

	"golang.org/x/oauth2"
)

// errNoRefreshFunc is returned by every call on a user client created
// without a refresh callback.
var errNoRefreshFunc = errors.New("a refresh callback is required: pass a non-nil RefreshFunc to ForUser")

// RefreshFunc receives each user token the SDK refreshes, so the caller can
// persist it.
//
// It is called synchronously after a refresh, before the request that
// triggered it is sent, with a background context rather than that call's
// context. tok holds the new access token, its expiry and the refresh token
// to use next time, which is the previous one when Monerium did not rotate
// it. tok is a secret: store it, but never log it.
//
// Return nil once tok is stored. A non-nil error fails the triggering call
// with that error wrapped, and tok is not used until a later call has handed
// it to the RefreshFunc again and got nil back.
type RefreshFunc func(ctx context.Context, tok *oauth2.Token) error

// ForUser returns a client that calls the API on behalf of the user whose
// stored token is token, with the same configuration and methods as c.
//
// The client sends token's access token until it expires, then refreshes it
// at the environment's /auth/token with token's refresh token and the client
// ID, without the client secret. onRefresh is called with every refreshed
// token before the request continues; if it returns an error, the call fails
// with that error and the token is offered to onRefresh again on the next
// call. Refreshes and onRefresh run with a background context, not the
// call's context. When the user has to authorize the app again, because the
// refresh token is missing or Monerium rejects it, calls return an error
// matching [ErrReauthorizationRequired].
//
// Create one user client per user and reuse it: refreshes and onRefresh
// calls are serialized within one client, so concurrent calls refresh once,
// but separate clients for the same user cannot coordinate refreshes if
// Monerium rotates refresh tokens. The SDK does not coordinate refreshes
// across processes. The tokens are secrets, so never log them.
//
// ForUser does no network I/O and modifies neither c nor token. Refreshing
// needs a client created with [WithCredentials], and every call fails when
// onRefresh is nil.
func (c *Client) ForUser(token *oauth2.Token, onRefresh RefreshFunc) *Client {
	user := *c
	user.httpClient = newAuthorizedHTTPClient(c.baseHTTPClient, c.newUserTokenSource(token, onRefresh))
	return &user
}

// newUserTokenSource returns the token source of a user client that starts
// from a copy of token, or from an empty token when token is nil.
func (c *Client) newUserTokenSource(token *oauth2.Token, onRefresh RefreshFunc) *userTokenSource {
	stored := &oauth2.Token{}
	if token != nil {
		copied := *token
		stored = &copied
	}
	config := oauth2.Config{
		ClientID: c.clientID,
		Endpoint: oauth2.Endpoint{TokenURL: c.tokenURL, AuthStyle: oauth2.AuthStyleInParams},
	}
	refreshContext := context.WithValue(context.Background(), oauth2.HTTPClient, c.tokenHTTPClient)
	return &userTokenSource{
		source:    config.TokenSource(refreshContext, stored),
		onRefresh: onRefresh,
		clientID:  c.clientID,
		latest:    stored,
		persisted: true,
	}
}

// userTokenSource is a user's token source. It hands every refreshed token
// to onRefresh and serves it only once onRefresh has returned nil for it.
type userTokenSource struct {
	source    oauth2.TokenSource
	onRefresh RefreshFunc
	clientID  string

	mu sync.Mutex
	// latest is the last token source returned; persisted reports whether
	// onRefresh has accepted it.
	latest    *oauth2.Token
	persisted bool
}

// Token returns the user's current token, refreshing it first when it has
// expired, and fails while onRefresh has not accepted a refreshed token.
func (s *userTokenSource) Token() (*oauth2.Token, error) {
	if s.onRefresh == nil {
		return nil, errNoRefreshFunc
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.checkRefreshable(); err != nil {
		return nil, err
	}
	token, err := s.source.Token()
	if err != nil {
		return nil, s.refreshError(err)
	}
	if token != s.latest {
		s.latest, s.persisted = token, false
	}
	if !s.persisted {
		if err := s.onRefresh(context.Background(), token); err != nil {
			return nil, fmt.Errorf("refresh callback: %w", err)
		}
		s.persisted = true
	}
	return token, nil
}

// checkRefreshable returns an error when the latest token has expired and
// cannot be refreshed, so no refresh request is sent.
func (s *userTokenSource) checkRefreshable() error {
	if s.latest.Valid() {
		return nil
	}
	if s.clientID == "" {
		return errors.New("refreshing a user token needs a client ID: pass WithCredentials")
	}
	if s.latest.RefreshToken == "" {
		return fmt.Errorf("user token expired and has no refresh token: %w", ErrReauthorizationRequired)
	}
	return nil
}

// refreshError returns the error for a failed refresh. A token response
// becomes an *APIError with the refresh token redacted, which matches
// ErrReauthorizationRequired for a 400 or 401; other errors are returned
// unchanged.
func (s *userTokenSource) refreshError(err error) error {
	var retrieveErr *oauth2.RetrieveError
	if !errors.As(err, &retrieveErr) {
		return err
	}
	sanitized := sanitizeRetrieveError(retrieveErr, s.latest.RefreshToken)
	apiErr := newTokenAPIError(sanitized)
	if apiErr == nil {
		return sanitized
	}
	apiErr.reauthorizationRequired = apiErr.StatusCode == http.StatusBadRequest ||
		apiErr.StatusCode == http.StatusUnauthorized
	return apiErr
}
