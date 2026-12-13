package monerium

import (
	"strings"
	"time"
)

// RedeemOrder is a redeem order that burns tokens and pays the money out to
// an IBAN. One value gives both the message to sign ([RedeemOrder.Message])
// and the POST /orders body ([RedeemOrder.Request]), so the message sent
// always describes the order's own fields.
//
// The caller signs Message with its own wallet and passes the signature to
// Request; the SDK never signs. The time in the message is At: it is never
// taken from the clock. Monerium accepts a timestamp within 5 minutes of now
// or in the future, so a far-future At keeps a leaked signed message usable
// until then. The currency is uppercased in the message only, and the IBAN
// is normalized in both the message and the body. With ShortIBAN the message
// uses the short IBAN form only when the normalized IBAN is valid; otherwise
// it shows the full normalized IBAN. Monerium compares the message with the
// order, so the amount is embedded exactly as given: "1" and "1.00" differ.
//
// Monerium refuses an order whose signed message matches an earlier order's
// (same currency, amount, IBAN and timestamp) with a 400 "Duplicate order",
// even when the order ID is new: duplicates are detected by message, not
// ID. Two distinct redeem orders signed within the same minute must
// therefore differ in their message, for example in Amount or At.
type RedeemOrder struct {
	// Address is the linked wallet address to redeem from. It is sent as
	// given.
	Address string
	// Chain is the chain of Address. It is sent exactly as given.
	Chain Chain
	// Currency is the currency to redeem. It is sent as given in the body
	// and uppercased in the message.
	Currency Currency
	// Amount is the amount to redeem. It is embedded unchanged in both the
	// message and the body.
	Amount Amount
	// IBAN is the payout IBAN. It is normalized with [NormalizeIBAN] in both
	// the message and the body.
	IBAN IBAN
	// Details describes who owns the payout account.
	Details CounterpartDetails
	// ShortIBAN uses the short IBAN form from [IBAN.Short] in the message
	// only, and only when the normalized IBAN passes [IBAN.Valid]; an
	// invalid IBAN shows in full and normalized. The body always carries
	// the full IBAN.
	ShortIBAN bool
	// Memo is the optional payment reference; it is omitted from the body
	// when empty.
	Memo string
	// ReferenceNumber is the optional reference number; it is omitted from
	// the body when empty.
	ReferenceNumber string
	// SupportingDocumentID is the optional ID of an uploaded [File]
	// supporting the order; it is omitted from the body when empty.
	SupportingDocumentID string
	// At is the time written in the message, rendered in UTC as RFC 3339
	// with sub-second precision dropped.
	At time.Time
}

// Message returns the exact text the caller signs for o:
//
//	Send <CURRENCY> <AMOUNT> to <IBAN> at <TIMESTAMP>
//
// such as "Send EUR 1.23 to EE127310138155512606682602 at
// 2024-07-12T12:02:49Z". The currency is uppercased, the amount is embedded
// exactly as given ("1" and "1.00" differ), the IBAN is normalized (or its
// short form when ShortIBAN is true and the normalized IBAN is valid; an
// invalid IBAN is shown in full) and the timestamp is At in UTC. Message
// never reads the clock and never signs: sign the result with your own
// wallet and pass the signature to [RedeemOrder.Request]. Monerium accepts a
// timestamp within 5 minutes of now or in the future, so a far-future At
// keeps a leaked signed message usable until then.
func (o RedeemOrder) Message() string {
	return "Send " + strings.ToUpper(string(o.Currency)) + " " + string(o.Amount) +
		" to " + o.messageIBAN() + " at " + o.At.UTC().Format(time.RFC3339)
}

// messageIBAN returns the IBAN as it appears in the message: normalized, or
// its short form when ShortIBAN is true and the normalized IBAN is valid.
func (o RedeemOrder) messageIBAN() string {
	iban := NormalizeIBAN(string(o.IBAN))
	if o.ShortIBAN && iban.Valid() {
		return iban.Short()
	}
	return string(iban)
}

// Request returns the POST /orders body for o, with Message set to
// [RedeemOrder.Message] and Signature set to signature as given. Sign
// Message with your own wallet, or pass "0x" for Safe (ERC-1271) on-chain
// signing; the SDK never signs. The counterpart IBAN is the full normalized
// IBAN even when ShortIBAN is true, the currency is sent as given (only the
// message uppercases it), and the amount is sent exactly as given. Request
// never reads the clock, validates nothing and never fails; Monerium rejects
// bad values when the order is placed.
func (o RedeemOrder) Request(signature string) PlaceOrderRequest {
	return PlaceOrderRequest{
		Kind:     OrderKindRedeem,
		Address:  o.Address,
		Chain:    o.Chain,
		Currency: o.Currency,
		Amount:   o.Amount,
		Counterpart: Counterpart{
			Identifier: CounterpartIdentifier{
				Standard: CounterpartStandardIBAN,
				IBAN:     NormalizeIBAN(string(o.IBAN)),
			},
			Details: o.Details,
		},
		Message:              o.Message(),
		Signature:            signature,
		Memo:                 o.Memo,
		ReferenceNumber:      o.ReferenceNumber,
		SupportingDocumentID: o.SupportingDocumentID,
	}
}
