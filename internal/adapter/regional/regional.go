// Package regional contains additional no-key MSP servers: Russian rail, air
// and bus tickets, Russian tour/voucher offers (resorts, Golden Ring, Baikal,
// Altai, Karelia, Caucasus) and international transport aggregators (CIS rail,
// European rail, international buses, low-cost, charter and premium flights).
//
// Every source generates deterministic external IDs and prices in the local
// currency (RUB for Russian offers, USD for international ones) so the catalog
// can be synced repeatedly into PostgreSQL without duplicates.
package regional

import (
	"context"
	"fmt"
	"math"
	"math/rand"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
	"go-travel/internal/model"
)

// Source is the full source contract implemented by every regional server.
type Source interface {
	Name() string
	FetchDestinations(context.Context) ([]model.Destination, error)
	FetchTours(context.Context) ([]model.Tour, error)
	FetchTickets(context.Context) ([]model.Ticket, error)
	Describe() model.SourceInfo
}

// Route describes a point-to-point ticket route.
type Route struct {
	From, FromCountry string
	To, ToCountry     string
}

// TicketConfig configures a synthetic transport MSP server.
type TicketConfig struct {
	Source        string
	Description   string
	Type          string // flight | train | bus
	Currency      string
	NumberPrefix  string
	Routes        []Route
	Carriers      []string
	Classes       []string
	PriceMin      float64
	PriceMax      float64
	Count         int
	MinDuration   time.Duration
	MaxDuration   time.Duration
	DepartureStep time.Duration
	StartOffset   time.Duration
}

// TicketSource generates tickets for one transport provider.
type TicketSource struct {
	cfg  TicketConfig
	rand *rand.Rand
}

// Name implements Source.
func (s *TicketSource) Name() string { return s.cfg.Source }

// Describe implements Source.
func (s *TicketSource) Describe() model.SourceInfo {
	return model.SourceInfo{
		Name:           s.cfg.Source,
		Kind:           "msp",
		Description:    s.cfg.Description,
		RequiresAPIKey: false,
		Tickets:        true,
	}
}

// FetchDestinations implements Source: ticket-only servers have no destinations.
func (s *TicketSource) FetchDestinations(ctx context.Context) ([]model.Destination, error) {
	return []model.Destination{}, nil
}

// FetchTours implements Source: ticket-only servers have no tours.
func (s *TicketSource) FetchTours(ctx context.Context) ([]model.Tour, error) {
	return []model.Tour{}, nil
}

// FetchTickets implements Source.
func (s *TicketSource) FetchTickets(ctx context.Context) ([]model.Ticket, error) {
	now := time.Now()
	out := make([]model.Ticket, 0, s.cfg.Count)
	for i := 0; i < s.cfg.Count; i++ {
		r := s.cfg.Routes[i%len(s.cfg.Routes)]
		departure := now.Add(s.cfg.StartOffset + time.Duration(i)*s.cfg.DepartureStep)
		duration := s.cfg.MinDuration
		if span := s.cfg.MaxDuration - s.cfg.MinDuration; span > 0 {
			duration += time.Duration(s.rand.Int63n(int64(span)))
		}
		price := s.cfg.PriceMin + s.rand.Float64()*(s.cfg.PriceMax-s.cfg.PriceMin)
		price = math.Round(price*100) / 100
		photos := model.PhotoGallery(fmt.Sprintf("%s-%d", s.cfg.Source, i), 3)
		out = append(out, model.Ticket{
			ID:                 uuid.New(),
			Type:               s.cfg.Type,
			Provider:           s.cfg.Source,
			OriginCity:         r.From,
			OriginCountry:      r.FromCountry,
			DestinationCity:    r.To,
			DestinationCountry: r.ToCountry,
			DepartureAt:        departure,
			ArrivalAt:          departure.Add(duration),
			Price:              price,
			Currency:           s.cfg.Currency,
			Carrier:            s.cfg.Carriers[s.rand.Intn(len(s.cfg.Carriers))],
			Number:             fmt.Sprintf("%s-%d", s.cfg.NumberPrefix, 100+i),
			Class:              s.cfg.Classes[i%len(s.cfg.Classes)],
			AvailableSeats:     5 + s.rand.Intn(90),
			Source:             s.cfg.Source,
			ExternalID:         fmt.Sprintf("%s:ticket:%d", s.cfg.Source, i),
			ImageURL:           photos[0],
			Photos:             photos,
		})
	}
	return out, nil
}

