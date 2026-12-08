package worldbank

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const worldBankBody = `[
  {"page":1,"pages":1,"per_page":"400","total":2},
  [
    {"id":"FRA","iso2Code":"FR","name":"France",
     "region":{"value":"Europe & Central Asia"},
     "incomeLevel":{"value":"High income"},
     "capitalCity":"Paris","latitude":"48.8566","longitude":"2.3522"},
    {"id":"AFE","iso2Code":"ZH","name":"Africa Eastern and Southern",
     "region":{"value":"Sub-Saharan Africa"},
     "incomeLevel":{"value":"Aggregates"},
     "capitalCity":"","latitude":"","longitude":""}
  ]
]`

func newWorldBankStub(t *testing.T) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(worldBankBody))
	}))
}

func TestFetchDestinationsSkipsAggregates(t *testing.T) {
	srv := newWorldBankStub(t)
	defer srv.Close()

	src := NewSourceWithBaseURL(srv.URL)
	dests, err := src.FetchDestinations(context.Background())
	if err != nil {
		t.Fatalf("FetchDestinations: %v", err)
	}
	if len(dests) != 1 {
		t.Fatalf("destinations = %d, want 1", len(dests))
	}
	d := dests[0]
	if d.City != "Paris" || d.Country != "France" {
		t.Fatalf("destination = %s/%s", d.City, d.Country)
	}
	if d.ExternalID != "worldbank:city:FR:Paris" {
		t.Fatalf("external id = %q", d.ExternalID)
	}
	if !strings.Contains(d.Description, "Europe & Central Asia") || !strings.Contains(d.Description, "High income") {
		t.Fatalf("description missing metadata: %q", d.Description)
	}
}

func TestFetchTours(t *testing.T) {
	srv := newWorldBankStub(t)
	defer srv.Close()

	src := NewSourceWithBaseURL(srv.URL)
	tours, err := src.FetchTours(context.Background())
	if err != nil {
		t.Fatalf("FetchTours: %v", err)
	}
	if len(tours) != 1 {
		t.Fatalf("tours = %d, want 1", len(tours))
	}
	if tours[0].Source != "worldbank" {
		t.Fatalf("source = %q", tours[0].Source)
	}
}

func TestCoordinates(t *testing.T) {
	srv := newWorldBankStub(t)
	defer srv.Close()

	src := NewSourceWithBaseURL(srv.URL)
	lat, lng, err := src.Coordinates(context.Background(), "FRA")
	if err != nil {
		t.Fatalf("Coordinates: %v", err)
	}
	if lat != 48.8566 || lng != 2.3522 {
		t.Fatalf("coords = %f,%f", lat, lng)
	}
}
