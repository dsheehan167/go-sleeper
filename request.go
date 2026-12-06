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

func (c *Client) getBody(ctx context.Context, endpoint string) ([]byte, error) {
	if c.client == nil {
		return nil, errors.New("http client is not initialized")
	}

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

	if res.StatusCode >= http.StatusOK && res.StatusCode < http.StatusMultipleChoices {
		return b, nil
	}

	return nil, &APIError{
		StatusCode: res.StatusCode,
		Message:    http.StatusText(res.StatusCode),
	}
}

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
