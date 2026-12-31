// Package overpass adapts the public OpenStreetMap Overpass API
// (https://overpass-api.de) — a keyless query service for real
// OpenStreetMap data. It fetches named attractions, museums, galleries,
// viewpoints, theme parks and zoos inside the city centers of a curated list
// of destinations and turns every POI into a bookable city activity (tour).
package overpass

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"go-travel/internal/adapter/catalog"
	"go-travel/internal/adapter/httpx"
	"go-travel/internal/model"
)

const (
	// DefaultBaseURL is the public Overpass API interpreter endpoint.
	DefaultBaseURL = "https://overpass-api.de/api/interpreter"
	// cacheTTL limits Overpass traffic: one city/POI snapshot is reused by
	// FetchDestinations and FetchTours and across adjacent sync runs.
	cacheTTL = 15 * time.Minute
	// defaultLimit is the maximum number of POIs requested per city. Two POIs
	// per city across ten cities gives 20 real activities and keeps the whole
	// Overpass response around 13 KB — below the public endpoint's response
	// cutoff and small enough to be delivered reliably in one request.
	defaultLimit = 2
	// cityBatch groups cities into one Overpass request. All ten default
	// cities fit into one ~13 KB request; the batching loop remains for future
	// additions to the city list.
	cityBatch = 10
	// fetchBudget and batchTimeout bound Overpass requests so a slow public
	// endpoint can never consume the whole sync timeout.
	fetchBudget  = 30 * time.Second
	batchTimeout = 20 * time.Second
)

type city struct {
	Name    string
	Country string
	Slug    string
	South   float64
	West    float64
	North   float64
	East    float64
}

// defaultCities are compact bounding boxes around well-known city centers.
var defaultCities = []city{
	{Name: "Moscow", Country: "Russia", Slug: "moscow", South: 55.65, West: 37.45, North: 55.85, East: 37.85},
	{Name: "Saint Petersburg", Country: "Russia", Slug: "saint-petersburg", South: 59.80, West: 30.10, North: 60.10, East: 30.55},
	{Name: "Sochi", Country: "Russia", Slug: "sochi", South: 43.50, West: 39.60, North: 43.68, East: 39.85},
	{Name: "Paris", Country: "France", Slug: "paris", South: 48.80, West: 2.25, North: 48.92, East: 2.45},
	{Name: "Rome", Country: "Italy", Slug: "rome", South: 41.85, West: 12.40, North: 41.95, East: 12.55},
	{Name: "Barcelona", Country: "Spain", Slug: "barcelona", South: 41.35, West: 2.10, North: 41.45, East: 2.22},
	{Name: "Istanbul", Country: "Turkey", Slug: "istanbul", South: 40.95, West: 28.85, North: 41.10, East: 29.10},
	{Name: "Dubai", Country: "United Arab Emirates", Slug: "dubai", South: 25.15, West: 55.20, North: 25.30, East: 55.35},
	{Name: "Tokyo", Country: "Japan", Slug: "tokyo", South: 35.60, West: 139.65, North: 35.75, East: 139.85},
	{Name: "Bangkok", Country: "Thailand", Slug: "bangkok", South: 13.70, West: 100.45, North: 13.80, East: 100.60},
}

var tourismLabels = map[string]string{
	"attraction": "Attraction",
	"museum":     "Museum",
	"viewpoint":  "Viewpoint",
	"gallery":    "Art gallery",
	"theme_park": "Theme park",
	"zoo":        "Zoo",
}

type overpassElement struct {
	Type   string  `json:"type"`
	ID     int64   `json:"id"`
	Lat    float64 `json:"lat"`
	Lon    float64 `json:"lon"`
	Center *struct {
		Lat float64 `json:"lat"`
		Lon float64 `json:"lon"`
	} `json:"center"`
	Tags map[string]string `json:"tags"`
}

type overpassResponse struct {
	Elements []overpassElement `json:"elements"`
	Remark   string            `json:"remark"`
}

type poi struct {
	Key         string
	Name        string
	Description string
	ImageURL    string
}

type cityData struct {
	City          city
	DestinationID uuid.UUID
	ImageURL      string
	POIs          []poi
}

// Source fetches real city attractions and points of interest from Overpass.
type Source struct {
	baseURL string
	client  *http.Client
	cities  []city
	limit   int

	mu       sync.Mutex
	cached   []cityData
	cachedAt time.Time
}

// NewSource creates the adapter with the public Overpass endpoint.
func NewSource() *Source { return NewSourceWithBaseURL(DefaultBaseURL) }

// NewSourceWithBaseURL points the adapter at a stub server in tests.
func NewSourceWithBaseURL(baseURL string) *Source {
	return &Source{
		baseURL: strings.TrimRight(baseURL, "/"),
		client:  &http.Client{Timeout: 20 * time.Second},
		cities:  append([]city(nil), defaultCities...),
		limit:   defaultLimit,
	}
}

// Name implements service.Source.
func (s *Source) Name() string { return "osm_overpass" }

