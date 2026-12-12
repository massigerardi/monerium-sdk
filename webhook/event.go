package webhook

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"time"

	"github.com/massigerardi/monerium-sdk"
)

// Event is a parsed Monerium webhook delivery. Its Type is open: switch on
// it with cases for the types you handle and a default branch, and use
// [Event.Order], [Event.Profile] or [Event.IBAN] to decode Data. For types
// without an accessor, such as profile.error or types Monerium adds later,
// read Data yourself.
type Event struct {
	// ID is the delivery's webhook-id header, the key to dedup deliveries
	// with: Monerium reuses it when it retries a delivery. The id inside
	// Data is the ID of the order, profile or IBAN, not the event ID.
	ID string
	// Type is the envelope type, kept exactly as sent, including types the
	// SDK has no constant for.
	Type monerium.WebhookEventType
	// Timestamp is the envelope timestamp. It is the zero time when the
	// timestamp is missing or not RFC 3339.
	Timestamp time.Time
	// Data is the envelope data, exactly as sent. It is nil when the
	// envelope has no data, as for subscription.created.
	Data json.RawMessage
}

// envelope is the JSON body of a webhook delivery.
type envelope struct {
	Type      string          `json:"type"`
	Timestamp json.RawMessage `json:"timestamp"`
	Data      json.RawMessage `json:"data"`
}

// Parse decodes the delivery with header and body into an [Event]. It does
// not check the signature: call [Verifier.Verify] with the same header and
// raw body first. ID comes from the webhook-id header and is empty when the
// header is missing. Parse returns an error only when body is not a JSON
// object or its type is missing, not a string or empty. Any other type,
// known or not, parses: switch on [Event.Type] with a default branch, and
// read [Event.Data] yourself for types without an accessor.
func Parse(header http.Header, body []byte) (*Event, error) {
	var parsed *envelope
	if err := json.Unmarshal(body, &parsed); err != nil {
		return nil, fmt.Errorf("monerium: decoding webhook event: %w", err)
	}
	if parsed == nil {
		return nil, errors.New("monerium: webhook event is null")
	}
	if parsed.Type == "" {
		return nil, errors.New("monerium: webhook event has no type")
	}
	return &Event{
		ID:        header.Get("webhook-id"),
		Type:      monerium.WebhookEventType(parsed.Type),
		Timestamp: parseTimestamp(parsed.Timestamp),
		Data:      parsed.Data,
	}, nil
}

// parseTimestamp returns the RFC 3339 time in raw, or the zero time when raw
// is missing, not a string or not RFC 3339.
func parseTimestamp(raw json.RawMessage) time.Time {
	var value string
	if err := json.Unmarshal(raw, &value); err != nil {
		return time.Time{}
	}
	timestamp, err := time.Parse(time.RFC3339Nano, value)
	if err != nil {
		return time.Time{}
	}
	return timestamp
}

// Order decodes Data into a [monerium.Order]. It accepts the event types
// order.created and order.updated, and returns an error for any other type,
// for missing or null data and for data that is not an order.
func (e *Event) Order() (*monerium.Order, error) {
	return decodeData[monerium.Order](e, "Order",
		monerium.WebhookEventOrderCreated, monerium.WebhookEventOrderUpdated)
}

// Profile decodes Data into a [monerium.Profile]. It accepts the event type
// profile.updated, and returns an error for any other type, for missing or
// null data and for data that is not a profile.
func (e *Event) Profile() (*monerium.Profile, error) {
	return decodeData[monerium.Profile](e, "Profile", monerium.WebhookEventProfileUpdated)
}

// IBAN decodes Data into a [monerium.IBANDetails]. It accepts the event
// type iban.updated, and returns an error for any other type, for missing or
// null data and for data that is not an IBAN.
func (e *Event) IBAN() (*monerium.IBANDetails, error) {
	return decodeData[monerium.IBANDetails](e, "IBAN", monerium.WebhookEventIBANUpdated)
}

// decodeData decodes e.Data into a new T for the accessor named accessor,
// when e.Type is one of accepted and e.Data holds a value.
func decodeData[T any](e *Event, accessor string, accepted ...monerium.WebhookEventType) (*T, error) {
	if !slices.Contains(accepted, e.Type) {
		return nil, fmt.Errorf("monerium: webhook event type %q has no %s data", e.Type, accessor)
	}
	if len(e.Data) == 0 || bytes.Equal(e.Data, []byte("null")) {
		return nil, fmt.Errorf("monerium: webhook event %q has no data", e.Type)
	}
	value := new(T)
	if err := json.Unmarshal(e.Data, value); err != nil {
		return nil, fmt.Errorf("monerium: decoding webhook event %q data: %w", e.Type, err)
	}
	return value, nil
}
