package monerium

import (
	"encoding/base64"
	"errors"
	"net/http"
	"reflect"
	"strings"
	"testing"
)

const (
	// webhookSubscriptionID is the subscription the update tests change.
	webhookSubscriptionID = "3fa85f64-5717-4562-b3fc-2c963f66afa6"
	// webhookURL is the receiver URL the webhook tests subscribe.
	webhookURL = "https://partner.example.com/monerium/webhooks"
	// webhookSecret is the secret the webhook tests create a subscription with.
	webhookSecret = "whsec_mUt3nH+3wx/djdHf8RHn9yJMMiAhq10b"
)

// webhookSubscriptionBody is a WebhookSubscription response for
// webhookSubscriptionID, an active subscription without deactivationReason.
const webhookSubscriptionBody = `{"id":"` + webhookSubscriptionID + `","url":"` + webhookURL + `",` +
	`"types":["iban.updated","profile.error"],"state":"active"}`

// wantWebhookSubscription is webhookSubscriptionBody decoded.
var wantWebhookSubscription = &WebhookSubscription{
	ID:    webhookSubscriptionID,
	URL:   webhookURL,
	Types: []WebhookEventType{WebhookEventIBANUpdated, WebhookEventProfileError},
	State: WebhookSubscriptionStateActive,
}

// webhookSubscriptionListBody is a GET /webhooks response with
// webhookSubscriptionBody, a subscription Monerium deactivated, and one with
// an unknown event type, an unknown state and an unknown field.
const webhookSubscriptionListBody = `{"subscriptions": [` + webhookSubscriptionBody + `,
	{"id": "sub-2", "url": "https://other.example.com/hook", "types": ["order.created", "order.updated"],
	 "state": "inactive", "deactivationReason": "max delivery attempts reached"},
	{"id": "sub-3", "url": "https://third.example.com/hook", "types": ["payment.settled"],
	 "state": "suspended", "createdAt": "2026-12-12T10:00:00Z"}
]}`

// wantWebhookSubscriptionList is webhookSubscriptionListBody decoded.
var wantWebhookSubscriptionList = []WebhookSubscription{
	*wantWebhookSubscription,
	{
		ID: "sub-2", URL: "https://other.example.com/hook",
		Types:              []WebhookEventType{WebhookEventOrderCreated, WebhookEventOrderUpdated},
		State:              WebhookSubscriptionStateInactive,
		DeactivationReason: "max delivery attempts reached",
	},
	{
		ID: "sub-3", URL: "https://third.example.com/hook",
		Types: []WebhookEventType{WebhookEventType("payment.settled")},
		State: WebhookSubscriptionState("suspended"),
	},
}

// webhookCreateRequest returns a create request for webhookURL with
// webhookSecret and two event types.
func webhookCreateRequest() CreateWebhookSubscriptionRequest {
	return CreateWebhookSubscriptionRequest{
		URL:    webhookURL,
		Secret: webhookSecret,
		Types:  []WebhookEventType{WebhookEventIBANUpdated, WebhookEventProfileError},
	}
}

// updateWebhookSubscription calls UpdateWebhookSubscription on client and
// fails the test on an error.
func updateWebhookSubscription(t *testing.T, client *Client, subscriptionID string, req UpdateWebhookSubscriptionRequest) *WebhookSubscription {
	t.Helper()
	got, err := client.UpdateWebhookSubscription(t.Context(), subscriptionID, req)
	if err != nil {
		t.Fatalf("UpdateWebhookSubscription error = %v", err)
	}
	return got
}

func TestListWebhookSubscriptionsRequestShape(t *testing.T) {
	client, captured := startCaptureClient(t, http.StatusOK, webhookSubscriptionListBody)
	got, err := client.ListWebhookSubscriptions(t.Context())
	if err != nil {
		t.Fatalf("ListWebhookSubscriptions error = %v", err)
	}

	assertRequest(t, <-captured, wantRequest{
		method:        http.MethodGet,
		path:          "/webhooks",
		authorization: "Bearer " + captureToken,
	})
	if !reflect.DeepEqual(got, wantWebhookSubscriptionList) {
		t.Errorf("ListWebhookSubscriptions = %+v, want %+v", got, wantWebhookSubscriptionList)
	}
}

func TestCreateWebhookSubscriptionRequestShape(t *testing.T) {
	client, captured := startCaptureClient(t, http.StatusCreated, webhookSubscriptionBody)
	got, err := client.CreateWebhookSubscription(t.Context(), webhookCreateRequest())
	if err != nil {
		t.Fatalf("CreateWebhookSubscription error = %v", err)
	}

	assertRequest(t, <-captured, wantRequest{
		method:        http.MethodPost,
		path:          "/webhooks",
		authorization: "Bearer " + captureToken,
		contentType:   "application/json",
		body:          `{"url":"` + webhookURL + `","secret":"` + webhookSecret + `","types":["iban.updated","profile.error"]}`,
	})
	if !reflect.DeepEqual(got, wantWebhookSubscription) {
		t.Errorf("CreateWebhookSubscription = %+v, want %+v", got, wantWebhookSubscription)
	}
}

