package service

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"go-travel/internal/model"
)

type plainSource struct{}

func (plainSource) Name() string { return "plain" }
func (plainSource) FetchDestinations(context.Context) ([]model.Destination, error) {
	return nil, nil
}
func (plainSource) FetchTours(context.Context) ([]model.Tour, error) { return nil, nil }

type ticketSource struct{ plainSource }

func (ticketSource) Name() string { return "tickets" }
func (ticketSource) FetchTickets(context.Context) ([]model.Ticket, error) {
	return nil, nil
}

type describedSource struct{ plainSource }

func (describedSource) Name() string { return "described" }
func (describedSource) Describe() model.SourceInfo {
	return model.SourceInfo{
		Name:           "described",
		Kind:           "public-api",
		Description:    "public source",
		RequiresAPIKey: false,
		Destinations:   true,
	}
}

func TestSourcesDeriveCapabilities(t *testing.T) {
	svc := NewSyncService(nil, plainSource{}, ticketSource{}, describedSource{})
	infos := svc.Sources()
	if len(infos) != 3 {
		t.Fatalf("sources = %d, want 3", len(infos))
	}

	plain := infos[0]
	if plain.Name != "plain" || plain.Kind != "msp" {
		t.Fatalf("plain = %+v", plain)
	}
	if !plain.Destinations || !plain.Tours || plain.Tickets {
		t.Fatalf("plain capabilities = %+v", plain)
	}

	tickets := infos[1]
	if tickets.Name != "tickets" || !tickets.Tickets {
		t.Fatalf("tickets = %+v", tickets)
	}

	described := infos[2]
	if described.Kind != "public-api" || !described.Destinations || described.Tours {
		t.Fatalf("described = %+v", described)
	}
}

func TestSourcesEmpty(t *testing.T) {
	svc := NewSyncService(nil)
	if got := svc.Sources(); len(got) != 0 {
		t.Fatalf("sources = %v, want empty", got)
	}
}

func TestResolveTourDestination(t *testing.T) {
	first := uuid.New()
	second := uuid.New()
	storedFirst := uuid.New()
	storedSecond := uuid.New()
	ids := []uuid.UUID{storedFirst, storedSecond}
	idMap := map[uuid.UUID]uuid.UUID{
		first:  storedFirst,
		second: storedSecond,
	}

	if got := resolveTourDestination(second, idMap, ids, 0); got != storedSecond {
		t.Fatalf("mapped destination = %s, want %s", got, storedSecond)
	}
	if got := resolveTourDestination(uuid.Nil, idMap, ids, 2); got != storedFirst {
		t.Fatalf("modulo fallback = %s, want %s", got, storedFirst)
	}
	if got := resolveTourDestination(uuid.New(), idMap, ids, 1); got != storedSecond {
		t.Fatalf("unknown fallback = %s, want %s", got, storedSecond)
	}
	if got := resolveTourDestination(first, idMap, nil, 0); got != uuid.Nil {
		t.Fatalf("empty destinations = %s, want nil", got)
	}
}
