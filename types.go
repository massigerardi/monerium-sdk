package monerium

// Currency is a fiat currency code as the Monerium API sends it, in lower
// case. The set is open: currencies Monerium adds later decode unchanged,
// so keep a default branch when switching on a Currency. The constants
// reflect the values observed on 2026-12-11.
type Currency string

const (
	// CurrencyEUR is the euro.
	CurrencyEUR Currency = "eur"
	// CurrencyUSD is the US dollar.
	CurrencyUSD Currency = "usd"
	// CurrencyGBP is the British pound.
	CurrencyGBP Currency = "gbp"
	// CurrencyISK is the Icelandic króna.
	CurrencyISK Currency = "isk"
)

// ProfileState is the onboarding state of a Monerium profile. The set is
// open: states Monerium adds later decode unchanged, so keep a default
// branch when switching on a ProfileState. The constants reflect the values
// observed on 2026-12-11.
type ProfileState string

const (
	// ProfileStateCreated means the profile exists but no details are submitted.
	ProfileStateCreated ProfileState = "created"
	// ProfileStateIncomplete means the profile is missing required details.
	ProfileStateIncomplete ProfileState = "incomplete"
	// ProfileStatePending means the profile is waiting for Monerium to review it.
	ProfileStatePending ProfileState = "pending"
	// ProfileStateReview means Monerium is reviewing the profile.
	ProfileStateReview ProfileState = "review"
	// ProfileStateApproved means the profile is approved and can transact.
	ProfileStateApproved ProfileState = "approved"
	// ProfileStateRejected means Monerium rejected the profile.
	ProfileStateRejected ProfileState = "rejected"
	// ProfileStateClosed means the profile is closed.
	ProfileStateClosed ProfileState = "closed"
)

// ProfileKind is whether a Monerium profile belongs to a person or a
// company. The set is open: kinds Monerium adds later decode unchanged, so
// keep a default branch when switching on a ProfileKind. The constants
// reflect the values observed on 2026-12-11.
type ProfileKind string

const (
	// ProfileKindPersonal is a profile for a person.
	ProfileKindPersonal ProfileKind = "personal"
	// ProfileKindCorporate is a profile for a company.
	ProfileKindCorporate ProfileKind = "corporate"
)

// OrderState is the processing state of a Monerium order. The set is open:
// states Monerium adds later decode unchanged, so keep a default branch when
// switching on an OrderState. The constants reflect the values observed on
// 2026-12-11.
type OrderState string

const (
	// OrderStatePlaced means the order is placed and not yet processed.
	OrderStatePlaced OrderState = "placed"
	// OrderStatePending means the order is being processed.
	OrderStatePending OrderState = "pending"
	// OrderStateProcessed means the order is complete.
	OrderStateProcessed OrderState = "processed"
	// OrderStateRejected means the order was rejected.
	OrderStateRejected OrderState = "rejected"
)

// IBANState is the state of an IBAN Monerium issued. The set is open: states
// Monerium adds later decode unchanged, so keep a default branch when
// switching on an IBANState. The constants reflect the values observed on
// 2026-12-11.
type IBANState string

const (
	// IBANStateRequested means the IBAN is requested and not yet issued.
	IBANStateRequested IBANState = "requested"
	// IBANStateApproved means the IBAN is issued and active.
	IBANStateApproved IBANState = "approved"
	// IBANStatePending means the IBAN request is being processed.
	IBANStatePending IBANState = "pending"
	// IBANStateRejected means the IBAN request was rejected.
	IBANStateRejected IBANState = "rejected"
	// IBANStateClosed means the IBAN is closed.
	IBANStateClosed IBANState = "closed"
)

// OrderKind is whether a Monerium order mints or burns tokens. The set is
// open: kinds Monerium adds later decode unchanged, so keep a default branch
// when switching on an OrderKind. The constants reflect the values observed
// on 2026-12-12.
type OrderKind string

const (
	// OrderKindRedeem burns tokens and pays the money out to a counterpart.
	OrderKindRedeem OrderKind = "redeem"
	// OrderKindIssue mints tokens for money received.
	OrderKindIssue OrderKind = "issue"
)

// CounterpartStandard is the kind of identifier an order counterpart uses.
// The set is open: standards Monerium adds later decode unchanged, so keep a
// default branch when switching on a CounterpartStandard. The constants
// reflect the values observed on 2026-12-12.
type CounterpartStandard string

const (
	// CounterpartStandardIBAN identifies the counterpart by an IBAN.
	CounterpartStandardIBAN CounterpartStandard = "iban"
	// CounterpartStandardChain identifies the counterpart by a wallet address
	// on a chain.
	CounterpartStandardChain CounterpartStandard = "chain"
	// CounterpartStandardAccount identifies the counterpart by a bank account
	// number.
	CounterpartStandardAccount CounterpartStandard = "account"
)

// WebhookSubscriptionState is whether Monerium delivers events to a webhook
// subscription. The set is open: states Monerium adds later decode
// unchanged, so keep a default branch when switching on a
// WebhookSubscriptionState. The constants reflect the values observed on
// 2026-12-12.
type WebhookSubscriptionState string

const (
	// WebhookSubscriptionStateActive means Monerium delivers events to the
	// subscription.
	WebhookSubscriptionStateActive WebhookSubscriptionState = "active"
	// WebhookSubscriptionStateInactive means the subscription is turned off,
	// by the partner or by Monerium after failed deliveries.
	WebhookSubscriptionStateInactive WebhookSubscriptionState = "inactive"
)

// WebhookEventType is a kind of event a webhook subscription receives. The
// set is open: event types Monerium adds later decode unchanged, so keep a
// default branch when switching on a WebhookEventType. The constants reflect
// the values observed on 2026-12-12.
type WebhookEventType string

const (
	// WebhookEventIBANUpdated is sent when an IBAN changes.
	WebhookEventIBANUpdated WebhookEventType = "iban.updated"
	// WebhookEventOrderCreated is sent when an order is created.
	WebhookEventOrderCreated WebhookEventType = "order.created"
	// WebhookEventOrderUpdated is sent when an order changes.
	WebhookEventOrderUpdated WebhookEventType = "order.updated"
	// WebhookEventProfileError is sent when processing a profile fails. It
	// is opt-in: subscribe to it explicitly.
	WebhookEventProfileError WebhookEventType = "profile.error"
	// WebhookEventProfileUpdated is sent when a profile changes.
	WebhookEventProfileUpdated WebhookEventType = "profile.updated"
)
