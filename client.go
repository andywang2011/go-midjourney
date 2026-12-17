package midjourney

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

// MaxResponseBytes caps how much of a response body the client reads.
const MaxResponseBytes = 8 << 20

type doer interface {
	Do(req *http.Request) (*http.Response, error)
}

type client struct {
	host   string
	apiKey string
	http   doer
}

// NewClient builds a Client from Config.
func NewClient(cfg Config) (Client, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	if cfg.HTTPClient != nil {
		return NewClientWithHTTPClient(cfg, cfg.HTTPClient)
	}
	timeout := cfg.Timeout
	if timeout <= 0 {
		timeout = DefaultTimeout
	}
	transport := http.DefaultTransport.(*http.Transport).Clone()
	if strings.TrimSpace(cfg.ProxyURL) != "" {
		u, err := url.Parse(cfg.ProxyURL)
		if err != nil {
			return nil, fmt.Errorf("midjourney: parse ProxyURL: %w", err)
		}
		transport.Proxy = http.ProxyURL(u)
	}
	return &client{
		host:   strings.TrimRight(strings.TrimSpace(cfg.Host), "/"),
		apiKey: strings.TrimSpace(cfg.APIKey),
		http:   &http.Client{Timeout: timeout, Transport: transport},
	}, nil
}

// NewClientWithHTTPClient builds a Client that uses the given HTTP client (httptest).
func NewClientWithHTTPClient(cfg Config, hc *http.Client) (Client, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	if hc == nil {
		return nil, fmt.Errorf("midjourney: HTTPClient is nil")
	}
	return &client{
		host:   strings.TrimRight(strings.TrimSpace(cfg.Host), "/"),
		apiKey: strings.TrimSpace(cfg.APIKey),
		http:   hc,
	}, nil
}

// Close releases resources. The default client has nothing to close.
func (c *client) Close() error { return nil }

// call marshals req, POSTs it to path and decodes the 2xx body into Resp.
func call[Resp any](ctx context.Context, c *client, path string, req any) (*Resp, error) {
	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("midjourney: marshal: %w", err)
	}
	raw, err := c.postJSON(ctx, path, body)
	if err != nil {
		return nil, err
	}
	var resp Resp
	if err := json.Unmarshal(raw, &resp); err != nil {
		return nil, fmt.Errorf("midjourney: unmarshal: %w", err)
	}
	return &resp, nil
}

func (c *client) postJSON(ctx context.Context, path string, body []byte) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.host+path, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("midjourney: create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-API-KEY", c.apiKey)

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("midjourney: request failed: %w", err)
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(io.LimitReader(resp.Body, MaxResponseBytes+1))
	if err != nil {
		return nil, fmt.Errorf("midjourney: read body: %w", err)
	}
	if len(data) > MaxResponseBytes {
		return nil, fmt.Errorf("midjourney: response body exceeds %d bytes", MaxResponseBytes)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, &APIError{StatusCode: resp.StatusCode, Body: truncate(string(data), 512)}
	}
	return data, nil
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}
