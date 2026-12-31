package wikivoyage

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

func TestFetchDestinationsAndTours(t *testing.T) {
	var requests int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&requests, 1)
		if got := r.URL.Query().Get("titles"); !strings.Contains(got, "Moscow") || !strings.Contains(got, "Missing City") {
			t.Fatalf("titles query = %q", got)
		}
		if ua := r.Header.Get("User-Agent"); !strings.Contains(ua, "GoTravel") {
			t.Fatalf("User-Agent = %q", ua)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"query": map[string]any{
				"pages": []map[string]any{
					{
						"pageid": 1,
						"title":  "Moscow",
						"extract": "Moscow is the capital of Russia. " +
							strings.Repeat("Red Square and the Kremlin are must-see places. ", 3),
						"thumbnail":   map[string]any{"source": "https://upload.wikimedia.org/moscow.jpg"},
						"coordinates": []map[string]any{{"lat": 55.7558, "lon": 37.6173}},
					},
					{"pageid": 2, "title": "Missing City", "missing": true},
				},
			},
		})
	}))
	defer srv.Close()

	src := NewSourceWithBaseURL(srv.URL)
	src.seeds = []destinationSeed{
		{Title: "Moscow", Country: "Russia"},
		{Title: "Missing City", Country: "Nowhere"},
	}
	if src.Name() != "wikivoyage" {
		t.Fatalf("name = %q", src.Name())
	}

	dests, err := src.FetchDestinations(context.Background())
	if err != nil {
		t.Fatalf("FetchDestinations: %v", err)
	}
	if len(dests) != 1 {
		t.Fatalf("destinations = %d, want 1", len(dests))
	}
	d := dests[0]
	if d.City != "Moscow" || d.Country != "Russia" || d.Source != "wikivoyage" {
		t.Fatalf("destination = %+v", d)
	}
	if d.ImageURL != "https://upload.wikimedia.org/moscow.jpg" {
		t.Fatalf("image = %q", d.ImageURL)
	}
	if d.ExternalID != "wikivoyage:city:1" {
		t.Fatalf("external id = %q", d.ExternalID)
	}
	if !strings.Contains(d.Description, "Red Square") || !strings.Contains(d.Description, "55.7558") {
		t.Fatalf("description = %q", d.Description)
	}

	tours, err := src.FetchTours(context.Background())
	if err != nil {
		t.Fatalf("FetchTours: %v", err)
	}
	if len(tours) != 1 {
		t.Fatalf("tours = %d, want 1", len(tours))
	}
	tour := tours[0]
	if tour.Source != "wikivoyage" || tour.DestinationID != d.ID {
		t.Fatalf("tour = %+v", tour)
	}
	if tour.ExternalID != "wikivoyage:tour:1" || !strings.Contains(tour.Description, "Wikivoyage") {
		t.Fatalf("tour = %+v", tour)
	}
	if tour.ImageURL != d.ImageURL || tour.DurationDays < 1 || tour.Price <= 0 {
		t.Fatalf("tour = %+v", tour)
	}
	if got := atomic.LoadInt32(&requests); got != 1 {
		t.Fatalf("requests = %d, want 1 (cached between destinations and tours)", got)
	}
}

func TestFetchDestinationsError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"error": map[string]any{"code": "badquery", "info": "no titles"},
		})
	}))
	defer srv.Close()

	src := NewSourceWithBaseURL(srv.URL)
	src.seeds = []destinationSeed{{Title: "Moscow", Country: "Russia"}}
	if _, err := src.FetchDestinations(context.Background()); err == nil {
		t.Fatal("expected error from Wikivoyage API error response")
	}
}