// Describe implements service.SourceDescriber.
func (s *Source) Describe() model.SourceInfo {
	return model.SourceInfo{
		Name:           s.Name(),
		Kind:           "public-api",
		Description:    "Реальные достопримечательности, музеи, смотровые площадки и парки из OpenStreetMap Overpass API (без ключа). Превращает POI в городские экскурсии-туры.",
		URL:            DefaultBaseURL,
		RequiresAPIKey: false,
		Destinations:   true,
		Tours:          true,
	}
}

func (s *Source) load(ctx context.Context) ([]cityData, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if len(s.cached) > 0 && time.Since(s.cachedAt) < cacheTTL {
		return s.cached, nil
	}

	data, err := s.fetch(ctx)
	if err != nil {
		return nil, err
	}
	s.cached = data
	s.cachedAt = time.Now()
	return s.cached, nil
}

func (s *Source) fetch(ctx context.Context) ([]cityData, error) {
	result := make([]cityData, len(s.cities))
	seen := make([]map[string]struct{}, len(s.cities))
	for i, c := range s.cities {
		result[i] = cityData{City: c, DestinationID: uuid.New()}
	}

	fetchCtx, cancel := context.WithTimeout(ctx, fetchBudget)
	defer cancel()

	var (
		lastErr   error
		succeeded int
	)
	for start := 0; start < len(s.cities); start += cityBatch {
		end := start + cityBatch
		if end > len(s.cities) {
			end = len(s.cities)
		}
		if err := fetchCtx.Err(); err != nil {
			lastErr = err
			break
		}
		batch := s.cities[start:end]
		batchCtx, batchCancel := context.WithTimeout(fetchCtx, batchTimeout)
		elements, err := s.fetchBatch(batchCtx, batch)
		batchCancel()
		if err != nil {
			lastErr = err
			slog.Warn("overpass batch failed", "start", start, "err", err)
			continue
		}
		succeeded++
		for _, el := range elements {
			idx := cityIndexFor(batch, el)
			if idx < 0 {
				continue
			}
			idx += start
			if seen[idx] == nil {
				seen[idx] = make(map[string]struct{})
			}
			appendPOI(&result[idx], el, seen[idx])
		}
	}
	if succeeded == 0 {
		if lastErr != nil {
			return nil, lastErr
		}
		return nil, fmt.Errorf("overpass returned no city data")
	}
	return result, nil
}

// fetchBatch asks Overpass for up to s.limit POIs per city in one request. The
// query uses one output statement per city, so all ten cities with two POIs
// each return at most 20 elements (about 13 KB of JSON) — small enough for the
// public endpoint to deliver reliably within the per-batch timeout.
func (s *Source) fetchBatch(ctx context.Context, batch []city) ([]overpassElement, error) {
	var b strings.Builder
	b.WriteString("[out:json][timeout:15];")
	for _, c := range batch {
		fmt.Fprintf(&b,
			`nwr["tourism"~"^(attraction|museum|viewpoint|gallery|theme_park|zoo)$"]["name"](%.5f,%.5f,%.5f,%.5f);out center tags %d;`,
			c.South, c.West, c.North, c.East, s.limit,
		)
	}
	u := s.baseURL + "?" + url.Values{"data": {b.String()}}.Encode()
	var resp overpassResponse
	if err := httpx.GetJSONWithHeaders(ctx, s.client, u,
		map[string]string{"User-Agent": httpx.BotUserAgent}, &resp); err != nil {
		return nil, err
	}
	if len(resp.Elements) == 0 && resp.Remark != "" {
		return nil, fmt.Errorf("overpass remark: %s", resp.Remark)
	}
	return resp.Elements, nil
}

func cityIndexFor(batch []city, el overpassElement) int {
	lat, lon := elementCoordinates(el)
	for i, c := range batch {
		if lat >= c.South && lat <= c.North && lon >= c.West && lon <= c.East {
			return i
		}
	}
	return -1
}

func elementCoordinates(el overpassElement) (float64, float64) {
	if el.Center != nil {
		return el.Center.Lat, el.Center.Lon
	}
	return el.Lat, el.Lon
}

func appendPOI(cd *cityData, el overpassElement, seen map[string]struct{}) bool {
	name := strings.TrimSpace(el.Tags["name"])
	if name == "" {
		return false
	}
	key := fmt.Sprintf("%s-%d", el.Type, el.ID)
	if _, ok := seen[key]; ok {
		return false
	}
	seen[key] = struct{}{}

	lat, lon := elementCoordinates(el)
	category := strings.TrimSpace(el.Tags["tourism"])
	label := tourismLabels[category]
	if label == "" {
		label = "Point of interest"
	}
	desc := fmt.Sprintf("%s in %s, %s.", label, cd.City.Name, cd.City.Country)
	if lat != 0 || lon != 0 {
		desc += fmt.Sprintf(" Coordinates: %.5f, %.5f.", lat, lon)
	}
	if street := strings.TrimSpace(el.Tags["addr:street"]); street != "" {
		desc += " Address: " + street
		if house := strings.TrimSpace(el.Tags["addr:housenumber"]); house != "" {
			desc += ", " + house
		}
		desc += "."
	}
	if wp := wikipediaURL(el.Tags["wikipedia"]); wp != "" {
		desc += " Wikipedia: " + wp + "."
	}
	desc += " Data: OpenStreetMap contributors (ODbL)."

	image := imageFromTags(el.Tags)
	if image == "" {
		image = fmt.Sprintf("https://picsum.photos/seed/osm-%s-%s/800/600", cd.City.Slug, key)
	}
	cd.POIs = append(cd.POIs, poi{
		Key:         key,
		Name:        name,
		Description: desc,
		ImageURL:    image,
	})
	if cd.ImageURL == "" && imageFromTags(el.Tags) != "" {
		cd.ImageURL = image
	}
	return true
}

