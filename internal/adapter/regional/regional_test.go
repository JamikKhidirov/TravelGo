package regional

import (
	"context"
	"strings"
	"testing"

	"github.com/google/uuid"
	"go-travel/internal/i18n"
	"go-travel/internal/model"
)

func TestAllSourcesCountAndUniqueNames(t *testing.T) {
	sources := AllSources()
	if len(sources) < 125 {
		t.Fatalf("sources = %d, want at least 125", len(sources))
	}
	seen := map[string]bool{}
	for _, src := range sources {
		name := src.Name()
		if seen[name] {
			t.Fatalf("duplicate source name %q", name)
		}
		seen[name] = true
		info := src.Describe()
		if info.Name != name || info.Kind != "msp" || info.RequiresAPIKey {
			t.Fatalf("unexpected Describe() for %s: %+v", name, info)
		}
		if !info.Tickets && !info.Hotels && !(info.Destinations && info.Tours) {
			t.Fatalf("source %s advertises no data: %+v", name, info)
		}
		if info.Hotels {
			if _, ok := src.(interface {
				FetchHotels(context.Context) ([]model.Hotel, error)
			}); !ok {
				t.Fatalf("source %s advertises hotels but has no FetchHotels", name)
			}
		}
	}
	for _, required := range []string{
		"ru_rail_msp_server", "ru_air_msp_server", "ru_bus_msp_server", "ru_resort_msp_server",
		"ru_rail_siberia_msp_server", "ru_air_far_east_msp_server", "ru_bus_caucasus_msp_server",
		"ru_rail_premium_msp_server", "ru_spa_msp_server", "ru_winter_msp_server", "ru_cis_tour_msp_server",
		"ru_rail_caucasus_msp_server", "ru_air_caucasus_msp_server", "ru_bus_caucasus_extra_msp_server",
		"cis_rail_extra_msp_server", "intl_rail_extra_msp_server", "intl_air_extra_msp_server",
		"intl_bus_extra_msp_server", "lowcost_air_extra_msp_server", "ru_hotel_msp_server",
		"ru_sanatorium_caucasus_msp_server", "intl_tour_extra_msp_server",
		"ru_rail_center_extra_msp_server", "ru_air_center_extra_msp_server",
		"intl_rail_extra2_msp_server", "intl_air_extra2_msp_server",
		"ru_hotel_moscow_msp_server", "ru_hotel_sochi_msp_server",
		"ru_hotel_caucasus_msp_server", "ru_hotel_sanatorium_msp_server",
		"intl_hotel_turkey_msp_server", "intl_hotel_europe_msp_server",
	} {
		if !seen[required] {
			t.Fatalf("missing required source %q", required)
		}
	}
}

func TestTicketSourcesProduceValidLocalizedTickets(t *testing.T) {
	ctx := context.Background()
	totalTickets := 0
	for _, src := range AllSources() {
		tickets, err := src.FetchTickets(ctx)
		if err != nil {
			t.Fatalf("%s FetchTickets: %v", src.Name(), err)
		}
		if len(tickets) == 0 {
			continue
		}
		totalTickets += len(tickets)
		ids := map[string]bool{}
		for i := range tickets {
			tk := tickets[i]
			if tk.Source != src.Name() || tk.Provider != src.Name() {
				t.Fatalf("%s ticket has wrong source/provider: %+v", src.Name(), tk)
			}
			if tk.Type != "flight" && tk.Type != "train" && tk.Type != "bus" {
				t.Fatalf("%s ticket has invalid type %q", src.Name(), tk.Type)
			}
			if tk.OriginCity == "" || tk.DestinationCity == "" || tk.Carrier == "" || tk.Price <= 0 {
				t.Fatalf("%s ticket incomplete: %+v", src.Name(), tk)
			}
			if !tk.ArrivalAt.After(tk.DepartureAt) {
				t.Fatalf("%s ticket arrival not after departure: %+v", src.Name(), tk)
			}
			if ids[tk.ExternalID] {
				t.Fatalf("%s duplicate external_id %q", src.Name(), tk.ExternalID)
			}
			ids[tk.ExternalID] = true
			if tk.Translations != nil {
				t.Fatalf("source must not pre-fill translations")
			}

			// Every generated ticket must be fully translatable to both RU and EN.
			raw := tk
			i18n.EnrichTicket(&tk, "")
			en := tk.Translations[i18n.LangEN]
			ru := tk.Translations[i18n.LangRU]
			for label, fields := range map[string]model.TicketTranslation{"en": en, "ru": ru} {
				for field, value := range map[string]string{
					"origin_city": fields.OriginCity, "origin_country": fields.OriginCountry,
					"destination_city": fields.DestinationCity, "destination_country": fields.DestinationCountry,
					"carrier": fields.Carrier, "class": fields.Class,
				} {
					if strings.TrimSpace(value) == "" {
						t.Fatalf("%s ticket %+v: %s %s is empty", src.Name(), raw, label, field)
					}
				}
			}
			// Unknown-to-dictionary values are returned as-is, so a missing
			// dictionary entry shows up as identical RU and EN values.
			for field, pair := range map[string][2]string{
				"origin_city":         {raw.OriginCity, en.OriginCity},
				"destination_city":    {raw.DestinationCity, en.DestinationCity},
				"origin_country":      {raw.OriginCountry, en.OriginCountry},
				"destination_country": {raw.DestinationCountry, en.DestinationCountry},
				"carrier":             {raw.Carrier, en.Carrier},
			} {
				// Same value in RU and EN is only suspicious when the raw value
				// is Cyrillic (it must have been translated to English).
				if hasCyrillic(pair[0]) && hasCyrillic(pair[1]) {
					t.Fatalf("%s ticket %+v: %s was not translated to English (%q)", src.Name(), raw, field, pair[1])
				}
			}
		}
	}
	if totalTickets < 2000 {
		t.Fatalf("ticket sources produced only %d tickets, want a large catalog (>=2000)", totalTickets)
	}
	for _, src := range AllSources() {
		tickets, err := src.FetchTickets(context.Background())
		if err != nil {
			t.Fatalf("%s FetchTickets: %v", src.Name(), err)
		}
		for _, tk := range tickets {
			if tk.ImageURL == "" || len(tk.Photos) == 0 {
				t.Fatalf("%s ticket %s has no photos", src.Name(), tk.ExternalID)
			}
		}
	}
}

