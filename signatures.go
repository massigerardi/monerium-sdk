package monerium

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"time"
)

// SignatureKind is what a pending signature request is for. The set is open:
// kinds Monerium adds later decode unchanged, so keep a default branch when
// switching on a SignatureKind. The constants reflect the values observed on
// 2026-12-12.
type SignatureKind string

const (
	// SignatureKindLinkAddress is a signature that links a wallet address.
	SignatureKindLinkAddress SignatureKind = "linkAddress"
	// SignatureKindOrder is a signature that places an order.
	SignatureKindOrder SignatureKind = "order"
)

// PendingSignature is a Safe/multisig signature request still waiting for a
// signature.
type PendingSignature struct {
	// ID is the order ID; it is empty unless Kind is SignatureKindOrder.
	ID string `json:"id"`
	// Kind is what the signature is for.
	Kind SignatureKind `json:"kind"`
	// Chain is the chain the signature is for.
	Chain Chain `json:"chain"`
	// Address is the wallet address that must sign.
	Address string `json:"address"`
	// Amount is the order amount, for the order kind only.
	Amount Amount `json:"amount"`
	// Counterpart is the order's counterpart as raw JSON, for the order kind
	// only.
	Counterpart json.RawMessage `json:"counterpart"`
	// Currency is the order currency, for the order kind only.
	Currency Currency `json:"currency"`
	// Message is the message to sign, for the order kind only.
	Message string `json:"message"`
	// CreatedAt is when the signature request was created.
	CreatedAt time.Time `json:"createdAt"`
}

// PendingSignatures is what [Client.ListPendingSignatures] returns.
type PendingSignatures struct {
	// Pending are the signature requests still waiting for a signature.
	Pending []PendingSignature `json:"pending"`
	// Total is Monerium's total count of pending signatures.
	Total int `json:"total"`
}

// ListPendingSignaturesOptions filters the signature requests
// [Client.ListPendingSignatures] returns. A zero-value field does not filter.
type ListPendingSignaturesOptions struct {
	// Address returns only requests for this wallet address.
	Address string
	// Chain returns only requests on this chain.
	Chain Chain
	// Kind returns only requests of this kind.
	Kind SignatureKind
	// Profile returns only requests for this profile ID; Monerium defaults
	// to the user's default profile.
	Profile string
}

// ListPendingSignatures calls GET /signatures and returns the Safe/multisig
// signature requests still waiting for a signature, together with Monerium's
// total count. Pass opts to filter by address, chain, kind and profile; nil
// returns every pending request. The filters are sent exactly as given. A
// non-2xx response returns an [*APIError].
func (c *Client) ListPendingSignatures(ctx context.Context, opts *ListPendingSignaturesOptions) (*PendingSignatures, error) {
	var out PendingSignatures
	if err := c.do(ctx, http.MethodGet, "/signatures", opts.query(), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// query returns the query parameters for opts, or nil when nothing filters.
func (opts *ListPendingSignaturesOptions) query() url.Values {
	if opts == nil {
		return nil
	}
	query := url.Values{}
	if opts.Address != "" {
		query.Set("address", opts.Address)
	}
	if opts.Chain != "" {
		query.Set("chain", string(opts.Chain))
	}
	if opts.Kind != "" {
		query.Set("kind", string(opts.Kind))
	}
	if opts.Profile != "" {
		query.Set("profile", opts.Profile)
	}
	return query
}
