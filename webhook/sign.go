package webhook

import (
	"strconv"
	"time"
)

// Sign returns the webhook-signature header value "v1,<signature>" for a
// delivery of body with webhook-id id and webhook-timestamp timestamp,
// signed with secret, a "whsec_" secret as given to [NewVerifier]. It is for
// tests: use it to build signed deliveries for a [Verifier] or [Handler].
// Set the delivery's webhook-id header to id and its webhook-timestamp
// header to timestamp in Unix seconds, strconv.FormatInt(timestamp.Unix(), 10);
// sub-second parts are dropped. Sign returns "" and an error for any secret
// [NewVerifier] rejects. Errors never contain the secret.
func Sign(secret, id string, timestamp time.Time, body []byte) (string, error) {
	key, err := decodeSecret(secret)
	if err != nil {
		return "", err
	}
	unixSeconds := strconv.FormatInt(timestamp.Unix(), 10)
	return signatureVersion + "," + string(sign(key, id, unixSeconds, body)), nil
}
