package external

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"math/rand"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"

	"go-travel/internal/model"
)

// DemoData is the catalog returned by the bundled REST and gRPC demo MSP
// servers. It exists so both external connectors can be exercised end-to-end
// without third-party credentials; point configs/config.yaml at real servers
// to replace it.
type DemoData struct {
	Destinations []model.Destination `json:"destinations"`
	Tours        []model.Tour        `json:"tours"`
	Tickets      []model.Ticket      `json:"tickets"`
	Hotels       []model.Hotel       `json:"hotels"`
}

// GenerateDemoData builds a small Russian catalog (RUB, with photos).
func GenerateDemoData(source string) DemoData {
	rnd := rand.New(rand.NewSource(time.Now().UnixNano()))
	now := time.Now().UTC().Truncate(time.Minute)

	cities := []struct{ City, Country string }{
		{"Москва", "Россия"},
		{"Санкт-Петербург", "Россия"},
		{"Казань", "Россия"},
		{"Сочи", "Россия"},
		{"Махачкала", "Россия"},
	}

	destinations := make([]model.Destination, 0, len(cities))
	for i, c := range cities {
		gallery := model.PhotoGallery(fmt.Sprintf("%s-dest-%d", source, i), 1)
		destinations = append(destinations, model.Destination{
			ID:          uuid.New(),
			Name:        c.City,
			City:        c.City,
			Country:     c.Country,
			Description: fmt.Sprintf("%s — город из каталога внешнего MSP %s.", c.City, source),
			ImageURL:    gallery[0],
			Rating:      math.Round((4.3+rnd.Float64()*0.6)*100) / 100,
			PriceFrom:   math.Round((3500+rnd.Float64()*9000)*100) / 100,
			Currency:    "RUB",
			Source:      source,
			ExternalID:  fmt.Sprintf("%s:destination:%d", source, i),
		})
	}

	tourTitles := []string{
		"Выходные в Москве",
		"Петербург: белые ночи",
		"Казань за 3 дня",
		"Сочи: море и горы",
		"Дагестан: Махачкала и Дербент",
		"Золотое кольцо России",
	}
	tours := make([]model.Tour, 0, len(tourTitles))
	for i, title := range tourTitles {
		c := cities[i%len(cities)]
		days := 2 + i%5
		start := now.Add(time.Duration(24*(i+3)) * time.Hour)
		tours = append(tours, model.Tour{
			ID:           uuid.New(),
			Title:        fmt.Sprintf("%s (%s)", title, c.City),
			Description:  fmt.Sprintf("Авторский тур «%s» от внешнего MSP %s. Проживание, экскурсии и фотоотчёт включены.", title, source),
			Price:        math.Round((12000+rnd.Float64()*28000)*100) / 100,
			Currency:     "RUB",
			DurationDays: days,
			StartDate:    start,
			EndDate:      start.Add(time.Duration(days*24) * time.Hour),
			Available:    true,
			ImageURL:     model.PhotoGallery(fmt.Sprintf("%s-tour-%d", source, i), 1)[0],
			Source:       source,
			ExternalID:   fmt.Sprintf("%s:tour:%d", source, i),
		})
	}

	type route struct {
		from, to, typ, carrier, class string
		base                          float64
	}
	routes := []route{
		{"Москва", "Санкт-Петербург", "train", "РЖД", "купе", 1800},
		{"Москва", "Казань", "train", "РЖД", "плацкарт", 2200},
		{"Санкт-Петербург", "Москва", "train", "Сапсан", "сидячий", 2500},
		{"Москва", "Сочи", "flight", "Аэрофлот", "эконом", 5200},
		{"Москва", "Махачкала", "flight", "Победа", "эконом", 4100},
		{"Казань", "Сочи", "flight", "S7 Airlines", "эконом", 6300},
		{"Москва", "Санкт-Петербург", "flight", "Победа", "эконом", 2900},
		{"Сочи", "Москва", "flight", "Россия", "комфорт", 5800},
	}
	tickets := make([]model.Ticket, 0, len(routes))
	for i, r := range routes {
		dep := now.Add(time.Duration(6+i*5) * time.Hour)
		dur := time.Duration(2+i%7) * time.Hour
		if r.typ == "flight" {
			dur = time.Duration(2+i%3) * time.Hour
		}
		gallery := model.PhotoGallery(fmt.Sprintf("%s-ticket-%d", source, i), 3)
		price := math.Round((r.base+rnd.Float64()*r.base*0.6)*100) / 100
		tickets = append(tickets, model.Ticket{
			ID:                 uuid.New(),
			Type:               r.typ,
			Provider:           source,
			OriginCity:         r.from,
			OriginCountry:      "Россия",
			DestinationCity:    r.to,
			DestinationCountry: "Россия",
			DepartureAt:        dep,
			ArrivalAt:          dep.Add(dur),
			Price:              price,
			Currency:           "RUB",
			Carrier:            r.carrier,
			Number:             fmt.Sprintf("%s-%d", map[string]string{"train": "T", "flight": "F"}[r.typ], 100+i),
			Class:              r.class,
			AvailableSeats:     10 + i,
			Source:             source,
			ExternalID:         fmt.Sprintf("%s:ticket:%d", source, i),
			ImageURL:           gallery[0],
			Photos:             gallery,
		})
	}

	hotelSpecs := []struct {
		name, city string
		stars      int
		base       float64
	}{
		{"Отель «Москва Сити»", "Москва", 5, 9800},
		{"Бутик-отель «Арбат»", "Москва", 4, 6400},
		{"Гранд-отель «Невский»", "Санкт-Петербург", 5, 8200},
		{"Отель «Казанская Ривьера»", "Казань", 4, 5600},
		{"Курорт «Сочи Парк»", "Сочи", 5, 11200},
		{"Городской отель «Махачкала»", "Махачкала", 3, 3900},
	}
	amenities := pq.StringArray{"Wi-Fi", "Завтрак", "Кондиционер", "Парковка", "Спа", "Бассейн", "Ресторан", "Трансфер"}
	hotels := make([]model.Hotel, 0, len(hotelSpecs))
	for i, h := range hotelSpecs {
		photos := model.PhotoGallery(fmt.Sprintf("%s-hotel-%d", source, i), 5)
		hotels = append(hotels, model.Hotel{
			ID:            uuid.New(),
			Name:          h.name,
			City:          h.city,
			Country:       "Россия",
			Address:       fmt.Sprintf("%s, ул. Центральная, %d", h.city, 1+i*3),
			Stars:         h.stars,
			Rating:        math.Round((4.2+rnd.Float64()*0.7)*100) / 100,
			PricePerNight: math.Round((h.base+rnd.Float64()*h.base*0.5)*100) / 100,
			Currency:      "RUB",
			Description:   fmt.Sprintf("%s в городе %s от внешнего MSP %s. %d★, завтрак и фото галерея.", h.name, h.city, source, h.stars),
			ImageURL:      photos[0],
			Photos:        photos,
			Amenities:     amenities,
			Source:        source,
			ExternalID:    fmt.Sprintf("%s:hotel:%d", source, i),
		})
	}

	return DemoData{Destinations: destinations, Tours: tours, Tickets: tickets, Hotels: hotels}
}

