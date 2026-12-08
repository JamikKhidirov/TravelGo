package countriesnow

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func newStub(t *testing.T, body string, status int) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v0.1/countries/capital" {
			t.Errorf("unexpected path %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
}

const capitalsBody = `{"error":false,"msg":"countries and capitals retrieved","data":[
  {"name":"France","capital":"Paris","iso2":"FR","iso3":"FRA"},
  {"name":"Japan","capital":"Tokyo","iso2":"JP","iso3":"JPN"},
  {"name":"Antarctica","capital":"","iso2":"AQ","iso3":"ATA"}
]}`

func TestFetchDestinations(t *testing.T) {
	srv := newStub(t, capitalsBody, http.StatusOK)
	defer srv.Close()

	src := NewSourceWithBaseURL(srv.URL)
	dests, err := src.FetchDestinations(context.Background())
	if err != nil {
		t.Fatalf("FetchDestinations: %v", err)
	}
	// Two countries have capitals, Antarctica is skipped.
	if len(dests) != 2 {
		t.Fatalf("destinations = %d, want 2", len(dests))
	}
	first := dests[0]
	if first.City != "Paris" || first.Country != "France" {
		t.Fatalf("first destination = %s/%s, want Paris/France", first.City, first.Country)
	}
	if first.Source != "countriesnow" {
		t.Fatalf("source = %q", first.Source)
	}
	if first.ExternalID != "countriesnow:city:FR:Paris" {
		t.Fatalf("external id = %q", first.ExternalID)
	}
}

func TestFetchToursMatchesDestinations(t *testing.T) {
	srv := newStub(t, capitalsBody, http.StatusOK)
	defer srv.Close()

	src := NewSourceWithBaseURL(srv.URL)
	tours, err := src.FetchTours(context.Background())
	if err != nil {
		t.Fatalf("FetchTours: %v", err)
	}
	if len(tours) != 2 {
		t.Fatalf("tours = %d, want 2", len(tours))
	}
	if tours[0].Source != "countriesnow" {
		t.Fatalf("source = %q", tours[0].Source)
	}
	if !strings.Contains(tours[0].Title, "Paris") {
		t.Fatalf("title = %q, want it to mention Paris", tours[0].Title)
	}
}

func TestAPIErrorIsReturned(t *testing.T) {
	srv := newStub(t, `{"error":true,"msg":"boom","data":null}`, http.StatusOK)
	defer srv.Close()

	src := NewSourceWithBaseURL(srv.URL)
	if _, err := src.FetchDestinations(context.Background()); err == nil || !strings.Contains(err.Error(), "boom") {
		t.Fatalf("err = %v, want boom", err)
	}
}
