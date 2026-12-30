package countryjson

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
			{"country":"France","city":"Paris"},
			{"country":"Japan","city":"Tokyo"},
			{"country":"Antarctica","city":null},
			{"country":"France","city":"Paris"}
		]`))
	}))
	defer srv.Close()

	src := NewSourceWithBaseURL(srv.URL)
	if src.Name() != "countryjson" {
		t.Fatalf("name = %q", src.Name())
	}
	dests, err := src.FetchDestinations(context.Background())
	if err != nil {
		t.Fatalf("FetchDestinations: %v", err)
	}
	if len(dests) != 2 {
		t.Fatalf("destinations = %d, want 2 (empty city and duplicate skipped)", len(dests))
	}
	if dests[0].City != "Paris" || dests[0].Country != "France" || dests[0].Source != "countryjson" {
		t.Fatalf("first destination = %+v", dests[0])
	}
	tours, err := src.FetchTours(context.Background())
	if err != nil {
		t.Fatalf("FetchTours: %v", err)
	}
	if len(tours) != 2 || tours[0].Source != "countryjson" || !strings.Contains(tours[0].Title, "Paris") {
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
		_, _ = w.Write([]byte(`not json`))
	}))
	defer srv.Close()
	if _, err := NewSourceWithBaseURL(srv.URL).FetchDestinations(context.Background()); err == nil {
		t.Fatal("expected decode error")
	}
}
