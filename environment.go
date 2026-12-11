package monerium

import (
	"errors"
	"net"
	"net/url"
	"strings"
)

// Environment is the base URL of the Monerium API a [Client] talks to.
// Use [Sandbox] or [Production], or convert any other absolute base URL,
// such as an httptest server URL, with Environment(url).
type Environment string

const (
	// Sandbox is the Monerium sandbox API, for testing with test money.
	Sandbox Environment = "https://api.monerium.dev"
	// Production is the live Monerium API, which moves real money.
	Production Environment = "https://api.monerium.app"
)

// normalizeEnvironment validates env and returns it as a base URL without
// trailing slashes. Errors never echo env, so user info cannot leak.
func normalizeEnvironment(env Environment) (string, error) {
	if env == "" {
		return "", errors.New("monerium: environment is required")
	}
	u, err := url.Parse(string(env))
	if err != nil {
		return "", errors.New("monerium: environment is not a valid URL")
	}
	if err := validateEnvironmentURL(u); err != nil {
		return "", err
	}
	return u.Scheme + "://" + u.Host + strings.TrimRight(u.EscapedPath(), "/"), nil
}

// validateEnvironmentURL rejects URLs that cannot serve as an API root.
func validateEnvironmentURL(u *url.URL) error {
	switch {
	case u.Scheme == "" || u.Hostname() == "":
		return errors.New("monerium: environment must be an absolute URL with a scheme and host")
	case u.User != nil:
		return errors.New("monerium: environment must not contain user info")
	case u.RawQuery != "" || u.ForceQuery:
		return errors.New("monerium: environment must not contain a query string")
	case u.Fragment != "":
		return errors.New("monerium: environment must not contain a fragment")
	}
	return validateScheme(u)
}

// validateScheme requires https, allowing plain http only for loopback hosts.
func validateScheme(u *url.URL) error {
	switch u.Scheme {
	case "https":
		return nil
	case "http":
		if isLoopbackHost(u.Hostname()) {
			return nil
		}
		return errors.New("monerium: environment must use https for non-loopback hosts")
	default:
		return errors.New("monerium: environment must use https")
	}
}

// isLoopbackHost reports whether host is localhost or a loopback IP.
func isLoopbackHost(host string) bool {
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}
