package monerium

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"net/http"
)

// webhookSecretPrefix starts every Monerium webhook secret.
const webhookSecretPrefix = "whsec_"

// WebhookSubscription is a URL Monerium delivers webhook events to.
type WebhookSubscription struct {
	// ID is the subscription's UUID.
	ID string `json:"id"`
	// URL is where Monerium delivers the events.
	URL string `json:"url"`
	// Types are the event types delivered to URL.
	Types []WebhookEventType `json:"types"`
	// State is whether Monerium delivers events to URL.
	State WebhookSubscriptionState `json:"state"`
	// DeactivationReason is why Monerium deactivated the subscription, for
	// example "max delivery attempts reached". It is empty when Monerium
	// leaves it out.
	DeactivationReason string `json:"deactivationReason"`
}

// CreateWebhookSubscriptionRequest is the subscription
// [Client.CreateWebhookSubscription] creates.
type CreateWebhookSubscriptionRequest struct {
	// URL is where Monerium delivers the events. It is sent as given and
	// cannot be changed later.
	URL string
	// Secret is the "whsec_" secret Monerium signs deliveries with, for
	// example from [NewWebhookSecret]. It is a credential: it is sent to
	// Monerium but replaced by [REDACTED] when the request is printed or
	// logged, and left out of encoding/json output. It cannot be changed
	// later.
	Secret string `json:"-"`
	// Types are the event types to subscribe to. Nil or empty Types are not
	// sent, and Monerium subscribes to iban.updated and profile.updated.
	Types []WebhookEventType
}

// UpdateWebhookSubscriptionRequest is the change
// [Client.UpdateWebhookSubscription] applies. Only the fields that are set
// are sent.
type UpdateWebhookSubscriptionRequest struct {
	// State activates or deactivates the subscription. An empty State is not
	// sent.
	State WebhookSubscriptionState
	// Types replace the subscribed event types. Nil or empty Types are not
	// sent.
	Types []WebhookEventType
}

// webhookSubscriptionList is the GET /webhooks response.
type webhookSubscriptionList struct {
	Subscriptions []WebhookSubscription `json:"subscriptions"`
}

// createWebhookSubscriptionBody is the POST /webhooks request body.
type createWebhookSubscriptionBody struct {
	URL    string             `json:"url"`
	Secret string             `json:"secret"`
	Types  []WebhookEventType `json:"types,omitempty"`
}

// updateWebhookSubscriptionBody is the PATCH /webhooks/{subscription}
// request body.
type updateWebhookSubscriptionBody struct {
	State WebhookSubscriptionState `json:"state,omitempty"`
	Types []WebhookEventType       `json:"types,omitempty"`
}

// ListWebhookSubscriptions calls GET /webhooks and returns the partner's
// webhook subscriptions. It is a whitelabel (partner) endpoint. It never
// retries the request. A non-2xx response returns an [*APIError].
func (c *Client) ListWebhookSubscriptions(ctx context.Context) ([]WebhookSubscription, error) {
	var out webhookSubscriptionList
	if err := c.do(ctx, http.MethodGet, "/webhooks", nil, nil, &out); err != nil {
		return nil, err
	}
	return out.Subscriptions, nil
}

// CreateWebhookSubscription calls POST /webhooks to subscribe req.URL to
// webhook events signed with req.Secret, and returns the new subscription.
// It is a whitelabel (partner) endpoint. During the call Monerium sends a
// subscription.created event to the URL and creates the subscription only if
// that delivery gets a 200, so deploy the receiver first. A URL already
// registered by another application returns an [*APIError] whose StatusCode
// is 409 ([net/http.StatusConflict]). CreateWebhookSubscription sends req
// exactly as given and never retries the request. A non-2xx response returns
// an [*APIError].
func (c *Client) CreateWebhookSubscription(ctx context.Context, req CreateWebhookSubscriptionRequest) (*WebhookSubscription, error) {
	var out WebhookSubscription
	if err := c.do(ctx, http.MethodPost, "/webhooks", nil, createWebhookSubscriptionBody(req), &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// UpdateWebhookSubscription calls PATCH /webhooks/{subscriptionID} to change
// the state or event types of a subscription, and returns the updated
// subscription. It is a whitelabel (partner) endpoint. The URL and secret
// cannot be changed. Setting [WebhookSubscriptionStateActive] reactivates a
// subscription Monerium deactivated, but events missed meanwhile are not
// replayed. There is no delete: set [WebhookSubscriptionStateInactive] to turn
// a subscription off. UpdateWebhookSubscription returns an error without any
// network I/O when subscriptionID is empty, "." or "..", sends req exactly as
// given, and never retries the request. A non-2xx response returns an
// [*APIError]; a 404 matches [ErrNotFound].
func (c *Client) UpdateWebhookSubscription(ctx context.Context, subscriptionID string, req UpdateWebhookSubscriptionRequest) (*WebhookSubscription, error) {
	segment, ok := pathSegment(subscriptionID)
	if !ok {
		return nil, errors.New("monerium: UpdateWebhookSubscription needs a subscription ID")
	}
	var out WebhookSubscription
	if err := c.do(ctx, http.MethodPatch, "/webhooks/"+segment, nil, updateWebhookSubscriptionBody(req), &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// NewWebhookSecret returns a new webhook secret for
// [CreateWebhookSubscriptionRequest]: "whsec_" followed by the standard
// base64 of 32 bytes from crypto/rand. Store it before creating the
// subscription: Monerium never returns it, and it is needed to verify the
// deliveries.
func NewWebhookSecret() string {
	var random [32]byte
	// crypto/rand.Read never returns an error; it aborts the program instead.
	_, _ = rand.Read(random[:])
	return webhookSecretPrefix + base64.StdEncoding.EncodeToString(random[:])
}
