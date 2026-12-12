package monerium

import (
	"context"
	"errors"
	"net/http"
)

// MoveIBANRequest is the address and chain [Client.MoveIBAN] moves an IBAN
// to.
type MoveIBANRequest struct {
	// Address is the linked wallet address incoming EUR is routed to from
	// now on. It is sent as given.
	Address string
	// Chain is the chain of Address. It is sent exactly as given.
	Chain Chain
}

// MoveIBAN calls PATCH /ibans/{iban} to re-route incoming EUR for the IBAN
// to the address and chain in req. The IBAN is normalized with
// [NormalizeIBAN] before it goes in the path, but not validated. MoveIBAN
// returns an error without any network I/O when iban is empty, "." or ".."
// after normalizing, sends req exactly as given, and never retries the
// request. A non-2xx response returns an [*APIError]; a 404 matches
// [ErrNotFound].
func (c *Client) MoveIBAN(ctx context.Context, iban IBAN, req MoveIBANRequest) error {
	path, ok := ibanPath(iban)
	if !ok {
		return errors.New("monerium: MoveIBAN needs an IBAN")
	}
	return c.do(ctx, http.MethodPatch, path, nil, requestIBANBody(req), nil)
}