func TestCreateWebhookSubscriptionDefaultTypes(t *testing.T) {
	client, captured := startCaptureClient(t, http.StatusCreated, webhookSubscriptionBody)
	req := CreateWebhookSubscriptionRequest{URL: webhookURL, Secret: webhookSecret}
	if _, err := client.CreateWebhookSubscription(t.Context(), req); err != nil {
		t.Fatalf("CreateWebhookSubscription error = %v", err)
	}
	assertJSONBody(t, (<-captured).body, `{"url":"`+webhookURL+`","secret":"`+webhookSecret+`"}`)
}

func TestUpdateWebhookSubscriptionRequestShape(t *testing.T) {
	client, captured := startCaptureClient(t, http.StatusOK, webhookSubscriptionBody)
	got := updateWebhookSubscription(t, client, webhookSubscriptionID, UpdateWebhookSubscriptionRequest{
		State: WebhookSubscriptionStateActive,
		Types: []WebhookEventType{WebhookEventIBANUpdated, WebhookEventProfileError},
	})

	assertRequest(t, <-captured, wantRequest{
		method:        http.MethodPatch,
		path:          "/webhooks/" + webhookSubscriptionID,
		authorization: "Bearer " + captureToken,
		contentType:   "application/json",
		body:          `{"state":"active","types":["iban.updated","profile.error"]}`,
	})
	if !reflect.DeepEqual(got, wantWebhookSubscription) {
		t.Errorf("UpdateWebhookSubscription = %+v, want %+v", got, wantWebhookSubscription)
	}
}

func TestUpdateWebhookSubscriptionPartialBody(t *testing.T) {
	tests := []struct {
		name string
		req  UpdateWebhookSubscriptionRequest
		want string
	}{
		{"state only", UpdateWebhookSubscriptionRequest{State: WebhookSubscriptionStateInactive}, `{"state":"inactive"}`},
		{"types only", UpdateWebhookSubscriptionRequest{Types: []WebhookEventType{WebhookEventOrderUpdated}}, `{"types":["order.updated"]}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, captured := startCaptureClient(t, http.StatusOK, webhookSubscriptionBody)
			updateWebhookSubscription(t, client, webhookSubscriptionID, tt.req)
			assertJSONBody(t, (<-captured).body, tt.want)
		})
	}
}

func TestUpdateWebhookSubscriptionEscapesID(t *testing.T) {
	client, captured := startCaptureClient(t, http.StatusOK, webhookSubscriptionBody)
	updateWebhookSubscription(t, client, "../x", UpdateWebhookSubscriptionRequest{State: WebhookSubscriptionStateActive})

	if got, want := (<-captured).url.EscapedPath(), "/webhooks/..%2Fx"; got != want {
		t.Errorf("escaped path = %q, want %q", got, want)
	}
}

func TestUpdateWebhookSubscriptionEmptyID(t *testing.T) {
	const wantErr = "monerium: UpdateWebhookSubscription needs a subscription ID"
	for _, subscriptionID := range []string{"", "  \t", ".", ".."} {
		srv, requests := startCountingServer(t)
		client := newServerClient(t, srv.URL)

		got, err := client.UpdateWebhookSubscription(t.Context(), subscriptionID,
			UpdateWebhookSubscriptionRequest{State: WebhookSubscriptionStateActive})
		assertNilWebhookSubscription(t, got)
		if err == nil || err.Error() != wantErr {
			t.Errorf("UpdateWebhookSubscription(%q) error = %v, want %q", subscriptionID, err, wantErr)
		}
		if calls := requests.Load(); calls != 0 {
			t.Errorf("UpdateWebhookSubscription(%q) sent %d requests, want 0", subscriptionID, calls)
		}
	}
}

func TestUpdateWebhookSubscriptionNotFound(t *testing.T) {
	body := `{"code":404,"status":"Not Found","message":"Subscription not found"}`
	client, _ := startCaptureClient(t, http.StatusNotFound, body)

	got, err := client.UpdateWebhookSubscription(t.Context(), webhookSubscriptionID,
		UpdateWebhookSubscriptionRequest{State: WebhookSubscriptionStateActive})
	assertNilWebhookSubscription(t, got)
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("error = %v, want one matching ErrNotFound", err)
	}
}

// assertNilWebhookSubscription checks that a failed call returned no
// subscription.
func assertNilWebhookSubscription(t *testing.T, got *WebhookSubscription) {
	t.Helper()
	if got != nil {
		t.Errorf("WebhookSubscription = %+v, want nil", got)
	}
}

func TestNewWebhookSecret(t *testing.T) {
	first, second := NewWebhookSecret(), NewWebhookSecret()
	for _, secret := range []string{first, second} {
		encoded, found := strings.CutPrefix(secret, "whsec_")
		if !found {
			t.Fatalf("NewWebhookSecret = %q, want the prefix whsec_", secret)
		}
		random, err := base64.StdEncoding.DecodeString(encoded)
		if err != nil {
			t.Fatalf("decode %q error = %v", encoded, err)
		}
		if len(random) != 32 {
			t.Errorf("NewWebhookSecret decodes to %d bytes, want 32", len(random))
		}
	}
	if first == second {
		t.Errorf("NewWebhookSecret returned %q twice, want different secrets", first)
	}
}
