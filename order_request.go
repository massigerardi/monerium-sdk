package monerium

// PlaceOrderRequest is the POST /orders request body. Build it with
// [RedeemOrder.Request], [CrossChainOrder.Request] or [IssueOrder.Request]
// rather than by hand, so the signed Message and the fields it describes
// match.
type PlaceOrderRequest struct {
	// ID is the order's UUID, chosen by the caller. When it is empty,
	// [Client.PlaceOrder] generates a random UUIDv4. The builders leave it
	// empty.
	ID string `json:"id,omitempty"`
	// Kind is whether the order is a redeem or an issue.
	Kind OrderKind `json:"kind"`
	// Address is the linked wallet address the order is for.
	Address string `json:"address"`
	// Chain is the chain of Address.
	Chain Chain `json:"chain"`
	// Currency is the currency of the order, in lower case on the wire.
	Currency Currency `json:"currency"`
	// Amount is the order amount.
	Amount Amount `json:"amount"`
	// Counterpart is who receives the money.
	Counterpart Counterpart `json:"counterpart"`
	// Message is the exact text Signature signs. It is empty, and so
	// omitted, for an issue order.
	Message string `json:"message,omitempty"`
	// Signature is the caller's signature of Message by Address, or "0x"
	// for Safe (ERC-1271) on-chain signing. It is empty, and so omitted, for
	// an issue order.
	Signature string `json:"signature,omitempty"`
	// Memo is the optional payment reference; it is omitted when empty.
	Memo string `json:"memo,omitempty"`
	// ReferenceNumber is the optional reference number; it is omitted when
	// empty.
	ReferenceNumber string `json:"referenceNumber,omitempty"`
	// SupportingDocumentID is the optional ID of an uploaded [File]
	// supporting the order; it is omitted when empty.
	SupportingDocumentID string `json:"supportingDocumentId,omitempty"`
}

// Counterpart is the receiving side of an order: how it is identified and
// who it is.
type Counterpart struct {
	// Identifier is the counterpart's account.
	Identifier CounterpartIdentifier `json:"identifier"`
	// Details describes who owns the account. It is omitted when zero, as
	// it is for a chain counterpart.
	Details CounterpartDetails `json:"details,omitzero"`
}

// CounterpartIdentifier identifies a counterpart's account.
type CounterpartIdentifier struct {
	// Standard is the kind of identifier, such as [CounterpartStandardIBAN].
	Standard CounterpartStandard `json:"standard"`
	// IBAN is the counterpart's IBAN when Standard is
	// [CounterpartStandardIBAN].
	IBAN IBAN `json:"iban,omitempty"`
	// Address is the counterpart's wallet address when Standard is
	// [CounterpartStandardChain].
	Address string `json:"address,omitempty"`
	// Chain is the chain of Address when Standard is
	// [CounterpartStandardChain].
	Chain Chain `json:"chain,omitempty"`
}

// CounterpartDetails describes who owns a counterpart's account, in one of
// three shapes: an individual (FirstName, LastName and Country), a company
// (CompanyName and Country) or the payer's own account (Own: true). Fields
// left empty are omitted from the JSON.
type CounterpartDetails struct {
	// FirstName is an individual's first name.
	FirstName string `json:"firstName,omitempty"`
	// LastName is an individual's last name.
	LastName string `json:"lastName,omitempty"`
	// CompanyName is a company's name.
	CompanyName string `json:"companyName,omitempty"`
	// Country is the ISO 3166-1 alpha-2 country code of the individual or
	// company, such as "IS".
	Country string `json:"country,omitempty"`
	// Own is true when the account belongs to the payer.
	Own bool `json:"own,omitempty"`
}
