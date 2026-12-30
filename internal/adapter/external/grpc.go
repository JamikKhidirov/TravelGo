package external

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"strings"

	"google.golang.org/grpc/encoding"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/credentials/insecure"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/status"

	"go-travel/internal/model"
)

// jsonCodec lets gRPC connectors talk to MSP servers that expose a JSON
// contract (content-subtype "json") without generated protobuf stubs.
type jsonCodec struct{}

func (jsonCodec) Marshal(v interface{}) ([]byte, error) {
	if raw, ok := v.(json.RawMessage); ok {
		return raw, nil
	}
	return json.Marshal(v)
}

func (jsonCodec) Unmarshal(data []byte, v interface{}) error {
	if raw, ok := v.(*json.RawMessage); ok {
		*raw = append((*raw)[:0], data...)
		return nil
	}
	return json.Unmarshal(data, v)
}

func (jsonCodec) Name() string { return "json" }

func init() {
	// Registered once per process; used by both the gRPC connector and the
	// bundled demo gRPC server via content-subtype "json".
	encoding.RegisterCodec(jsonCodec{})
}

const defaultGRPCMethod = "/gotravel.msp.v1.MSP"

// GRPCSource pulls catalog data from an external gRPC MSP server.
//
// Health: standard grpc.health.v1.Health/Check.
// Catalog: unary methods on GRPCMethod (default /gotravel.msp.v1.MSP):
//
//	GetDestinations({}) -> {"items":[Destination...]} or {"data":[...]}
//	GetTours({})        -> {"items":[Tour...]}
//	GetTickets({})      -> {"items":[Ticket...]}
//	GetHotels({})       -> {"items":[Hotel...]}
//
// Calls use the "json" content-subtype (application/grpc+json), so the server
// can be implemented in any language as long as it registers a JSON codec.
type GRPCSource struct {
	cfg    IntegrationConfig
	method string
	conn   *grpc.ClientConn
	health healthpb.HealthClient
}

// NewGRPCSource creates a gRPC connector. Connection is lazy; use Ping or any
// Fetch* method to actually reach the server.
func NewGRPCSource(cfg IntegrationConfig) (*GRPCSource, error) {
	rawURL := strings.TrimSpace(cfg.URL)
	if strings.TrimSpace(cfg.Name) == "" || rawURL == "" {
		return nil, fmt.Errorf("grpc integration requires name and url")
	}
	useTLS := false
	target := rawURL
	switch {
	case strings.HasPrefix(rawURL, "https://"):
		useTLS = true
		target = strings.TrimPrefix(rawURL, "https://")
	case strings.HasPrefix(rawURL, "grpcs://"):
		useTLS = true
		target = strings.TrimPrefix(rawURL, "grpcs://")
	case strings.HasPrefix(rawURL, "http://"):
		target = strings.TrimPrefix(rawURL, "http://")
	case strings.HasPrefix(rawURL, "grpc://"):
		target = strings.TrimPrefix(rawURL, "grpc://")
	}
	target = strings.TrimRight(target, "/")

	var creds credentials.TransportCredentials
	if useTLS {
		creds = credentials.NewTLS(&tls.Config{MinVersion: tls.VersionTLS12})
	} else {
		creds = insecure.NewCredentials()
	}
	conn, err := grpc.NewClient(target, grpc.WithTransportCredentials(creds))
	if err != nil {
		return nil, fmt.Errorf("grpc %s dial %s: %w", cfg.Name, target, err)
	}
	method := strings.TrimSpace(cfg.GRPCMethod)
	if method == "" {
		method = defaultGRPCMethod
	}
	if !strings.HasPrefix(method, "/") {
		method = "/" + method
	}
	method = strings.TrimRight(method, "/")
	return &GRPCSource{
		cfg:    cfg,
		method: method,
		conn:   conn,
		health: healthpb.NewHealthClient(conn),
	}, nil
}

func (s *GRPCSource) Name() string                { return s.cfg.Name }
func (s *GRPCSource) Describe() model.SourceInfo  { return s.cfg.describe("grpc") }
func (s *GRPCSource) Info() model.IntegrationInfo { return s.cfg.Info() }

func (s *GRPCSource) Close() error {
	if s.conn != nil {
		return s.conn.Close()
	}
	return nil
}

// Ping uses the standard gRPC health checking protocol and falls back to a
// catalog RPC when the server does not register the health service.
func (s *GRPCSource) Ping(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, s.cfg.timeout())
	defer cancel()
	resp, err := s.health.Check(ctx, &healthpb.HealthCheckRequest{})
	if err == nil {
		if resp.GetStatus() == healthpb.HealthCheckResponse_SERVING {
			return nil
		}
		return fmt.Errorf("grpc %s health: status %s", s.cfg.Name, resp.GetStatus().String())
	}
	if status.Code(err) != codes.Unimplemented && status.Code(err) != codes.NotFound {
		return fmt.Errorf("grpc %s health: %w", s.cfg.Name, err)
	}
	// Health service is not registered; verify the catalog service instead.
	_, callErr := s.call(ctx, "GetDestinations")
	if callErr != nil {
		return fmt.Errorf("grpc %s ping: %w", s.cfg.Name, callErr)
	}
	return nil
}

func (s *GRPCSource) call(ctx context.Context, method string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, s.cfg.timeout())
	defer cancel()
	var resp json.RawMessage
	req := json.RawMessage(`{}`)
	if err := s.conn.Invoke(ctx, s.method+"/"+method, req, &resp, grpc.CallContentSubtype("json")); err != nil {
		return nil, fmt.Errorf("grpc %s %s: %w", s.cfg.Name, method, err)
	}
	return resp, nil
}

func (s *GRPCSource) fetch(ctx context.Context, capability, method string, out interface{}) error {
	if !s.cfg.hasCapability(capability) {
		return nil
	}
	body, err := s.call(ctx, method)
	if err != nil {
		return err
	}
	if err := decodeList(body, out); err != nil {
		return fmt.Errorf("grpc %s %s: decode: %w", s.cfg.Name, method, err)
	}
	return nil
}

func (s *GRPCSource) FetchDestinations(ctx context.Context) ([]model.Destination, error) {
	var items []model.Destination
	if err := s.fetch(ctx, "destinations", "GetDestinations", &items); err != nil {
		return nil, err
	}
	return normalizeDestinations(s.cfg.Name, items), nil
}

func (s *GRPCSource) FetchTours(ctx context.Context) ([]model.Tour, error) {
	var items []model.Tour
	if err := s.fetch(ctx, "tours", "GetTours", &items); err != nil {
		return nil, err
	}
	return normalizeTours(s.cfg.Name, items), nil
}

func (s *GRPCSource) FetchTickets(ctx context.Context) ([]model.Ticket, error) {
	var items []model.Ticket
	if err := s.fetch(ctx, "tickets", "GetTickets", &items); err != nil {
		return nil, err
	}
	return normalizeTickets(s.cfg.Name, items), nil
}

func (s *GRPCSource) FetchHotels(ctx context.Context) ([]model.Hotel, error) {
	var items []model.Hotel
	if err := s.fetch(ctx, "hotels", "GetHotels", &items); err != nil {
		return nil, err
	}
	return normalizeHotels(s.cfg.Name, items), nil
}
