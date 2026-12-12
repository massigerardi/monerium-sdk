package monerium

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/http"
)

// PlaceOrderResult is the outcome of [Client.PlaceOrder].
type PlaceOrderResult struct {
	// ID is the order ID that was sent: the caller's PlaceOrderRequest.ID,
	// or the UUIDv4 generated for it. It is set even when PlaceOrder
	// returns an error, so the order can be looked up by ID.
	ID string
	// Pending is true when Monerium answered 202 Accepted: it accepted the
	// order, but the order is waiting for a Safe/multisig signature and no
	// order body came back.
	Pending bool
	// Order is the placed order for any 2xx other than 202. It is nil when
	// Pending is true, DecodeError is set or an error is returned.
	Order *Order
	// DecodeError is set when Monerium answered a 2xx other than 202 but
	// its body could not be read or decoded as an [Order]. The order was
	// placed all the same: PlaceOrder returns a nil error, and Order is nil.
	// Look the order up by ID instead of placing it again.
	DecodeError error
}

// PlaceOrder calls POST /orders to place the order in req, built with
// [RedeemOrder.Request], [CrossChainOrder.Request] or [IssueOrder.Request].
//
// Every order is sent with an ID: req.ID as given when it is not empty, or
// a random UUIDv4 otherwise. The result's ID carries that ID even when
// PlaceOrder returns an error.
//
// The result's Order is the placed order (200). Pending is true and Order
// is nil when Monerium answered 202 Accepted: the order has no body yet and
// waits for its Safe/multisig signature. Find it among
// [Client.ListPendingSignatures], whose ID is the order ID, or through the
// order webhooks; do not place it again. A 202 body is not used, so one that
// does not decode is ignored.
//
// Any 2xx means the order was placed, so PlaceOrder never returns an error
// for one. When the body of a 2xx other than 202 cannot be read or decoded,
// PlaceOrder returns a nil error with Order nil and the result's DecodeError
// set. Timestamps in the order's meta never fail the decode: see
// [OrderMeta].
//
// The request is sent exactly once and never retried. The API has no
// idempotency key, so after a timeout, transport error or 5xx response,
// look the order up by its ID (GET /orders/{id}) before placing it again.
// A non-2xx response returns an [*APIError].
//
// PlaceOrder validates nothing. [RedeemOrder], [CrossChainOrder] and
// [IssueOrder.Request] validate nothing either. [RedeemOrder] and
// [CrossChainOrder] embed the amount, address and IBAN verbatim in the
// message the user signs, so validate them before building the message and
// showing it to the user for signing: for example the amount with
// [ParseAmount] (plus your own limits), the IBAN with [IBAN.Valid], and that
// the address is the user's linked wallet address.
func (c *Client) PlaceOrder(ctx context.Context, req PlaceOrderRequest) (PlaceOrderResult, error) {
	if req.ID == "" {
		id, err := newOrderID()
		if err != nil {
			return PlaceOrderResult{}, fmt.Errorf("monerium: PlaceOrder: generate order ID: %w", err)
		}
		req.ID = id
	}
	var order Order
	status, err := c.doStatus(ctx, http.MethodPost, "/orders", nil, req, &order)
	switch {
	case status == 0:
		return PlaceOrderResult{ID: req.ID}, err
	case status == http.StatusAccepted:
		return PlaceOrderResult{ID: req.ID, Pending: true}, nil
	case err != nil:
		return PlaceOrderResult{ID: req.ID, DecodeError: err}, nil
	}
	return PlaceOrderResult{ID: req.ID, Order: &order}, nil
}

// newOrderID returns a random UUIDv4 read from crypto/rand, formatted as
// lowercase 8-4-4-4-12 hex.
func newOrderID() (string, error) {
	var random [16]byte
	if _, err := rand.Read(random[:]); err != nil {
		return "", err
	}
	random[6] = random[6]&0x0f | 0x40 // version 4
	random[8] = random[8]&0x3f | 0x80 // variant 10
	digits := hex.EncodeToString(random[:])
	return digits[0:8] + "-" + digits[8:12] + "-" + digits[12:16] + "-" + digits[16:20] + "-" + digits[20:32], nil
}
