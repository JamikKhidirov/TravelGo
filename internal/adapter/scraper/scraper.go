package adapter

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/google/uuid"
	"go-travel/internal/model"
)

// defaultPageSize is the largest page the free CityAPI tier serves reliably.
// The cursor endpoint is blocked with "Pagination depth limit reached", so one
// page of 100 countries is the practical maximum for an unauthenticated call.
const defaultPageSize = 100

type CityAPISource struct {
	baseURL  string
	pageSize int
	client   *http.Client

	mu       sync.Mutex
	cached   []cityAPICountry
	cachedAt time.Time
	cacheTTL time.Duration
}

func NewCityAPISource() *CityAPISource {
	return &CityAPISource{
		baseURL:  "https://api.cityapi.org",
		pageSize: defaultPageSize,
		client:   &http.Client{Timeout: 30 * time.Second},
		cacheTTL: 5 * time.Minute,
	}
}

func (s *CityAPISource) Name() string {
	return "cityapi_free"
}

// Describe implements service.SourceDescriber.
func (s *CityAPISource) Describe() model.SourceInfo {
	return model.SourceInfo{
		Name:           s.Name(),
		Kind:           "public-api",
		Description:    "Страны и столицы из открытого CityAPI (без ключа, бесплатный тариф: одна страница до 100 стран).",
		URL:            "https://api.cityapi.org/v1/countries",
		RequiresAPIKey: false,
		Destinations:   true,
		Tours:          true,
	}
}

func (s *CityAPISource) doGet(ctx context.Context, url string) ([]byte, error) {
	const attempts = 3
	var lastErr error
	for attempt := 1; attempt <= attempts; attempt++ {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("User-Agent", "go-travel-bot/1.0")
		req.Header.Set("Accept", "application/json")

		resp, err := s.client.Do(req)
		if err != nil {
			lastErr = err
		} else {
			body, readErr := io.ReadAll(resp.Body)
			_ = resp.Body.Close()
			if readErr != nil {
				lastErr = readErr
			} else if resp.StatusCode == http.StatusOK {
				return body, nil
			} else {
				lastErr = fmt.Errorf("unexpected status %d: %s", resp.StatusCode, truncate(body, 200))
				// 4xx (except 429) will not get better with a retry.
				if resp.StatusCode < 500 && resp.StatusCode != http.StatusTooManyRequests {
					return nil, lastErr
				}
			}
		}

		if attempt < attempts {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(time.Duration(attempt) * 500 * time.Millisecond):
			}
		}
	}
	return nil, lastErr
}

func truncate(b []byte, n int) string {
	if len(b) <= n {
		return string(b)
	}
	return string(b[:n]) + "..."
}

type cityAPICountry struct {
	ISOAlpha2  string  `json:"iso_alpha2"`
	CommonName string  `json:"common_name"`
	Capital    string  `json:"capital"`
	Region     string  `json:"region"`
	Population int64   `json:"population"`
	Latitude   float64 `json:"latitude"`
	Longitude  float64 `json:"longitude"`
	FlagURL    string  `json:"flag_url"`
}

type cityAPICountriesResp struct {
	Data []cityAPICountry `json:"data"`
	Meta struct {
		Count   int    `json:"count"`
		HasMore bool   `json:"has_more"`
		NextCur string `json:"next_cursor"`
	} `json:"meta"`
	Error *struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

// countries fetches the country catalog once per sync run. Destinations and
// tours are both built from it, so the short-lived cache halves the external
// traffic and keeps the two lists consistent.
func (s *CityAPISource) countries(ctx context.Context) ([]cityAPICountry, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if len(s.cached) > 0 && time.Since(s.cachedAt) < s.cacheTTL {
		return s.cached, nil
	}

	url := s.baseURL + "/v1/countries?limit=" + strconv.Itoa(s.pageSize)
	data, err := s.doGet(ctx, url)
	if err != nil {
		return nil, err
	}
	var resp cityAPICountriesResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("decode cityapi countries: %w", err)
	}
	if resp.Error != nil {
		return nil, fmt.Errorf("cityapi error %s: %s", resp.Error.Code, resp.Error.Message)
	}
	if len(resp.Data) == 0 {
		return nil, fmt.Errorf("cityapi returned no countries")
	}
	if resp.Meta.HasMore {
		// Free tier blocks cursor pagination, so log the truncation instead of
		// silently pretending the catalog is complete.
		slog.Info("cityapi catalog truncated by free tier",
			"received", len(resp.Data), "has_more", resp.Meta.HasMore)
	}

	s.cached = resp.Data
	s.cachedAt = time.Now()
	return s.cached, nil
}

