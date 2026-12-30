package external

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"google.golang.org/grpc"

	"go-travel/internal/model"
)

func boolPtr(b bool) *bool { return &b }

func TestRESTSourceDemoContract(t *testing.T) {
	srv := httptest.NewServer(NewRESTDemoHandler("rest_test_msp"))
	defer srv.Close()

	src, err := NewSource(IntegrationConfig{
		Name:     "rest_test_msp",
		Protocol: "rest",
		URL:      srv.URL,
	})
	if err != nil {
		t.Fatalf("NewSource: %v", err)
	}
	defer src.Close()

	ctx := context.Background()
	if err := src.Ping(ctx); err != nil {
		t.Fatalf("Ping: %v", err)
	}
	info := src.Describe()
	if info.Kind != "msp" || !info.Destinations || !info.Tours || !info.Tickets || !info.Hotels {
		t.Fatalf("unexpected Describe: %+v", info)
	}

	dests, err := src.FetchDestinations(ctx)
	if err != nil || len(dests) == 0 {
		t.Fatalf("destinations=%d err=%v", len(dests), err)
	}
	for _, d := range dests {
		if d.Source != "rest_test_msp" || d.ExternalID == "" || d.ImageURL == "" {
			t.Fatalf("destination not normalized: %+v", d)
		}
	}
	tours, err := src.FetchTours(ctx)
	if err != nil || len(tours) == 0 {
		t.Fatalf("tours=%d err=%v", len(tours), err)
	}
	for _, tr := range tours {
		if tr.Source != "rest_test_msp" || tr.ExternalID == "" || tr.ImageURL == "" || tr.DestinationID.String() != "00000000-0000-0000-0000-000000000000" {
			t.Fatalf("tour not normalized: %+v", tr)
		}
	}
	tickets, err := src.FetchTickets(ctx)
	if err != nil || len(tickets) == 0 {
		t.Fatalf("tickets=%d err=%v", len(tickets), err)
	}
	for _, tk := range tickets {
		if tk.Source != "rest_test_msp" || tk.Provider != "rest_test_msp" || tk.ExternalID == "" || tk.Currency != "RUB" {
			t.Fatalf("ticket not normalized: %+v", tk)
		}
		if tk.ImageURL == "" || len(tk.Photos) < 3 {
			t.Fatalf("ticket has no photos: %+v", tk)
		}
		if tk.Translations != nil {
			t.Fatalf("external tickets must not carry pre-filled translations")
		}
	}
	hotels, err := src.FetchHotels(ctx)
	if err != nil || len(hotels) == 0 {
		t.Fatalf("hotels=%d err=%v", len(hotels), err)
	}
	for _, h := range hotels {
		if h.Source != "rest_test_msp" || h.ExternalID == "" || h.ImageURL == "" || len(h.Photos) < 3 || h.ImageURL != h.Photos[0] {
			t.Fatalf("hotel not normalized: %+v", h)
		}
	}
}

func TestRESTSourceAuthHeaderAndCapabilities(t *testing.T) {
	var gotAuth string
	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusOK) })
	mux.HandleFunc("/tickets", func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		// Plain array response (not wrapped in an envelope).
		_ = json.NewEncoder(w).Encode([]model.Ticket{{
			Type: "train", OriginCity: "Москва", OriginCountry: "Россия",
			DestinationCity: "Казань", DestinationCountry: "Россия",
			Price: 1500, Currency: "RUB", Carrier: "РЖД", Number: "T-1", Class: "купе",
		}})
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	src, err := NewSource(IntegrationConfig{
		Name: "rest_auth", Protocol: "rest", URL: srv.URL,
		APIKey: "secret-key", Capabilities: []string{"tickets"},
	})
	if err != nil {
		t.Fatalf("NewSource: %v", err)
	}
	defer src.Close()
	if info := src.Info(); !info.APIKeyConfigured || info.Enabled != true {
		t.Fatalf("unexpected info: %+v", info)
	}
	ctx := context.Background()
	tickets, err := src.FetchTickets(ctx)
	if err != nil {
		t.Fatalf("FetchTickets: %v", err)
	}
	if gotAuth != "Bearer secret-key" {
		t.Fatalf("Authorization header = %q", gotAuth)
	}
	if len(tickets) != 1 || tickets[0].Source != "rest_auth" || tickets[0].ImageURL == "" {
		t.Fatalf("unexpected tickets: %+v", tickets)
	}
	// Capabilities not configured are not fetched at all.
	hotels, err := src.FetchHotels(ctx)
	if err != nil || len(hotels) != 0 {
		t.Fatalf("hotels=%d err=%v, want 0 nil", len(hotels), err)
	}
	if info := src.Describe(); info.Hotels || info.Destinations || info.Tours || !info.Tickets || !info.RequiresAPIKey {
		t.Fatalf("unexpected Describe: %+v", info)
	}
}

