package overpass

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
		data := r.URL.Query().Get("data")
		if !strings.Contains(data, "55.65000,37.45000,55.85000,37.85000") {
			t.Fatalf("unexpected Overpass query: %q", data)
		}
		if ua := r.Header.Get("User-Agent"); !strings.Contains(ua, "GoTravel") {
			t.Fatalf("User-Agent = %q", ua)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"elements": []map[string]any{
				{
					"type": "node", "id": 101, "lat": 55.751244, "lon": 37.618423,
					"tags": map[string]string{
						"name": "Red Square", "tourism": "attraction",
						"image": "https://upload.wikimedia.org/red-square.jpg",
					},
				},
				{
					"type": "way", "id": 202,
					"center": map[string]float64{"lat": 55.741, "lon": 37.615},
					"tags": map[string]string{
						"name": "Tretyakov Gallery", "tourism": "gallery",
						"wikimedia_commons": "File:Tretyakov Gallery.jpg",
						"wikipedia":         "en:Tretyakov Gallery",
						"addr:street":       "Lavrushinsky Lane",
						"addr:housenumber":  "10",
					},
				},
				{
					"type": "node", "id": 303, "lat": 55.75, "lon": 37.62,
					"tags": map[string]string{"tourism": "museum"},
				},
			},
		})
	}))
	defer srv.Close()

	src := NewSourceWithBaseURL(srv.URL)
	src.cities = []city{{
		Name: "Moscow", Country: "Russia", Slug: "moscow",
		South: 55.65, West: 37.45, North: 55.85, East: 37.85,
	}}
	if src.Name() != "osm_overpass" {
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
	if d.City != "Moscow" || d.Country != "Russia" || d.Source != "osm_overpass" {
		t.Fatalf("destination = %+v", d)
	}
	if d.ImageURL != "https://upload.wikimedia.org/red-square.jpg" {
		t.Fatalf("destination image = %q", d.ImageURL)
	}
	if d.ExternalID != "osm_overpass:city:moscow" {
		t.Fatalf("external id = %q", d.ExternalID)
	}

	tours, err := src.FetchTours(context.Background())
	if err != nil {
		t.Fatalf("FetchTours: %v", err)
	}
	if len(tours) != 2 {
		t.Fatalf("tours = %d, want 2 (unnamed POI skipped)", len(tours))
	}
	first := tours[0]
	if first.DestinationID != d.ID || first.Source != "osm_overpass" {
		t.Fatalf("first tour = %+v", first)
	}
	if first.Title != "Red Square (Moscow)" || first.DurationDays != 1 || first.Price <= 0 {
		t.Fatalf("first tour = %+v", first)
	}
	if !strings.Contains(first.Description, "Attraction in Moscow, Russia") ||
		!strings.Contains(first.Description, "55.75124") {
		t.Fatalf("first description = %q", first.Description)
	}

	second := tours[1]
	if second.ImageURL != "https://commons.wikimedia.org/wiki/Special:FilePath/Tretyakov%20Gallery.jpg?width=800" {
		t.Fatalf("second image = %q", second.ImageURL)
	}
	if !strings.Contains(second.Description, "Art gallery") ||
		!strings.Contains(second.Description, "Lavrushinsky Lane, 10") ||
		!strings.Contains(second.Description, "https://en.wikipedia.org/wiki/Tretyakov_Gallery") {
		t.Fatalf("second description = %q", second.Description)
	}
	if got := atomic.LoadInt32(&requests); got != 1 {
		t.Fatalf("requests = %d, want 1 (cached between destinations and tours)", got)
	}
}

func TestFetchBatchMultipleCities(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		data := r.URL.Query().Get("data")
		if !strings.Contains(data, "55.65000,37.45000,55.85000,37.85000") ||
			!strings.Contains(data, "48.80000,2.25000,48.92000,2.45000") {
			t.Fatalf("batch query missing a city bbox: %q", data)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"elements": []map[string]any{
				{"type": "node", "id": 1, "lat": 55.751, "lon": 37.618, "tags": map[string]string{"name": "Moscow Museum", "tourism": "museum"}},
				{"type": "node", "id": 2, "lat": 48.860, "lon": 2.337, "tags": map[string]string{"name": "Paris Museum", "tourism": "museum"}},
				{"type": "node", "id": 3, "lat": 55.752, "lon": 37.619, "tags": map[string]string{"name": "Moscow Gallery", "tourism": "gallery"}},
			},
		})
	}))
	defer srv.Close()

	src := NewSourceWithBaseURL(srv.URL)
	src.cities = []city{
		{Name: "Moscow", Country: "Russia", Slug: "moscow", South: 55.65, West: 37.45, North: 55.85, East: 37.85},
		{Name: "Paris", Country: "France", Slug: "paris", South: 48.80, West: 2.25, North: 48.92, East: 2.45},
	}
	dests, err := src.FetchDestinations(context.Background())
	if err != nil {
		t.Fatalf("FetchDestinations: %v", err)
	}
	if len(dests) != 2 {
		t.Fatalf("destinations = %d, want 2", len(dests))
	}
	tours, err := src.FetchTours(context.Background())
	if err != nil {
		t.Fatalf("FetchTours: %v", err)
	}
	if len(tours) != 3 {
		t.Fatalf("tours = %d, want 3", len(tours))
	}
	byTitle := make(map[string]string, len(tours))
	for _, tour := range tours {
		byTitle[tour.Title] = tour.DestinationID.String()
	}
	if byTitle["Moscow Museum (Moscow)"] != dests[0].ID.String() ||
		byTitle["Moscow Gallery (Moscow)"] != dests[0].ID.String() {
		t.Fatalf("Moscow tours linked to wrong destinations: %+v", byTitle)
	}
	if byTitle["Paris Museum (Paris)"] != dests[1].ID.String() {
		t.Fatalf("Paris tour linked to wrong destination: %+v", byTitle)
	}
}

func TestFetchDestinationsError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "bad request", http.StatusBadRequest)
	}))
	defer srv.Close()

	src := NewSourceWithBaseURL(srv.URL)
	src.cities = []city{{Name: "Moscow", Country: "Russia", Slug: "moscow"}}
	if _, err := src.FetchDestinations(context.Background()); err == nil {
		t.Fatal("expected error when Overpass returns 400")
	}
}
