package monerium

import (
	"context"
	"net/http"
)

// AuthMethod is how the client was authenticated, as reported in
// [AuthDetails]. The set is open: methods Monerium adds later decode
// unchanged, so keep a default branch when switching on an AuthMethod. The
// constants reflect the values observed on 2026-12-11.
type AuthMethod string

const (
	// AuthMethodPassword means authentication with a password.
	AuthMethodPassword AuthMethod = "password"
	// AuthMethodResource means authentication with a resource token.
	AuthMethodResource AuthMethod = "resource"
	// AuthMethodJWT means authentication with a JWT.
	AuthMethodJWT AuthMethod = "jwt"
	// AuthMethodAPIKey means authentication with an API key.
	AuthMethodAPIKey AuthMethod = "apikey"
	// AuthMethodBearer means authentication with an OAuth bearer token.
	AuthMethodBearer AuthMethod = "bearer"
)

// Role is a role the authenticated user or partner holds. The set is open:
// roles Monerium adds later decode unchanged, so keep a default branch when
// switching on a Role. The constants reflect the values observed on
// 2026-12-11.
type Role string

const (
	// RoleAdmin is the administrator role.
	RoleAdmin Role = "admin"
)

// AuthContext describes who the client is authenticated as (a partner, or a
// user for a [Client.ForUser] client) and the profiles it can access.
type AuthContext struct {
	// UserID is the ID of the authenticated user or partner.
	UserID string `json:"userId"`
	// Email is the email address of the account.
	Email string `json:"email"`
	// Name is the user name or alias.
	Name string `json:"name"`
	// Roles are the roles the account holds.
	Roles []Role `json:"roles"`
	// Auth describes how the client was authenticated.
	Auth AuthDetails `json:"auth"`
	// DefaultProfile is the ID of the profile that calls act on when no
	// profile is given.
	DefaultProfile string `json:"defaultProfile"`
	// Profiles are the profiles the account can access.
	Profiles []ProfileSummary `json:"profiles"`
}

// AuthDetails describes how the client was authenticated.
type AuthDetails struct {
	// Method is the authentication method.
	Method AuthMethod `json:"method"`
	// Subject is the identifier used to authenticate: the partner ID for a
	// partner, and the OAuth client ID for a user acting through OAuth.
	Subject string `json:"subject"`
	// Verified reports whether the account's email address is confirmed.
	Verified bool `json:"verified"`
}

// ProfileSummary is a short description of a profile the client can access.
type ProfileSummary struct {
	// ID is the profile ID.
	ID string `json:"id"`
	// Kind is whether the profile is personal or corporate.
	Kind ProfileKind `json:"kind"`
	// Name is the name of the person or company the profile belongs to.
	Name string `json:"name"`
	// State is the profile's onboarding state.
	State ProfileState `json:"state"`
	// Meta explains the profile's state, for example why it was closed.
	Meta ProfileMeta `json:"meta"`
}

// AuthContext calls GET /auth/context and returns who the client is
// authenticated as, its default profile and the profiles it can access.
//
// It works the same for partner clients ([WithCredentials]), clients with a
// [WithTokenSource] source and [Client.ForUser] clients, so it is a cheap way
// to check that credentials work. A non-2xx response returns an [*APIError].
func (c *Client) AuthContext(ctx context.Context) (*AuthContext, error) {
	var out AuthContext
	if err := c.do(ctx, http.MethodGet, "/auth/context", nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