// NewRESTDemoHandler exposes DemoData over the REST contract used by
// RESTSource: GET /health, /destinations, /tours, /tickets, /hotels.
func NewRESTDemoHandler(source string) http.Handler {
	mux := http.NewServeMux()
	write := func(w http.ResponseWriter, v interface{}) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"success": true, "data": v})
	}
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		write(w, map[string]string{"status": "ok", "source": source, "protocol": "rest"})
	})
	mux.HandleFunc("/destinations", func(w http.ResponseWriter, r *http.Request) {
		write(w, GenerateDemoData(source).Destinations)
	})
	mux.HandleFunc("/tours", func(w http.ResponseWriter, r *http.Request) {
		write(w, GenerateDemoData(source).Tours)
	})
	mux.HandleFunc("/tickets", func(w http.ResponseWriter, r *http.Request) {
		write(w, GenerateDemoData(source).Tickets)
	})
	mux.HandleFunc("/hotels", func(w http.ResponseWriter, r *http.Request) {
		write(w, GenerateDemoData(source).Hotels)
	})
	return mux
}

type demoMSP interface{}

type demoGRPCService struct{ source string }

func demoUnary(fn func(DemoData) interface{}) func(interface{}, context.Context, func(interface{}) error, grpc.UnaryServerInterceptor) (interface{}, error) {
	return func(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
		var req json.RawMessage
		if err := dec(&req); err != nil {
			return nil, err
		}
		svc, _ := srv.(*demoGRPCService)
		source := "grpc_demo_msp"
		if svc != nil && svc.source != "" {
			source = svc.source
		}
		data := GenerateDemoData(source)
		handler := func(ctx context.Context, req interface{}) (interface{}, error) {
			return fn(data), nil
		}
		if interceptor != nil {
			return interceptor(ctx, &req, &grpc.UnaryServerInfo{Server: srv}, handler)
		}
		return handler(ctx, &req)
	}
}

// NewGRPCDemoServer builds a gRPC server implementing the JSON catalog
// contract expected by GRPCSource plus the standard grpc.health.v1 service.
func NewGRPCDemoServer(source string) *grpc.Server {
	srv := grpc.NewServer()
	hs := health.NewServer()
	hs.SetServingStatus("", healthpb.HealthCheckResponse_SERVING)
	hs.SetServingStatus("gotravel.msp.v1.MSP", healthpb.HealthCheckResponse_SERVING)
	healthpb.RegisterHealthServer(srv, hs)

	srv.RegisterService(&grpc.ServiceDesc{
		ServiceName: "gotravel.msp.v1.MSP",
		HandlerType: (*demoMSP)(nil),
		Methods: []grpc.MethodDesc{
			{MethodName: "GetDestinations", Handler: demoUnary(func(d DemoData) interface{} { return map[string]interface{}{"items": d.Destinations} })},
			{MethodName: "GetTours", Handler: demoUnary(func(d DemoData) interface{} { return map[string]interface{}{"items": d.Tours} })},
			{MethodName: "GetTickets", Handler: demoUnary(func(d DemoData) interface{} { return map[string]interface{}{"items": d.Tickets} })},
			{MethodName: "GetHotels", Handler: demoUnary(func(d DemoData) interface{} { return map[string]interface{}{"items": d.Hotels} })},
		},
		Metadata: "gotravel/msp/v1/msp.json",
	}, &demoGRPCService{source: source})
	return srv
}
