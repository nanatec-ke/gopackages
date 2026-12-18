// Package peleza provides a Go client for the Peleza verification platform
// (https://docs.peleza.com). It wraps the Peleza Identity Hub (government ID,
// business/KYB, biometric and eKYC verification) and Anti-Fraud Hub (AML/PEP
// screening and background checks) REST APIs.
//
// The package follows the same structure and conventions as the DMVIC client
// in this repository: a Config describes the environment and credentials, a
// NewClient constructor returns a Client interface, authentication tokens are
// cached in a TTLCache, and all operations return typed request/response
// structs together with a rich *ClientError on failure.
package peleza

import (
	"context"
	"fmt"
	"time"
)

// Environment represents the Peleza environment type (production or sandbox).
// It determines which Peleza API host is used for operations.
type Environment string

const (
	// Production represents the live Peleza environment (https://api.peleza.com).
	Production Environment = "production"
	// Sandbox represents the testing/UAT Peleza environment
	// (https://sandbox.peleza.com). Sandbox API keys must only be used with the
	// sandbox host, and production keys only with the production host.
	Sandbox Environment = "sandbox"
)

// Credentials holds the OAuth 2.0 client-credentials pair for Peleza API access.
// The client_id and client_secret are created from the Peleza dashboard
// (https://verify.peleza.com) under "Manage Credentials". Each environment has
// its own credential pair.
type Credentials struct {
	ClientID     string `json:"client_id"`     // OAuth client identifier
	ClientSecret string `json:"client_secret"` // OAuth client secret
}

// Config contains all configuration needed to create a Peleza client.
// It includes authentication details, environment settings and timeout
// configuration. Unlike DMVIC, Peleza uses plain OAuth 2.0 bearer tokens, so no
// mutual-TLS certificate paths are required.
type Config struct {
	Credentials        Credentials     // OAuth client credentials
	Environment        Environment     // Target environment (production or sandbox)
	CustomEndpoint     string          // Custom base URL (overrides Environment)
	Timeout            time.Duration   // HTTP request timeout
	TokenTTL           time.Duration   // Cleanup interval for the token cache (sweeper); actual expiry comes from expires_in
	InsecureSkipVerify bool            // Skip TLS certificate verification (testing only)
	Debug              bool            // Enable debug logging
	Context            context.Context // Context for HTTP requests
}

// Validate checks that the configuration is complete and valid and applies
// default values where appropriate. It returns an error if any required field
// is missing or invalid.
func (c *Config) Validate() error {
	if c.Credentials.ClientID == "" || c.Credentials.ClientSecret == "" {
		return fmt.Errorf("missing credentials: client_id and client_secret are required")
	}
	if c.Environment == "" && c.CustomEndpoint == "" {
		return fmt.Errorf("either Environment or CustomEndpoint must be specified")
	}
	if c.CustomEndpoint == "" && c.Environment != Production && c.Environment != Sandbox {
		return fmt.Errorf("invalid Environment: %s, must be 'production' or 'sandbox'", c.Environment)
	}
	if c.Context == nil {
		c.Context = context.Background()
	}
	if c.Timeout == 0 {
		c.Timeout = 30 * time.Second
	}
	// Peleza access tokens are short-lived (expires_in is ~6 minutes). The
	// TokenTTL here only drives the background cache sweeper; the real per-token
	// expiry is derived from the token response.
	if c.TokenTTL == 0 {
		c.TokenTTL = 6 * time.Minute
	}
	return nil
}

// GetEndpoint returns the appropriate API base URL based on configuration.
// If CustomEndpoint is set, it takes precedence over the Environment setting.
func (c *Config) GetEndpoint() string {
	if c.CustomEndpoint != "" {
		return c.CustomEndpoint
	}
	switch c.Environment {
	case Production:
		return "https://api.peleza.com"
	case Sandbox:
		return "https://sandbox.peleza.com"
	default:
		return "https://sandbox.peleza.com"
	}
}
