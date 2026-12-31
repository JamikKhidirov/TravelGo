// Package wikivoyage adapts the public Wikivoyage MediaWiki API
// (https://www.mediawiki.org/wiki/API:Main_page). It requires no API key and
// returns real travel-guide introductions, coordinates and photos (via
// pageimages) for a curated list of major destinations. The catalogue layer
// turns each guide into one destination and one self-guided city tour.
package wikivoyage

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
	// DefaultBaseURL is the English Wikivoyage API endpoint.
	DefaultBaseURL = "https://en.wikivoyage.org/w/api.php"
	// cacheTTL keeps destinations and tours built from the same API snapshot.
	cacheTTL = 10 * time.Minute
	// batchSize is the maximum number of pages that MediaWiki returns
	// non-empty extracts for per request (exlimit=max).
	batchSize = 20
	// maxExtractRunes keeps descriptions readable in list responses.
	maxExtractRunes = 1200
	// batchTimeout bounds one Wikimedia request. Two 20-city batches therefore
	// use at most ~24 seconds even when TLS is slow, instead of consuming the
	// whole 120-second sync budget.
	batchTimeout = 12 * time.Second
)

type destinationSeed struct {
	Title   string
	Country string
}

// defaultSeeds is a curated set of popular city guides across Russia, Europe,
// the Middle East, Asia, Africa and Oceania. Wikivoyage page titles are stable
// and resolve redirects; missing pages are skipped gracefully.
var defaultSeeds = []destinationSeed{
	{Title: "Moscow", Country: "Russia"},
	{Title: "Saint Petersburg", Country: "Russia"},
	{Title: "Sochi", Country: "Russia"},
	{Title: "Kazan", Country: "Russia"},
	{Title: "Yekaterinburg", Country: "Russia"},
	{Title: "Novosibirsk", Country: "Russia"},
	{Title: "Vladivostok", Country: "Russia"},
	{Title: "Kaliningrad", Country: "Russia"},
	{Title: "Irkutsk", Country: "Russia"},
	{Title: "Murmansk", Country: "Russia"},
	{Title: "Paris", Country: "France"},
	{Title: "London", Country: "United Kingdom"},
	{Title: "Rome", Country: "Italy"},
	{Title: "Barcelona", Country: "Spain"},
	{Title: "Amsterdam", Country: "Netherlands"},
	{Title: "Prague", Country: "Czech Republic"},
	{Title: "Vienna", Country: "Austria"},
	{Title: "Venice", Country: "Italy"},
	{Title: "Istanbul", Country: "Turkey"},
	{Title: "Dubai", Country: "United Arab Emirates"},
	{Title: "Abu Dhabi", Country: "United Arab Emirates"},
	{Title: "Cairo", Country: "Egypt"},
	{Title: "Marrakech", Country: "Morocco"},
	{Title: "Cape Town", Country: "South Africa"},
	{Title: "Tokyo", Country: "Japan"},
	{Title: "Kyoto", Country: "Japan"},
	{Title: "Bangkok", Country: "Thailand"},
	{Title: "Phuket", Country: "Thailand"},
	{Title: "Singapore", Country: "Singapore"},
	{Title: "Seoul", Country: "South Korea"},
	{Title: "Beijing", Country: "China"},
	{Title: "Hong Kong", Country: "China"},
	{Title: "Bali", Country: "Indonesia"},
	{Title: "Delhi", Country: "India"},
	{Title: "Tbilisi", Country: "Georgia"},
	{Title: "Yerevan", Country: "Armenia"},
	{Title: "New York City", Country: "United States"},
	{Title: "Los Angeles", Country: "United States"},
	{Title: "Rio de Janeiro", Country: "Brazil"},
	{Title: "Sydney", Country: "Australia"},
}

type cityGuide struct {
	PageID        int
	Title         string
	Country       string
	Extract       string
	ImageURL      string
	Latitude      float64
	Longitude     float64
	DestinationID uuid.UUID
}

type apiPage struct {
	PageID    int    `json:"pageid"`
	Title     string `json:"title"`
	Missing   bool   `json:"missing"`
	Extract   string `json:"extract"`
	Thumbnail *struct {
		Source string `json:"source"`
	} `json:"thumbnail"`
	Coordinates []struct {
		Lat float64 `json:"lat"`
		Lon float64 `json:"lon"`
	} `json:"coordinates"`
}

type apiResponse struct {
	Query struct {
		Normalized []struct {
			From string `json:"from"`
			To   string `json:"to"`
		} `json:"normalized"`
		Redirects []struct {
			From string `json:"from"`
			To   string `json:"to"`
		} `json:"redirects"`
		Pages []apiPage `json:"pages"`
	} `json:"query"`
	Error *struct {
		Code string `json:"code"`
		Info string `json:"info"`
	} `json:"error"`
}

