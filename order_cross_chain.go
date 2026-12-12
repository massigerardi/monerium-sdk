package monerium

import (
	"strings"
	"time"
)

// CrossChainOrder is a cross-chain order that burns tokens on one chain and
// mints them to an address on another chain. One value gives both the
// message to sign ([CrossChainOrder.Message]) and the POST /orders body
// ([CrossChainOrder.Request]), so the message sent always describes the
// order's own fields.
//
// The caller signs Message with its own wallet and passes the signature to
// Request; the SDK never signs. The time in the message is At: it is never
// taken from the clock. Monerium accepts a timestamp within 5 minutes of now
// or in the future, so a far-future At keeps a leaked signed message usable
// until then. The currency is uppercased in the message only, and the
// addresses and chains are sent exactly as given. Monerium compares the
// message with the order, so the amount is embedded exactly as given: "1"
// and "1.00" differ.
type CrossChainOrder struct {
	// Address is the linked wallet address to burn tokens from. It is sent
	// as given.
	Address string
	// Chain is the chain of Address. It is sent exactly as given.
	Chain Chain
	// Currency is the currency to move. It is sent as given in the body and
	// uppercased in the message.
	Currency Currency
	// Amount is the amount to move. It is embedded unchanged in both the
	// message and the body.
	Amount Amount
	// ToAddress is the recipient wallet address. It is sent exactly as given
	// in both the message and the body.
	ToAddress string
	// ToChain is the recipient chain. It is sent exactly as given in both
	// the message and the body.
	ToChain Chain
	// Memo is the optional payment reference; it is omitted from the body
	// when empty.
	Memo string
	// SupportingDocumentID is the optional ID of an uploaded [File]
	// supporting the order; it is omitted from the body when empty.
	// Monerium requires it for amounts of EUR 15,000 or more.
	SupportingDocumentID string
	// At is the time written in the message, rendered in UTC as RFC 3339
	// with sub-second precision dropped.
	At time.Time
}

// Message returns the exact text the caller signs for o:
//
//	Send <CURRENCY> <AMOUNT> to <ADDRESS> on <CHAIN> at <TIMESTAMP>
//
// such as "Send EUR 1.23 to 0x4B4c34f35b0Bb9Af56418FAdD4677ce45ADF7760 on
// ethereum at 2024-07-12T12:02:49Z". The currency is uppercased, the amount
// is embedded exactly as given ("1" and "1.00" differ), ToAddress and ToChain
// are embedded exactly as given and the timestamp is At in UTC. Message never
// reads the clock and never signs: sign the result with your own wallet and
// pass the signature to [CrossChainOrder.Request]. Monerium accepts a
// timestamp within 5 minutes of now or in the future, so a far-future At
// keeps a leaked signed message usable until then.
func (o CrossChainOrder) Message() string {
	return "Send " + strings.ToUpper(string(o.Currency)) + " " + string(o.Amount) +
		" to " + o.ToAddress + " on " + string(o.ToChain) + " at " + o.At.UTC().Format(time.RFC3339)
}

// Request returns the POST /orders body for o, with a chain counterpart
// (ToAddress on ToChain), Message set to [CrossChainOrder.Message] and
// Signature set to signature as given. Sign Message with your own wallet, or
// pass "0x" for Safe (ERC-1271) on-chain signing; the SDK never signs. The
// currency is sent as given (only the message uppercases it), the addresses
// and chains are sent exactly as given, and the amount is sent exactly as
// given. Request never reads the clock, validates nothing and never fails;
// Monerium rejects bad values when the order is placed.
func (o CrossChainOrder) Request(signature string) PlaceOrderRequest {
	return PlaceOrderRequest{
		Kind:     OrderKindRedeem,
		Address:  o.Address,
		Chain:    o.Chain,
		Currency: o.Currency,
		Amount:   o.Amount,
		Counterpart: Counterpart{
			Identifier: CounterpartIdentifier{
				Standard: CounterpartStandardChain,
				Address:  o.ToAddress,
				Chain:    o.ToChain,
			},
		},
		Message:              o.Message(),
		Signature:            signature,
		Memo:                 o.Memo,
		SupportingDocumentID: o.SupportingDocumentID,
	}
}
