// Package worldbank adapts the public World Bank Countries API
// (https://api.worldbank.org/v2/country) which requires no API key.
//
// It supplies country capitals, region, income level and coordinates. Entries
// without a capital (regional aggregates) are skipped.
package worldbank

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"go-travel/internal/adapter/catalog"
	"go-travel/internal/adapter/httpx"
	"go-travel/internal/model"
)

const (
	// DefaultBaseURL is the public endpoint; it is overridable for tests.
	DefaultBaseURL = "https://api.worldbank.org"
	perPage        = 400
	cacheTTL       = 5 * time.Minute
)

// Source fetches country metadata from the World Bank.
type Source struct {
	baseURL string
	client  *http.Client

	mu       sync.Mutex
	cached   []catalog.Point
	cachedAt time.Time
}

type country struct {
	ID     string `json:"id"`
	ISO2   string `json:"iso2Code"`
	Name   string `json:"name"`
	Region struct {
		Value string `json:"value"`
	} `json:"region"`
	Income struct {
		Value string `json:"value"`
	} `json:"incomeLevel"`
	Capital   string `json:"capitalCity"`
	Latitude  string `json:"latitude"`
	Longitude string `json:"longitude"`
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
func (s *Source) Name() string { return "worldbank" }

// Describe implements service.SourceDescriber.
func (s *Source) Describe() model.SourceInfo {
	return model.SourceInfo{
		Name:           s.Name(),
		Kind:           "public-api",
		Description:    "Страны, столицы, регион и уровень дохода из открытого World Bank API (без ключа).",
		URL:            "https://api.worldbank.org/v2/country?format=json",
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

	url := fmt.Sprintf("%s/v2/country?format=json&per_page=%d", s.baseURL, perPage)
	var raw []json.RawMessage
	if err := httpx.GetJSON(ctx, s.client, url, &raw); err != nil {
		return nil, err
	}
	if len(raw) < 2 {
		return nil, fmt.Errorf("worldbank returned %d parts", len(raw))
	}

	var countries []country
	if err := json.Unmarshal(raw[1], &countries); err != nil {
		return nil, fmt.Errorf("decode worldbank countries: %w", err)
	}

	points := make([]catalog.Point, 0, len(countries))
	for _, c := range countries {
		capital := strings.TrimSpace(c.Capital)
		if capital == "" || strings.TrimSpace(c.Name) == "" {
			continue
		}
		iso := strings.TrimSpace(c.ISO2)
		if iso == "" {
			iso = strings.TrimSpace(c.ID)
		}
		points = append(points, catalog.Point{
			Country: strings.TrimSpace(c.Name),
			City:    capital,
			ISO2:    iso,
			ISO3:    strings.TrimSpace(c.ID),
			Region:  strings.TrimSpace(c.Region.Value),
			Income:  strings.TrimSpace(c.Income.Value),
		})
	}
	if len(points) == 0 {
		return nil, fmt.Errorf("worldbank returned no capitals")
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
	return catalog.Destinations(s.Name(), points, 300, 3500), nil
}

// FetchTours returns one curated tour per capital.
func (s *Source) FetchTours(ctx context.Context) ([]model.Tour, error) {
	points, err := s.points(ctx)
	if err != nil {
		return nil, err
	}
	return catalog.Tours(s.Name(), points, []string{
		"Capital Highlights",
		"History and Architecture",
		"Business and Leisure",
		"Weekend in the Capital",
	}), nil
}

// Coordinates returns lat/lng for a country id when present (helper for future
// enrichment; currently unused by the sync).
func (s *Source) Coordinates(ctx context.Context, id string) (float64, float64, error) {
	url := fmt.Sprintf("%s/v2/country/%s?format=json", s.baseURL, id)
	var raw []json.RawMessage
	if err := httpx.GetJSON(ctx, s.client, url, &raw); err != nil {
		return 0, 0, err
	}
	if len(raw) < 2 {
		return 0, 0, fmt.Errorf("worldbank returned %d parts", len(raw))
	}
	var countries []country
	if err := json.Unmarshal(raw[1], &countries); err != nil || len(countries) == 0 {
		return 0, 0, fmt.Errorf("decode worldbank country %s", id)
	}
	lat, _ := strconv.ParseFloat(countries[0].Latitude, 64)
	lng, _ := strconv.ParseFloat(countries[0].Longitude, 64)
	return lat, lng, nil
}