func imageFromTags(tags map[string]string) string {
	if image := strings.TrimSpace(tags["image"]); image != "" {
		if strings.HasPrefix(image, "http://") || strings.HasPrefix(image, "https://") {
			return image
		}
		if name := commonsFileName(image); name != "" {
			return commonsURL(name)
		}
	}
	if name := commonsFileName(tags["wikimedia_commons"]); name != "" {
		return commonsURL(name)
	}
	return ""
}

func commonsFileName(v string) string {
	v = strings.TrimSpace(v)
	if v == "" || strings.HasPrefix(v, "http://") || strings.HasPrefix(v, "https://") {
		return ""
	}
	lower := strings.ToLower(v)
	if strings.HasPrefix(lower, "category:") {
		return ""
	}
	if strings.HasPrefix(lower, "file:") {
		v = v[len("file:"):]
	}
	return strings.TrimSpace(v)
}

func commonsURL(filename string) string {
	return "https://commons.wikimedia.org/wiki/Special:FilePath/" + url.PathEscape(filename) + "?width=800"
}

func wikipediaURL(tag string) string {
	tag = strings.TrimSpace(tag)
	if tag == "" {
		return ""
	}
	lang := "en"
	title := tag
	if idx := strings.Index(tag, ":"); idx > 0 {
		lang = strings.TrimSpace(tag[:idx])
		title = tag[idx+1:]
	}
	title = strings.TrimSpace(title)
	if title == "" || lang == "" {
		return ""
	}
	return "https://" + lang + ".wikipedia.org/wiki/" + url.PathEscape(strings.ReplaceAll(title, " ", "_"))
}

// FetchDestinations returns one city destination per Overpass bounding box.
func (s *Source) FetchDestinations(ctx context.Context) ([]model.Destination, error) {
	data, err := s.load(ctx)
	if err != nil {
		return nil, err
	}
	dests := make([]model.Destination, 0, len(data))
	for _, cd := range data {
		image := cd.ImageURL
		if image == "" {
			image = fmt.Sprintf("https://picsum.photos/seed/osm-city-%s/800/600", cd.City.Slug)
		}
		desc := fmt.Sprintf("OpenStreetMap city guide for %s, %s: %d attractions, museums and viewpoints in the city center.", cd.City.Name, cd.City.Country, len(cd.POIs))
		seed := "osm:" + cd.City.Name
		dests = append(dests, model.Destination{
			ID:          cd.DestinationID,
			Name:        cd.City.Name,
			Country:     cd.City.Country,
			City:        cd.City.Name,
			Description: desc,
			ImageURL:    image,
			Rating:      catalog.RatingFor(seed),
			PriceFrom:   catalog.PriceFor(seed, 15, 120),
			Currency:    "USD",
			Source:      s.Name(),
			ExternalID:  "osm_overpass:city:" + cd.City.Slug,
		})
	}
	return dests, nil
}

// FetchTours turns every OpenStreetMap POI into a one-day city activity. Names,
// categories, coordinates and links are real OSM data; price and start date are
// deterministic catalogue estimates because OSM does not sell tickets.
func (s *Source) FetchTours(ctx context.Context) ([]model.Tour, error) {
	data, err := s.load(ctx)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	var tours []model.Tour
	index := 0
	for _, cd := range data {
		for _, p := range cd.POIs {
			seed := "osm:tour:" + cd.City.Slug + ":" + p.Key
			start := now.AddDate(0, 0, index%14+2)
			tours = append(tours, model.Tour{
				ID:            uuid.New(),
				DestinationID: cd.DestinationID,
				Title:         fmt.Sprintf("%s (%s)", p.Name, cd.City.Name),
				Description:   p.Description,
				Price:         catalog.PriceFor(seed, 15, 120),
				Currency:      "USD",
				DurationDays:  1,
				StartDate:     start,
				EndDate:       start.AddDate(0, 0, 1),
				Available:     true,
				ImageURL:      p.ImageURL,
				Source:        s.Name(),
				ExternalID:    fmt.Sprintf("osm_overpass:tour:%s:%s", cd.City.Slug, p.Key),
			})
			index++
		}
	}
	return tours, nil
}
