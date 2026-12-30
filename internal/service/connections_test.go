package service

import (
	"context"
	"testing"
	"time"

	"go-travel/internal/adapter/regional"
	"go-travel/internal/i18n"
	"go-travel/internal/model"
)

func TestSynonymsKindAndCanonicalCity(t *testing.T) {
	en := i18n.SynonymsKind("Moscow", i18n.KindCity)
	if len(en) < 2 || en[0] != "Moscow" {
		t.Fatalf("SynonymsKind(Moscow) = %v", en)
	}
	foundRU := false
	for _, v := range en {
		if v == "Москва" {
			foundRU = true
		}
	}
	if !foundRU {
		t.Fatalf("SynonymsKind(Moscow) = %v, want Москва", en)
	}
	if i18n.CanonicalCity("Moscow") != i18n.CanonicalCity("Москва") {
		t.Fatal("CanonicalCity must match RU and EN names")
	}
	if got := i18n.SynonymsKind("Unknown City", i18n.KindCity); len(got) != 1 || got[0] != "Unknown City" {
		t.Fatalf("unknown term must stay single: %v", got)
	}
}

func TestComposeConnectionsLayoverAndContract(t *testing.T) {
	base := time.Date(2026, 12, 30, 8, 0, 0, 0, time.UTC)
	leg1 := model.Ticket{
		ID:                 [16]byte{1},
		Type:               "train",
		Provider:           "p1",
		OriginCity:         "Москва",
		OriginCountry:      "Россия",
		DestinationCity:    "Ростов-на-Дону",
		DestinationCountry: "Россия",
		DepartureAt:        base,
		ArrivalAt:          base.Add(6 * time.Hour),
		Price:              2000,
		Currency:           "RUB",
		Carrier:            "РЖД",
		Number:             "РЖД-1",
		Class:              "купе",
		AvailableSeats:     20,
		Source:             "s1",
		ExternalID:         "e1",
	}
	leg2 := model.Ticket{
		ID:                 [16]byte{2},
		Type:               "bus",
		Provider:           "p2",
		OriginCity:         "Rostov-on-Don",
		OriginCountry:      "Russia",
		DestinationCity:    "Makhachkala",
		DestinationCountry: "Russia",
		DepartureAt:        base.Add(8 * time.Hour),
		ArrivalAt:          base.Add(14 * time.Hour),
		Price:              1500,
		Currency:           "RUB",
		Carrier:            "Кавказ-Транс",
		Number:             "КБ-2",
		Class:              "стандарт",
		AvailableSeats:     12,
		Source:             "s2",
		ExternalID:         "e2",
	}
	tooEarly := leg2
	tooEarly.ID = [16]byte{3}
	tooEarly.OriginCity = "Ростов-на-Дону"
	tooEarly.DepartureAt = base.Add(6*time.Hour + 5*time.Minute)

	f := model.TicketFilter{Origin: "Moscow", Destination: "Makhachkala"}
	journeys := composeConnections([]model.Ticket{leg1}, []model.Ticket{leg2, tooEarly}, f, "departure_asc", "", true)
	if len(journeys) != 1 {
		t.Fatalf("journeys = %d, want 1 (too-early layover must be rejected)", len(journeys))
	}
	j := journeys[0]
	if j.OriginCity != "Москва" || j.DestinationCity != "Makhachkala" || j.Transfers != 1 {
		t.Fatalf("unexpected journey: %+v", j)
	}
	if j.Price != 3500 || j.Currency != "RUB" || j.AvailableSeats != 12 {
		t.Fatalf("price/currency/seats = %v/%s/%d", j.Price, j.Currency, j.AvailableSeats)
	}
	if len(j.Segments) != 2 || j.Segments[0].LayoverMinutes != 0 || j.Segments[1].LayoverMinutes != 120 {
		t.Fatalf("segments = %+v", j.Segments)
	}
	if j.ImageURL == "" || len(j.Photos) < 3 || j.ImageURL != j.Photos[0] {
		t.Fatalf("journey has no photo gallery: image=%q photos=%d", j.ImageURL, len(j.Photos))
	}
	for _, seg := range j.Segments {
		if seg.ImageURL == "" || len(seg.Photos) < 3 || seg.ImageURL != seg.Photos[0] {
			t.Fatalf("segment has no photo gallery: %+v", seg)
		}
	}
	i18n.EnrichTicket(&j, "en")
	if j.OriginCity != "Moscow" || j.DestinationCity != "Makhachkala" || j.Carrier != "Russian Railways + Kavkaz-Trans" {
		t.Fatalf("localized journey = %+v", j)
	}
	if j.Segments[0].OriginCity != "Moscow" || j.Segments[1].DestinationCity != "Makhachkala" {
		t.Fatalf("localized segments = %+v", j.Segments)
	}
}