// City is a destination offered by a tour MSP server.
type City struct {
	Country string
	City    string
}

// TourConfig configures a synthetic tour/voucher MSP server.
type TourConfig struct {
	Source      string
	Description string
	Currency    string
	Cities      []City
	TourTitles  []string // fmt pattern with one %s for the city name
	TourCount   int
	MinDays     int
	MaxDays     int
	PriceMin    float64
	PriceMax    float64
}

// TourSource generates destinations and tours (voucher-ready offers) for one
// regional tour operator.
type TourSource struct {
	cfg  TourConfig
	rand *rand.Rand
}

// Name implements Source.
func (s *TourSource) Name() string { return s.cfg.Source }

// Describe implements Source.
func (s *TourSource) Describe() model.SourceInfo {
	return model.SourceInfo{
		Name:           s.cfg.Source,
		Kind:           "msp",
		Description:    s.cfg.Description,
		RequiresAPIKey: false,
		Destinations:   true,
		Tours:          true,
	}
}

// FetchDestinations implements Source.
func (s *TourSource) FetchDestinations(ctx context.Context) ([]model.Destination, error) {
	out := make([]model.Destination, 0, len(s.cfg.Cities))
	for _, c := range s.cfg.Cities {
		price := s.cfg.PriceMin + s.rand.Float64()*(s.cfg.PriceMax-s.cfg.PriceMin)
		out = append(out, model.Destination{
			ID:          uuid.New(),
			Name:        c.City,
			Country:     c.Country,
			City:        c.City,
			Description: fmt.Sprintf("Направление %s (%s) от партнёра %s.", c.City, c.Country, s.cfg.Source),
			ImageURL:    fmt.Sprintf("https://picsum.photos/seed/%s-%s/800/600", s.cfg.Source, c.City),
			Rating:      math.Round((3.8+s.rand.Float64()*1.1)*100) / 100,
			PriceFrom:   math.Round(price*100) / 100,
			Currency:    s.cfg.Currency,
			Source:      s.cfg.Source,
			ExternalID:  fmt.Sprintf("%s:city:%s", s.cfg.Source, c.City),
		})
	}
	return out, nil
}

// FetchTours implements Source. DestinationID is left empty: the sync service
// links each tour to a destination of the same source.
func (s *TourSource) FetchTours(ctx context.Context) ([]model.Tour, error) {
	now := time.Now()
	days := s.cfg.MaxDays - s.cfg.MinDays + 1
	if days < 1 {
		days = 1
	}
	out := make([]model.Tour, 0, s.cfg.TourCount)
	for i := 0; i < s.cfg.TourCount; i++ {
		c := s.cfg.Cities[i%len(s.cfg.Cities)]
		duration := s.cfg.MinDays + i%days
		start := now.AddDate(0, 0, i+2)
		price := s.cfg.PriceMin + s.rand.Float64()*(s.cfg.PriceMax-s.cfg.PriceMin)
		out = append(out, model.Tour{
			ID:            uuid.New(),
			DestinationID: uuid.Nil,
			Title:         fmt.Sprintf(s.cfg.TourTitles[i%len(s.cfg.TourTitles)], c.City),
			Description:   fmt.Sprintf("Предложение от %s: %s, %s. Тур готов к оформлению ваучера.", s.cfg.Source, c.City, c.Country),
			Price:         math.Round(price*100) / 100,
			Currency:      s.cfg.Currency,
			DurationDays:  duration,
			StartDate:     start,
			EndDate:       start.AddDate(0, 0, duration),
			Available:     true,
			ImageURL:      fmt.Sprintf("https://picsum.photos/seed/%s-%d/800/600", s.cfg.Source, i),
			Source:        s.cfg.Source,
			ExternalID:    fmt.Sprintf("%s:tour:%d", s.cfg.Source, i),
		})
	}
	return out, nil
}

// FetchTickets implements Source: tour-only servers have no tickets.
func (s *TourSource) FetchTickets(ctx context.Context) ([]model.Ticket, error) {
	return []model.Ticket{}, nil
}

// HotelConfig configures a synthetic hotel MSP server.
type HotelConfig struct {
	Source      string
	Description string
	Currency    string
	Cities      []City
	HotelNames  []string // fmt pattern with one %s for the city name
	Amenities   []string
	Count       int
	PriceMin    float64
	PriceMax    float64
	StarMin     int
	StarMax     int
}

