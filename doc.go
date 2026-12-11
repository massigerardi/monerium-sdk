// Package monerium is a Go client for the Monerium v2 API.
//
// Create a client with [NewClient]. The environment is a required argument
// and has no default, so a client never talks to production by accident:
//
//	client, err := monerium.NewClient(monerium.Sandbox)
//
// Use [Sandbox] for https://api.monerium.dev and [Production] for
// https://api.monerium.app. Any other absolute base URL is accepted as a
// custom environment, for example a proxy or an [net/http/httptest] server
// in tests. A custom base URL must use https; plain http is only accepted
// for loopback hosts (localhost, 127.0.0.1, ::1). Trailing slashes are
// trimmed and a path prefix is kept.
//
// The OAuth token URL is always derived from the environment as
// base URL + "/auth/token" and cannot be configured on its own, so
// credentials are only ever sent to the environment's host.
package monerium
