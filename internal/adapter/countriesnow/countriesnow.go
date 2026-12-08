// Package countriesnow adapts the public CountriesNow API
// (https://countriesnow.space) which requires no API key.
//
// It uses the compact /countries/capital endpoint: unlike /countries it does not
// return every city in the world (a multi-megabyte, heavily throttled response)
// but still gives one destination per country and stays fast enough for a sync.
package countriesnow

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"go-travel/internal/adapter/catalog"
	"go-travel/internal/adapter/httpx"
	"go-travel/internal/model"
)

const (
	// DefaultBaseURL is the public endpoint; it is overridable for tests.
	DefaultBaseURL = "https://countriesnow.space"
	cacheTTL       = 5 * time.Minute
)

// Source fetches countries and their capitals from CountriesNow.
type Source struct {
	baseURL string
	client  *http.Client

	mu       sync.Mutex
	cached   []catalog.Point
	cachedAt time.Time
}

type country struct {
	ISO2    string `json:"iso2"`
	ISO3    string `json:"iso3"`
	Name    string `json:"name"`
	Capital string `json:"capital"`
}

type capitalsResponse struct {
	Error bool      `json:"error"`
	Msg   string    `json:"msg"`
	Data  []country `json:"data"`
}

// NewSource creates the adapter with the default public endpoint.
func NewSource() *Source { return NewSourceWithBaseURL(DefaultBaseURL) }

// NewSourceWithBaseURL is used by tests to point the adapter at a stub server.
func NewSourceWithBaseURL(baseURL string) *Source {
	return &Source{
		baseURL: strings.TrimRight(baseURL, "/"),
		client:  &http.Client{Timeout: 30 * time.Second},
	}
}

// Name implements service.Source.
func (s *Source) Name() string { return "countriesnow" }

// Describe implements service.SourceDescriber.
func (s *Source) Describe() model.SourceInfo {
	return model.SourceInfo{
		Name:           s.Name(),
		Kind:           "public-api",
		Description:    "Страны и столицы из открытого CountriesNow API (без ключа). Даёт направления и туры по столицам.",
		URL:            "https://countriesnow.space/api/v0.1/countries/capital",
		RequiresAPIKey: false,
		Destinations:   true,
		Tours:          true,
	}
}

func (s *Source) points(ctx context.Context) ([]catalog.Point, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if len(s.cached) > 0 && time.Since(s.cachedAt) < cacheTTL {
		return s.cached, nil
	}

	var resp capitalsResponse
	url := s.baseURL + "/api/v0.1/countries/capital"
	if err := httpx.GetJSON(ctx, s.client, url, &resp); err != nil {
		return nil, err
	}
	if resp.Error {
		return nil, fmt.Errorf("countriesnow error: %s", resp.Msg)
	}

	points := make([]catalog.Point, 0, len(resp.Data))
	seen := make(map[string]struct{}, len(resp.Data))
	for _, c := range resp.Data {
		name := strings.TrimSpace(c.Name)
		capital := strings.TrimSpace(c.Capital)
		if name == "" || capital == "" {
			continue
		}
		key := strings.ToLower(c.ISO2 + ":" + capital)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		points = append(points, catalog.Point{
			Country: name,
			City:    capital,
			ISO2:    strings.TrimSpace(c.ISO2),
			ISO3:    strings.TrimSpace(c.ISO3),
		})
	}
	if len(points) == 0 {
		return nil, fmt.Errorf("countriesnow returned no capitals")
	}

	s.cached = points
	s.cachedAt = time.Now()
	return points, nil
}

// FetchDestinations returns one destination (the capital) per country.
func (s *Source) FetchDestinations(ctx context.Context) ([]model.Destination, error) {
	points, err := s.points(ctx)
	if err != nil {
		return nil, err
	}
	return catalog.Destinations(s.Name(), points, 250, 3000), nil
}

// FetchTours returns one curated tour per capital destination.
func (s *Source) FetchTours(ctx context.Context) ([]model.Tour, error) {
	points, err := s.points(ctx)
	if err != nil {
		return nil, err
	}
	return catalog.Tours(s.Name(), points, []string{
		"City Break",
		"Cultural Discovery",
		"Food and Wine Weekend",
		"Family City Trip",
	}), nil
}
