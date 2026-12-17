package midjourney

import (
	"fmt"
	"net/http"
	"strings"
	"time"
)

const (
	// DefaultTimeout is used when Config.Timeout is zero.
	DefaultTimeout = 60 * time.Second
)

// Config configures the Midjourney (GoAPI) HTTP client.
type Config struct {
	// Host is the API base URL without a trailing slash (for example https://api.goapi.ai).
	Host string
	// APIKey is sent as the X-API-KEY header.
	APIKey string
	// ProxyURL is an optional HTTP/SOCKS proxy URL for the default transport.
	ProxyURL string
	// Timeout is the per-request timeout; zero means DefaultTimeout.
	Timeout time.Duration
	// HTTPClient overrides the library-built client when non-nil (for httptest).
	HTTPClient *http.Client
}

// ConfigDefault returns a Config with Timeout set to DefaultTimeout.
func ConfigDefault() Config {
	return Config{Timeout: DefaultTimeout}
}

// Validate reports missing required fields.
func (c Config) Validate() error {
	if strings.TrimSpace(c.Host) == "" {
		return fmt.Errorf("midjourney: Host is required")
	}
	if strings.TrimSpace(c.APIKey) == "" {
		return fmt.Errorf("midjourney: APIKey is required")
	}
	return nil
}

// String redacts the API key for logging.
func (c Config) String() string {
	return fmt.Sprintf("Config{Host:%q APIKey:REDACTED ProxyURL:%q Timeout:%s}", c.Host, c.ProxyURL, c.Timeout)
}

// GoString redacts the API key for %#v.
func (c Config) GoString() string { return c.String() }
