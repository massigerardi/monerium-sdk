package monerium

import (
	"encoding/json"
	"time"
)

// Order is a Monerium order, as returned by [Client.PlaceOrder],
// [Client.ListOrders] and [Client.GetOrder].
type Order struct {
	// ID is the order's UUID.
	ID string `json:"id"`
	// Kind is whether the order is a redeem or an issue.
	Kind OrderKind `json:"kind"`
	// Profile is the ID of the profile the order belongs to.
	Profile string `json:"profile"`
	// Address is the wallet address the order is for.
	Address string `json:"address"`
	// Chain is the chain of Address.
	Chain Chain `json:"chain"`
	// Currency is the currency of the order.
	Currency Currency `json:"currency"`
	// Amount is the order amount.
	Amount Amount `json:"amount"`
	// Counterpart is the other side of the order.
	Counterpart Counterpart `json:"counterpart"`
	// Memo is the payment reference.
	Memo string `json:"memo"`
	// ReferenceNumber is the reference number, empty when absent.
	ReferenceNumber string `json:"referenceNumber"`
	// State is the processing state of the order.
	State OrderState `json:"state"`
	// Meta holds the order's timestamps and processing details.
	Meta OrderMeta `json:"meta"`
}

// OrderMeta holds the timestamps and processing details of an [Order].
type OrderMeta struct {
	// PlacedAt is when the order was placed. It decodes from an RFC 3339
	// timestamp or a date-only value such as "2024-07-12" (midnight UTC); a
	// missing, null, empty or unparseable value gives the zero time.
	PlacedAt time.Time `json:"placedAt"`
	// ProcessedAt is when the order was processed. It decodes like PlacedAt,
	// and is zero when absent.
	ProcessedAt time.Time `json:"processedAt"`
	// RejectedReason is why the order was rejected, empty when absent.
	RejectedReason string `json:"rejectedReason"`
	// SupportingDocumentID is the ID of the [File] supporting the order,
	// empty when absent.
	SupportingDocumentID string `json:"supportingDocumentId"`
	// TxHashes are the hashes of the order's on-chain transactions.
	TxHashes []string `json:"txHashes"`
}

// UnmarshalJSON decodes order metadata, accepting each timestamp as an RFC
// 3339 timestamp or a date-only value. A timestamp that does not parse gives
// the zero time rather than an error, so a placed order always decodes with
// its ID. Metadata that is not a JSON object returns an error.
func (m *OrderMeta) UnmarshalJSON(data []byte) error {
	var raw struct {
		PlacedAt             json.RawMessage `json:"placedAt"`
		ProcessedAt          json.RawMessage `json:"processedAt"`
		RejectedReason       string          `json:"rejectedReason"`
		SupportingDocumentID string          `json:"supportingDocumentId"`
		TxHashes             []string        `json:"txHashes"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	*m = OrderMeta{
		PlacedAt:             parseDate(raw.PlacedAt),
		ProcessedAt:          parseDate(raw.ProcessedAt),
		RejectedReason:       raw.RejectedReason,
		SupportingDocumentID: raw.SupportingDocumentID,
		TxHashes:             raw.TxHashes,
	}
	return nil
}
