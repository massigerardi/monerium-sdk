package monerium

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"
)

// Address is a wallet address linked to a Monerium profile.
type Address struct {
	// Profile is the ID of the profile that owns the address.
	Profile string `json:"profile"`
	// Address is the wallet address as Monerium returns it.
	Address string `json:"address"`
	// Chains are the chains the address is linked on.
	Chains []Chain `json:"chains"`
}

// ListAddressesOptions filters the addresses [Client.ListAddresses] returns.
// A zero-value field does not filter.
type ListAddressesOptions struct {
	// Profile returns only addresses owned by this profile ID.
	Profile string
	// Chain returns only addresses linked on this chain.
	Chain Chain
}

// addressList is the GET /addresses response.
type addressList struct {
	Addresses []Address `json:"addresses"`
}

// ListAddresses calls GET /addresses and returns the linked addresses the
// client can access. Pass opts to filter by profile and chain; nil returns
// every address. The filters are sent exactly as given. A non-2xx response
// returns an [*APIError].
func (c *Client) ListAddresses(ctx context.Context, opts *ListAddressesOptions) ([]Address, error) {
	var out addressList
	if err := c.do(ctx, http.MethodGet, "/addresses", opts.query(), nil, &out); err != nil {
		return nil, err
	}
	return out.Addresses, nil
}

// query returns the query parameters for opts, or nil when nothing filters.
func (opts *ListAddressesOptions) query() url.Values {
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

// GetAddress calls GET /addresses/{address} and returns the linked address.
// The address is sent exactly as given. GetAddress returns an error without
// any network I/O when address is empty. A non-2xx response returns an
// [*APIError].
func (c *Client) GetAddress(ctx context.Context, address string) (*Address, error) {
	if strings.TrimSpace(address) == "" {
		return nil, errors.New("monerium: GetAddress needs an address")
	}
	var out Address
	if err := c.do(ctx, http.MethodGet, "/addresses/"+url.PathEscape(address), nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
