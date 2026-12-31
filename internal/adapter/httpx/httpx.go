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
	"strconv"
	"time"
)

const (
	// UserAgent is sent with every outgoing catalog request.
	UserAgent = "go-travel-bot/1.0"
	// BotUserAgent is a descriptive User-Agent for APIs such as Wikimedia and
	// Overpass that ask clients to identify the application and a contact URL.
	BotUserAgent = "GoTravel/1.6 (https://github.com/JamikKhidirov/TravelGo; travel aggregator)"
	// maxBody caps responses so a misbehaving API cannot exhaust memory.
	maxBody = 16 << 20 // 16 MiB
)

// GetJSON performs a GET request and decodes a JSON response into out.
// 4xx responses (except 429) are returned immediately; 5xx, 429 and network
// errors are retried up to three times with a short backoff.
func GetJSON(ctx context.Context, client *http.Client, url string, out any) error {
	return GetJSONWithHeaders(ctx, client, url, nil, out)
}

// GetJSONWithHeaders is GetJSON with optional request headers. A custom
// User-Agent header overrides the default httpx.UserAgent.
func GetJSONWithHeaders(ctx context.Context, client *http.Client, url string, headers map[string]string, out any) error {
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
		for k, v := range headers {
			req.Header.Set(k, v)
		}

		var retryAfter time.Duration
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
				if resp.StatusCode == http.StatusTooManyRequests {
					retryAfter = parseRetryAfter(resp.Header.Get("Retry-After"))
				}
			}
		}

		if attempt < attempts {
			wait := time.Duration(attempt) * 500 * time.Millisecond
			if retryAfter > 0 {
				wait = retryAfter
			}
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(wait):
			}
		}
	}
	return lastErr
}

// parseRetryAfter reads a whole-second Retry-After header and caps it at 10s
// so a sync request cannot hang for an unreasonable amount of time.
func parseRetryAfter(v string) time.Duration {
	if v == "" {
		return 0
	}
	secs, err := strconv.Atoi(v)
	if err != nil || secs <= 0 {
		return 0
	}
	if secs > 10 {
		secs = 10
	}
	return time.Duration(secs) * time.Second
}

// Truncate shortens a response body for error messages.
func Truncate(body []byte, n int) string {
	if len(body) <= n {
		return string(body)
	}
	return string(body[:n]) + "..."
}
