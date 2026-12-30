package external

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"

	"go-travel/internal/model"
)

// RESTSource pulls catalog data from an external REST MSP server.
//
// Expected endpoints (all GET, JSON array or {"success":true,"data":[...]}):
//
//	GET {url}/health        -> 2xx when healthy
//	GET {url}/destinations  -> []Destination
//	GET {url}/tours         -> []Tour
//	GET {url}/tickets       -> []Ticket
//	GET {url}/hotels        -> []Hotel
//
// A 404 for a resource endpoint is treated as "no data" for that capability.
// Authentication is optional: when api_key is configured it is sent in
// api_key_header (default Authorization: Bearer <key>).
type RESTSource struct {
	cfg    IntegrationConfig
	base   string
	client *http.Client
}

// NewRESTSource creates a REST connector.
func NewRESTSource(cfg IntegrationConfig) (*RESTSource, error) {
	if strings.TrimSpace(cfg.Name) == "" || strings.TrimSpace(cfg.URL) == "" {
		return nil, fmt.Errorf("rest integration requires name and url")
	}
	return &RESTSource{
		cfg:    cfg,
		base:   strings.TrimRight(strings.TrimSpace(cfg.URL), "/"),
		client: &http.Client{Timeout: cfg.timeout()},
	}, nil
}

func (s *RESTSource) Name() string                { return s.cfg.Name }
func (s *RESTSource) Describe() model.SourceInfo  { return s.cfg.describe("rest") }
func (s *RESTSource) Info() model.IntegrationInfo { return s.cfg.Info() }
func (s *RESTSource) Close() error                { return nil }

func (s *RESTSource) get(ctx context.Context, path string) ([]byte, int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.base+path, nil)
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("Accept", "application/json")
	if key := strings.TrimSpace(s.cfg.APIKey); key != "" {
		header := strings.TrimSpace(s.cfg.APIKeyHeader)
		if header == "" {
			header = "Authorization"
			req.Header.Set(header, "Bearer "+key)
		} else {
			req.Header.Set(header, key)
		}
	}
	resp, err := s.client.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, resp.StatusCode, err
	}
	return body, resp.StatusCode, nil
}

func (s *RESTSource) fetch(ctx context.Context, capability, path string, out interface{}) error {
	if !s.cfg.hasCapability(capability) {
		return nil
	}
	body, status, err := s.get(ctx, path)
	if err != nil {
		return fmt.Errorf("rest %s %s: %w", s.cfg.Name, path, err)
	}
	if status == http.StatusNotFound {
		return nil
	}
	if status < 200 || status >= 300 {
		return fmt.Errorf("rest %s %s: unexpected status %d: %s", s.cfg.Name, path, status, strings.TrimSpace(string(body)))
	}
	if err := decodeList(body, out); err != nil {
		return fmt.Errorf("rest %s %s: decode: %w", s.cfg.Name, path, err)
	}
	return nil
}

// Ping checks GET {url}/health (falling back to the base URL when /health is
// not implemented).
func (s *RESTSource) Ping(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, s.cfg.timeout())
	defer cancel()
	_, status, err := s.get(ctx, "/health")
	if err != nil {
		return err
	}
	if status == http.StatusNotFound {
		_, status, err = s.get(ctx, "")
		if err != nil {
			return err
		}
	}
	if status >= 200 && status < 400 {
		return nil
	}
	return fmt.Errorf("rest %s health: status %d", s.cfg.Name, status)
}

func (s *RESTSource) FetchDestinations(ctx context.Context) ([]model.Destination, error) {
	var items []model.Destination
	if err := s.fetch(ctx, "destinations", "/destinations", &items); err != nil {
		return nil, err
	}
	return normalizeDestinations(s.cfg.Name, items), nil
}

func (s *RESTSource) FetchTours(ctx context.Context) ([]model.Tour, error) {
	var items []model.Tour
	if err := s.fetch(ctx, "tours", "/tours", &items); err != nil {
		return nil, err
	}
	return normalizeTours(s.cfg.Name, items), nil
}

func (s *RESTSource) FetchTickets(ctx context.Context) ([]model.Ticket, error) {
	var items []model.Ticket
	if err := s.fetch(ctx, "tickets", "/tickets", &items); err != nil {
		return nil, err
	}
	return normalizeTickets(s.cfg.Name, items), nil
}

func (s *RESTSource) FetchHotels(ctx context.Context) ([]model.Hotel, error) {
	var items []model.Hotel
	if err := s.fetch(ctx, "hotels", "/hotels", &items); err != nil {
		return nil, err
	}
	return normalizeHotels(s.cfg.Name, items), nil
}
