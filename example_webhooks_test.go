package monerium_test

import (
	"context"
	"fmt"
	"log"
	"strings"

	"github.com/massigerardi/monerium-sdk"
)

func ExampleNewWebhookSecret() {
	secret := monerium.NewWebhookSecret()
	// Store the secret: Monerium never returns it, and it verifies deliveries.
	fmt.Println(strings.HasPrefix(secret, "whsec_"))
	// Output: true
}

func ExampleClient_CreateWebhookSubscription() {
	client, err := monerium.NewClient(monerium.Sandbox,
		monerium.WithCredentials(monerium.Credentials{
			ClientID:     "your-client-id",
			ClientSecret: "your-client-secret",
		}),
	)
	if err != nil {
		log.Fatal(err)
	}
	// Deploy the receiver first: Monerium sends subscription.created to the
	// URL during the call and creates the subscription only if it gets a 200.
	subscription, err := client.CreateWebhookSubscription(context.Background(),
		monerium.CreateWebhookSubscriptionRequest{
			URL:    "https://your-app.example.com/monerium/webhooks",
			Secret: monerium.NewWebhookSecret(),
			Types: []monerium.WebhookEventType{
				monerium.WebhookEventOrderCreated,
				monerium.WebhookEventOrderUpdated,
			},
		})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(subscription.ID, subscription.State)
}

func ExampleClient_ListWebhookSubscriptions() {
	client, err := monerium.NewClient(monerium.Sandbox,
		monerium.WithCredentials(monerium.Credentials{
			ClientID:     "your-client-id",
			ClientSecret: "your-client-secret",
		}),
	)
	if err != nil {
		log.Fatal(err)
	}
	subscriptions, err := client.ListWebhookSubscriptions(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	for _, subscription := range subscriptions {
		fmt.Println(subscription.ID, subscription.URL, subscription.State, subscription.DeactivationReason)
	}
}

func ExampleClient_UpdateWebhookSubscription() {
	client, err := monerium.NewClient(monerium.Sandbox,
		monerium.WithCredentials(monerium.Credentials{
			ClientID:     "your-client-id",
			ClientSecret: "your-client-secret",
		}),
	)
	if err != nil {
		log.Fatal(err)
	}
	subscriptions, err := client.ListWebhookSubscriptions(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	for _, subscription := range subscriptions {
		if subscription.State != monerium.WebhookSubscriptionStateInactive {
			continue
		}
		// Events missed while the subscription was inactive are not replayed.
		_, err := client.UpdateWebhookSubscription(context.Background(), subscription.ID,
			monerium.UpdateWebhookSubscriptionRequest{State: monerium.WebhookSubscriptionStateActive})
		if err != nil {
			log.Fatal(err)
		}
	}
}
