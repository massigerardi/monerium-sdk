package webhook

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
)

// secretPrefix starts every Monerium webhook secret.
const secretPrefix = "whsec_"

// signatureVersion is the only webhook-signature entry version checked.
const signatureVersion = "v1"

// redacted replaces a secret in formatted and logged output.
const redacted = "[REDACTED]"

// ErrInvalidSignature is matched with [errors.Is] by every error
// [Verifier.Verify] returns: a missing signing header, no matching v1
// signature or a verifier not built by [NewVerifier].
var ErrInvalidSignature = errors.New("monerium: invalid webhook signature")

// Verifier checks the signatures of Monerium webhook deliveries. It holds
// the decoded webhook secret, is immutable after [NewVerifier] builds it and
// is safe for concurrent use.
type Verifier struct {
	key []byte
}

// NewVerifier returns a [Verifier] for secret, the "whsec_" secret given to
// monerium.Client.CreateWebhookSubscription. It returns an error when secret
// does not start with "whsec_", or the rest is not valid standard base64 or
// decodes to no bytes. Errors never contain the secret.
func NewVerifier(secret string) (*Verifier, error) {
	encoded, found := strings.CutPrefix(secret, secretPrefix)
	if !found {
		return nil, errors.New("monerium: webhook secret does not start with " + secretPrefix)
	}
	key, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return nil, errors.New("monerium: webhook secret is not valid base64 after " + secretPrefix)
	}
	if len(key) == 0 {
		return nil, errors.New("monerium: webhook secret is empty after " + secretPrefix)
	}
	return &Verifier{key: key}, nil
}

// Verify returns nil when the delivery with header and body is authentic.
// Pass body as the raw request body bytes, before any JSON decoding: the
// signature covers the exact bytes Monerium sent. The webhook-signature
// header may hold several space-separated "v1,<signature>" entries; the
// delivery passes if any one of them matches, and entries of other versions
// are ignored. Signatures are compared in constant time. Verify does not
// check the age of webhook-timestamp. Every error it returns matches
// [ErrInvalidSignature].
func (v *Verifier) Verify(header http.Header, body []byte) error {
	if v == nil || len(v.key) == 0 {
		return fmt.Errorf("%w: verifier has no key, build it with NewVerifier", ErrInvalidSignature)
	}
	id, err := requiredHeader(header, "webhook-id")
	if err != nil {
		return err
	}
	timestamp, err := requiredHeader(header, "webhook-timestamp")
	if err != nil {
		return err
	}
	signatures, err := requiredHeader(header, "webhook-signature")
	if err != nil {
		return err
	}
	expected := sign(v.key, id, timestamp, body)
	for _, entry := range strings.Fields(signatures) {
		version, signature, found := strings.Cut(entry, ",")
		if !found || version != signatureVersion {
			continue
		}
		if hmac.Equal([]byte(signature), expected) {
			return nil
		}
	}
	return fmt.Errorf("%w: no matching %s signature", ErrInvalidSignature, signatureVersion)
}

// requiredHeader returns the value of the header name, or an error when it
// is missing or empty.
func requiredHeader(header http.Header, name string) (string, error) {
	value := header.Get(name)
	if value == "" {
		return "", fmt.Errorf("%w: missing %s header", ErrInvalidSignature, name)
	}
	return value, nil
}

// sign returns the base64 HMAC-SHA256 of "id.timestamp.body" under key.
func sign(key []byte, id, timestamp string, body []byte) []byte {
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(id + "." + timestamp + "."))
	mac.Write(body)
	return []byte(base64.StdEncoding.EncodeToString(mac.Sum(nil)))
}

// String returns v with the secret replaced by [REDACTED], so %v, %+v, %s
// and %q never print it.
func (v Verifier) String() string {
	return "{Secret:" + redacted + "}"
}

// GoString returns v as Go syntax with the secret replaced by [REDACTED], so
// %#v never prints it.
func (v Verifier) GoString() string {
	return fmt.Sprintf("webhook.Verifier{Secret:%q}", redacted)
}

// LogValue implements [slog.LogValuer]. It logs v as a group with the secret
// replaced by [REDACTED].
func (v Verifier) LogValue() slog.Value {
	return slog.GroupValue(slog.String("Secret", redacted))
}
