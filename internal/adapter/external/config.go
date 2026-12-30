// Package external integrates third-party MSP/API servers over REST and gRPC.
//
// A connector is configured in configs/config.yaml under integrations.connectors
// and implements the same Source/TicketSource/HotelSource/Pinger contracts as
// the built-in adapters, so external offers are synchronised into PostgreSQL
// and served by the regular catalog endpoints alongside local sources.
package external

import (
	"context"
	"fmt"
	"strings"
	"time"

	"go-travel/internal/model"
)

// IntegrationConfig describes one external connector.
type IntegrationConfig struct {
	Name           string   `yaml:"name" json:"name"`
	Protocol       string   `yaml:"protocol" json:"protocol"` // rest | grpc
	URL            string   `yaml:"url" json:"url"`
	APIKey         string   `yaml:"api_key" json:"-"`
	APIKeyHeader   string   `yaml:"api_key_header" json:"-"`
	Enabled        *bool    `yaml:"enabled" json:"enabled"`
	TimeoutSeconds int      `yaml:"timeout_seconds" json:"-"`
	Capabilities   []string `yaml:"capabilities" json:"capabilities"`
	// GRPCMethod is the fully-qualified gRPC service name without a leading
	// slash. Resource methods are derived as <GRPCMethod>/Get<Resource>.
	GRPCMethod string `yaml:"grpc_method" json:"-"`
}

// IsEnabled reports whether the connector is enabled. Missing "enabled" means
// enabled, matching the rest of the configuration.
func (c IntegrationConfig) IsEnabled() bool {
	return c.Enabled == nil || *c.Enabled
}

// NormalizedProtocol returns the lower-cased protocol name.
func (c IntegrationConfig) NormalizedProtocol() string {
	return strings.ToLower(strings.TrimSpace(c.Protocol))
}

// Capabilities returns the configured capabilities or the default full set.
func (c IntegrationConfig) NormalizedCapabilities() []string {
	if len(c.Capabilities) == 0 {
		return []string{"destinations", "tours", "tickets", "hotels"}
	}
	out := make([]string, 0, len(c.Capabilities))
	seen := map[string]bool{}
	for _, raw := range c.Capabilities {
		capName := strings.ToLower(strings.TrimSpace(raw))
		if capName == "" || seen[capName] {
			continue
		}
		seen[capName] = true
		out = append(out, capName)
	}
	if len(out) == 0 {
		return []string{"destinations", "tours", "tickets", "hotels"}
	}
	return out
}

func (c IntegrationConfig) hasCapability(name string) bool {
	for _, capName := range c.NormalizedCapabilities() {
		if capName == name {
			return true
		}
	}
	return false
}

func (c IntegrationConfig) timeout() time.Duration {
	if c.TimeoutSeconds <= 0 {
		return 15 * time.Second
	}
	return time.Duration(c.TimeoutSeconds) * time.Second
}

// Info returns the public metadata for GET /api/v1/integrations.
func (c IntegrationConfig) Info() model.IntegrationInfo {
	return model.IntegrationInfo{
		Name:             c.Name,
		Protocol:         c.NormalizedProtocol(),
		URL:              c.URL,
		Enabled:          c.IsEnabled(),
		APIKeyConfigured: strings.TrimSpace(c.APIKey) != "",
		Capabilities:     c.NormalizedCapabilities(),
	}
}

// Source is the common contract implemented by REST and gRPC connectors.
type Source interface {
	Name() string
	Describe() model.SourceInfo
	Info() model.IntegrationInfo
	Ping(ctx context.Context) error
	Close() error
	FetchDestinations(ctx context.Context) ([]model.Destination, error)
	FetchTours(ctx context.Context) ([]model.Tour, error)
	FetchTickets(ctx context.Context) ([]model.Ticket, error)
	FetchHotels(ctx context.Context) ([]model.Hotel, error)
}

// NewSource builds a REST or gRPC connector from its configuration.
func NewSource(cfg IntegrationConfig) (Source, error) {
	cfg.Name = strings.TrimSpace(cfg.Name)
	cfg.URL = strings.TrimSpace(cfg.URL)
	if cfg.Name == "" {
		return nil, fmt.Errorf("integration name is required")
	}
	if cfg.URL == "" {
		return nil, fmt.Errorf("integration %q: url is required", cfg.Name)
	}
	switch cfg.NormalizedProtocol() {
	case "rest", "http", "https":
		return NewRESTSource(cfg)
	case "grpc", "grpcs":
		return NewGRPCSource(cfg)
	default:
		return nil, fmt.Errorf("integration %q: unsupported protocol %q (want rest or grpc)", cfg.Name, cfg.Protocol)
	}
}

func (c IntegrationConfig) describe(protocol string) model.SourceInfo {
	caps := c.NormalizedCapabilities()
	has := func(name string) bool {
		for _, v := range caps {
			if v == name {
				return true
			}
		}
		return false
	}
	label := "REST"
	if protocol == "grpc" {
		label = "gRPC"
	}
	return model.SourceInfo{
		Name:           c.Name,
		Kind:           "msp",
		Description:    fmt.Sprintf("Внешний %s MSP/API сервер (%s). Данные синхронизируются в PostgreSQL, без встроенного генератора.", label, c.URL),
		URL:            c.URL,
		RequiresAPIKey: strings.TrimSpace(c.APIKey) != "",
		Destinations:   has("destinations"),
		Tours:          has("tours"),
		Tickets:        has("tickets"),
		Hotels:         has("hotels"),
	}
}
