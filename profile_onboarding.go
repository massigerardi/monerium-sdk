package monerium

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
)

// shareKYCProvider is the only KYC provider Monerium accepts on
// POST /profiles/{profile}/share.
const shareKYCProvider = "sumsub"

// ShareProfileKYCRequest is the Sumsub applicant whose KYC data
// [Client.ShareProfileKYC] shares with Monerium.
type ShareProfileKYCRequest struct {
	// Kind is whether the applicant is a person or a company. It is sent as
	// given, as the body key that holds Token. It must not be blank or
	// "provider", the body key of the KYC provider.
	Kind ProfileKind
	// Token is the Sumsub applicant token. It is a credential: it is sent to
	// Monerium but replaced by [REDACTED] when the request is printed or
	// logged, and left out of encoding/json output. Decoding JSON ignores it.
	Token string `json:"-"`
}

// shareKYCToken is the token object of the POST /profiles/{profile}/share
// request body.
type shareKYCToken struct {
	Token string `json:"token"`
}

// UpdateProfileDetailsRequest holds the details [Client.UpdateProfileDetails]
// submits. Set exactly one of the two fields.
type UpdateProfileDetailsRequest struct {
	// Personal is the person's details as raw JSON following Monerium's
	// PersonalDetails schema plus idDocument. The SDK does not validate it.
	Personal json.RawMessage `json:"personal,omitempty"`
	// Corporate is the company's details as raw JSON following Monerium's
	// CorporateDetails schema. The SDK does not validate it.
	Corporate json.RawMessage `json:"corporate,omitempty"`
}

// UpdateProfileFormRequest holds the onboarding form [Client.UpdateProfileForm]
// submits. Set exactly one of the two fields.
type UpdateProfileFormRequest struct {
	// Personal is the form of a personal profile.
	Personal *PersonalForm `json:"personal,omitempty"`
	// Corporate is the form of a corporate profile.
	Corporate *CorporateForm `json:"corporate,omitempty"`
}

// UpdateProfileVerificationsRequest holds the verifications
// [Client.UpdateProfileVerifications] submits. Set exactly one of the two
// fields.
type UpdateProfileVerificationsRequest struct {
	// Personal are the verifications of a personal profile.
	Personal []VerificationUpdate `json:"personal,omitempty"`
	// Corporate are the verifications of a corporate profile.
	Corporate []VerificationUpdate `json:"corporate,omitempty"`
}

// VerificationUpdate is one verification submitted with
// [Client.UpdateProfileVerifications].
type VerificationUpdate struct {
	// Kind is the verification the documents are for.
	Kind VerificationKind `json:"kind"`
	// PersonID is only for corporate person-scoped verifications: the
	// representative, director or beneficial owner they are about. An empty
	// PersonID is not sent.
	PersonID string `json:"personId,omitempty"`
	// Documents are the uploaded files that support the verification. Empty
	// Documents are not sent.
	Documents []VerificationDocument `json:"documents,omitempty"`
}

// VerificationDocument is one uploaded file in a [VerificationUpdate].
type VerificationDocument struct {
	// Kind is what the document is. An empty Kind is not sent.
	Kind DocumentKind `json:"kind,omitempty"`
	// FileID is the ID returned by the file upload (POST /files,
	// [Client.UploadFile]).
	FileID string `json:"fileId"`
	// Side is the side of the document the file shows. An empty Side is not
	// sent.
	Side DocumentSide `json:"side,omitempty"`
}

// ShareProfileKYC calls POST /profiles/{profileID}/share to share the Sumsub
// applicant in req with Monerium, which fills the profile's details and
// verifications from it. The provider is always Sumsub. It is a whitelabel
// (partner) endpoint. Monerium accepts the request asynchronously (202
// Accepted) and reports progress through the profile.updated webhook.
// Corporate sharing must be enabled for the partner; otherwise Monerium
// returns an [*APIError] whose StatusCode is 403. Sumsub does not supply the
// corporate form, so it still has to be sent with [Client.UpdateProfileForm].
// ShareProfileKYC returns an error without any network I/O when profileID is
// empty, "." or "..", or when req.Kind is blank or "provider"; any other Kind
// is sent as given. It never retries the request. A non-2xx response returns
// an [*APIError].
func (c *Client) ShareProfileKYC(ctx context.Context, profileID string, req ShareProfileKYCRequest) error {
	path, ok := profilePath(profileID, "share")
	if !ok {
		return errors.New("monerium: ShareProfileKYC needs a profile ID")
	}
	if strings.TrimSpace(string(req.Kind)) == "" {
		return errors.New("monerium: ShareProfileKYC needs a profile kind")
	}
	if req.Kind == "provider" {
		return errors.New(`monerium: ShareProfileKYC: kind "provider" is the provider key, not a profile kind`)
	}
	body := map[string]any{string(req.Kind): shareKYCToken{Token: req.Token}}
	body["provider"] = shareKYCProvider
	return c.do(ctx, http.MethodPost, path, nil, body, nil)
}

