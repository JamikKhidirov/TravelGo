package msp2

import (
	"context"
	"fmt"
	"math/rand"
	"time"

	"github.com/google/uuid"
	"go-travel/internal/model"
)

type MSP2Source struct {
	rand *rand.Rand
}

func NewMSP2Source() *MSP2Source {
	return &MSP2Source{rand: rand.New(rand.NewSource(time.Now().UnixNano() + 100))}
}

func (s *MSP2Source) Name() string {
	return "msp2_server"
}

// Describe implements service.SourceDescriber.
func (s *MSP2Source) Describe() model.SourceInfo {
	return model.SourceInfo{
		Name:           s.Name(),
		Kind:           "msp",
		Description:    "Демонстрационный MSP №2: направления, туры и билеты. Без ключа, генерируется локально.",
		RequiresAPIKey: false,
		Destinations:   true,
		Tours:          true,
		Tickets:        true,
	}
}

func (s *MSP2Source) FetchDestinations(ctx context.Context) ([]model.Destination, error) {
	countries := []struct {
		Country string
		Cities  []string
	}{
		{Country: "ОАЭ", Cities: []string{"Дубай", "Абу-Даби", "Аль-Айн"}},
		{Country: "Египет", Cities: []string{"Хургада", "Шарм-Эль-Шейх", "Марса-Алам"}},
		{Country: "Мальдивы", Cities: []string{"Мале", "Хулумале", "Атолл Баа"}},
		{Country: "Индия", Cities: []string{"Гואה", "Дели", "Мумбаи"}},
		{Country: "Чехия", Cities: []string{"Прага", "Брно", "Карлови Вары"}},
		{Country: "Хорватия", Cities: []string{"Загреб", "Сплит", "Дубровник"}},
	}

	var destinations []model.Destination
	for _, c := range countries {
		for _, city := range c.Cities {
			destinations = append(destinations, model.Destination{
				ID:          uuid.New(),
				Name:        city,
				Country:     c.Country,
				City:        city,
				Description: fmt.Sprintf("Премиум направление %s от MSP-2", city),
				ImageURL:    fmt.Sprintf("https://picsum.photos/seed/msp2-%s-%s/800/600", c.Country, city),
				Rating:      4.0 + s.rand.Float64()*1.0,
				PriceFrom:   500 + s.rand.Float64()*3000,
				Currency:    "USD",
				Source:      s.Name(),
				ExternalID:  fmt.Sprintf("%s:%s:%s", s.Name(), c.Country, city),
			})
		}
	}
	return destinations, nil
}

func (s *MSP2Source) FetchTours(ctx context.Context) ([]model.Tour, error) {
	titles := []string{
		"Роскошный отдых в ОАЭ",
		"Погружение в Египте",
		"Мальдивские острова",
		"Экзотика Индии",
		"Европейские каникулы",
		"Адриатическое побережье",
	}

	var tours []model.Tour
	now := time.Now()
	for i := 0; i < 20; i++ {
		start := now.AddDate(0, 0, i+2)
		end := start.AddDate(0, 0, 5+i%7)
		tours = append(tours, model.Tour{
			ID:            uuid.New(),
			DestinationID: uuid.New(),
			Title:         titles[s.rand.Intn(len(titles))],
			Description:   "Эксклюзивный тур от партнера MSP-2",
			Price:         800 + s.rand.Float64()*4000,
			Currency:      "USD",
			DurationDays:  5 + s.rand.Intn(12),
			StartDate:     start,
			EndDate:       end,
			Available:     true,
			ImageURL:      fmt.Sprintf("https://picsum.photos/seed/msp2-tour-%d/800/600", i),
			Source:        s.Name(),
			ExternalID:    fmt.Sprintf("%s:tour:%d", s.Name(), i),
		})
	}
	return tours, nil
}

var _ interface {
	FetchDestinations(context.Context) ([]model.Destination, error)
	FetchTours(context.Context) ([]model.Tour, error)
} = (*MSP2Source)(nil)

func (s *MSP2Source) FetchTickets(ctx context.Context) ([]model.Ticket, error) {
	routes := []struct {
		From, FromCountry, To, ToCountry string
	}{
		{"New York", "USA", "London", "United Kingdom"},
		{"London", "United Kingdom", "Paris", "France"},
		{"Dubai", "UAE", "Moscow", "Russia"},
		{"Tokyo", "Japan", "Seoul", "South Korea"},
		{"Barcelona", "Spain", "Lisbon", "Portugal"},
		{"Istanbul", "Turkey", "Berlin", "Germany"},
		{"Moscow", "Russia", "Yerevan", "Armenia"},
		{"Almaty", "Kazakhstan", "Moscow", "Russia"},
	}
	types := []string{"flight", "train"}
	now := time.Now()
	var tickets []model.Ticket
	for i := 0; i < 16; i++ {
		r := routes[i%len(routes)]
		t := types[i%len(types)]
		departure := now.Add(time.Duration(10+i*5) * time.Hour)
		duration := time.Duration(2+i%10) * time.Hour
		if t == "train" {
			duration = time.Duration(6+i%14) * time.Hour
		}
		carrier := "MSP2 Air"
		number := fmt.Sprintf("M2-%d", 200+i)
		class := "economy"
		if t == "train" {
			carrier = "MSP2 Rail"
			number = fmt.Sprintf("M2R-%d", 300+i)
			class = "second"
		}
		tickets = append(tickets, model.Ticket{
			ID:                 uuid.New(),
			Type:               t,
			Provider:           s.Name(),
			OriginCity:         r.From,
			OriginCountry:      r.FromCountry,
			DestinationCity:    r.To,
			DestinationCountry: r.ToCountry,
			DepartureAt:        departure,
			ArrivalAt:          departure.Add(duration),
			Price:              120 + s.rand.Float64()*900,
			Currency:           "USD",
			Carrier:            carrier,
			Number:             number,
			Class:              class,
			AvailableSeats:     10 + s.rand.Intn(80),
			Source:             s.Name(),
			ExternalID:         fmt.Sprintf("%s:ticket:%d", s.Name(), i),
		})
	}
	return tickets, nil
}

var _ interface {
	FetchTickets(context.Context) ([]model.Ticket, error)
} = (*MSP2Source)(nil)
