package monerium

import "fmt"

// Option configures a [Client] in [NewClient]. Options run in the order
// given; the first one that returns an error stops client creation.
type Option func(*clientConfig) error

// clientConfig collects the settings options apply before the client is built.
type clientConfig struct{}

// applyOptions runs opts in order on cfg and wraps the first error.
func applyOptions(cfg *clientConfig, opts []Option) error {
	for _, opt := range opts {
		if err := opt(cfg); err != nil {
			return fmt.Errorf("monerium: invalid option: %w", err)
		}
	}
	return nil
}