// HotelSource generates bookable hotels with photo galleries for one hotel
// provider. It implements Source and additionally FetchHotels.
type HotelSource struct {
	cfg  HotelConfig
	rand *rand.Rand
}

// Name implements Source.
func (s *HotelSource) Name() string { return s.cfg.Source }

// Describe implements Source.
func (s *HotelSource) Describe() model.SourceInfo {
	return model.SourceInfo{
		Name:           s.cfg.Source,
		Kind:           "msp",
		Description:    s.cfg.Description,
		RequiresAPIKey: false,
		Hotels:         true,
	}
}

// FetchDestinations implements Source: hotel-only servers have no destinations.
func (s *HotelSource) FetchDestinations(ctx context.Context) ([]model.Destination, error) {
	return []model.Destination{}, nil
}

// FetchTours implements Source: hotel-only servers have no tours.
func (s *HotelSource) FetchTours(ctx context.Context) ([]model.Tour, error) {
	return []model.Tour{}, nil
}

// FetchTickets implements Source: hotel-only servers have no tickets.
func (s *HotelSource) FetchTickets(ctx context.Context) ([]model.Ticket, error) {
	return []model.Ticket{}, nil
}

// FetchHotels implements HotelSource.
func (s *HotelSource) FetchHotels(ctx context.Context) ([]model.Hotel, error) {
	out := make([]model.Hotel, 0, s.cfg.Count)
	starsSpan := s.cfg.StarMax - s.cfg.StarMin + 1
	if starsSpan < 1 {
		starsSpan = 1
	}
	for i := 0; i < s.cfg.Count; i++ {
		c := s.cfg.Cities[i%len(s.cfg.Cities)]
		name := fmt.Sprintf(s.cfg.HotelNames[i%len(s.cfg.HotelNames)], c.City)
		price := s.cfg.PriceMin + s.rand.Float64()*(s.cfg.PriceMax-s.cfg.PriceMin)
		photos := model.PhotoGallery(fmt.Sprintf("%s-%d", s.cfg.Source, i), 5)
		stars := s.cfg.StarMin + i%starsSpan
		out = append(out, model.Hotel{
			ID:            uuid.New(),
			Name:          name,
			City:          c.City,
			Country:       c.Country,
			Address:       fmt.Sprintf("%s, %s, %d", c.City, c.Country, 1+i%40),
			Stars:         stars,
			Rating:        math.Round((3.8+s.rand.Float64()*1.1)*100) / 100,
			PricePerNight: math.Round(price*100) / 100,
			Currency:      s.cfg.Currency,
			Description:   fmt.Sprintf("Отель «%s» в городе %s (%s) от партнёра %s. %d★, удобное расположение и фото галерея.", name, c.City, c.Country, s.cfg.Source, stars),
			ImageURL:      photos[0],
			Photos:        photos,
			Amenities:     pq.StringArray(s.cfg.Amenities),
			Source:        s.cfg.Source,
			ExternalID:    fmt.Sprintf("%s:hotel:%d", s.cfg.Source, i),
		})
	}
	return out, nil
}

func route(from, fromCountry, to, toCountry string) Route {
	return Route{From: from, FromCountry: fromCountry, To: to, ToCountry: toCountry}
}

func ru(from, to string) Route { return route(from, "Россия", to, "Россия") }

// AllSources returns the 125 regional MSP servers in registration order: the
// 15 base servers, 30 from extra.go, 30 from extra2.go and 50 more from
// extra3.go (15 rail, 15 air and 20 hotel servers, all returning photos).
func AllSources() []Source {
	seed := time.Now().UnixNano()
	tickets := append(ticketConfigs(), extraTicketConfigs()...)
	tickets = append(tickets, extraTicketConfigs2()...)
	tickets = append(tickets, extraTicketConfigs3()...)
	tours := append(tourConfigs(), extraTourConfigs()...)
	tours = append(tours, extraTourConfigs2()...)
	hotels := extraHotelConfigs()
	out := make([]Source, 0, len(tickets)+len(tours)+len(hotels))
	i := 0
	for _, cfg := range tickets {
		i++
		out = append(out, &TicketSource{cfg: cfg, rand: rand.New(rand.NewSource(seed + int64(1000+i)))})
	}
	for _, cfg := range tours {
		i++
		out = append(out, &TourSource{cfg: cfg, rand: rand.New(rand.NewSource(seed + int64(1000+i)))})
	}
	for _, cfg := range hotels {
		i++
		out = append(out, &HotelSource{cfg: cfg, rand: rand.New(rand.NewSource(seed + int64(1000+i)))})
	}
	return out
}

