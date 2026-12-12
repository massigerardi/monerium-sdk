package webhook

import (
	"fmt"
	"strconv"
	"time"
)

// VerifierOption configures a [Verifier] in [NewVerifier].
type VerifierOption func(*Verifier)

// WithTolerance makes [Verifier.Verify] reject a delivery whose
// webhook-timestamp is more than d before or after the current time. A d of
// zero or less leaves the check off, which is the default. Monerium's own
// sample uses 5 minutes. Whether Monerium's retries carry a fresh timestamp
// is unconfirmed, so a window shorter than the retry schedule (up to 12
// hours) may reject retries.
func WithTolerance(d time.Duration) VerifierOption {
	return func(v *Verifier) {
		v.tolerance = d
	}
}

// checkTimestamp returns nil when the tolerance check is off, or when
// timestamp is a plain integer of Unix seconds within the tolerance of the
// current time.
func (v *Verifier) checkTimestamp(timestamp string) error {
	if v.tolerance <= 0 {
		return nil
	}
	seconds, err := parseUnixSeconds(timestamp)
	if err != nil {
		return err
	}
	diff := time.Now().Sub(time.Unix(seconds, 0))
	if diff > v.tolerance || diff < -v.tolerance {
		return fmt.Errorf("%w: webhook-timestamp outside tolerance", ErrInvalidSignature)
	}
	return nil
}

// parseUnixSeconds returns timestamp as Unix seconds. It accepts only ASCII
// digits that fit in an int64: no sign, space, decimal point or exponent.
func parseUnixSeconds(timestamp string) (int64, error) {
	notInteger := fmt.Errorf("%w: webhook-timestamp is not an integer", ErrInvalidSignature)
	for _, char := range []byte(timestamp) {
		if char < '0' || char > '9' {
			return 0, notInteger
		}
	}
	seconds, err := strconv.ParseInt(timestamp, 10, 64)
	if err != nil {
		return 0, notInteger
	}
	return seconds, nil
}
