package monerium

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"
)

// CloseProfileRequest says why [Client.CloseProfile] closes a profile.
type CloseProfileRequest struct {
	// ReasonCode is why the profile is closed. Monerium requires it.
	ReasonCode ProfileReasonCode
	// Reason is optional free text of at least 5 characters explaining the
	// close. Monerium requires it when ReasonCode is
	// [ProfileReasonCodeOther]. An empty Reason is not sent.
	Reason string
}

// closeProfileBody is the PATCH /profiles/{profile}/state request body.
type closeProfileBody struct {
	State      ProfileState      `json:"state"`
	ReasonCode ProfileReasonCode `json:"reasonCode"`
	Reason     string            `json:"reason,omitempty"`
}

// CloseProfile calls PATCH /profiles/{profileID}/state to close the profile
// for the reason in req. It is a whitelabel (partner) endpoint. Monerium
// accepts the request asynchronously (202 Accepted): the profile's state
// becomes closed ([ProfileStateClosed]), and Monerium also closes the
// profile's IBANs asynchronously. A profile that is already closed, or that
// has pending orders, returns an [*APIError] whose StatusCode is 409
// ([net/http.StatusConflict]). CloseProfile returns an error without any
// network I/O when profileID is empty, sends req exactly as given, and never
// retries the request. A non-2xx response returns an [*APIError].
func (c *Client) CloseProfile(ctx context.Context, profileID string, req CloseProfileRequest) error {
	if strings.TrimSpace(profileID) == "" {
		return errors.New("monerium: CloseProfile needs a profile ID")
	}
	body := closeProfileBody{State: ProfileStateClosed, ReasonCode: req.ReasonCode, Reason: req.Reason}
	return c.do(ctx, http.MethodPatch, "/profiles/"+url.PathEscape(profileID)+"/state", nil, body, nil)
}
