package monerium

import (
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"

	"golang.org/x/oauth2"
)

// redacted replaces a secret in formatted and logged output.
const redacted = "[REDACTED]"

// String returns c with the client secret replaced by [REDACTED]. Every
// verb but %#v prints it, through [Credentials.Format].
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

// Format implements [fmt.Formatter]. It writes [Credentials.GoString]
// for %#v and [Credentials.String] for every other verb, by value and
// through a pointer, so no verb prints the secret.
func (c Credentials) Format(state fmt.State, verb rune) {
	formatRedacted(state, verb, c)
}

// String returns r with the PKCE verifier replaced by [REDACTED]. Every
// verb but %#v prints it, through [AuthCodeRequest.Format].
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

// Format implements [fmt.Formatter]. It writes [AuthCodeRequest.GoString]
// for %#v and [AuthCodeRequest.String] for every other verb, by value and
// through a pointer, so no verb prints the secret.
func (r AuthCodeRequest) Format(state fmt.State, verb rune) {
	formatRedacted(state, verb, r)
}

// String returns r with the Sumsub token replaced by [REDACTED]. Every
// verb but %#v prints it, through [ShareProfileKYCRequest.Format].
func (r ShareProfileKYCRequest) String() string {
	return "{Kind:" + string(r.Kind) + " Token:" + redacted + "}"
}

// GoString returns r as Go syntax with the Sumsub token replaced by
// [REDACTED], so %#v never prints it.
func (r ShareProfileKYCRequest) GoString() string {
	return fmt.Sprintf("monerium.ShareProfileKYCRequest{Kind:%q, Token:%q}", r.Kind, redacted)
}

// LogValue implements [slog.LogValuer]. It logs r as a group with the Sumsub
// token replaced by [REDACTED].
func (r ShareProfileKYCRequest) LogValue() slog.Value {
	return slog.GroupValue(slog.String("Kind", string(r.Kind)), slog.String("Token", redacted))
}

// Format implements [fmt.Formatter]. It writes
// [ShareProfileKYCRequest.GoString] for %#v and [ShareProfileKYCRequest.String]
// for every other verb, by value and through a pointer, so no verb prints the
// secret.
func (r ShareProfileKYCRequest) Format(state fmt.State, verb rune) {
	formatRedacted(state, verb, r)
}

// String returns r with the webhook secret replaced by [REDACTED]. Every
// verb but %#v prints it, through [CreateWebhookSubscriptionRequest.Format].
func (r CreateWebhookSubscriptionRequest) String() string {
	return "{URL:" + r.URL + " Secret:" + redacted + " Types:" + fmt.Sprint(r.Types) + "}"
}

// GoString returns r as Go syntax with the webhook secret replaced by
// [REDACTED], so %#v never prints it.
func (r CreateWebhookSubscriptionRequest) GoString() string {
	return fmt.Sprintf("monerium.CreateWebhookSubscriptionRequest{URL:%q, Secret:%q, Types:%#v}",
		r.URL, redacted, r.Types)
}

// LogValue implements [slog.LogValuer]. It logs r as a group with the
// webhook secret replaced by [REDACTED].
func (r CreateWebhookSubscriptionRequest) LogValue() slog.Value {
	return slog.GroupValue(slog.String("URL", r.URL), slog.String("Secret", redacted),
		slog.Any("Types", r.Types))
}

// Format implements [fmt.Formatter]. It writes
// [CreateWebhookSubscriptionRequest.GoString] for %#v and
// [CreateWebhookSubscriptionRequest.String] for every other verb, by value and
// through a pointer, so no verb prints the secret.
func (r CreateWebhookSubscriptionRequest) Format(state fmt.State, verb rune) {
	formatRedacted(state, verb, r)
}

// redactedFormatter is a secret-holding value whose String and GoString
// replace the secret with [REDACTED].
type redactedFormatter interface {
	fmt.Stringer
	fmt.GoStringer
}

// formatRedacted writes value.GoString() to state for %#v and value.String()
// for every other verb. Width, precision and other flags are ignored.
func formatRedacted(state fmt.State, verb rune, value redactedFormatter) {
	text := value.String()
	if verb == 'v' && state.Flag('#') {
		text = value.GoString()
	}
	// Format cannot return an error, and fmt.State writes to fmt's buffer.
	_, _ = io.WriteString(state, text)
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
	return nil, sanitizeRetrieveError(retrieveErr, s.secret)
}

// sanitizeRetrieveError returns a copy of retrieveErr with every secret
// replaced in its body and error parameters, and without the original token
// request.
func sanitizeRetrieveError(retrieveErr *oauth2.RetrieveError, secrets ...string) *oauth2.RetrieveError {
	return &oauth2.RetrieveError{
		Response:         withoutRequestBody(retrieveErr.Response),
		Body:             []byte(redactSecrets(string(retrieveErr.Body), secrets)),
		ErrorCode:        redactSecrets(retrieveErr.ErrorCode, secrets),
		ErrorDescription: redactSecrets(retrieveErr.ErrorDescription, secrets),
		ErrorURI:         redactSecrets(retrieveErr.ErrorURI, secrets),
	}
}

// redactSecrets replaces every occurrence of each non-empty secret, raw or
// query-escaped, in text with [REDACTED]. Empty secrets are skipped, because
// replacing an empty string would insert [REDACTED] between every character.
func redactSecrets(text string, secrets []string) string {
	for _, secret := range secrets {
		if secret == "" {
			continue
		}
		text = strings.ReplaceAll(text, secret, redacted)
		text = strings.ReplaceAll(text, url.QueryEscape(secret), redacted)
	}
	return text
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