func ticketConfigs() []TicketConfig {
	return []TicketConfig{
		// --- Russian tickets (RUB) -----------------------------------------
		{
			Source:       "ru_rail_msp_server",
			Description:  "Российские ЖД-билеты (РЖД, ФПК, Гранд Сервис Экспресс): поезда между городами России, цены в рублях. Без ключа, генерируется локально.",
			Type:         "train",
			Currency:     "RUB",
			NumberPrefix: "РЖД",
			Routes: []Route{
				ru("Москва", "Санкт-Петербург"),
				ru("Москва", "Казань"),
				ru("Москва", "Нижний Новгород"),
				ru("Москва", "Сочи"),
				ru("Москва", "Екатеринбург"),
				ru("Москва", "Новосибирск"),
				ru("Москва", "Калининград"),
				ru("Москва", "Мурманск"),
				ru("Санкт-Петербург", "Москва"),
				ru("Казань", "Сочи"),
				ru("Ростов-на-Дону", "Краснодар"),
				ru("Самара", "Уфа"),
				ru("Екатеринбург", "Тюмень"),
				ru("Новосибирск", "Красноярск"),
				ru("Иркутск", "Владивосток"),
				ru("Москва", "Ярославль"),
				ru("Москва", "Воронеж"),
				ru("Москва", "Волгоград"),
				ru("Москва", "Саратов"),
				ru("Москва", "Пермь"),
				ru("Москва", "Челябинск"),
				ru("Москва", "Омск"),
				ru("Санкт-Петербург", "Петрозаводск"),
				ru("Москва", "Тула"),
			},
			Carriers:      []string{"РЖД", "ФПК", "Гранд Сервис Экспресс", "РЖД"},
			Classes:       []string{"плацкарт", "купе", "СВ", "сидячий"},
			PriceMin:      1200,
			PriceMax:      9500,
			Count:         40,
			MinDuration:   3 * time.Hour,
			MaxDuration:   60 * time.Hour,
			DepartureStep: 4 * time.Hour,
			StartOffset:   6 * time.Hour,
		},
		{
			Source:       "ru_air_msp_server",
			Description:  "Российские авиабилеты (Аэрофлот, Россия, Победа, S7, Уральские авиалинии и др.): рейсы между городами России, цены в рублях. Без ключа, генерируется локально.",
			Type:         "flight",
			Currency:     "RUB",
			NumberPrefix: "RU",
			Routes: []Route{
				ru("Москва", "Сочи"),
				ru("Москва", "Санкт-Петербург"),
				ru("Москва", "Казань"),
				ru("Москва", "Екатеринбург"),
				ru("Москва", "Новосибирск"),
				ru("Москва", "Калининград"),
				ru("Москва", "Мурманск"),
				ru("Москва", "Владивосток"),
				ru("Москва", "Иркутск"),
				ru("Москва", "Краснодар"),
				ru("Москва", "Симферополь"),
				ru("Москва", "Минеральные Воды"),
				ru("Москва", "Махачкала"),
				ru("Москва", "Уфа"),
				ru("Москва", "Самара"),
				ru("Москва", "Тюмень"),
				ru("Санкт-Петербург", "Сочи"),
				ru("Санкт-Петербург", "Москва"),
				ru("Новосибирск", "Владивосток"),
				ru("Екатеринбург", "Сочи"),
				ru("Казань", "Симферополь"),
				ru("Москва", "Омск"),
			},
			Carriers:      []string{"Аэрофлот", "Россия", "Победа", "S7 Airlines", "Уральские авиалинии", "Smartavia", "Nordwind Airlines", "Red Wings", "ЮВТ Аэро", "ИрАэро", "Якутия", "Аврора"},
			Classes:       []string{"эконом", "комфорт", "бизнес"},
			PriceMin:      2900,
			PriceMax:      19000,
			Count:         40,
			MinDuration:   1 * time.Hour,
			MaxDuration:   9 * time.Hour,
			DepartureStep: 2 * time.Hour,
			StartOffset:   3 * time.Hour,
		},
		{
			Source:       "ru_bus_msp_server",
			Description:  "Российские автобусные билеты (РусЛайн, Экспресс-Авто, междугородние линии): рейсы между городами России, цены в рублях. Без ключа, генерируется локально.",
			Type:         "bus",
			Currency:     "RUB",
			NumberPrefix: "АВ",
			Routes: []Route{
				ru("Москва", "Тула"),
				ru("Москва", "Калуга"),
				ru("Москва", "Рязань"),
				ru("Москва", "Владимир"),
				ru("Москва", "Ярославль"),
				ru("Москва", "Тверь"),
				ru("Москва", "Нижний Новгород"),
				ru("Санкт-Петербург", "Великий Новгород"),
				ru("Санкт-Петербург", "Псков"),
				ru("Казань", "Чебоксары"),
				ru("Ростов-на-Дону", "Краснодар"),
				ru("Краснодар", "Сочи"),
				ru("Сочи", "Геленджик"),
				ru("Екатеринбург", "Челябинск"),
				ru("Новосибирск", "Томск"),
				ru("Симферополь", "Ялта"),
				ru("Симферополь", "Севастополь"),
				ru("Пятигорск", "Нальчик"),
				ru("Махачкала", "Дербент"),
				ru("Иркутск", "Листвянка"),
			},
			Carriers:      []string{"РусЛайн", "Экспресс-Авто", "Междугородние линии", "Кавказ-Транс", "Сибирь-Экспресс", "АвтоЛайн"},
			Classes:       []string{"стандарт", "комфорт", "бизнес"},
			PriceMin:      400,
			PriceMax:      3200,
			Count:         36,
			MinDuration:   1 * time.Hour,
			MaxDuration:   14 * time.Hour,
			DepartureStep: 3 * time.Hour,
			StartOffset:   4 * time.Hour,
		},
		// --- International transport (USD) ---------------------------------
		{
			Source:       "cis_rail_msp_server",
			Description:  "ЖД-билеты по СНГ: Казахстан, Узбекистан, Беларусь, Азербайджан, Грузия, Армения, Кыргызстан. Без ключа, генерируется локально.",
			Type:         "train",
			Currency:     "USD",
			NumberPrefix: "CIS",
			Routes: []Route{
				route("Moscow", "Russia", "Minsk", "Belarus"),
				route("Minsk", "Belarus", "Brest", "Belarus"),
				route("Almaty", "Kazakhstan", "Astana", "Kazakhstan"),
				route("Tashkent", "Uzbekistan", "Samarkand", "Uzbekistan"),
				route("Tashkent", "Uzbekistan", "Bukhara", "Uzbekistan"),
				route("Baku", "Azerbaijan", "Tbilisi", "Georgia"),
				route("Tbilisi", "Georgia", "Yerevan", "Armenia"),
				route("Bishkek", "Kyrgyzstan", "Almaty", "Kazakhstan"),
				route("Astana", "Kazakhstan", "Almaty", "Kazakhstan"),
				route("Samarkand", "Uzbekistan", "Bukhara", "Uzbekistan"),
				route("Moscow", "Russia", "Tashkent", "Uzbekistan"),
				route("Yekaterinburg", "Russia", "Astana", "Kazakhstan"),
			},
			Carriers:      []string{"Belarusian Railway", "Kazakhstan Temir Zholy", "Uzbekistan Railways", "Georgian Railway", "Armenian Railways", "Russian Railways"},
			Classes:       []string{"second", "sleeper", "first"},
			PriceMin:      30,
			PriceMax:      260,
			Count:         28,
			MinDuration:   4 * time.Hour,
			MaxDuration:   36 * time.Hour,
			DepartureStep: 5 * time.Hour,
			StartOffset:   8 * time.Hour,
		},
		{
			Source:       "intl_rail_msp_server",
			Description:  "ЖД-билеты по Европе (EuroRail, TGV, ICE, Frecciarossa, AVE, Railjet, Thalys, Eurostar): популярные маршруты между странами ЕС и Великобританией. Без ключа, генерируется локально.",
			Type:         "train",
			Currency:     "USD",
			NumberPrefix: "EU",
			Routes: []Route{
				route("Paris", "France", "Berlin", "Germany"),
				route("Paris", "France", "Amsterdam", "Netherlands"),
				route("Rome", "Italy", "Milan", "Italy"),
				route("Madrid", "Spain", "Barcelona", "Spain"),
				route("Vienna", "Austria", "Prague", "Czech Republic"),
				route("Berlin", "Germany", "Amsterdam", "Netherlands"),
				route("Brussels", "Belgium", "Paris", "France"),
				route("London", "United Kingdom", "Paris", "France"),
				route("Zurich", "Switzerland", "Milan", "Italy"),
				route("Munich", "Germany", "Vienna", "Austria"),
				route("Venice", "Italy", "Florence", "Italy"),
				route("Paris", "France", "Brussels", "Belgium"),
			},
			Carriers:      []string{"EuroRail", "TGV", "ICE", "Frecciarossa", "AVE", "Railjet", "Thalys", "Eurostar"},
			Classes:       []string{"second", "first", "sleeper"},
			PriceMin:      25,
			PriceMax:      240,
			Count:         32,
			MinDuration:   1 * time.Hour,
			MaxDuration:   15 * time.Hour,
			DepartureStep: 3 * time.Hour,
			StartOffset:   5 * time.Hour,
		},
		{
			Source:       "intl_bus_msp_server",
			Description:  "Международные автобусные билеты (FlixBus, Eurolines, RegioJet, BlaBlaCar Bus, ALSA, Itabus) по Европе. Без ключа, генерируется локально.",
			Type:         "bus",
			Currency:     "USD",
			NumberPrefix: "IB",
			Routes: []Route{
				route("Prague", "Czech Republic", "Vienna", "Austria"),
				route("Berlin", "Germany", "Prague", "Czech Republic"),
				route("Barcelona", "Spain", "Madrid", "Spain"),
				route("Rome", "Italy", "Florence", "Italy"),
				route("Paris", "France", "Brussels", "Belgium"),
				route("Amsterdam", "Netherlands", "Brussels", "Belgium"),
				route("Vienna", "Austria", "Budapest", "Hungary"),
				route("Prague", "Czech Republic", "Berlin", "Germany"),
				route("Milan", "Italy", "Venice", "Italy"),
				route("Munich", "Germany", "Prague", "Czech Republic"),
				route("Warsaw", "Poland", "Berlin", "Germany"),
				route("Lisbon", "Portugal", "Porto", "Portugal"),
			},
			Carriers:      []string{"FlixBus", "Eurolines", "RegioJet", "BlaBlaCar Bus", "ALSA", "Itabus"},
			Classes:       []string{"standard", "comfort"},
			PriceMin:      10,
			PriceMax:      85,
			Count:         30,
			MinDuration:   2 * time.Hour,
			MaxDuration:   16 * time.Hour,
			DepartureStep: 3 * time.Hour,
			StartOffset:   4 * time.Hour,
		},
		{
			Source:       "lowcost_air_msp_server",
			Description:  "Лоукост-авиабилеты (Ryanair, EasyJet, Wizz Air, Vueling, Eurowings, Transavia) по Европе. Без ключа, генерируется локально.",
			Type:         "flight",
			Currency:     "USD",
			NumberPrefix: "LC",
			Routes: []Route{
				route("London", "United Kingdom", "Barcelona", "Spain"),
				route("Paris", "France", "Rome", "Italy"),
				route("Berlin", "Germany", "Madrid", "Spain"),
				route("Vienna", "Austria", "London", "United Kingdom"),
				route("Dublin", "Ireland", "Amsterdam", "Netherlands"),
				route("Warsaw", "Poland", "Paris", "France"),
				route("Prague", "Czech Republic", "Milan", "Italy"),
				route("Budapest", "Hungary", "Barcelona", "Spain"),
				route("Amsterdam", "Netherlands", "Lisbon", "Portugal"),
				route("Brussels", "Belgium", "Rome", "Italy"),
				route("Madrid", "Spain", "Paris", "France"),
				route("Athens", "Greece", "Berlin", "Germany"),
			},
			Carriers:      []string{"Ryanair", "EasyJet", "Wizz Air", "Vueling", "Eurowings", "Transavia"},
			Classes:       []string{"economy", "standard"},
			PriceMin:      19,
			PriceMax:      180,
			Count:         36,
			MinDuration:   1 * time.Hour,
			MaxDuration:   5 * time.Hour,
			DepartureStep: 2 * time.Hour,
			StartOffset:   3 * time.Hour,
		},
		{
			Source:       "charter_air_msp_server",
			Description:  "Чартерные авиабилеты из России (Azur Air, Royal Flight, Pegas Fly, iFly, Corendon, Southwind, UTair, Nordwind): Турция, Египет, ОАЭ, Таиланд, цены в рублях. Без ключа, генерируется локально.",
			Type:         "flight",
			Currency:     "RUB",
			NumberPrefix: "CH",
			Routes: []Route{
				ru("Москва", "Анталья"),
				route("Москва", "Россия", "Шарм-Эль-Шейх", "Египет"),
				route("Москва", "Россия", "Хургада", "Египет"),
				ru("Санкт-Петербург", "Анталья"),
				route("Москва", "Россия", "Дубай", "ОАЭ"),
				route("Москва", "Россия", "Пхукет", "Таиланд"),
				ru("Екатеринбург", "Анталья"),
				route("Казань", "Россия", "Дубай", "ОАЭ"),
				route("Москва", "Россия", "Бодрум", "Турция"),
				route("Новосибирск", "Россия", "Пхукет", "Таиланд"),
			},
			Carriers:      []string{"Azur Air", "Royal Flight", "Pegas Fly", "iFly", "Corendon Airlines", "Southwind Airlines", "UTair", "Nordwind Airlines"},
			Classes:       []string{"эконом", "комфорт", "бизнес"},
			PriceMin:      12000,
			PriceMax:      65000,
			Count:         30,
			MinDuration:   3 * time.Hour,
			MaxDuration:   11 * time.Hour,
			DepartureStep: 3 * time.Hour,
			StartOffset:   5 * time.Hour,
		},
		{
			Source:       "premium_air_msp_server",
			Description:  "Премиальные авиабилеты (Emirates, Qatar Airways, Singapore Airlines, Turkish Airlines, Lufthansa, British Airways, Air France, KLM): бизнес и первый класс между хабами. Без ключа, генерируется локально.",
			Type:         "flight",
			Currency:     "USD",
			NumberPrefix: "PR",
			Routes: []Route{
				route("Dubai", "UAE", "London", "United Kingdom"),
				route("Doha", "Qatar", "Paris", "France"),
				route("Singapore", "Singapore", "Sydney", "Australia"),
				route("Tokyo", "Japan", "New York", "USA"),
				route("Dubai", "UAE", "New York", "USA"),
				route("Istanbul", "Turkey", "New York", "USA"),
				route("London", "United Kingdom", "Singapore", "Singapore"),
				route("Paris", "France", "Tokyo", "Japan"),
				route("Frankfurt", "Germany", "Dubai", "UAE"),
				route("Amsterdam", "Netherlands", "Dubai", "UAE"),
				route("New York", "USA", "London", "United Kingdom"),
				route("Dubai", "UAE", "Singapore", "Singapore"),
			},
			Carriers:      []string{"Emirates", "Qatar Airways", "Singapore Airlines", "Turkish Airlines", "Lufthansa", "British Airways", "Air France", "KLM"},
			Classes:       []string{"business", "first"},
			PriceMin:      900,
			PriceMax:      6500,
			Count:         28,
			MinDuration:   5 * time.Hour,
			MaxDuration:   14 * time.Hour,
			DepartureStep: 4 * time.Hour,
			StartOffset:   6 * time.Hour,
		},
	}
}

