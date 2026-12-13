// Command redeem-order places a EUR redeem order in the sandbox: it burns
// tokens at a linked wallet address and pays the money out to an IBAN.
//
// It validates the amount with [monerium.ParseAmount] and the IBAN with
// [monerium.NormalizeIBAN] and [monerium.IBAN.Valid], builds one
// [monerium.RedeemOrder] timestamped now and prints its message for you to
// sign with the wallet at -address; the SDK never signs. It then reads the
// signature as one line from stdin and places the order once with
// [monerium.Client.PlaceOrder], using the body built from the same
// RedeemOrder, so the signed message always matches the order. Monerium
// accepts the message's timestamp for about 5 minutes, so sign promptly.
//
// Each run places the order once. A definite rejection, a 4xx
// [monerium.APIError] other than 408, 409 and 429 (such as a 422 for a stale
// timestamp or a bad signature), means the order was not placed: the program
// does not look it up, and you fix the input and run it again. When PlaceOrder
// fails in any other way, the program looks the order up once by its ID with
// [monerium.Client.GetOrder] and prints what it found; a 404 then is
// inconclusive. To place that order again, run the program again with -id and
// the printed ID, never with a new ID. Later state changes arrive through the
// order webhooks (see the webhook-receiver example) or GetOrder; the program
// does not poll.
//
// It authenticates as a partner with the client_credentials grant, using the
// MONERIUM_CLIENT_ID and MONERIUM_CLIENT_SECRET environment variables.
//
// Flags (all required except -chain and -id):
//
//	-address     the linked wallet address to redeem from
//	-chain       the chain of the address (default "sepolia")
//	-amount      the EUR amount, such as "1.23"
//	-iban        the payout IBAN
//	-first-name  the first name of the IBAN owner
//	-last-name   the last name of the IBAN owner
//	-country     the ISO 3166-1 alpha-2 country code of the IBAN owner
//	-id          the order ID to place it again with (default: a new ID)
//
// Run it with:
//
//	MONERIUM_CLIENT_ID=... MONERIUM_CLIENT_SECRET=... \
//	  go run ./examples/redeem-order -address 0x... -amount 1.23 \
//	  -iban "GB82 WEST 1234 5698 7654 32" -first-name Jane -last-name Doe -country IS
//
// It talks to [monerium.Sandbox], which moves test money. Switch to
// [monerium.Production] in the code to move real money.
package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/massigerardi/monerium-sdk"
)

// redeemInput is what redeem-order reads from its flags.
type redeemInput struct {
	Address   string
	Chain     monerium.Chain
	Amount    string
	IBAN      string
	FirstName string
	LastName  string
	Country   string
	ID        string
}

func main() {
	input := parseFlags()
	clientID := requireValue("MONERIUM_CLIENT_ID", os.Getenv("MONERIUM_CLIENT_ID"))
	clientSecret := requireValue("MONERIUM_CLIENT_SECRET", os.Getenv("MONERIUM_CLIENT_SECRET"))

	client, err := monerium.NewClient(monerium.Sandbox, monerium.WithCredentials(monerium.Credentials{
		ClientID:     clientID,
		ClientSecret: clientSecret,
	}))
	if err != nil {
		fmt.Fprintln(os.Stderr, "redeem-order:", err)
		os.Exit(1)
	}
	if err := redeem(context.Background(), client, input, os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "redeem-order:", err)
		os.Exit(1)
	}
}

// parseFlags parses the command line into a redeemInput and exits with a
// usage error when a required flag is missing.
func parseFlags() redeemInput {
	address := flag.String("address", "", "linked wallet address to redeem from (required)")
	chain := flag.String("chain", "sepolia", "chain of the address")
	amount := flag.String("amount", "", "EUR amount, such as 1.23 (required)")
	iban := flag.String("iban", "", "payout IBAN (required)")
	firstName := flag.String("first-name", "", "first name of the IBAN owner (required)")
	lastName := flag.String("last-name", "", "last name of the IBAN owner (required)")
	country := flag.String("country", "", "ISO 3166-1 alpha-2 country code of the IBAN owner (required)")
	id := flag.String("id", "", "order ID of an earlier inconclusive attempt, to place that order again (default: a new ID)")
	flag.Parse()
	return redeemInput{
		Address:   requireValue("-address", *address),
		Chain:     monerium.Chain(*chain),
		Amount:    requireValue("-amount", *amount),
		IBAN:      requireValue("-iban", *iban),
		FirstName: requireValue("-first-name", *firstName),
		LastName:  requireValue("-last-name", *lastName),
		Country:   requireValue("-country", *country),
		ID:        *id,
	}
}

// requireValue returns value, or prints a usage error naming name to stderr
// and exits with status 2 when value is empty.
func requireValue(name, value string) string {
	if value == "" {
		fmt.Fprintf(os.Stderr, "redeem-order: %s is required\n", name)
		flag.Usage()
		os.Exit(2)
	}
	return value
}

