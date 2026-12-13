package monerium

import (
	"context"
	"errors"
	"net/http"
	"strings"
)

// ibanAlreadyRequestedMessage starts the message of the 400 Monerium sends
// for a profile that already has an IBAN.
const ibanAlreadyRequestedMessage = "IBAN already requested or provisioned"

// IBANRequest is the address and chain [Client.RequestIBAN] requests an IBAN
// for.
type IBANRequest struct {
	// Address is the linked wallet address the IBAN pays out to. It is sent
	// as given.
	Address string
	// Chain is the chain of Address. It is sent exactly as given.
	Chain Chain
}

// IBANRequestOutcome tells how Monerium answered [Client.RequestIBAN].
type IBANRequestOutcome string

// IBAN request outcomes.
const (
	// IBANRequestCreated means Monerium answered with a 2xx other than 202.
	IBANRequestCreated IBANRequestOutcome = "created"
	// IBANRequestPending means Monerium answered 202 Accepted: it is
	// provisioning the IBAN and reports completion through the iban.updated
	// webhook.
	IBANRequestPending IBANRequestOutcome = "pending"
	// IBANRequestNotModified means Monerium answered 304 Not Modified, or
	// 400 with a message starting with "IBAN already requested or
	// provisioned", which is what the sandbox sends: the profile already has
	// an IBAN, so move it to another address or chain with [Client.MoveIBAN]
	// instead of requesting a new one. The 400 is recognised by matching
	// Monerium's message text, so if Monerium changes that text it comes
	// back as an [*APIError] again.
	IBANRequestNotModified IBANRequestOutcome = "notModified"
)

// IBANRequestResult is the result of [Client.RequestIBAN].
type IBANRequestResult struct {
	// Outcome is created, pending (202) or not modified (304, or 400 "IBAN
	// already requested or provisioned").
	Outcome IBANRequestOutcome
}

// requestIBANBody is the POST /ibans request body.
type requestIBANBody struct {
	Address string `json:"address"`
	Chain   Chain  `json:"chain"`
}

// RequestIBAN calls POST /ibans to request an EUR IBAN for the address and
// chain in req. The profile must be approved and the address linked. The
// result's Outcome is [IBANRequestPending] for 202 Accepted, when Monerium is
// provisioning the IBAN and reports completion through the iban.updated
// webhook; [IBANRequestNotModified] for 304 Not Modified, or for a 400 whose
// message starts with "IBAN already requested or provisioned" (what the
// sandbox sends), when the profile already has an IBAN; and
// [IBANRequestCreated] for any other 2xx. The 400 is recognised by matching
// Monerium's message text, so a change to that text on Monerium's side makes
// it an [*APIError] again. RequestIBAN sends req exactly as given and never
// retries the request. Any other non-2xx response returns an [*APIError].
func (c *Client) RequestIBAN(ctx context.Context, req IBANRequest) (IBANRequestResult, error) {
	body := requestIBANBody(req)
	status, err := c.doStatus(ctx, http.MethodPost, "/ibans", nil, body, nil)
	if isNotModified(err) || isIBANAlreadyRequested(err) {
		return IBANRequestResult{Outcome: IBANRequestNotModified}, nil
	}
	if err != nil {
		return IBANRequestResult{}, err
	}
	if status == http.StatusAccepted {
		return IBANRequestResult{Outcome: IBANRequestPending}, nil
	}
	return IBANRequestResult{Outcome: IBANRequestCreated}, nil
}

// isNotModified reports whether err is an [*APIError] for a 304 Not Modified
// response.
func isNotModified(err error) bool {
	var apiErr *APIError
	return errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusNotModified
}

// isIBANAlreadyRequested reports whether err is an [*APIError] for a 400
// whose message says the profile already has an IBAN.
func isIBANAlreadyRequested(err error) bool {
	var apiErr *APIError
	return errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusBadRequest &&
		strings.HasPrefix(apiErr.Message, ibanAlreadyRequestedMessage)
}
