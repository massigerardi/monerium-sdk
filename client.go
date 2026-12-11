package monerium

// tokenPath is the OAuth token endpoint, relative to the base URL.
const tokenPath = "/auth/token"

// Client is a Monerium API client. Its configuration is fixed at creation,
// and it is safe for concurrent use.
type Client struct {
	baseURL  string
	tokenURL string
}

// NewClient returns a client for env, configured by opts.
//
// env is required: pass [Sandbox], [Production] or a custom absolute base
// URL. It must use https, except for loopback hosts, and must not contain
// user info, a query string or a fragment. The token URL is derived from env.
// NewClient does no network I/O.
func NewClient(env Environment, opts ...Option) (*Client, error) {
	baseURL, err := normalizeEnvironment(env)
	if err != nil {
		return nil, err
	}
	var cfg clientConfig
	if err := applyOptions(&cfg, opts); err != nil {
		return nil, err
	}
	return &Client{baseURL: baseURL, tokenURL: baseURL + tokenPath}, nil
}
