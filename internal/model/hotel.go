package model

import (
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
)

// PhotoGallery builds a deterministic gallery of photo URLs for a seed. The
// first element is intended to be used as the cover ImageURL.
func PhotoGallery(seed string, n int) pq.StringArray {
	if n <= 0 {
		n = 3
	}
	out := make(pq.StringArray, 0, n)
	for i := 1; i <= n; i++ {
		out = append(out, fmt.Sprintf("https://picsum.photos/seed/%s-%d/800/600", seed, i))
	}
	return out
}

// Hotel is a bookable accommodation offer returned by hotel MSP servers and
// external integrations. Photos is a gallery: ImageURL is always the cover
// photo and Photos holds all gallery images.
type Hotel struct {
	ID            uuid.UUID      `json:"id" db:"id"`
	Name          string         `json:"name" db:"name"`
	City          string         `json:"city" db:"city"`
	Country       string         `json:"country" db:"country"`
	Address       string         `json:"address" db:"address"`
	Stars         int            `json:"stars" db:"stars"`
	Rating        float64        `json:"rating" db:"rating"`
	PricePerNight float64        `json:"price_per_night" db:"price_per_night"`
	Currency      string         `json:"currency" db:"currency"`
	Description   string         `json:"description" db:"description"`
	ImageURL      string         `json:"image_url" db:"image_url"`
	Photos        pq.StringArray `json:"photos" db:"photos"`
	Amenities     pq.StringArray `json:"amenities" db:"amenities"`
	Source        string         `json:"source" db:"source"`
	ExternalID    string         `json:"external_id" db:"external_id"`
	CreatedAt     time.Time      `json:"created_at" db:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at" db:"updated_at"`
}

// HotelFilter narrows the hotel list. Zero values mean "no filter".
type HotelFilter struct {
	City      string
	Country   string
	Query     string
	Source    string
	MinStars  int
	MinRating float64
	MaxPrice  float64
	Sort      string // price_asc | price_desc | rating_desc | stars_desc
}

// IntegrationInfo describes one configured external MSP/API connector.
type IntegrationInfo struct {
	Name             string   `json:"name"`
	Protocol         string   `json:"protocol"` // rest | grpc
	URL              string   `json:"url"`
	Enabled          bool     `json:"enabled"`
	APIKeyConfigured bool     `json:"api_key_configured"`
	Capabilities     []string `json:"capabilities"`
}