// redeem validates input, prints the order message to sign, reads its
// signature from signatures, places the order once and prints the outcome to
// out.
func redeem(ctx context.Context, client *monerium.Client, input redeemInput, signatures io.Reader, out io.Writer) error {
	order, err := newRedeemOrder(input, time.Now())
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(out, "Sign this message with the wallet at %s:\n\n%s\n\nPaste the signature and press Enter:\n",
		order.Address, order.Message())
	if err != nil {
		return fmt.Errorf("print message: %w", err)
	}
	signature, err := readSignature(signatures)
	if err != nil {
		return err
	}
	request := order.Request(signature)
	request.ID = input.ID
	result, err := client.PlaceOrder(ctx, request)
	if err != nil {
		return reportFailedOrder(ctx, client, result.ID, err, out)
	}
	if _, err := fmt.Fprintln(out, placedOrderOutcome(result)); err != nil {
		return fmt.Errorf("print outcome: %w", err)
	}
	return nil
}

// newRedeemOrder validates the amount and IBAN in input and returns the EUR
// redeem order for it, timestamped at.
func newRedeemOrder(input redeemInput, at time.Time) (monerium.RedeemOrder, error) {
	amount, err := monerium.ParseAmount(input.Amount)
	if err != nil {
		return monerium.RedeemOrder{}, err
	}
	iban := monerium.NormalizeIBAN(input.IBAN)
	if !iban.Valid() {
		return monerium.RedeemOrder{}, fmt.Errorf("invalid IBAN %q", input.IBAN)
	}
	return monerium.RedeemOrder{
		Address:  input.Address,
		Chain:    input.Chain,
		Currency: monerium.CurrencyEUR,
		Amount:   amount,
		IBAN:     iban,
		Details: monerium.CounterpartDetails{
			FirstName: input.FirstName,
			LastName:  input.LastName,
			Country:   input.Country,
		},
		At: at,
	}, nil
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

// reportFailedOrder prints placeErr and what is known about order id to out,
// and returns placeErr wrapped. It never places the order again.
func reportFailedOrder(ctx context.Context, client *monerium.Client, id string, placeErr error, out io.Writer) error {
	failure := fmt.Errorf("place order %s: %w", id, placeErr)
	_, printErr := fmt.Fprintf(out, "Placing order %s failed: %v\n%s\n", id, placeErr, failureOutcome(ctx, client, id, placeErr))
	if printErr != nil {
		return errors.Join(failure, fmt.Errorf("print outcome: %w", printErr))
	}
	return failure
}

// failureOutcome describes what is known about order id after PlaceOrder
// failed with placeErr. A definite rejection needs no lookup; any other
// failure looks the order up once.
func failureOutcome(ctx context.Context, client *monerium.Client, id string, placeErr error) string {
	if apiErr, ok := errors.AsType[*monerium.APIError](placeErr); ok && definiteRejection(apiErr.StatusCode) {
		return "Monerium rejected order " + id + ", so it was not placed. " +
			"Fix the input (or sign again promptly) and run the program again."
	}
	return lookupOutcome(ctx, client, id)
}

// definiteRejection reports whether statusCode means Monerium refused the
// order outright: a 4xx other than 408 (timeout), 409 (conflict, such as an
// order with this ID already existing) and 429 (rate limited).
func definiteRejection(statusCode int) bool {
	switch statusCode {
	case http.StatusRequestTimeout, http.StatusConflict, http.StatusTooManyRequests:
		return false
	}
	return statusCode >= 400 && statusCode < 500
}

// lookupOutcome looks the order up once by id after PlaceOrder failed and
// describes what it found.
func lookupOutcome(ctx context.Context, client *monerium.Client, id string) string {
	order, err := client.GetOrder(ctx, id)
	switch {
	case errors.Is(err, monerium.ErrNotFound):
		return "Order " + id + " was not found. The outcome is inconclusive: Monerium may still be processing it. " +
			"Look it up again later by this ID; do not place it again with a new ID. " +
			"To place it again, run this program again with -id " + id + " so the order carries the same ID."
	case err != nil:
		return fmt.Sprintf("Looking up order %s failed: %v. Look it up again later by this ID; do not place it again with a new ID. "+
			"To place it again, run this program again with -id %s so the order carries the same ID.", id, err, id)
	default:
		return fmt.Sprintf("Order %s exists and is %s. Do not place it again.", order.ID, order.State)
	}
}

// placedOrderOutcome describes the outcome of an order PlaceOrder accepted.
func placedOrderOutcome(result monerium.PlaceOrderResult) string {
	switch {
	case result.Pending:
		return "Order " + result.ID + " is waiting for its Safe/multisig signature."
	case result.DecodeError != nil:
		return fmt.Sprintf("Order %s may be placed, but its response could not be read: %v. "+
			"Look it up by this ID; do not place it again.", result.ID, result.DecodeError)
	default:
		return fmt.Sprintf("Order %s is %s. Further updates arrive through the order webhooks or GetOrder.",
			result.Order.ID, result.Order.State)
	}
}
