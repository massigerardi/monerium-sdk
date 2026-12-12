package monerium

import (
	"context"
	"errors"
	"net/http"
	"time"
)

// PaymentDirection is the direction of a payment's funds relative to the
// Monerium account. The set is open: directions Monerium adds later decode
// unchanged, so keep a default branch when switching on a PaymentDirection.
// The constants reflect the values observed on 2026-12-12.
type PaymentDirection string

const (
	// PaymentDirectionIn is a payment whose funds were received into the
	// account.
	PaymentDirectionIn PaymentDirection = "in"
	// PaymentDirectionOut is a payment whose funds were sent from the
	// account.
	PaymentDirectionOut PaymentDirection = "out"
)

// PaymentType is the payment scheme the payment provider assigned to a
// payment. The set is open: types Monerium adds later decode unchanged, so
// keep a default branch when switching on a PaymentType. The constants
// reflect the values observed on 2026-12-12.
type PaymentType string

const (
	// PaymentTypeInternal is a payment between accounts held at the same
	// financial institution.
	PaymentTypeInternal PaymentType = "INTERNAL"
	// PaymentTypeInstant is a SEPA Instant Credit Transfer.
	PaymentTypeInstant PaymentType = "INST"
	// PaymentTypeTIPS is a TARGET Instant Payment.
	PaymentTypeTIPS PaymentType = "TIPS"
	// PaymentTypeTARGET2 is a payment received through TARGET2.
	PaymentTypeTARGET2 PaymentType = "TARGET2"
	// PaymentTypeSEPA is a SEPA Credit Transfer.
	PaymentTypeSEPA PaymentType = "SEPA"
	// PaymentTypeSWIFT is an international payment via the SWIFT network.
	PaymentTypeSWIFT PaymentType = "SWIFT"
)

// Payment is a payment Monerium processed for an order, such as the SEPA
// payout of a redeem order or its refund.
type Payment struct {
	// ID is the payment's UUID.
	ID string `json:"id"`
	// OrderID is the UUID of the order the payment belongs to.
	OrderID string `json:"orderId"`
	// Direction is whether the funds were received into or sent from the
	// Monerium account.
	Direction PaymentDirection `json:"direction"`
	// Currency is the currency of the payment.
	Currency Currency `json:"currency"`
	// Amount is the payment amount.
	Amount Amount `json:"amount"`
	// Counterpart is the other side of the payment.
	Counterpart Counterpart `json:"counterpart"`
	// Memo is the payment reference.
	Memo string `json:"memo"`
	// ReferenceNumber is the structured SEPA reference.
	ReferenceNumber string `json:"referenceNumber"`
	// Reference is the Account Servicer Reference Monerium assigned to
	// identify the payment.
	Reference string `json:"reference"`
	// Type is the payment scheme, such as [PaymentTypeSEPA].
	Type PaymentType `json:"type"`
	// UETR is the Unique End-to-end Transaction Reference that tracks an
	// international wire transfer across the SWIFT network.
	UETR string `json:"uetr"`
	// InstructionID is the Instruction Identification the sending party
	// assigned to the payment.
	InstructionID string `json:"instructionId"`
	// Meta holds when the payment was processed.
	Meta PaymentMeta `json:"meta"`
}

// PaymentMeta is the metadata of a [Payment].
type PaymentMeta struct {
	// ProcessedAt is when the payment was processed. It is zero until the
	// payment is processed.
	ProcessedAt time.Time `json:"processedAt"`
}

// OrderPayments is what [Client.ListOrderPayments] returns.
type OrderPayments struct {
	// Payments are the payments Monerium processed for the order.
	Payments []Payment `json:"payments"`
	// Total is Monerium's total count of payments for the order.
	Total int `json:"total"`
}

// ListOrderPayments calls GET /orders/{orderId}/payments and returns the
// payments Monerium processed for the order, together with the total count.
// An order can have several payments, such as a rejected or refunded one;
// cross-chain orders and transfers between Monerium accounts have none. The
// ID is sent exactly as given. ListOrderPayments returns an error without
// any network I/O when orderID is empty, "." or "..". A non-2xx response
// returns an [*APIError]; a 404 matches [ErrNotFound].
func (c *Client) ListOrderPayments(ctx context.Context, orderID string) (*OrderPayments, error) {
	segment, ok := pathSegment(orderID)
	if !ok {
		return nil, errors.New("monerium: ListOrderPayments needs an order ID")
	}
	var out OrderPayments
	if err := c.do(ctx, http.MethodGet, "/orders/"+segment+"/payments", nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
