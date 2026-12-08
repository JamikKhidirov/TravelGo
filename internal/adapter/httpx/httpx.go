// Package httpx contains the small HTTP/JSON client shared by public API
// adapters. Every request is retried on transient network errors and 5xx
// responses, and always identifies the service with a User-Agent header.
package httpx

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const (
	// UserAgent is sent with every outgoing catalog request.
	UserAgent = "go-travel-bot/1.0"
	// maxBody caps responses so a misbehaving API cannot exhaust memory.
	maxBody = 16 << 20 // 16 MiB
)

// GetJSON performs a GET request and decodes a JSON response into out.
// 4xx responses (except 429) are returned immediately; 5xx and network errors
// are retried up to three times with a short backoff.
func GetJSON(ctx context.Context, client *http.Client, url string, out any) error {
	if client == nil {
		client = &http.Client{Timeout: 30 * time.Second}
	}
	const attempts = 3
	var lastErr error
	for attempt := 1; attempt <= attempts; attempt++ {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		if err != nil {
			return err
		}
		req.Header.Set("User-Agent", UserAgent)
		req.Header.Set("Accept", "application/json")

		resp, err := client.Do(req)
		if err != nil {
			lastErr = err
		} else {
			body, readErr := io.ReadAll(io.LimitReader(resp.Body, maxBody))
			_ = resp.Body.Close()
			if readErr != nil {
				lastErr = readErr
			} else if resp.StatusCode == http.StatusOK {
				if err := json.Unmarshal(body, out); err != nil {
					return fmt.Errorf("decode %s: %w", url, err)
				}
				return nil
			} else {
				lastErr = fmt.Errorf("GET %s: status %d: %s", url, resp.StatusCode, Truncate(body, 160))
				if resp.StatusCode < 500 && resp.StatusCode != http.StatusTooManyRequests {
					return lastErr
				}
			}
		}

		if attempt < attempts {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(time.Duration(attempt) * 500 * time.Millisecond):
			}
		}
	}
	return lastErr
}

// Truncate shortens a response body for error messages.
func Truncate(body []byte, n int) string {
	if len(body) <= n {
		return string(body)
	}
	return string(body[:n]) + "..."
}
