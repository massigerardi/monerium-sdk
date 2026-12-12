// Command link-address links a wallet address to a Monerium profile in the
// sandbox.
//
// It prints [monerium.LinkAddressMessage] for you to sign with the wallet at
// -address, for example with personal_sign; the SDK never signs. It then
// reads the signature as one line from stdin, calls [monerium.Client.LinkAddress]
// and prints whether the address is linked (201) or still pending on-chain
// signature verification (202).
//
// It authenticates as a partner with the client_credentials grant, using the
// MONERIUM_CLIENT_ID and MONERIUM_CLIENT_SECRET environment variables.
//
// Flags:
//
//	-address  the wallet address to link (required)
//	-chain    the chain of the address (default "sepolia")
//	-profile  the profile ID to link to (optional; empty uses the
//	          authenticated user's profile)
//
// Run it with:
//
//	MONERIUM_CLIENT_ID=... MONERIUM_CLIENT_SECRET=... \
//	  go run ./examples/link-address -address 0x...
//
// It talks to [monerium.Sandbox]. Switch to [monerium.Production] in the code
// to link addresses that move real money.
package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/massigerardi/monerium-sdk"
)

// linkInput is what link-address reads from its flags.
type linkInput struct {
	Address string
	Chain   monerium.Chain
	Profile string
}

func main() {
	address := flag.String("address", "", "wallet address to link (required)")
	chain := flag.String("chain", "sepolia", "chain of the address")
	profile := flag.String("profile", "", "profile ID to link the address to (optional)")
	flag.Parse()
	requireValue("-address", *address)
	clientID := requireValue("MONERIUM_CLIENT_ID", os.Getenv("MONERIUM_CLIENT_ID"))
	clientSecret := requireValue("MONERIUM_CLIENT_SECRET", os.Getenv("MONERIUM_CLIENT_SECRET"))

	client, err := monerium.NewClient(monerium.Sandbox, monerium.WithCredentials(monerium.Credentials{
		ClientID:     clientID,
		ClientSecret: clientSecret,
	}))
	if err != nil {
		fmt.Fprintln(os.Stderr, "link-address:", err)
		os.Exit(1)
	}
	input := linkInput{Address: *address, Chain: monerium.Chain(*chain), Profile: *profile}
	if err := linkAddress(context.Background(), client, input, os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "link-address:", err)
		os.Exit(1)
	}
}

// requireValue returns value, or prints a usage error naming name to stderr
// and exits with status 2 when value is empty.
func requireValue(name, value string) string {
	if value == "" {
		fmt.Fprintf(os.Stderr, "link-address: %s is required\n", name)
		flag.Usage()
		os.Exit(2)
	}
	return value
}

// linkAddress prints the message to sign, reads its signature from
// signatures, links input.Address and prints the outcome to out.
func linkAddress(ctx context.Context, client *monerium.Client, input linkInput, signatures io.Reader, out io.Writer) error {
	_, err := fmt.Fprintf(out, "Sign this message with the wallet at %s:\n\n%s\n\nPaste the signature and press Enter:\n",
		input.Address, monerium.LinkAddressMessage)
	if err != nil {
		return fmt.Errorf("print message: %w", err)
	}
	signature, err := readSignature(signatures)
	if err != nil {
		return err
	}
	result, err := client.LinkAddress(ctx, monerium.LinkAddressRequest{
		Profile:   input.Profile,
		Address:   input.Address,
		Chain:     input.Chain,
		Signature: signature,
	})
	if err != nil {
		return fmt.Errorf("link address %s: %w", input.Address, err)
	}
	if _, err := fmt.Fprintln(out, linkOutcome(input.Address, result)); err != nil {
		return fmt.Errorf("print outcome: %w", err)
	}
	return nil
}

// linkOutcome describes result, the outcome of linking address.
func linkOutcome(address string, result monerium.LinkAddressResult) string {
	if result.Pending {
		return "Address " + address + " is pending on-chain signature verification (202). Wait for it to appear; do not link it again."
	}
	return "Address " + address + " is linked (201)."
}

// readSignature reads one line from r and returns it without surrounding
// whitespace. An empty line or no line at all is an error.
func readSignature(r io.Reader) (string, error) {
	scanner := bufio.NewScanner(r)
	if !scanner.Scan() {
		if err := scanner.Err(); err != nil {
			return "", fmt.Errorf("read signature: %w", err)
		}
		return "", errors.New("read signature: no input")
	}
	signature := strings.TrimSpace(scanner.Text())
	if signature == "" {
		return "", errors.New("read signature: empty line")
	}
	return signature, nil
}
