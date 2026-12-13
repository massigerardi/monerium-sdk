package integration

import (
	"crypto/ecdsa"
	"errors"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/crypto"
	"github.com/massigerardi/monerium-sdk"
)

// wallet is the funded test wallet from MONERIUM_PRIVATE_KEY on
// MONERIUM_CHAIN.
type wallet struct {
	key     *ecdsa.PrivateKey
	address string
	chain   monerium.Chain
}

// newSandboxClient returns a sandbox client authenticated with the partner
// credentials in env.
func newSandboxClient(t *testing.T, env map[string]string) *monerium.Client {
	t.Helper()
	client, err := monerium.NewClient(monerium.Sandbox, monerium.WithCredentials(monerium.Credentials{
		ClientID:     env[envClientID],
		ClientSecret: env[envClientSecret],
	}))
	if err != nil {
		t.Fatalf("monerium.NewClient: %v", err)
	}
	return client
}

// linkedWallet returns the wallet in env and makes sure its address is
// linked: it links the address only when GetAddress reports it not found.
func linkedWallet(t *testing.T, client *monerium.Client, env map[string]string) wallet {
	t.Helper()
	w := loadWallet(t, env)
	_, err := client.GetAddress(t.Context(), w.address)
	if err == nil {
		return w
	}
	if !errors.Is(err, monerium.ErrNotFound) {
		t.Fatalf("GetAddress(%s): %v", w.address, err)
	}
	result, err := client.LinkAddress(t.Context(), monerium.LinkAddressRequest{
		Address:   w.address,
		Chain:     w.chain,
		Signature: signMessage(t, w.key, monerium.LinkAddressMessage),
	})
	if err != nil {
		t.Fatalf("LinkAddress(%s): %v", w.address, err)
	}
	if result.Pending {
		t.Fatalf("LinkAddress(%s) is pending, want the EOA linked", w.address)
	}
	return w
}

// loadWallet parses the private key in env, with or without a 0x prefix.
// Its error is not printed, so no part of the key reaches the output.
func loadWallet(t *testing.T, env map[string]string) wallet {
	t.Helper()
	key, err := crypto.HexToECDSA(strings.TrimPrefix(env[envPrivateKey], "0x"))
	if err != nil {
		t.Fatalf("%s is not a hex secp256k1 private key", envPrivateKey)
	}
	return wallet{
		key:     key,
		address: crypto.PubkeyToAddress(key.PublicKey).Hex(),
		chain:   monerium.Chain(env[envChain]),
	}
}
