package sleeper

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
)

// APIError represents an error response from the Sleeper API
type APIError struct {
	StatusCode int
	Message    string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("API error: %d %s", e.StatusCode, e.Message)
}

// getBody sends a GET request to endpoint, after waiting on the rate limiter,
// and returns the raw response body. A non-2xx status is returned as an
// *APIError. Use getAndDecode for JSON endpoints.
func (c *Client) getBody(ctx context.Context, endpoint string) ([]byte, error) {
	if c.client == nil {
		return nil, errors.New("http client is not initialised")
	}

	// Wait for rate limiter
	if err := c.rateLimiter.Wait(ctx); err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, http.NoBody)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}

	res, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("completing request: %w", err)
	}
	defer res.Body.Close()

	b, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, fmt.Errorf("reading response: %w", err)
	}

	// Return successful responses
	if res.StatusCode >= http.StatusOK && res.StatusCode < http.StatusMultipleChoices {
		return b, nil
	}

	return nil, &APIError{
		StatusCode: res.StatusCode,
		Message:    http.StatusText(res.StatusCode),
	}
}

// getAndDecode sends a GET request to endpoint and decodes the JSON response
// into a T. Request errors are returned as getBody reports them. It is a
// function rather than a method because Go methods cannot have type parameters.
func getAndDecode[T any](ctx context.Context, c *Client, endpoint string) (T, error) {
	var v T
	by, err := c.getBody(ctx, endpoint)
	if err != nil {
		return v, err
	}

	if err := json.Unmarshal(by, &v); err != nil {
		return v, fmt.Errorf("unmarshaling response: %w", err)
	}

	return v, nil
}
