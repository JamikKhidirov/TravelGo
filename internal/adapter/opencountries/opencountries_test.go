package opencountries

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestFetchDestinationsAndTours(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[
			{"name":{"common":"France"},"capital":["Paris"],"cca2":"FR","cca3":"FRA","region":"Europe","subregion":"Western Europe"},
			{"name":{"common":"Japan"},"capital":["Tokyo"],"cca2":"JP","cca3":"JPN","region":"Asia","subregion":"Eastern Asia"},
			{"name":{"common":"Antarctica"},"capital":[],"cca2":"AQ","cca3":"ATA","region":"Antarctic","subregion":""}
		]`))
	}))
	defer srv.Close()

	src := NewSourceWithBaseURL(srv.URL)
	if src.Name() != "open_countries" {
		t.Fatalf("name = %q", src.Name())
	}
	dests, err := src.FetchDestinations(context.Background())
	if err != nil {
		t.Fatalf("FetchDestinations: %v", err)
	}
	if len(dests) != 2 {
		t.Fatalf("destinations = %d, want 2", len(dests))
	}
	if dests[0].City != "Paris" || dests[0].Country != "France" || dests[0].Source != "open_countries" {
		t.Fatalf("first destination = %+v", dests[0])
	}
	if !strings.Contains(dests[0].Description, "Europe / Western Europe") {
		t.Fatalf("description = %q, want region/subregion", dests[0].Description)
	}
	tours, err := src.FetchTours(context.Background())
	if err != nil {
		t.Fatalf("FetchTours: %v", err)
	}
	if len(tours) != 2 || tours[0].Source != "open_countries" || !strings.Contains(tours[0].Title, "Paris") {
		t.Fatalf("tours = %+v", tours)
	}
	tickets, err := src.FetchTickets(context.Background())
	if err != nil || len(tickets) != 0 {
		t.Fatalf("tickets = %d, err = %v", len(tickets), err)
	}
	info := src.Describe()
	if info.Kind != "public-api" || info.RequiresAPIKey || !info.Destinations || !info.Tours || info.Tickets {
		t.Fatalf("describe = %+v", info)
	}
}

func TestBadJSONReturnsError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{}`))
	}))
	defer srv.Close()
	if _, err := NewSourceWithBaseURL(srv.URL).FetchDestinations(context.Background()); err == nil {
		t.Fatal("expected decode error")
	}
}
