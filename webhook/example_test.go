package webhook_test

import (
	"context"
	"fmt"
	"log"
	"net/http"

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
		// Monerium retries a delivery with the same event.ID, so dedup on
		// it. Returning an error answers 500, which makes Monerium retry.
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
