package monerium

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"golang.org/x/oauth2"
)

// Exchange exchanges an authorization code and its PKCE verifier for the
// user's tokens at the environment's /auth/token.
//
// Call it on the callback from [Client.AuthCodeURL], after checking that the
// callback's state parameter matches [AuthCodeRequest.State]. Pass the
// callback's code and the stored [AuthCodeRequest.Verifier]. Exchange returns
// the user's access and refresh token for the caller to store. The returned
// *oauth2.Token holds secrets and prints them with %v, so never log it.
//
// The request is sent once with the client ID and Credentials.RedirectURL
// but without the client secret, and ctx bounds it. Exchange returns an
// error without any network I/O when the client has no [WithCredentials],
// Credentials.RedirectURL is empty, or code or verifier is empty. A failed
// token response returns an [*APIError] with the code and verifier replaced
// by [REDACTED].
func (c *Client) Exchange(ctx context.Context, code, verifier string) (*oauth2.Token, error) {
	if err := c.checkExchangeInput(code, verifier); err != nil {
		return nil, err
	}
	tokenURL, err := url.Parse(c.tokenURL)
	if err != nil {
		return nil, fmt.Errorf("monerium: Exchange: parse token URL: %w", err)
	}
	config := oauth2.Config{
		ClientID:    c.clientID,
		RedirectURL: c.redirectURL,
		Endpoint:    oauth2.Endpoint{TokenURL: c.tokenURL, AuthStyle: oauth2.AuthStyleInParams},
	}
	exchangeContext := context.WithValue(ctx, oauth2.HTTPClient, c.tokenHTTPClient)
	token, err := config.Exchange(exchangeContext, code, oauth2.VerifierOption(verifier))
	if err != nil {
		return nil, exchangeError(err, tokenURL.Path, code, verifier)
	}
	return token, nil
}

// checkExchangeInput returns an error when the client lacks the
// authorization-code configuration or code or verifier is empty. The error
// never contains code or verifier.
func (c *Client) checkExchangeInput(code, verifier string) error {
	if err := c.checkAuthCodeConfig("Exchange"); err != nil {
		return err
	}
	if strings.TrimSpace(code) == "" {
		return errors.New("monerium: Exchange needs an authorization code")
	}
	if strings.TrimSpace(verifier) == "" {
		return errors.New("monerium: Exchange needs a PKCE verifier")
	}
	return nil
}

// exchangeError returns the error for a failed exchange at path. A token
// response becomes an *APIError with code and verifier redacted; any other
// failure is wrapped with the method and path.
func exchangeError(err error, path, code, verifier string) error {
	cause := unwrapURLError(err)
	var retrieveErr *oauth2.RetrieveError
	if errors.As(cause, &retrieveErr) {
		cause = sanitizeRetrieveError(retrieveErr, code, verifier)
	}
	if apiErr := newTokenAPIError(cause); apiErr != nil {
		return apiErr
	}
	return fmt.Errorf("monerium: %s %s: %w", http.MethodPost, path, cause)
}