func TestCombineWithConnectionsKeepsDirectFirstAndPaginates(t *testing.T) {
	direct := []model.Ticket{{ID: [16]byte{1}}, {ID: [16]byte{2}}}
	conns := []model.Ticket{{ID: [16]byte{3}}, {ID: [16]byte{4}}, {ID: [16]byte{5}}}
	p := &model.Pagination{Page: 1, PageSize: 4}
	page, total := combineWithConnections(direct, 2, conns, p)
	if total != 5 || len(page) != 4 {
		t.Fatalf("page1 total=%d len=%d, want 5/4", total, len(page))
	}
	if page[0].ID != direct[0].ID || page[1].ID != direct[1].ID || page[2].ID != conns[0].ID || page[3].ID != conns[1].ID {
		t.Fatalf("unexpected order on page 1: %+v", page)
	}
	p = &model.Pagination{Page: 2, PageSize: 4}
	page, total = combineWithConnections(nil, 2, conns, p)
	if total != 5 || len(page) != 1 || page[0].ID != conns[2].ID {
		t.Fatalf("page2 total=%d page=%+v", total, page)
	}
	// No direct tickets: behaves like paginating connections.
	p = &model.Pagination{Page: 1, PageSize: 2}
	page, total = combineWithConnections(nil, 0, conns, p)
	if total != 3 || len(page) != 2 || page[0].ID != conns[0].ID || page[1].ID != conns[1].ID {
		t.Fatalf("direct-less page total=%d page=%+v", total, page)
	}
	p = &model.Pagination{Page: 9, PageSize: 2}
	page, total = combineWithConnections(nil, 0, conns, p)
	if total != 3 || len(page) != 0 {
		t.Fatalf("out-of-range page total=%d len=%d", total, len(page))
	}
}

func TestConnectionsMoscowToMakhachkalaHaveTrainsAndMixedModes(t *testing.T) {
	ctx := context.Background()
	var outbound, inbound []model.Ticket
	originKey := i18n.CanonicalCity("Moscow")
	destKey := i18n.CanonicalCity("Makhachkala")
	for _, src := range regional.AllSources() {
		tickets, err := src.FetchTickets(ctx)
		if err != nil {
			t.Fatalf("%s: %v", src.Name(), err)
		}
		for _, tk := range tickets {
			from := i18n.CanonicalCity(tk.OriginCity)
			to := i18n.CanonicalCity(tk.DestinationCity)
			if from == originKey && to != destKey {
				outbound = append(outbound, tk)
			}
			if to == destKey && from != originKey {
				inbound = append(inbound, tk)
			}
		}
	}

	var trainsOut, trainsIn []model.Ticket
	for _, tk := range outbound {
		if tk.Type == "train" {
			trainsOut = append(trainsOut, tk)
		}
	}
	for _, tk := range inbound {
		if tk.Type == "train" {
			trainsIn = append(trainsIn, tk)
		}
	}
	trainFilter := model.TicketFilter{Origin: "Moscow", Destination: "Makhachkala", Type: "train"}
	trainJourneys := composeConnections(trainsOut, trainsIn, trainFilter, "departure_asc", "train", true)
	if len(trainJourneys) < 2 {
		t.Fatalf("train connections = %d, want several trains", len(trainJourneys))
	}
	for _, j := range trainJourneys {
		if j.Transfers != 1 || len(j.Segments) != 2 {
			t.Fatalf("bad transfer journey: %+v", j)
		}
		for _, seg := range j.Segments {
			if seg.Type != "train" {
				t.Fatalf("train-only query returned %s leg", seg.Type)
			}
		}
	}

	mixedFilter := model.TicketFilter{Origin: "Moscow", Destination: "Makhachkala"}
	mixed := composeConnections(outbound, inbound, mixedFilter, "departure_asc", "", true)
	if len(mixed) < 2 {
		t.Fatalf("mixed connections = %d, want several options", len(mixed))
	}
	hasTrain, hasMixed := false, false
	for _, j := range mixed {
		a, b := j.Segments[0].Type, j.Segments[1].Type
		if a == "train" && b == "train" {
			hasTrain = true
		}
		if a != b {
			hasMixed = true
		}
	}
	if !hasTrain || !hasMixed {
		t.Fatalf("connections must include trains and mixed modes (hasTrain=%v, hasMixed=%v)", hasTrain, hasMixed)
	}
	// Without an explicit type the result should be diversified across mode
	// combinations, so the first page contains trains as well as other modes.
	if len(mixed) >= 2 && connectionCombo(mixed[0]) == connectionCombo(mixed[1]) {
		t.Fatalf("first two connections have the same mode combo: %s", connectionCombo(mixed[0]))
	}
}
