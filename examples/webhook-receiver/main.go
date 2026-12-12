// Command webhook-receiver receives Monerium webhooks and logs each event.
//
// It serves [webhook.Handler] at /monerium/webhooks. Every delivery is checked
// against the webhook secret before it is parsed; a bad signature answers 401.
// Order events are decoded with [webhook.Event.Order], profile.updated with
// [webhook.Event.Profile] and iban.updated with [webhook.Event.IBAN], and their
// main fields are logged to stdout. Other event types are logged as unhandled.
// A payload that does not decode answers 500, so Monerium retries it.
//
// It reads the "whsec_" webhook secret from the MONERIUM_WEBHOOK_SECRET
// environment variable, and one flag:
//
//	-addr  the address to listen on (default ":8080")
//
// Run it with:
//
//	MONERIUM_WEBHOOK_SECRET=whsec_... go run ./examples/webhook-receiver -addr :8080
//
// Start the receiver at a publicly reachable URL before you subscribe: create
// the secret with [monerium.NewWebhookSecret], start the receiver with it, and
// only then call [monerium.Client.CreateWebhookSubscription] with that URL and
// secret. Monerium delivers subscription.created synchronously while it
// creates the subscription, and creates it only if that delivery gets a 200.
//
// The verifier uses the SDK defaults: no timestamp tolerance and no dedup
// store. Tolerance is off by default because it is unconfirmed whether
// Monerium's retries carry a fresh timestamp (see the webhook package
// documentation). Production code should add [webhook.WithDedupStore] with
// persistent storage, as ExampleWithDedupStore shows, because Monerium retries
// deliveries with the same webhook-id.
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/massigerardi/monerium-sdk"
	"github.com/massigerardi/monerium-sdk/webhook"
)

// webhookPath is the path the receiver serves deliveries at.
const webhookPath = "/monerium/webhooks"

func main() {
	addr := flag.String("addr", ":8080", "address to listen on")
	flag.Parse()
	secret := os.Getenv("MONERIUM_WEBHOOK_SECRET")
	if secret == "" {
		fmt.Fprintln(os.Stderr, "webhook-receiver: MONERIUM_WEBHOOK_SECRET is required")
		flag.Usage()
		os.Exit(2)
	}

	handler, err := newHandler(secret, os.Stdout)
	if err != nil {
		fmt.Fprintln(os.Stderr, "webhook-receiver:", err)
		os.Exit(1)
	}
	server := &http.Server{Addr: *addr, Handler: handler, ReadHeaderTimeout: 10 * time.Second}
	log.Printf("webhook-receiver: listening on %s%s", *addr, webhookPath)
	if err := server.ListenAndServe(); err != nil {
		log.Fatalf("webhook-receiver: %v", err)
	}
}

// newHandler returns the receiver's routes: [webhook.Handler] at webhookPath,
// verifying deliveries with secret and logging events to out.
func newHandler(secret string, out io.Writer) (http.Handler, error) {
	verifier, err := webhook.NewVerifier(secret)
	if err != nil {
		return nil, err
	}
	receiver := eventLogger{logger: log.New(out, "", log.LstdFlags)}
	mux := http.NewServeMux()
	mux.Handle(webhookPath, webhook.Handler(verifier, receiver.handle))
	return mux, nil
}

// eventLogger logs the webhook events it handles.
type eventLogger struct {
	logger *log.Logger
}

// handle logs event and the main fields of its payload. It returns an error,
// which answers 500, when the payload does not decode.
func (l eventLogger) handle(_ context.Context, event *webhook.Event) error {
	l.logger.Printf("event %s: %s", event.ID, event.Type)
	var err error
	switch event.Type {
	case monerium.WebhookEventOrderCreated, monerium.WebhookEventOrderUpdated:
		err = l.logOrder(event)
	case monerium.WebhookEventProfileUpdated:
		err = l.logProfile(event)
	case monerium.WebhookEventIBANUpdated:
		err = l.logIBAN(event)
	default:
		l.logger.Printf("event %s: unhandled type %s", event.ID, event.Type)
	}
	if err != nil {
		l.logger.Printf("event %s: %v", event.ID, err)
	}
	return err
}

// logOrder logs the order in an order event.
func (l eventLogger) logOrder(event *webhook.Event) error {
	order, err := event.Order()
	if err != nil {
		return err
	}
	l.logger.Printf("order %s: %s %s %s on %s, state %s",
		order.ID, order.Kind, order.Amount, order.Currency, order.Chain, order.State)
	return nil
}

// logProfile logs the profile in a profile.updated event.
func (l eventLogger) logProfile(event *webhook.Event) error {
	profile, err := event.Profile()
	if err != nil {
		return err
	}
	l.logger.Printf("profile %s: %s, state %s", profile.ID, profile.Kind, profile.State)
	return nil
}

// logIBAN logs the IBAN in an iban.updated event.
func (l eventLogger) logIBAN(event *webhook.Event) error {
	iban, err := event.IBAN()
	if err != nil {
		return err
	}
	l.logger.Printf("iban %s: profile %s, %s on %s, state %s",
		iban.IBAN, iban.Profile, iban.Address, iban.Chain, iban.State)
	return nil
}
