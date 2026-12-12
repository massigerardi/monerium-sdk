package monerium

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strings"

	"golang.org/x/oauth2"
)

// redacted replaces a secret in formatted and logged output.
const redacted = "[REDACTED]"

// String returns c with the client secret replaced by [REDACTED], so %v,
// %+v, %s and %q never print it.
func (c Credentials) String() string {
	return "{ClientID:" + c.ClientID + " ClientSecret:" + redacted + " RedirectURL:" + c.RedirectURL + "}"
}

// GoString returns c as Go syntax with the client secret replaced by
// [REDACTED], so %#v never prints it.
func (c Credentials) GoString() string {
	return fmt.Sprintf("monerium.Credentials{ClientID:%q, ClientSecret:%q, RedirectURL:%q}",
		c.ClientID, redacted, c.RedirectURL)
}

// LogValue implements [slog.LogValuer]. It logs c as a group with the client
// secret replaced by [REDACTED].
func (c Credentials) LogValue() slog.Value {
	return slog.GroupValue(slog.String("ClientID", c.ClientID), slog.String("ClientSecret", redacted),
		slog.String("RedirectURL", c.RedirectURL))
}

// String returns r with the PKCE verifier replaced by [REDACTED], so %v,
// %+v, %s and %q never print it.
func (r AuthCodeRequest) String() string {
	return "{URL:" + r.URL + " State:" + r.State + " Verifier:" + redacted + "}"
}

// GoString returns r as Go syntax with the PKCE verifier replaced by
// [REDACTED], so %#v never prints it.
func (r AuthCodeRequest) GoString() string {
	return fmt.Sprintf("monerium.AuthCodeRequest{URL:%q, State:%q, Verifier:%q}", r.URL, r.State, redacted)
}

// LogValue implements [slog.LogValuer]. It logs r as a group with the PKCE
// verifier replaced by [REDACTED].
func (r AuthCodeRequest) LogValue() slog.Value {
	return slog.GroupValue(slog.String("URL", r.URL), slog.String("State", r.State),
		slog.String("Verifier", redacted))
}

// redactingTokenSource is a token source whose token-endpoint errors never
// contain the client secret or the token request that carried it.
type redactingTokenSource struct {
	source oauth2.TokenSource
	secret string
}

// Token returns the token from the wrapped source. An *oauth2.RetrieveError
// is replaced by a sanitized copy; other errors are returned unchanged.
func (s redactingTokenSource) Token() (*oauth2.Token, error) {
	token, err := s.source.Token()
	var retrieveErr *oauth2.RetrieveError
	if err == nil || !errors.As(err, &retrieveErr) {
		return token, err
	}
	return nil, s.sanitize(retrieveErr)
}

// sanitize returns a copy of retrieveErr with the secret replaced in its
// body and error parameters, and without the original token request.
func (s redactingTokenSource) sanitize(retrieveErr *oauth2.RetrieveError) *oauth2.RetrieveError {
	return &oauth2.RetrieveError{
		Response:         withoutRequestBody(retrieveErr.Response),
		Body:             []byte(s.redact(string(retrieveErr.Body))),
		ErrorCode:        s.redact(retrieveErr.ErrorCode),
		ErrorDescription: s.redact(retrieveErr.ErrorDescription),
		ErrorURI:         s.redact(retrieveErr.ErrorURI),
	}
}

// redact replaces every occurrence of the secret, raw or query-escaped, in
// text with [REDACTED].
func (s redactingTokenSource) redact(text string) string {
	text = strings.ReplaceAll(text, s.secret, redacted)
	return strings.ReplaceAll(text, url.QueryEscape(s.secret), redacted)
}

// withoutRequestBody returns a shallow copy of resp whose Request keeps only
// the method and URL, so the request's form can no longer be read or
// rebuilt. It returns nil for a nil resp.
func withoutRequestBody(resp *http.Response) *http.Response {
	if resp == nil {
		return nil
	}
	copied := *resp
	if resp.Request != nil {
		copied.Request = &http.Request{Method: resp.Request.Method, URL: resp.Request.URL}
	}
	return &copied
}
