package monerium

import (
	"context"
	"net/http"
)

// LinkAddressMessage is the exact message the wallet owner signs, for
// example with personal_sign, to link an address with [Client.LinkAddress]
// or during consent with [AuthCodeOptions]. The SDK never signs it.
const LinkAddressMessage = "I hereby declare that I am the address owner."

// LinkAddressRequest is a wallet address for [Client.LinkAddress] to link.
type LinkAddressRequest struct {
	// Profile is the optional ID of the profile to link the address to. An
	// empty Profile is not sent, and Monerium then uses the authenticated
	// user's profile.
	Profile string
	// Address is the wallet address. It is sent as given.
	Address string
	// Chain is the chain of Address. It is sent exactly as given.
	Chain Chain
	// Signature is the caller's signature of [LinkAddressMessage] by
	// Address. For a Safe (ERC-1271) on-chain signature it is "0x".
	Signature string
}

// LinkAddressResult is the outcome of [Client.LinkAddress].
type LinkAddressResult struct {
	// Pending is false when the address is linked (201 Created). It is true
	// when Monerium accepted the link but is still verifying the signature
	// on-chain (202 Accepted); wait for the address to appear rather than
	// link it again.
	Pending bool
}

// linkAddressBody is the POST /addresses request body.
type linkAddressBody struct {
	Profile   string `json:"profile,omitempty"`
	Address   string `json:"address"`
	Chain     Chain  `json:"chain"`
	Message   string `json:"message"`
	Signature string `json:"signature"`
}

// LinkAddress calls POST /addresses to link the wallet address in req to a
// profile. The caller signs [LinkAddressMessage] with their own wallet and
// passes the signature in req; the SDK always sends LinkAddressMessage as
// the message and never signs anything. A Signature of "0x" requests Safe
// (ERC-1271) on-chain signing. The result's Pending is false when the
// address is linked (201) and true when Monerium accepted the link but is
// still verifying the signature on-chain (202). LinkAddress sends req
// exactly as given and never retries the request. A non-2xx response
// returns an [*APIError].
func (c *Client) LinkAddress(ctx context.Context, req LinkAddressRequest) (LinkAddressResult, error) {
	body := linkAddressBody{
		Profile:   req.Profile,
		Address:   req.Address,
		Chain:     req.Chain,
		Message:   LinkAddressMessage,
		Signature: req.Signature,
	}
	status, err := c.doStatus(ctx, http.MethodPost, "/addresses", nil, body, nil)
	if err != nil {
		return LinkAddressResult{}, err
	}
	return LinkAddressResult{Pending: status == http.StatusAccepted}, nil
}
