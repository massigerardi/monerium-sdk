package monerium

import (
	"crypto/rand"
	"fmt"
	"strings"

	"golang.org/x/oauth2"
)

// AuthCodeOptions are the optional parameters of the authorization URL.
// A zero-value field is left out of the URL.
type AuthCodeOptions struct {
	// Email prefills the email on Monerium's login and sign-up pages.
	Email string
	// Address is a wallet address to link during consent.
	Address string
	// Signature is the caller's signature of [LinkAddressMessage] for
	// Address. The SDK never signs anything.
	Signature string
	// Chain is the chain of Address. It is sent unchanged.
	Chain Chain
}

// AuthCodeRequest is a user authorization request built by
// [Client.AuthCodeURL].
//
// Store State and Verifier server-side, for example in the user's session,
// then redirect the user to URL. When Monerium redirects back, compare the
// callback's state parameter with State before using the code; Verifier is
// needed later to exchange the code for a token.
type AuthCodeRequest struct {
	// URL is the authorization URL to redirect the user to.
	URL string
	// State is the random state sent in URL.
	State string
	// Verifier is the PKCE code verifier whose S256 challenge is sent in URL.
	// It is a secret: keep it server-side. It is left out of encoding/json
	// output, and decoding JSON ignores it, so if you store the request as
	// JSON, store Verifier separately.
	Verifier string `json:"-"`
}

// AuthCodeURL builds the URL that sends a user to Monerium to authorize the
// partner with the authorization-code flow and PKCE (S256).
//
// The URL is the environment's /auth with the client ID and RedirectURL from
// [Credentials], a fresh random state and the S256 challenge of a fresh
// verifier, plus the non-empty fields of opts. AuthCodeURL does no network
// I/O. It returns an error when the client has no [WithCredentials] or
// Credentials.RedirectURL is empty.
func (c *Client) AuthCodeURL(opts AuthCodeOptions) (AuthCodeRequest, error) {
	if err := c.checkAuthCodeConfig("AuthCodeURL"); err != nil {
		return AuthCodeRequest{}, err
	}
	config := oauth2.Config{
		ClientID:    c.clientID,
		RedirectURL: c.redirectURL,
		Endpoint:    oauth2.Endpoint{AuthURL: c.authorizeURL},
	}
	verifier := oauth2.GenerateVerifier()
	state := rand.Text()
	params := append([]oauth2.AuthCodeOption{oauth2.S256ChallengeOption(verifier)}, opts.params()...)
	return AuthCodeRequest{URL: config.AuthCodeURL(state, params...), State: state, Verifier: verifier}, nil
}

// checkAuthCodeConfig returns an error naming method when the client lacks
// the client ID or redirect URL the authorization-code flow needs.
func (c *Client) checkAuthCodeConfig(method string) error {
	if c.clientID == "" {
		return fmt.Errorf("monerium: %s needs a client ID: pass WithCredentials", method)
	}
	if strings.TrimSpace(c.redirectURL) == "" {
		return fmt.Errorf("monerium: %s needs Credentials.RedirectURL", method)
	}
	return nil
}

// params returns the authorization URL parameters for the non-empty fields
// of o.
func (o AuthCodeOptions) params() []oauth2.AuthCodeOption {
	values := []struct{ key, value string }{
		{"email", o.Email},
		{"address", o.Address},
		{"signature", o.Signature},
		{"chain", string(o.Chain)},
	}
	var params []oauth2.AuthCodeOption
	for _, v := range values {
		if v.value != "" {
			params = append(params, oauth2.SetAuthURLParam(v.key, v.value))
		}
	}
	return params
}
