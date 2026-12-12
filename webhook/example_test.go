package webhook_test

import (
	"fmt"
	"log"
	"net/http"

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
