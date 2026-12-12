package webhook_test

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/massigerardi/monerium-sdk"
	"github.com/massigerardi/monerium-sdk/webhook"
)

func ExampleVerifier_Verify() {
	// Build the verifier once, from the secret given to
	// CreateWebhookSubscription.
	verifier, err := webhook.NewVerifier("whsec_MfKQ9r8GKYqrTwjUPD8ILPZIo2LaLaSw")
	if err != nil {
		log.Fatal(err)
	}
	// In a handler these are r.Header and the raw bytes of r.Body, read
	// before any JSON decoding.
	header := http.Header{}
	header.Set("webhook-id", "msg_p5jXN8AQM9LWM0D4loKWxJek")
	header.Set("webhook-timestamp", "1614265330")
	header.Set("webhook-signature", "v1,g0hM9SsE+OTPJTGt/tmIKtSyZlE3uFJELVlNIOLJ1OE=")
	body := []byte(`{"test": 2432232314}`)
	if err := verifier.Verify(header, body); err != nil {
		fmt.Println("rejected:", err)
		return
	}
	fmt.Println("verified")
	// Output: verified
}

func ExampleSign() {
	// In a test, sign the delivery with the same secret the verifier uses.
	secret := "whsec_MfKQ9r8GKYqrTwjUPD8ILPZIo2LaLaSw"
	id := "msg_p5jXN8AQM9LWM0D4loKWxJek"
	timestamp := time.Unix(1614265330, 0)
	body := []byte(`{"test": 2432232314}`)
	signature, err := webhook.Sign(secret, id, timestamp, body)
	if err != nil {
		log.Fatal(err)
	}
	header := http.Header{}
	header.Set("webhook-id", id)
	header.Set("webhook-timestamp", strconv.FormatInt(timestamp.Unix(), 10))
	header.Set("webhook-signature", signature)
	verifier, err := webhook.NewVerifier(secret)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(signature)
	fmt.Println(verifier.Verify(header, body))
	// Output:
	// v1,g0hM9SsE+OTPJTGt/tmIKtSyZlE3uFJELVlNIOLJ1OE=
	// <nil>
}

func ExampleParse() {
	// In a handler these are r.Header and the raw bytes of r.Body, after
	// Verify accepted them.
	header := http.Header{}
	header.Set("webhook-id", "msg_2b4Yy9sT0bLzX8kZr1PqRwNm")
	body := []byte(`{"type":"order.updated","timestamp":"2024-07-12T12:05:01Z",` +
		`"data":{"id":"96cb9a1c-4058-11ef-b0e6-4a2b9a5e8f10","kind":"redeem","amount":"1.23","state":"processed"}}`)
	event, err := webhook.Parse(header, body)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(event.ID, event.Type)
	switch event.Type {
	case monerium.WebhookEventOrderCreated, monerium.WebhookEventOrderUpdated:
		order, err := event.Order()
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(order.ID, order.State)
	default:
		// Event types without an accessor: read event.Data directly.
		fmt.Println("unhandled", event.Type)
	}
	// Output:
	// msg_2b4Yy9sT0bLzX8kZr1PqRwNm order.updated
	// 96cb9a1c-4058-11ef-b0e6-4a2b9a5e8f10 processed
}

func ExampleHandler() {
	verifier, err := webhook.NewVerifier("whsec_MfKQ9r8GKYqrTwjUPD8ILPZIo2LaLaSw")
	if err != nil {
		log.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.Handle("/monerium/webhooks", webhook.Handler(verifier, func(ctx context.Context, event *webhook.Event) error {
		// Monerium retries with the same event.ID; see WithDedupStore.
		// Returning an error answers 500, which makes Monerium retry.
		switch event.Type {
		case monerium.WebhookEventOrderCreated, monerium.WebhookEventOrderUpdated:
			order, err := event.Order()
			if err != nil {
				return err
			}
			log.Println("order", order.ID, order.State)
		default:
			// Event types without an accessor: read event.Data directly.
		}
		return nil
	}))
	// Serve mux with your HTTP server, for example
	// http.ListenAndServe(":8080", mux).
}

// memoryStore is a webhook.DedupStore that keeps IDs in memory. Production
// code should use persistent storage that keeps IDs at least as long as the
// tolerance window.
type memoryStore struct {
	mu  sync.Mutex
	ids map[string]bool
}

func (s *memoryStore) Seen(_ context.Context, id string) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.ids[id], nil
}

func (s *memoryStore) Mark(_ context.Context, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ids[id] = true
	return nil
}

func ExampleWithDedupStore() {
	// Reject deliveries whose webhook-timestamp is more than 5 minutes off.
	verifier, err := webhook.NewVerifier("whsec_MfKQ9r8GKYqrTwjUPD8ILPZIo2LaLaSw", webhook.WithTolerance(5*time.Minute))
	if err != nil {
		log.Fatal(err)
	}
	store := &memoryStore{ids: map[string]bool{}}
	handle := func(ctx context.Context, event *webhook.Event) error {
		// A redelivery of an ID the store has marked is acknowledged without
		// calling handle again. Keep handle idempotent anyway: concurrent
		// deliveries of one ID, or a failed Mark, can call it twice.
		log.Println("event", event.ID, event.Type)
		return nil
	}
	mux := http.NewServeMux()
	mux.Handle("/monerium/webhooks", webhook.Handler(verifier, handle, webhook.WithDedupStore(store)))
	// Serve mux with your HTTP server, for example
	// http.ListenAndServe(":8080", mux).
}