type cityPage struct {
	PageID    int
	Title     string
	Country   string
	Missing   bool
	Extract   string
	ImageURL  string
	Latitude  float64
	Longitude float64
}

// Source fetches real destination guides from Wikivoyage.
type Source struct {
	baseURL string
	client  *http.Client
	seeds   []destinationSeed

	mu       sync.Mutex
	cached   []cityGuide
	cachedAt time.Time
}

// NewSource creates the adapter with the default Wikimedia endpoint.
func NewSource() *Source { return NewSourceWithBaseURL(DefaultBaseURL) }

// NewSourceWithBaseURL points the adapter at a stub server in tests.
func NewSourceWithBaseURL(baseURL string) *Source {
	return &Source{
		baseURL: baseURL,
		client:  &http.Client{Timeout: 15 * time.Second},
		seeds:   append([]destinationSeed(nil), defaultSeeds...),
	}
}

// Name implements service.Source.
func (s *Source) Name() string { return "wikivoyage" }

// Describe implements service.SourceDescriber.
func (s *Source) Describe() model.SourceInfo {
	return model.SourceInfo{
		Name:           s.Name(),
		Kind:           "public-api",
		Description:    "Реальные путеводители, описания, координаты и фото городов из Wikivoyage API (Wikimedia, без ключа). Даёт направления и городские туры.",
		URL:            DefaultBaseURL,
		RequiresAPIKey: false,
		Destinations:   true,
		Tours:          true,
	}
}

func (s *Source) guides(ctx context.Context) ([]cityGuide, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if len(s.cached) > 0 && time.Since(s.cachedAt) < cacheTTL {
		return s.cached, nil
	}

	guides, err := s.fetch(ctx)
	if err != nil {
		return nil, err
	}
	for i := range guides {
		guides[i].DestinationID = uuid.New()
	}
	s.cached = guides
	s.cachedAt = time.Now()
	return s.cached, nil
}

func (s *Source) fetch(ctx context.Context) ([]cityGuide, error) {
	var (
		guides  []cityGuide
		lastErr error
	)
	for start := 0; start < len(s.seeds); start += batchSize {
		end := start + batchSize
		if end > len(s.seeds) {
			end = len(s.seeds)
		}
		batch := s.seeds[start:end]
		batchCtx, cancel := context.WithTimeout(ctx, batchTimeout)
		pages, err := s.fetchBatch(batchCtx, batch)
		cancel()
		if err != nil {
			lastErr = err
			slog.Warn("wikivoyage batch failed", "start", start, "err", err)
			continue
		}
		for _, p := range pages {
			if p.Missing {
				continue
			}
			extract := cleanExtract(p.Extract)
			if extract == "" {
				country := p.Country
				if country == "" {
					country = "worldwide"
				}
				extract = fmt.Sprintf("Travel guide for %s (%s) from Wikivoyage.", p.Title, country)
			}
			image := p.ImageURL
			if image == "" {
				image = fmt.Sprintf("https://picsum.photos/seed/wikivoyage-%d/800/600", p.PageID)
			}
			guides = append(guides, cityGuide{
				PageID:    p.PageID,
				Title:     p.Title,
				Country:   p.Country,
				Extract:   extract,
				ImageURL:  image,
				Latitude:  p.Latitude,
				Longitude: p.Longitude,
			})
		}
	}
	if len(guides) == 0 {
		if lastErr != nil {
			return nil, lastErr
		}
		return nil, fmt.Errorf("wikivoyage returned no guides")
	}
	return guides, nil
}

