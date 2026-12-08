// Package catalog contains small building blocks shared by the public API
// adapters: a normalized city point plus deterministic helpers that turn it
// into destinations and tours.
package catalog

import (
	"fmt"
	"hash/fnv"
	"math"
	"time"

	"github.com/google/uuid"
	"go-travel/internal/model"
)

// Point is one city that an adapter can turn into a destination and a tour.
type Point struct {
	Country string
	City    string
	ISO2    string
	ISO3    string
	Region  string
	Income  string
}

// RatingFor returns a stable rating in the 3.8..4.9 range for a seed.
func RatingFor(seed string) float64 {
	return math.Round((3.8+float64(hash(seed)%12)/10.0)*100) / 100
}

// PriceFor returns a stable price in [min, min+span) for a seed.
func PriceFor(seed string, min, span float64) float64 {
	v := float64(hash(seed)%1000) / 1000.0
	return math.Round((min+v*span)*100) / 100
}

// Tours builds one tour per point, keeping the same order as the destinations
// produced by the matching adapter so the sync can link them one-to-one.
func Tours(source string, points []Point, titles []string) []model.Tour {
	now := time.Now()
	tours := make([]model.Tour, 0, len(points))
	for i, p := range points {
		seed := p.ISO2 + ":" + p.City
		start := now.AddDate(0, 0, i+3)
		duration := 3 + i%6
		tours = append(tours, model.Tour{
			ID:            uuid.New(),
			DestinationID: uuid.Nil,
			Title:         fmt.Sprintf("%s — %s", titles[i%len(titles)], p.City),
			Description:   fmt.Sprintf("Готовый тур в %s (%s) из открытого каталога.", p.City, p.Country),
			Price:         PriceFor(seed, 400, 2500),
			Currency:      "USD",
			DurationDays:  duration,
			StartDate:     start,
			EndDate:       start.AddDate(0, 0, duration),
			Available:     true,
			ImageURL:      fmt.Sprintf("https://picsum.photos/seed/tour-%s/800/600", seed),
			Source:        source,
			ExternalID:    fmt.Sprintf("%s:tour:%s:%s", source, p.ISO2, p.City),
		})
	}
	return tours
}

// Destinations builds one destination per point.
func Destinations(source string, points []Point, priceMin, priceSpan float64) []model.Destination {
	dests := make([]model.Destination, 0, len(points))
	for _, p := range points {
		seed := p.ISO2 + ":" + p.City
		desc := fmt.Sprintf("%s — город в стране %s.", p.City, p.Country)
		if p.Region != "" {
			desc += " Регион: " + p.Region + "."
		}
		if p.Income != "" {
			desc += " Уровень дохода: " + p.Income + "."
		}
		dests = append(dests, model.Destination{
			ID:          uuid.New(),
			Name:        p.City,
			Country:     p.Country,
			City:        p.City,
			Description: desc,
			ImageURL:    fmt.Sprintf("https://picsum.photos/seed/%s/800/600", seed),
			Rating:      RatingFor(seed),
			PriceFrom:   PriceFor(seed, priceMin, priceSpan),
			Currency:    "USD",
			Source:      source,
			ExternalID:  fmt.Sprintf("%s:city:%s:%s", source, p.ISO2, p.City),
		})
	}
	return dests
}

func hash(seed string) uint32 {
	h := fnv.New32a()
	_, _ = h.Write([]byte(seed))
	return h.Sum32()
}
