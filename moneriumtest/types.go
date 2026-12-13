package moneriumtest

import "github.com/massigerardi/monerium-sdk"

// Error is Monerium's JSON error body. Register it with a non-2xx status,
// and the client returns it as a [*monerium.APIError] with the same Code,
// Status, Message and Errors.
type Error struct {
	// Code is the HTTP status code repeated in the body.
	Code int `json:"code"`
	// Status is the status text, such as "Unprocessable Entity".
	Status string `json:"status"`
	// Message is the human-readable error message.
	Message string `json:"message"`
	// Errors maps request fields to their validation messages. It is
	// omitted when nil.
	Errors map[string]string `json:"errors,omitempty"`
}

// ProfileList is the GET /profiles response body.
type ProfileList struct {
	// Profiles are the profiles [monerium.Client.ListProfiles] returns.
	Profiles []monerium.ProfileSummary `json:"profiles"`
}

// AddressList is the GET /addresses response body.
type AddressList struct {
	// Addresses are the addresses [monerium.Client.ListAddresses] returns.
	Addresses []monerium.Address `json:"addresses"`
}

// IBANList is the GET /ibans response body.
type IBANList struct {
	// IBANs are the IBANs [monerium.Client.ListIBANs] returns.
	IBANs []monerium.IBANDetails `json:"ibans"`
}

// OrderList is the GET /orders response body.
type OrderList struct {
	// Orders are the orders [monerium.Client.ListOrders] returns.
	Orders []monerium.Order `json:"orders"`
}

// CountryList is the GET /countries response body.
type CountryList struct {
	// Countries are the countries [monerium.Client.ListCountries] returns.
	Countries []monerium.Country `json:"countries"`
}

// WebhookSubscriptionList is the GET /webhooks response body.
type WebhookSubscriptionList struct {
	// Subscriptions are the subscriptions
	// [monerium.Client.ListWebhookSubscriptions] returns.
	Subscriptions []monerium.WebhookSubscription `json:"subscriptions"`
}