func TestGRPCSourceDemoContract(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	srv := NewGRPCDemoServer("grpc_test_msp")
	go func() { _ = srv.Serve(ln) }()
	defer srv.Stop()

	src, err := NewSource(IntegrationConfig{
		Name:     "grpc_test_msp",
		Protocol: "grpc",
		URL:      ln.Addr().String(),
	})
	if err != nil {
		t.Fatalf("NewSource: %v", err)
	}
	defer src.Close()

	ctx := context.Background()
	if err := src.Ping(ctx); err != nil {
		t.Fatalf("Ping: %v", err)
	}
	info := src.Describe()
	if info.Kind != "msp" || !strings.Contains(info.Description, "gRPC") || !info.Hotels || !info.Tickets {
		t.Fatalf("unexpected Describe: %+v", info)
	}
	dests, err := src.FetchDestinations(ctx)
	if err != nil || len(dests) == 0 {
		t.Fatalf("destinations=%d err=%v", len(dests), err)
	}
	tours, err := src.FetchTours(ctx)
	if err != nil || len(tours) == 0 {
		t.Fatalf("tours=%d err=%v", len(tours), err)
	}
	tickets, err := src.FetchTickets(ctx)
	if err != nil || len(tickets) == 0 {
		t.Fatalf("tickets=%d err=%v", len(tickets), err)
	}
	hotels, err := src.FetchHotels(ctx)
	if err != nil || len(hotels) == 0 {
		t.Fatalf("hotels=%d err=%v", len(hotels), err)
	}
	for _, tk := range tickets {
		if tk.Source != "grpc_test_msp" || tk.ImageURL == "" || len(tk.Photos) < 3 {
			t.Fatalf("ticket not normalized: %+v", tk)
		}
	}
	for _, h := range hotels {
		if h.Source != "grpc_test_msp" || h.ImageURL == "" || len(h.Photos) < 3 || h.ImageURL != h.Photos[0] {
			t.Fatalf("hotel not normalized: %+v", h)
		}
	}
}

func TestGRPCSourcePingFallbackWithoutHealth(t *testing.T) {
	// A gRPC server without grpc.health.v1 registered: Ping falls back to the
	// catalog RPC.
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	plain := grpc.NewServer()
	go func() { _ = plain.Serve(ln) }()
	defer plain.Stop()

	src, err := NewSource(IntegrationConfig{Name: "grpc_plain", Protocol: "grpc", URL: "grpc://" + ln.Addr().String()})
	if err != nil {
		t.Fatalf("NewSource: %v", err)
	}
	defer src.Close()
	if err := src.Ping(context.Background()); err == nil {
		t.Fatal("Ping on empty gRPC server should fail")
	}
}

func TestNewSourceValidation(t *testing.T) {
	if _, err := NewSource(IntegrationConfig{Protocol: "rest", URL: "http://x"}); err == nil {
		t.Fatal("missing name should fail")
	}
	if _, err := NewSource(IntegrationConfig{Name: "x", Protocol: "rest"}); err == nil {
		t.Fatal("missing url should fail")
	}
	if _, err := NewSource(IntegrationConfig{Name: "x", Protocol: "soap", URL: "http://x"}); err == nil {
		t.Fatal("unsupported protocol should fail")
	}
	cfg := IntegrationConfig{Name: "x", Protocol: "REST", URL: "http://x", Enabled: boolPtr(false)}
	if cfg.IsEnabled() {
		t.Fatal("enabled=false must be respected")
	}
	if got := cfg.NormalizedCapabilities(); len(got) != 4 {
		t.Fatalf("default capabilities = %v", got)
	}
}