func tourConfigs() []TourConfig {
	return []TourConfig{
		{
			Source:      "ru_resort_msp_server",
			Description: "Российские курорты (Сочи, Анапа, Геленджик, Крым, Калининград): пляжные туры и санатории, цены в рублях. Без ключа, генерируется локально.",
			Currency:    "RUB",
			Cities: []City{
				{"Россия", "Сочи"}, {"Россия", "Анапа"}, {"Россия", "Геленджик"},
				{"Россия", "Ялта"}, {"Россия", "Севастополь"}, {"Россия", "Калининград"},
				{"Россия", "Светлогорск"}, {"Россия", "Зеленоградск"}, {"Россия", "Туапсе"},
			},
			TourTitles: []string{
				"Пляжный тур в %s",
				"Санаторий «Здоровье» — %s",
				"Отдых на море — %s",
				"Семейный курорт — %s",
			},
			TourCount: 24, MinDays: 5, MaxDays: 14, PriceMin: 18000, PriceMax: 95000,
		},
		{
			Source:      "ru_golden_ring_msp_server",
			Description: "Золотое кольцо России: Ярославль, Кострома, Владимир, Суздаль, Иваново, Ростов Великий, Сергиев Посад, Переславль-Залесский. Туры в рублях, без ключа.",
			Currency:    "RUB",
			Cities: []City{
				{"Россия", "Ярославль"}, {"Россия", "Кострома"}, {"Россия", "Владимир"},
				{"Россия", "Суздаль"}, {"Россия", "Иваново"}, {"Россия", "Ростов Великий"},
				{"Россия", "Сергиев Посад"}, {"Россия", "Переславль-Залесский"},
			},
			TourTitles: []string{
				"Золотое кольцо: %s",
				"Выходные в %s",
				"Исторический тур — %s",
				"Гастротур по Золотому кольцу — %s",
			},
			TourCount: 20, MinDays: 2, MaxDays: 5, PriceMin: 9000, PriceMax: 45000,
		},
		{
			Source:      "ru_baikal_msp_server",
			Description: "Байкал: Иркутск, Листвянка, Ольхон, Улан-Удэ, Северобайкальск. Зимние и летние туры в рублях, без ключа.",
			Currency:    "RUB",
			Cities: []City{
				{"Россия", "Иркутск"}, {"Россия", "Листвянка"}, {"Россия", "Ольхон"},
				{"Россия", "Улан-Удэ"}, {"Россия", "Северобайкальск"},
			},
			TourTitles: []string{
				"Байкал: %s",
				"Ледовый Байкал — %s",
				"Тур на Байкал из %s",
				"Эко-тур на Байкал — %s",
			},
			TourCount: 15, MinDays: 4, MaxDays: 9, PriceMin: 25000, PriceMax: 110000,
		},
		{
			Source:      "ru_altai_msp_server",
			Description: "Горный Алтай: Барнаул, Горно-Алтайск, Белокуриха, Чемал, Акташ. Треккинг и оздоровительные туры в рублях, без ключа.",
			Currency:    "RUB",
			Cities: []City{
				{"Россия", "Барнаул"}, {"Россия", "Горно-Алтайск"}, {"Россия", "Белокуриха"},
				{"Россия", "Чемал"}, {"Россия", "Акташ"},
			},
			TourTitles: []string{
				"Алтай: %s",
				"Горный Алтай — %s",
				"Треккинг на Алтае — %s",
				"Тур выходного дня — %s",
			},
			TourCount: 15, MinDays: 3, MaxDays: 10, PriceMin: 18000, PriceMax: 95000,
		},
		{
			Source:      "ru_karelia_msp_server",
			Description: "Карелия: Петрозаводск, Сортавала, Рускеала, Кондопога, Кемь. Туры и экскурсии в рублях, без ключа.",
			Currency:    "RUB",
			Cities: []City{
				{"Россия", "Петрозаводск"}, {"Россия", "Сортавала"}, {"Россия", "Рускеала"},
				{"Россия", "Кондопога"}, {"Россия", "Кемь"},
			},
			TourTitles: []string{
				"Карелия: %s",
				"Рускеала и водопады — %s",
				"Тур в Карелию — %s",
				"Зимняя Карелия — %s",
			},
			TourCount: 15, MinDays: 3, MaxDays: 7, PriceMin: 15000, PriceMax: 70000,
		},
		{
			Source:      "ru_caucasus_msp_server",
			Description: "Кавказ: Пятигорск, Кисловодск, Ессентуки, Нальчик, Владикавказ, Дербент, Махачкала, Грозный. Санатории и горные туры в рублях, без ключа.",
			Currency:    "RUB",
			Cities: []City{
				{"Россия", "Пятигорск"}, {"Россия", "Кисловодск"}, {"Россия", "Ессентуки"},
				{"Россия", "Нальчик"}, {"Россия", "Владикавказ"}, {"Россия", "Дербент"},
				{"Россия", "Махачкала"}, {"Россия", "Грозный"},
			},
			TourTitles: []string{
				"Кавказ: %s",
				"Санаторий в %s",
				"Термальные источники — %s",
				"Горный Кавказ — %s",
			},
			TourCount: 20, MinDays: 4, MaxDays: 12, PriceMin: 14000, PriceMax: 80000,
		},
	}
}
