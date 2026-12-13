package integration

import (
	"crypto/ecdsa"
	"regexp"
	"testing"

	"github.com/ethereum/go-ethereum/accounts"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/massigerardi/monerium-sdk"
)

// signatureFormat matches a 65-byte signature as 0x plus lowercase hex.
var signatureFormat = regexp.MustCompile(`^0x[0-9a-f]{130}$`)

// signMessage returns the EIP-191 personal_sign signature of message by
// key: the secp256k1 signature of accounts.TextHash(message) with 27 added
// to V, as 0x plus hex.
func signMessage(t *testing.T, key *ecdsa.PrivateKey, message string) string {
	t.Helper()
	signature, err := crypto.Sign(accounts.TextHash([]byte(message)), key)
	if err != nil {
		t.Fatalf("sign message: %v", err)
	}
	signature[crypto.RecoveryIDOffset] += 27
	return hexutil.Encode(signature)
}

func TestSignMessage(t *testing.T) {
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatalf("crypto.GenerateKey: %v", err)
	}
	signature := signMessage(t, key, monerium.LinkAddressMessage)
	if !signatureFormat.MatchString(signature) {
		t.Fatalf("signature = %q, want 0x plus 130 hex characters", signature)
	}
	raw, err := hexutil.Decode(signature)
	if err != nil {
		t.Fatalf("decode signature: %v", err)
	}
	v := raw[crypto.RecoveryIDOffset]
	if v != 27 && v != 28 {
		t.Fatalf("V = %d, want 27 or 28", v)
	}
	raw[crypto.RecoveryIDOffset] -= 27
	publicKey, err := crypto.SigToPub(accounts.TextHash([]byte(monerium.LinkAddressMessage)), raw)
	if err != nil {
		t.Fatalf("crypto.SigToPub: %v", err)
	}
	want := crypto.PubkeyToAddress(key.PublicKey)
	if got := crypto.PubkeyToAddress(*publicKey); got != want {
		t.Fatalf("recovered address = %s, want %s", got.Hex(), want.Hex())
	}
}