func (s *Source) fetchBatch(ctx context.Context, batch []destinationSeed) ([]cityPage, error) {
	titles := make([]string, 0, len(batch))
	for _, seed := range batch {
		titles = append(titles, seed.Title)
	}
	q := url.Values{}
	q.Set("action", "query")
	q.Set("format", "json")
	q.Set("formatversion", "2")
	q.Set("prop", "extracts|pageimages|coordinates")
	q.Set("exintro", "1")
	q.Set("explaintext", "1")
	q.Set("exlimit", "max")
	q.Set("piprop", "thumbnail")
	q.Set("pithumbsize", "1200")
	q.Set("colimit", "max")
	q.Set("redirects", "1")
	q.Set("titles", strings.Join(titles, "|"))

	var resp apiResponse
	if err := httpx.GetJSONWithHeaders(ctx, s.client, s.baseURL+"?"+q.Encode(),
		map[string]string{"User-Agent": httpx.BotUserAgent}, &resp); err != nil {
		return nil, err
	}
	if resp.Error != nil {
		return nil, fmt.Errorf("wikivoyage error %s: %s", resp.Error.Code, resp.Error.Info)
	}

	// Follow Normalized and Redirects to map the final page title back to the
	// seed (and therefore to the correct country).
	targets := make(map[int]string, len(batch))
	for i, seed := range batch {
		targets[i] = seed.Title
	}
	apply := func(from, to string) {
		for i := range targets {
			if strings.EqualFold(targets[i], from) {
				targets[i] = to
			}
		}
	}
	for _, n := range resp.Query.Normalized {
		apply(n.From, n.To)
	}
	for _, r := range resp.Query.Redirects {
		apply(r.From, r.To)
	}
	countryByFinal := make(map[string]string, len(batch))
	for i, final := range targets {
		countryByFinal[strings.ToLower(final)] = batch[i].Country
	}
	countryByTitle := make(map[string]string, len(batch))
	for _, seed := range batch {
		countryByTitle[strings.ToLower(seed.Title)] = seed.Country
	}

	pages := make([]cityPage, 0, len(resp.Query.Pages))
	for _, p := range resp.Query.Pages {
		title := strings.TrimSpace(p.Title)
		country := countryByFinal[strings.ToLower(title)]
		if country == "" {
			country = countryByTitle[strings.ToLower(title)]
		}
		image := ""
		if p.Thumbnail != nil {
			image = strings.TrimSpace(p.Thumbnail.Source)
		}
		cp := cityPage{
			PageID:   p.PageID,
			Title:    title,
			Country:  country,
			Missing:  p.Missing || title == "" || country == "",
			Extract:  p.Extract,
			ImageURL: image,
		}
		if len(p.Coordinates) > 0 {
			cp.Latitude = p.Coordinates[0].Lat
			cp.Longitude = p.Coordinates[0].Lon
		}
		pages = append(pages, cp)
	}
	return pages, nil
}

func cleanExtract(s string) string {
	clean := strings.Join(strings.Fields(strings.TrimSpace(s)), " ")
	runes := []rune(clean)
	if len(runes) > maxExtractRunes {
		return string(runes[:maxExtractRunes]) + "…"
	}
	return clean
}

// FetchDestinations returns one real city destination per Wikivoyage guide.
func (s *Source) FetchDestinations(ctx context.Context) ([]model.Destination, error) {
	guides, err := s.guides(ctx)
	if err != nil {
		return nil, err
	}
	dests := make([]model.Destination, 0, len(guides))
	for _, g := range guides {
		seed := "wikivoyage:" + g.Title
		desc := g.Extract
		if g.Latitude != 0 || g.Longitude != 0 {
			desc = fmt.Sprintf("%s Coordinates: %.4f, %.4f.", desc, g.Latitude, g.Longitude)
		}
		dests = append(dests, model.Destination{
			ID:          g.DestinationID,
			Name:        g.Title,
			Country:     g.Country,
			City:        g.Title,
			Description: desc,
			ImageURL:    g.ImageURL,
			Rating:      catalog.RatingFor(seed),
			PriceFrom:   catalog.PriceFor(seed, 320, 2800),
			Currency:    "USD",
			Source:      s.Name(),
			ExternalID:  fmt.Sprintf("wikivoyage:city:%d", g.PageID),
		})
	}
	return dests, nil
}

// FetchTours returns one self-guided city tour per guide. The title,
// description and photo are real Wikivoyage content; price and duration are
// deterministic catalogue estimates because Wikivoyage does not sell tours.
func (s *Source) FetchTours(ctx context.Context) ([]model.Tour, error) {
	guides, err := s.guides(ctx)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	tours := make([]model.Tour, 0, len(guides))
	for i, g := range guides {
		seed := "wikivoyage:tour:" + g.Title
		duration := 3 + i%4
		start := now.AddDate(0, 0, i%14+3)
		desc := "Self-guided city itinerary based on the Wikivoyage guide. " + g.Extract
		tours = append(tours, model.Tour{
			ID:            uuid.New(),
			DestinationID: g.DestinationID,
			Title:         fmt.Sprintf("City Highlights — %s", g.Title),
			Description:   desc,
			Price:         catalog.PriceFor(seed, 350, 2200),
			Currency:      "USD",
			DurationDays:  duration,
			StartDate:     start,
			EndDate:       start.AddDate(0, 0, duration),
			Available:     true,
			ImageURL:      g.ImageURL,
			Source:        s.Name(),
			ExternalID:    fmt.Sprintf("wikivoyage:tour:%d", g.PageID),
		})
	}
	return tours, nil
}
