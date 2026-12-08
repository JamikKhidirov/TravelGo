package aggregator

import (
	"context"
	"testing"
)

func TestHotelSource(t *testing.T) {
	src := NewHotelSource()
	dests, err := src.FetchDestinations(context.Background())
	if err != nil {
		t.Fatalf("destinations: %v", err)
	}
	if len(dests) != len(hotelCities) {
		t.Fatalf("destinations = %d, want %d", len(dests), len(hotelCities))
	}
	tours, err := src.FetchTours(context.Background())
	if err != nil {
		t.Fatalf("tours: %v", err)
	}
	if len(tours) != 18 {
		t.Fatalf("tours = %d, want 18", len(tours))
	}
	info := src.Describe()
	if info.Kind != "msp" || info.RequiresAPIKey || !info.Tours || !info.Destinations {
		t.Fatalf("unexpected info: %+v", info)
	}
}

func TestCruiseSource(t *testing.T) {
	src := NewCruiseSource()
	tours, err := src.FetchTours(context.Background())
	if err != nil {
		t.Fatalf("tours: %v", err)
	}
	if len(tours) != 12 {
		t.Fatalf("tours = %d, want 12", len(tours))
	}
}

func TestExcursionSource(t *testing.T) {
	src := NewExcursionSource()
	dests, err := src.FetchDestinations(context.Background())
	if err != nil {
		t.Fatalf("destinations: %v", err)
	}
	if len(dests) != len(excursionCities) {
		t.Fatalf("destinations = %d, want %d", len(dests), len(excursionCities))
	}
}

func TestBusTickets(t *testing.T) {
	src := NewBusSource()
	tickets, err := src.FetchTickets(context.Background())
	if err != nil {
		t.Fatalf("tickets: %v", err)
	}
	if len(tickets) != 20 {
		t.Fatalf("tickets = %d, want 20", len(tickets))
	}
	seen := make(map[string]struct{}, len(tickets))
	for _, tk := range tickets {
		if tk.Type != "bus" {
			t.Fatalf("type = %q, want bus", tk.Type)
		}
		if tk.Source != "bus_msp_server" {
			t.Fatalf("source = %q", tk.Source)
		}
		if tk.OriginCity == "" || tk.DestinationCity == "" || tk.Price <= 0 {
			t.Fatalf("incomplete ticket: %+v", tk)
		}
		if _, ok := seen[tk.ExternalID]; ok {
			t.Fatalf("duplicate external id %q", tk.ExternalID)
		}
		seen[tk.ExternalID] = struct{}{}
	}
	if info := src.Describe(); !info.Tickets || info.Destinations || info.Tours {
		t.Fatalf("unexpected info: %+v", info)
	}
}