func TestHotelSourcesProducePhotos(t *testing.T) {
	ctx := context.Background()
	hotelSources, totalHotels := 0, 0
	for _, src := range AllSources() {
		info := src.Describe()
		if !info.Hotels {
			continue
		}
		hotelSources++
		hs, ok := src.(interface {
			FetchHotels(context.Context) ([]model.Hotel, error)
		})
		if !ok {
			t.Fatalf("%s advertises hotels but does not implement FetchHotels", src.Name())
		}
		hotels, err := hs.FetchHotels(ctx)
		if err != nil {
			t.Fatalf("%s FetchHotels: %v", src.Name(), err)
		}
		if len(hotels) == 0 {
			t.Fatalf("%s returned no hotels", src.Name())
		}
		totalHotels += len(hotels)
		seen := map[string]bool{}
		for _, h := range hotels {
			if h.Source != src.Name() || h.ExternalID == "" || h.Name == "" || h.City == "" || h.Country == "" {
				t.Fatalf("%s hotel incomplete: %+v", src.Name(), h)
			}
			if seen[h.ExternalID] {
				t.Fatalf("%s duplicate hotel external_id %q", src.Name(), h.ExternalID)
			}
			seen[h.ExternalID] = true
			if h.PricePerNight <= 0 || h.Stars < 3 || h.Rating <= 0 {
				t.Fatalf("%s hotel has invalid price/stars/rating: %+v", src.Name(), h)
			}
			if h.ImageURL == "" || len(h.Photos) < 3 || h.ImageURL != h.Photos[0] {
				t.Fatalf("%s hotel %s has no photo gallery: image=%q photos=%d", src.Name(), h.Name, h.ImageURL, len(h.Photos))
			}
			if len(h.Amenities) == 0 {
				t.Fatalf("%s hotel %s has no amenities", src.Name(), h.Name)
			}
		}
	}
	if hotelSources < 20 || totalHotels < 350 {
		t.Fatalf("hotel catalog too small: sources=%d hotels=%d", hotelSources, totalHotels)
	}
}

func TestTourSourcesProduceDestinationsAndTours(t *testing.T) {
	ctx := context.Background()
	totalDests, totalTours := 0, 0
	for _, src := range AllSources() {
		dests, err := src.FetchDestinations(ctx)
		if err != nil {
			t.Fatalf("%s FetchDestinations: %v", src.Name(), err)
		}
		tours, err := src.FetchTours(ctx)
		if err != nil {
			t.Fatalf("%s FetchTours: %v", src.Name(), err)
		}
		if len(dests) == 0 && len(tours) == 0 {
			continue
		}
		totalDests += len(dests)
		totalTours += len(tours)
		if len(dests) == 0 || len(tours) == 0 {
			t.Fatalf("%s: tours sources must expose both destinations and tours", src.Name())
		}
		destExt := map[string]bool{}
		for _, d := range dests {
			if d.Source != src.Name() || d.ExternalID == "" {
				t.Fatalf("%s destination incomplete: %+v", src.Name(), d)
			}
			if destExt[d.ExternalID] {
				t.Fatalf("%s duplicate destination external_id %q", src.Name(), d.ExternalID)
			}
			destExt[d.ExternalID] = true
		}
		for _, tour := range tours {
			if tour.Source != src.Name() || tour.ExternalID == "" || tour.Title == "" || tour.Price <= 0 || tour.DurationDays <= 0 {
				t.Fatalf("%s tour incomplete: %+v", src.Name(), tour)
			}
			if tour.DestinationID != uuid.Nil {
				t.Fatalf("%s tour must leave DestinationID empty for sync: %+v", src.Name(), tour)
			}
			if !tour.EndDate.After(tour.StartDate) {
				t.Fatalf("%s tour end_date must be after start_date: %+v", src.Name(), tour)
			}
		}
	}
	if totalDests < 180 || totalTours < 450 {
		t.Fatalf("tour sources too small: destinations=%d tours=%d", totalDests, totalTours)
	}
}

func TestRussianTicketSourcesUseRubles(t *testing.T) {
	ctx := context.Background()
	want := map[string]bool{"ru_rail_msp_server": true, "ru_air_msp_server": true, "ru_bus_msp_server": true, "charter_air_msp_server": true}
	for _, src := range AllSources() {
		if !want[src.Name()] {
			continue
		}
		tickets, err := src.FetchTickets(ctx)
		if err != nil {
			t.Fatalf("%s: %v", src.Name(), err)
		}
		if len(tickets) == 0 {
			t.Fatalf("%s returned no tickets", src.Name())
		}
		for _, tk := range tickets {
			if tk.Currency != "RUB" {
				t.Fatalf("%s ticket currency = %q, want RUB", src.Name(), tk.Currency)
			}
			if tk.OriginCountry != "Россия" {
				t.Fatalf("%s ticket origin country = %q, want Россия", src.Name(), tk.OriginCountry)
			}
		}
	}
}

func hasCyrillic(s string) bool {
	for _, r := range s {
		if (r >= 'А' && r <= 'я') || r == 'Ё' || r == 'ё' {
			return true
		}
	}
	return false
}
