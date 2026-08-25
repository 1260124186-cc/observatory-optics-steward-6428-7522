package config

import (
	"fmt"
	"net"
	"strings"
	"time"
)

// NetworkProfile describes the service-facing portion of an Observatory configuration.
type NetworkProfile struct {
	Address       string
	PublicBaseURL string
	IdleTimeout   time.Duration
}

func DefaultNetworkProfile() NetworkProfile {
	return NetworkProfile{Address: ":8080", PublicBaseURL: "http://127.0.0.1:8080", IdleTimeout: 30 * time.Second}
}

func ParseNetworkProfile(address, baseURL string) (NetworkProfile, error) {
	profile := DefaultNetworkProfile()
	if strings.TrimSpace(address) != "" {
		profile.Address = strings.TrimSpace(address)
	}
	if strings.TrimSpace(baseURL) != "" {
		profile.PublicBaseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")
	}
	if _, _, err := net.SplitHostPort(profile.Address); err != nil && !strings.HasPrefix(profile.Address, ":") {
		return NetworkProfile{}, fmt.Errorf("invalid listen address %q: %w", profile.Address, err)
	}
	if !strings.HasPrefix(profile.PublicBaseURL, "http://") && !strings.HasPrefix(profile.PublicBaseURL, "https://") {
		return NetworkProfile{}, fmt.Errorf("public base URL must use HTTP or HTTPS")
	}
	return profile, nil
}

func (p NetworkProfile) Endpoint(path string) string {
	if path == "" {
		return p.PublicBaseURL
	}
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	return strings.TrimRight(p.PublicBaseURL, "/") + path
}

func (p NetworkProfile) Validate() error {
	if strings.TrimSpace(p.Address) == "" {
		return fmt.Errorf("listen address is required")
	}
	if strings.TrimSpace(p.PublicBaseURL) == "" {
		return fmt.Errorf("public base URL is required")
	}
	if p.IdleTimeout <= 0 {
		return fmt.Errorf("idle timeout must be positive")
	}
	return nil
}
