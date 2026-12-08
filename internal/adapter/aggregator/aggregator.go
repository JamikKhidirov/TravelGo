// Package aggregator contains additional no-key MSP-style aggregators used to
// demonstrate a multi-provider catalog: hotels, cruises, excursions and bus
// tickets. They generate their offers locally, so they need no API keys and
// always work offline. The real public APIs live in the sibling adapter
// packages (cityapi, countriesnow, worldbank).
package aggregator

import (
	"context"
	"fmt"
	"math/rand"
	"time"

	"github.com/google/uuid"
	"go-travel/internal/model"
)

type city struct {
	Country string
	City    string
}

var (
	hotelCities = []city{
		{"ОАЭ", "Дубай"},
		{"Турция", "Анталья"},
		{"Испания", "Барселона"},
		{"Италия", "Рим"},
		{"Таиланд", "Пхукет"},
		{"Египет", "Шарм-Эль-Шейх"},
	}
	cruisePorts = []city{
		{"США", "Майами"},
		{"Испания", "Барселона"},
		{"Италия", "Венеция"},
		{"Греция", "Афины"},
		{"Австралия", "Сидней"},
		{"Сингапур", "Сингапур"},
	}
	excursionCities = []city{
		{"Франция", "Париж"},
		{"Япония", "Токио"},
		{"Турция", "Стамбул"},
		{"Египет", "Каир"},
		{"Чехия", "Прага"},
		{"Португалия", "Лиссабон"},
	}
)

// HotelSource агрегирует гостиничные пакеты (отель + перелёт + трансфер).
type HotelSource struct{ rand *rand.Rand }

// CruiseSource агрегирует круизные туры.
type CruiseSource struct{ rand *rand.Rand }

// ExcursionSource агрегирует экскурсионные туры.
type ExcursionSource struct{ rand *rand.Rand }

// BusSource агрегирует автобусные билеты.
type BusSource struct{ rand *rand.Rand }

// NewHotelSource создаёт агрегатор отелей.
func NewHotelSource() *HotelSource {
	return &HotelSource{rand: rand.New(rand.NewSource(time.Now().UnixNano() + 400))}
}

// NewCruiseSource создаёт агрегатор круизов.
func NewCruiseSource() *CruiseSource {
	return &CruiseSource{rand: rand.New(rand.NewSource(time.Now().UnixNano() + 500))}
}

// NewExcursionSource создаёт агрегатор экскурсий.
func NewExcursionSource() *ExcursionSource {
	return &ExcursionSource{rand: rand.New(rand.NewSource(time.Now().UnixNano() + 600))}
}

// NewBusSource создаёт агрегатор автобусных билетов.
func NewBusSource() *BusSource {
	return &BusSource{rand: rand.New(rand.NewSource(time.Now().UnixNano() + 700))}
}

// --- Hotel -----------------------------------------------------------------

func (s *HotelSource) Name() string { return "hotel_msp_server" }

func (s *HotelSource) Describe() model.SourceInfo {
	return model.SourceInfo{
		Name:           s.Name(),
		Kind:           "msp",
		Description:    "Синтетический MSP гостиничных пакетов: отель + перелёт + трансфер. Без ключа, данные генерируются локально.",
		RequiresAPIKey: false,
		Destinations:   true,
		Tours:          true,
	}
}

func (s *HotelSource) FetchDestinations(ctx context.Context) ([]model.Destination, error) {
	return buildDestinations(s.Name(), hotelCities, s.rand), nil
}

func (s *HotelSource) FetchTours(ctx context.Context) ([]model.Tour, error) {
	return buildTours(s.Name(), hotelCities, 18, 2, 7, []string{
		"Отель 5★ — %s",
		"Пакет «Всё включено» — %s",
		"Городской отель — %s",
		"Семейный курорт — %s",
	}, s.rand), nil
}

// --- Cruise ----------------------------------------------------------------

func (s *CruiseSource) Name() string { return "cruise_msp_server" }

func (s *CruiseSource) Describe() model.SourceInfo {
	return model.SourceInfo{
		Name:           s.Name(),
		Kind:           "msp",
		Description:    "Синтетический MSP круизных туров по морским портам. Без ключа, данные генерируются локально.",
		RequiresAPIKey: false,
		Destinations:   true,
		Tours:          true,
	}
}

func (s *CruiseSource) FetchDestinations(ctx context.Context) ([]model.Destination, error) {
	return buildDestinations(s.Name(), cruisePorts, s.rand), nil
}

func (s *CruiseSource) FetchTours(ctx context.Context) ([]model.Tour, error) {
	return buildTours(s.Name(), cruisePorts, 12, 5, 12, []string{
		"Круиз из %s",
		"Морское путешествие из %s",
		"Круиз «Острова» из %s",
	}, s.rand), nil
}

// --- Excursion -------------------------------------------------------------

func (s *ExcursionSource) Name() string { return "excursion_msp_server" }

func (s *ExcursionSource) Describe() model.SourceInfo {
	return model.SourceInfo{
		Name:           s.Name(),
		Kind:           "msp",
		Description:    "Синтетический MSP экскурсионных туров по городам. Без ключа, данные генерируются локально.",
		RequiresAPIKey: false,
		Destinations:   true,
		Tours:          true,
	}
}

