// Package opencountries adapts the keyless mledoze/countries dataset published
// on jsDelivr. It supplies countries, capitals, ISO codes, regions and
// subregions and turns them into destinations and tours without an API key.
package opencountries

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
	DefaultBaseURL = "https://cdn.jsdelivr.net/gh/mledoze/countries@master/countries.json"
	cacheTTL       = 5 * time.Minute
)

type country struct {
	Name struct {
		Common string `json:"common"`
	} `json:"name"`
	Capital   []string `json:"capital"`
	CCA2      string   `json:"cca2"`
	CCA3      string   `json:"cca3"`
	Region    string   `json:"region"`
	Subregion string   `json:"subregion"`
}

// Source fetches country metadata from the mledoze/countries dataset.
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
func (s *Source) Name() string { return "open_countries" }

// Describe implements service.SourceDescriber.
func (s *Source) Describe() model.SourceInfo {
	return model.SourceInfo{
		Name:           s.Name(),
		Kind:           "public-api",
		Description:    "Страны, столицы, ISO-коды, регионы и субрегионы из открытого набора mledoze/countries (jsDelivr CDN, без ключа).",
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

	var raw []country
	if err := httpx.GetJSON(ctx, s.client, s.baseURL, &raw); err != nil {
		return nil, err
	}
	points := make([]catalog.Point, 0, len(raw))
	seen := make(map[string]struct{}, len(raw))
	for _, c := range raw {
		name := strings.TrimSpace(c.Name.Common)
		if name == "" || len(c.Capital) == 0 {
			continue
		}
		city := strings.TrimSpace(c.Capital[0])
		if city == "" {
			continue
		}
		iso2 := strings.ToUpper(strings.TrimSpace(c.CCA2))
		key := iso2 + ":" + strings.ToLower(city)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		region := strings.TrimSpace(c.Region)
		if sub := strings.TrimSpace(c.Subregion); sub != "" {
			if region != "" {
				region += " / " + sub
			} else {
				region = sub
			}
		}
		points = append(points, catalog.Point{
			Country: name,
			City:    city,
			ISO2:    iso2,
			ISO3:    strings.ToUpper(strings.TrimSpace(c.CCA3)),
			Region:  region,
		})
	}
	if len(points) == 0 {
		return nil, fmt.Errorf("open_countries returned no capitals")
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
	return catalog.Destinations(s.Name(), points, 300, 3600), nil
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

// FetchTickets returns no tickets: the dataset only publishes country metadata.
func (s *Source) FetchTickets(ctx context.Context) ([]model.Ticket, error) {
	return []model.Ticket{}, nil
}
