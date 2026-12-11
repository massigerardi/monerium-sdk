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
//
// By default a client sends requests through its own *http.Client with a
// 30-second timeout, never one shared with other clients. Pass [WithHTTPClient]
// to use your own client for proxies, custom timeouts or instrumentation; the
// SDK keeps a shallow copy, uses its Transport, Timeout, Jar and
// CheckRedirect as given, and never modifies your client. Requests carry the
// User-Agent monerium-sdk-go/<version>; [WithUserAgent] appends your own
// product token after it.
package monerium