func (s *CityAPISource) FetchDestinations(ctx context.Context) ([]model.Destination, error) {
	countries, err := s.countries(ctx)
	if err != nil {
		return nil, err
	}

	dests := make([]model.Destination, 0, len(countries))
	for _, c := range countries {
		if c.Capital == "" {
			continue
		}
		price := 300.0 + float64(c.Population)/100000.0
		if price > 5000 {
			price = 5000
		}
		rating := 3.8 + (float64(len(c.CommonName)%5) * 0.1)
		if rating > 5 {
			rating = 5
		}
		dests = append(dests, model.Destination{
			ID:          uuid.New(),
			Name:        c.Capital,
			Country:     c.CommonName,
			City:        c.Capital,
			Description: fmt.Sprintf("Destination in %s (%s). Population: %d", c.CommonName, c.Region, c.Population),
			ImageURL:    s.baseURL + c.FlagURL,
			Rating:      rating,
			PriceFrom:   price,
			Currency:    "USD",
			Source:      s.Name(),
			ExternalID:  fmt.Sprintf("%s:country:%s", s.Name(), c.ISOAlpha2),
		})
	}
	return dests, nil
}

func (s *CityAPISource) FetchTours(ctx context.Context) ([]model.Tour, error) {
	countries, err := s.countries(ctx)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	titles := []string{
		"City Highlights Tour",
		"Cultural Discovery Package",
		"Adventure and Nature Trip",
		"Family Vacation Package",
		"Weekend Getaway",
	}

	tours := make([]model.Tour, 0, len(countries))
	i := 0
	for _, c := range countries {
		if c.Capital == "" {
			continue
		}
		start := now.AddDate(0, 0, i+3)
		end := start.AddDate(0, 0, 4+i%6)
		tours = append(tours, model.Tour{
			ID:            uuid.New(),
			DestinationID: uuid.Nil,
			Title:         fmt.Sprintf("%s - %s", titles[i%len(titles)], c.Capital),
			Description:   fmt.Sprintf("Explore %s in %s with this curated travel package.", c.Capital, c.CommonName),
			Price:         400 + float64(i*37%2000),
			Currency:      "USD",
			DurationDays:  3 + i%8,
			StartDate:     start,
			EndDate:       end,
			Available:     true,
			ImageURL:      s.baseURL + c.FlagURL,
			Source:        s.Name(),
			ExternalID:    fmt.Sprintf("%s:tour:%s", s.Name(), c.ISOAlpha2),
		})
		i++
	}
	return tours, nil
}

// FetchTickets is not provided by CityAPI; it only exposes destinations and tours.
func (s *CityAPISource) FetchTickets(ctx context.Context) ([]model.Ticket, error) {
	return []model.Ticket{}, nil
}

var _ interface {
	FetchDestinations(context.Context) ([]model.Destination, error)
	FetchTours(context.Context) ([]model.Tour, error)
	FetchTickets(context.Context) ([]model.Ticket, error)
} = (*CityAPISource)(nil)

// keep Source alias
type Source = interface {
	Name() string
	FetchDestinations(context.Context) ([]model.Destination, error)
	FetchTours(context.Context) ([]model.Tour, error)
}
