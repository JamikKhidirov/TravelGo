// Package countryjson adapts the keyless CountryJSON dataset published on
// jsDelivr (country-by-capital-city.json). It provides one destination and one
// curated tour per country capital without requiring an API key.
package countryjson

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
	// DefaultBaseURL is the public jsDelivr endpoint; overridable for tests.
	DefaultBaseURL = "https://cdn.jsdelivr.net/npm/country-json/src/country-by-capital-city.json"
	cacheTTL       = 5 * time.Minute
)

type capital struct {
	Country string `json:"country"`
	City    string `json:"city"`
}

// Source fetches country capitals from CountryJSON.
type Source struct {
	baseURL string
	client  *http.Client

	mu       sync.Mutex
	cached   []catalog.Point
	cachedAt time.Time
}

// NewSource creates the adapter with the default public endpoint.
func NewSource() *Source { return NewSourceWithBaseURL(DefaultBaseURL) }

// NewSourceWithBaseURL points the adapter at a stub server in tests.
func NewSourceWithBaseURL(baseURL string) *Source {
	return &Source{
		baseURL: strings.TrimRight(baseURL, "/"),
		client:  &http.Client{Timeout: 30 * time.Second},
	}
}

// Name implements service.Source.
func (s *Source) Name() string { return "countryjson" }

// Describe implements service.SourceDescriber.
func (s *Source) Describe() model.SourceInfo {
	return model.SourceInfo{
		Name:           s.Name(),
		Kind:           "public-api",
		Description:    "Страны и столицы из открытого CountryJSON (jsDelivr CDN, без ключа). Даёт направления и туры по столицам.",
		URL:            DefaultBaseURL,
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

	var raw []capital
	if err := httpx.GetJSON(ctx, s.client, s.baseURL, &raw); err != nil {
		return nil, err
	}
	points := make([]catalog.Point, 0, len(raw))
	seen := make(map[string]struct{}, len(raw))
	for _, c := range raw {
		country := strings.TrimSpace(c.Country)
		city := strings.TrimSpace(c.City)
		if country == "" || city == "" {
			continue
		}
		key := strings.ToLower(country + "|" + city)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		points = append(points, catalog.Point{Country: country, City: city})
	}
	if len(points) == 0 {
		return nil, fmt.Errorf("countryjson returned no capitals")
	}
	s.cached = points
	s.cachedAt = time.Now()
	return points, nil
}

// FetchDestinations returns one destination per capital.
func (s *Source) FetchDestinations(ctx context.Context) ([]model.Destination, error) {
	points, err := s.points(ctx)
	if err != nil {
		return nil, err
	}
	return catalog.Destinations(s.Name(), points, 280, 3200), nil
}

// FetchTours returns one curated tour per capital.
func (s *Source) FetchTours(ctx context.Context) ([]model.Tour, error) {
	points, err := s.points(ctx)
	if err != nil {
		return nil, err
	}
	return catalog.Tours(s.Name(), points, []string{
		"Capital Weekend",
		"Cultural Discovery",
		"Food and Wine City Break",
		"Family Capital Trip",
	}), nil
}

// FetchTickets returns no tickets: CountryJSON only publishes capitals.
func (s *Source) FetchTickets(ctx context.Context) ([]model.Ticket, error) {
	return []model.Ticket{}, nil
}
