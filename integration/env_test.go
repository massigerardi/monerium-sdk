// Package integration holds the opt-in sandbox tests for the Monerium SDK.
// Each test skips unless the environment variables it needs are set; see
// README.md.
package integration

import (
	"os"
	"strings"
	"testing"
)

// Environment variables the sandbox tests read.
const (
	envClientID          = "MONERIUM_CLIENT_ID"
	envClientSecret      = "MONERIUM_CLIENT_SECRET"
	envChain             = "MONERIUM_CHAIN"
	envPrivateKey        = "MONERIUM_PRIVATE_KEY"
	envRedeemIBAN        = "MONERIUM_REDEEM_IBAN"
	envWebhookURL        = "MONERIUM_WEBHOOK_URL"
	envWebhookListenAddr = "MONERIUM_WEBHOOK_LISTEN_ADDR"
)

// requireEnv returns the values of the environment variables names. When
// any of them is empty it skips the test with a message naming every
// missing variable; values are never printed.
func requireEnv(t *testing.T, names ...string) map[string]string {
	t.Helper()
	values := make(map[string]string, len(names))
	var missing []string
	for _, name := range names {
		value := os.Getenv(name)
		if value == "" {
			missing = append(missing, name)
		}
		values[name] = value
	}
	if len(missing) > 0 {
		t.Skipf("sandbox test skipped: set %s", strings.Join(missing, ", "))
	}
	return values
}
