package integration

import (
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/crypto"
	"github.com/massigerardi/monerium-sdk"
)

func TestLinkAddress(t *testing.T) {
	env := requireEnv(t, envClientID, envClientSecret, envChain)
	client := newSandboxClient(t, env)
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatalf("crypto.GenerateKey: %v", err)
	}
	address := crypto.PubkeyToAddress(key.PublicKey).Hex()
	result, err := client.LinkAddress(t.Context(), monerium.LinkAddressRequest{
		Address:   address,
		Chain:     monerium.Chain(env[envChain]),
		Signature: signMessage(t, key, monerium.LinkAddressMessage),
	})
	if err != nil {
		t.Fatalf("LinkAddress(%s): %v", address, err)
	}
	if result.Pending {
		t.Fatalf("LinkAddress(%s) is pending, want an EOA linked with 201", address)
	}
	linked, err := client.GetAddress(t.Context(), address)
	if err != nil {
		t.Fatalf("GetAddress(%s): %v", address, err)
	}
	if !strings.EqualFold(linked.Address, address) {
		t.Fatalf("GetAddress address = %s, want %s", linked.Address, address)
	}
}
