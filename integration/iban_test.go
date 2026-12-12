package integration

import (
	"testing"

	"github.com/massigerardi/monerium-sdk"
)

func TestRequestIBAN(t *testing.T) {
	env := requireEnv(t, envClientID, envClientSecret, envChain, envPrivateKey)
	client := newSandboxClient(t, env)
	w := linkedWallet(t, client, env)
	result, err := client.RequestIBAN(t.Context(), monerium.IBANRequest{Address: w.address, Chain: w.chain})
	if err != nil {
		t.Fatalf("RequestIBAN(%s): %v", w.address, err)
	}
	switch result.Outcome {
	case monerium.IBANRequestCreated, monerium.IBANRequestPending, monerium.IBANRequestNotModified:
		t.Logf("RequestIBAN(%s) outcome: %s", w.address, result.Outcome)
	default:
		t.Fatalf("RequestIBAN(%s) outcome = %q, want created, pending or notModified", w.address, result.Outcome)
	}
}
