package monerium

import (
	"context"
	"errors"
	"net/http"
	"net/url"
)

// IBANDetails is an IBAN Monerium issued for a profile, with the address and
// chain incoming EUR is routed to.
type IBANDetails struct {
	// IBAN is the IBAN as Monerium sent it, not normalized.
	IBAN IBAN `json:"iban"`
	// Name is the IBAN owner's name, a person or a company.
	Name string `json:"name"`
	// BIC is the BIC of the bank holding the IBAN.
	BIC string `json:"bic"`
	// Profile is the ID of the profile that owns the IBAN.
	Profile string `json:"profile"`
	// Address is the wallet address incoming EUR is routed to.
	Address string `json:"address"`
	// Chain is the chain of Address.
	Chain Chain `json:"chain"`
	// State is the IBAN's state.
	State IBANState `json:"state"`
}

// ListIBANsOptions filters the IBANs [Client.ListIBANs] returns. A
// zero-value field does not filter.
type ListIBANsOptions struct {
	// Profile returns only IBANs of this profile ID.
	Profile string
	// Chain returns only IBANs connected to this chain.
	Chain Chain
}

// ibanList is the GET /ibans response.
type ibanList struct {
	IBANs []IBANDetails `json:"ibans"`
}

// ListIBANs calls GET /ibans and returns the IBANs the client can access.
// Pass opts to filter by profile and chain; nil returns every IBAN. The
// filters are sent exactly as given. A non-2xx response returns an
// [*APIError].
func (c *Client) ListIBANs(ctx context.Context, opts *ListIBANsOptions) ([]IBANDetails, error) {
	var out ibanList
	if err := c.do(ctx, http.MethodGet, "/ibans", opts.query(), nil, &out); err != nil {
		return nil, err
	}
	return out.IBANs, nil
}

// query returns the query parameters for opts, or nil when nothing filters.
func (opts *ListIBANsOptions) query() url.Values {
	if opts == nil {
		return nil
	}
	query := url.Values{}
	if opts.Profile != "" {
		query.Set("profile", opts.Profile)
	}
	if opts.Chain != "" {
		query.Set("chain", string(opts.Chain))
	}
	return query
}

// GetIBAN calls GET /ibans/{iban} and returns the IBAN's details. The IBAN
// is normalized with [NormalizeIBAN] before it goes in the path, but not
// validated. GetIBAN returns an error without any network I/O when iban is
// empty, "." or ".." after normalizing. A non-2xx response returns an
// [*APIError]; a 404 matches [ErrNotFound].
func (c *Client) GetIBAN(ctx context.Context, iban IBAN) (*IBANDetails, error) {
	path, ok := ibanPath(iban)
	if !ok {
		return nil, errors.New("monerium: GetIBAN needs an IBAN")
	}
	var out IBANDetails
	if err := c.do(ctx, http.MethodGet, path, nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ibanPath returns the /ibans/{iban} path for iban, normalized with
// [NormalizeIBAN] and escaped. It reports false when the normalized IBAN is
// empty, "." or "..".
func ibanPath(iban IBAN) (string, bool) {
	segment, ok := pathSegment(string(NormalizeIBAN(string(iban))))
	if !ok {
		return "", false
	}
	return "/ibans/" + segment, true
}
