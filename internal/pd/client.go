// Package pd is a thin wrapper around the PagerDuty REST API.
//
// This package intentionally contains only generic HTTP plumbing. Endpoint
// paths, query parameters, and response shapes are added per-command as the
// PagerDuty API docs are consulted — nothing here should be invented.
package pd

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

// TODO: switch back to https://api.pagerduty.com for production
const defaultBaseURL = "https://api.pd-staging.com"

// Client is a minimal PagerDuty REST API client.
type Client struct {
	BaseURL    string
	Token      string
	HTTPClient *http.Client
}

// NewClient builds a Client with sensible defaults.
func NewClient(token string) *Client {
	return &Client{
		BaseURL:    defaultBaseURL,
		Token:      token,
		HTTPClient: &http.Client{Timeout: 30 * time.Second},
	}
}

// APIError is returned when the PagerDuty API responds with a non-2xx status.
type APIError struct {
	StatusCode int
	Status     string
	Body       string
}

func (e *APIError) Error() string {
	if e.Body != "" {
		return fmt.Sprintf("pagerduty api: %s: %s", e.Status, e.Body)
	}
	return fmt.Sprintf("pagerduty api: %s", e.Status)
}

// DoRaw issues an authenticated request and returns the raw response body.
// If body is non-nil, it is sent as the request body with Content-Type: application/json.
func (c *Client) DoRaw(ctx context.Context, method, path string, query url.Values, body io.Reader) ([]byte, error) {
	u := c.BaseURL + path
	if len(query) > 0 {
		u += "?" + query.Encode()
	}

	req, err := http.NewRequestWithContext(ctx, method, u, body)
	if err != nil {
		return nil, fmt.Errorf("building request: %w", err)
	}
	req.Header.Set("Accept", "application/vnd.pagerduty+json;version=2")
	req.Header.Set("Authorization", "Token token="+c.Token)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("sending request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading response: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return respBody, &APIError{
			StatusCode: resp.StatusCode,
			Status:     resp.Status,
			Body:       string(respBody),
		}
	}
	return respBody, nil
}