// UpdateProfileDetails calls PATCH /profiles/{profileID}/details to submit
// the profile's details. It is for the KYC-reliance model only; otherwise use
// [Client.ShareProfileKYC] with Sumsub instead. The details are raw JSON
// sent as given (see [UpdateProfileDetailsRequest]); invalid JSON returns an
// error before any network I/O. It is a whitelabel (partner) endpoint.
// Monerium accepts the request asynchronously (202 Accepted) and reports
// progress through the profile.updated webhook. Details that are already
// approved return an [*APIError] whose StatusCode is 409
// ([net/http.StatusConflict]). UpdateProfileDetails returns an error without
// any network I/O when profileID is empty, "." or "..", and never retries the
// request. A non-2xx response returns an [*APIError].
func (c *Client) UpdateProfileDetails(ctx context.Context, profileID string, req UpdateProfileDetailsRequest) error {
	path, ok := profilePath(profileID, "details")
	if !ok {
		return errors.New("monerium: UpdateProfileDetails needs a profile ID")
	}
	return c.do(ctx, http.MethodPatch, path, nil, req, nil)
}

// UpdateProfileForm calls PATCH /profiles/{profileID}/form to submit the
// onboarding form, the risk data every profile needs. The SDK sends req as
// given and does not validate its codes. It is a whitelabel (partner)
// endpoint. Monerium accepts the request asynchronously (202 Accepted) and
// reports progress through the profile.updated webhook. A form that is
// already approved returns an [*APIError] whose StatusCode is 409
// ([net/http.StatusConflict]). UpdateProfileForm returns an error without any
// network I/O when profileID is empty, "." or "..", and never retries the
// request. A non-2xx response returns an [*APIError].
func (c *Client) UpdateProfileForm(ctx context.Context, profileID string, req UpdateProfileFormRequest) error {
	path, ok := profilePath(profileID, "form")
	if !ok {
		return errors.New("monerium: UpdateProfileForm needs a profile ID")
	}
	return c.do(ctx, http.MethodPatch, path, nil, req, nil)
}

// UpdateProfileVerifications calls PATCH /profiles/{profileID}/verifications
// to submit the documents of the profile's verifications. Only the
// verifications sent are updated. Every partner submits the
// [VerificationKindSourceOfFunds] verification here. Read the profile's
// current verifications with [Client.GetProfile] (Profile.Verifications). It
// is a whitelabel (partner) endpoint. Monerium accepts the request
// asynchronously (202 Accepted) and reports progress through the
// profile.updated webhook. Verifications that are already approved return an
// [*APIError] whose StatusCode is 409 ([net/http.StatusConflict]).
// UpdateProfileVerifications returns an error without any network I/O when
// profileID is empty, "." or "..", and never retries the request. A non-2xx
// response returns an [*APIError].
func (c *Client) UpdateProfileVerifications(ctx context.Context, profileID string, req UpdateProfileVerificationsRequest) error {
	path, ok := profilePath(profileID, "verifications")
	if !ok {
		return errors.New("monerium: UpdateProfileVerifications needs a profile ID")
	}
	return c.do(ctx, http.MethodPatch, path, nil, req, nil)
}

// profilePath returns the path of the sub-resource of the profile with
// profileID, escaping the ID. It reports false when profileID is empty, "."
// or "..".
func profilePath(profileID, resource string) (string, bool) {
	segment, ok := pathSegment(profileID)
	if !ok {
		return "", false
	}
	return "/profiles/" + segment + "/" + resource, true
}