func (s *ExcursionSource) FetchDestinations(ctx context.Context) ([]model.Destination, error) {
	return buildDestinations(s.Name(), excursionCities, s.rand), nil
}

func (s *ExcursionSource) FetchTours(ctx context.Context) ([]model.Tour, error) {
	return buildTours(s.Name(), excursionCities, 18, 1, 4, []string{
		"Обзорная экскурсия — %s",
		"Гастрономическая экскурсия — %s",
		"Исторический центр — %s",
		"Ночная экскурсия — %s",
	}, s.rand), nil
}

// --- Bus -------------------------------------------------------------------

func (s *BusSource) Name() string { return "bus_msp_server" }

func (s *BusSource) Describe() model.SourceInfo {
	return model.SourceInfo{
		Name:           s.Name(),
		Kind:           "msp",
		Description:    "Синтетический MSP автобусных билетов между городами. Без ключа, данные генерируются локально.",
		RequiresAPIKey: false,
		Tickets:        true,
	}
}

func (s *BusSource) FetchDestinations(ctx context.Context) ([]model.Destination, error) {
	return []model.Destination{}, nil
}

func (s *BusSource) FetchTours(ctx context.Context) ([]model.Tour, error) {
	return []model.Tour{}, nil
}

func (s *BusSource) FetchTickets(ctx context.Context) ([]model.Ticket, error) {
	routes := []struct {
		From, FromCountry, To, ToCountry string
	}{
		{"Москва", "Россия", "Санкт-Петербург", "Россия"},
		{"Москва", "Россия", "Казань", "Россия"},
		{"Казань", "Россия", "Нижний Новгород", "Россия"},
		{"Прага", "Чехия", "Вена", "Австрия"},
		{"Берлин", "Германия", "Прага", "Чехия"},
		{"Барселона", "Испания", "Мадрид", "Испания"},
		{"Рим", "Италия", "Флоренция", "Италия"},
		{"Стамбул", "Турция", "Анталья", "Турция"},
	}
	carriers := []string{"EcoBus", "CityCoach", "EuroLines", "MetroBus"}
	now := time.Now()
	var tickets []model.Ticket
	for i := 0; i < 20; i++ {
		r := routes[i%len(routes)]
		departure := now.Add(time.Duration(4+i*3) * time.Hour)
		tickets = append(tickets, model.Ticket{
			ID:                 uuid.New(),
			Type:               "bus",
			Provider:           s.Name(),
			OriginCity:         r.From,
			OriginCountry:      r.FromCountry,
			DestinationCity:    r.To,
			DestinationCountry: r.ToCountry,
			DepartureAt:        departure,
			ArrivalAt:          departure.Add(time.Duration(3+i%9) * time.Hour),
			Price:              15 + s.rand.Float64()*120,
			Currency:           "USD",
			Carrier:            carriers[s.rand.Intn(len(carriers))],
			Number:             fmt.Sprintf("BS-%d", 200+i),
			Class:              []string{"standard", "comfort"}[i%2],
			AvailableSeats:     8 + s.rand.Intn(40),
			Source:             s.Name(),
			ExternalID:         fmt.Sprintf("%s:ticket:%d", s.Name(), i),
		})
	}
	return tickets, nil
}

// buildDestinations turns a fixed city list into model destinations.
func buildDestinations(source string, cities []city, r *rand.Rand) []model.Destination {
	out := make([]model.Destination, 0, len(cities))
	for _, c := range cities {
		out = append(out, model.Destination{
			ID:          uuid.New(),
			Name:        c.City,
			Country:     c.Country,
			City:        c.City,
			Description: fmt.Sprintf("Направление %s в стране %s от партнёра %s.", c.City, c.Country, source),
			ImageURL:    fmt.Sprintf("https://picsum.photos/seed/%s-%s/800/600", source, c.City),
			Rating:      3.7 + r.Float64()*1.2,
			PriceFrom:   150 + r.Float64()*1500,
			Currency:    "USD",
			Source:      source,
			ExternalID:  fmt.Sprintf("%s:city:%s", source, c.City),
		})
	}
	return out
}

// buildTours creates count tours distributed over the given cities. Tours keep
// DestinationID empty; the sync links them to destinations of the same source.
func buildTours(source string, cities []city, count, minDays, maxDays int, titles []string, r *rand.Rand) []model.Tour {
	now := time.Now()
	out := make([]model.Tour, 0, count)
	for i := 0; i < count; i++ {
		c := cities[i%len(cities)]
		duration := minDays + i%(maxDays-minDays+1)
		start := now.AddDate(0, 0, i+2)
		out = append(out, model.Tour{
			ID:            uuid.New(),
			DestinationID: uuid.Nil,
			Title:         fmt.Sprintf(titles[i%len(titles)], c.City),
			Description:   fmt.Sprintf("Предложение от %s в городе %s (%s).", source, c.City, c.Country),
			Price:         200 + r.Float64()*3000,
			Currency:      "USD",
			DurationDays:  duration,
			StartDate:     start,
			EndDate:       start.AddDate(0, 0, duration),
			Available:     true,
			ImageURL:      fmt.Sprintf("https://picsum.photos/seed/%s-%d/800/600", source, i),
			Source:        source,
			ExternalID:    fmt.Sprintf("%s:tour:%d", source, i),
		})
	}
	return out
}
