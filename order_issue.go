package monerium

import (
	"context"
	"errors"
	"net/http"
)

// IssueOrder is a Beta issue order: it mints tokens to Address for a
// payment the application received from the payer outside Monerium.
// [IssueOrder.Request] builds its POST /orders body.
//
// An issue order needs the order.create.issue scope on the application,
// which Monerium grants, and has no message or signature. Address must be
// linked to a profile with approved KYC. Monerium does not process the
// order until [Client.AddOrderPayment] adds its payment.
type IssueOrder struct {
	// Address is the linked wallet address the tokens are minted to. It is
	// sent as given.
	Address string
	// Chain is the chain of Address. It is sent exactly as given.
	Chain Chain
	// Currency is the currency to issue. It is sent as given.
	Currency Currency
	// Amount is the amount to issue. It is sent exactly as given.
	Amount Amount
	// IBAN is the payer's IBAN. It is normalized with [NormalizeIBAN] in the
	// body.
	IBAN IBAN
	// Details describes who the payer is.
	Details CounterpartDetails
	// Memo is the optional payment reference; it is omitted from the body
	// when empty.
	Memo string
	// ReferenceNumber is the optional reference number; it is omitted from
	// the body when empty.
	ReferenceNumber string
	// SupportingDocumentID is the optional ID of an uploaded [File]
	// supporting the order; it is omitted from the body when empty.
	SupportingDocumentID string
}

// Request returns the POST /orders body for o, with the payer's normalized
// IBAN and Details as the counterpart. The body has no message or
// signature: the application's order.create.issue scope authorizes the
// order. Request validates nothing and never fails; Monerium rejects bad
// values when the order is placed.
func (o IssueOrder) Request() PlaceOrderRequest {
	return PlaceOrderRequest{
		Kind:     OrderKindIssue,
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
		Memo:                 o.Memo,
		ReferenceNumber:      o.ReferenceNumber,
		SupportingDocumentID: o.SupportingDocumentID,
	}
}

// AddOrderPaymentRequest is the POST /orders/{orderId}/payments request
// body.
type AddOrderPaymentRequest struct {
	// ExternalID is the application's own identifier for the payment. It
	// must be a UUID.
	ExternalID string `json:"externalId"`
	// Amount is the payment amount. It must match the order's amount.
	Amount Amount `json:"amount"`
	// Currency is the payment currency. It must match the order's currency.
	Currency Currency `json:"currency"`
}

// AddOrderPayment (Beta) calls POST /orders/{orderId}/payments to confirm
// that the application received the payment for an issue order placed with
// [IssueOrder], after which Monerium processes the order and mints the
// tokens. It returns the updated order.
//
// It works only for issue orders, needs the order.create.issue scope, and
// only the application that placed the order can call it. req is sent
// exactly as given, and the request is sent once and never retried.
//
// A payment can be added only once per order. Monerium answers a second
// one, a non-issue order, an unknown order or an amount or currency that
// does not match the order with a 400, which matches [ErrValidation]. A
// missing scope returns an [*APIError] with StatusCode 403. AddOrderPayment
// returns an error without any network I/O when orderID is blank, "." or
// "..".
func (c *Client) AddOrderPayment(ctx context.Context, orderID string, req AddOrderPaymentRequest) (*Order, error) {
	segment, ok := pathSegment(orderID)
	if !ok {
		return nil, errors.New("monerium: AddOrderPayment needs an order ID")
	}
	var out Order
	if err := c.do(ctx, http.MethodPost, "/orders/"+segment+"/payments", nil, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
