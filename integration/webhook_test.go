package integration

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"net"
	"net/http"
	"net/url"
	"testing"
	"time"

	"github.com/massigerardi/monerium-sdk"
	"github.com/massigerardi/monerium-sdk/webhook"
)

// webhookDeliveryTimeout bounds the wait for the order webhook.
const webhookDeliveryTimeout = 3 * time.Minute

// cleanupTimeout bounds each cleanup call.
const cleanupTimeout = 30 * time.Second

func TestWebhookDelivery(t *testing.T) {
	env := requireEnv(t, envClientID, envClientSecret, envChain, envPrivateKey, envRedeemIBAN,
		envWebhookURL, envWebhookListenAddr)
	client := newSandboxClient(t, env)
	w := linkedWallet(t, client, env)

	secret := monerium.NewWebhookSecret()
	orderIDs := startWebhookServer(t, env[envWebhookListenAddr], secret)
	subscription, err := client.CreateWebhookSubscription(t.Context(), monerium.CreateWebhookSubscriptionRequest{
		URL:    uniqueWebhookURL(t, env[envWebhookURL]),
		Secret: secret,
		Types:  []monerium.WebhookEventType{monerium.WebhookEventOrderCreated, monerium.WebhookEventOrderUpdated},
	})
	if err != nil {
		t.Fatalf("CreateWebhookSubscription: %v", err)
	}
	t.Cleanup(func() { deactivateSubscription(t, client, subscription.ID) })

	// EUR 2, so the signed message never equals TestRedeemOrder's EUR 1.
	result, err := client.PlaceOrder(t.Context(), signedRedeemOrder(t, w, env[envRedeemIBAN], "2"))
	if err != nil {
		t.Fatalf("PlaceOrder (id %s): %v", result.ID, err)
	}
	waitForOrderEvent(t, orderIDs, result.ID)
}

// startWebhookServer serves webhook.Handler on every path of addr, verifying
// deliveries with secret, and returns the IDs of the orders in verified
// order events. A delivery is dropped rather than block when the channel is
// full. The server shuts down when the test ends.
func startWebhookServer(t *testing.T, addr, secret string) <-chan string {
	t.Helper()
	verifier, err := webhook.NewVerifier(secret)
	if err != nil {
		t.Fatalf("webhook.NewVerifier: %v", err)
	}
	orderIDs := make(chan string, 64)
	handle := func(_ context.Context, event *webhook.Event) error {
		order, err := event.Order()
		if err != nil {
			return err
		}
		select {
		case orderIDs <- order.ID:
		default:
		}
		return nil
	}
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		t.Fatalf("listen on %s: %v", addr, err)
	}
	server := &http.Server{Handler: webhook.Handler(verifier, handle), ReadHeaderTimeout: 10 * time.Second}
	served := make(chan error, 1)
	go func() { served <- server.Serve(listener) }()
	t.Cleanup(func() { shutdownServer(t, server, served) })
	return orderIDs
}

// shutdownServer stops server and checks that Serve, whose result arrives
// on served, ended because of the shutdown.
func shutdownServer(t *testing.T, server *http.Server, served <-chan error) {
	ctx, cancel := context.WithTimeout(context.Background(), cleanupTimeout)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil {
		t.Errorf("shut down webhook server: %v", err)
	}
	if err := <-served; !errors.Is(err, http.ErrServerClosed) {
		t.Errorf("webhook server: %v", err)
	}
}

// uniqueWebhookURL returns base with a random path segment appended, so
// every run subscribes a URL Monerium has not seen.
func uniqueWebhookURL(t *testing.T, base string) string {
	t.Helper()
	var random [16]byte
	// crypto/rand.Read never returns an error; it aborts the program instead.
	_, _ = rand.Read(random[:])
	subscriptionURL, err := url.JoinPath(base, hex.EncodeToString(random[:]))
	if err != nil {
		t.Fatalf("%s is not a valid URL: %v", envWebhookURL, err)
	}
	return subscriptionURL
}

// deactivateSubscription sets the subscription to inactive; the API has no
// delete.
func deactivateSubscription(t *testing.T, client *monerium.Client, subscriptionID string) {
	ctx, cancel := context.WithTimeout(context.Background(), cleanupTimeout)
	defer cancel()
	_, err := client.UpdateWebhookSubscription(ctx, subscriptionID, monerium.UpdateWebhookSubscriptionRequest{
		State: monerium.WebhookSubscriptionStateInactive,
	})
	if err != nil {
		t.Errorf("deactivate webhook subscription %s: %v", subscriptionID, err)
	}
}

// waitForOrderEvent waits up to webhookDeliveryTimeout for a verified order
// event about orderID.
func waitForOrderEvent(t *testing.T, orderIDs <-chan string, orderID string) {
	t.Helper()
	timeout := time.After(webhookDeliveryTimeout)
	for {
		select {
		case id := <-orderIDs:
			if id == orderID {
				return
			}
		case <-timeout:
			t.Fatalf("no verified webhook delivery for order %s within %s", orderID, webhookDeliveryTimeout)
		}
	}
}
