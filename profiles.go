package monerium

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"
)

// ListProfilesOptions filters the profiles [Client.ListProfiles] returns. A
// zero-value field does not filter.
type ListProfilesOptions struct {
	// State returns only profiles in this state.
	State ProfileState
	// Kind returns only profiles of this kind.
	Kind ProfileKind
}

// profileList is the GET /profiles response.
type profileList struct {
	Profiles []ProfileSummary `json:"profiles"`
}

// ListProfiles calls GET /profiles and returns the profiles the client can
// access. Pass opts to filter by state and kind; nil returns every profile.
// The filters are sent exactly as given. A non-2xx response returns an
// [*APIError].
func (c *Client) ListProfiles(ctx context.Context, opts *ListProfilesOptions) ([]ProfileSummary, error) {
	var out profileList
	if err := c.do(ctx, http.MethodGet, "/profiles", opts.query(), nil, &out); err != nil {
		return nil, err
	}
	return out.Profiles, nil
}

// query returns the query parameters for opts, or nil when nothing filters.
func (opts *ListProfilesOptions) query() url.Values {
	if opts == nil {
		return nil
	}
	query := url.Values{}
	if opts.State != "" {
		query.Set("state", string(opts.State))
	}
	if opts.Kind != "" {
		query.Set("kind", string(opts.Kind))
	}
	return query
}

// GetProfile calls GET /profiles/{profileID} and returns the profile. Its
// Kind says whether it is personal or corporate. GetProfile returns an error
// without any network I/O when profileID is empty. A non-2xx response
// returns an [*APIError].
func (c *Client) GetProfile(ctx context.Context, profileID string) (*Profile, error) {
	if strings.TrimSpace(profileID) == "" {
		return nil, errors.New("monerium: GetProfile needs a profile ID")
	}
	var out Profile
	if err := c.do(ctx, http.MethodGet, "/profiles/"+url.PathEscape(profileID), nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
