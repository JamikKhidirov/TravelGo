package model

import (
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
)

type Ticket struct {
	ID                 uuid.UUID      `json:"id" db:"id"`
	Type               string         `json:"type" db:"type" binding:"required,oneof=flight train bus"`
	Provider           string         `json:"provider" db:"provider"`
	OriginCity         string         `json:"origin_city" db:"origin_city" binding:"required"`
	OriginCountry      string         `json:"origin_country" db:"origin_country"`
	DestinationCity    string         `json:"destination_city" db:"destination_city" binding:"required"`
	DestinationCountry string         `json:"destination_country" db:"destination_country"`
	DepartureAt        time.Time      `json:"departure_at" db:"departure_at" binding:"required"`
	ArrivalAt          time.Time      `json:"arrival_at" db:"arrival_at" binding:"required"`
	Price              float64        `json:"price" db:"price" binding:"required,gt=0"`
	Currency           string         `json:"currency" db:"currency"`
	Carrier            string         `json:"carrier" db:"carrier"`
	Number             string         `json:"number" db:"number"`
	Class              string         `json:"class" db:"class"`
	AvailableSeats     int            `json:"available_seats" db:"available_seats"`
	Source             string         `json:"source" db:"source"`
	ExternalID         string         `json:"external_id" db:"external_id"`
	ImageURL           string         `json:"image_url,omitempty" db:"image_url"`
	Photos             pq.StringArray `json:"photos,omitempty" db:"photos"`
	CreatedAt          time.Time      `json:"created_at" db:"created_at"`
	UpdatedAt          time.Time      `json:"updated_at" db:"updated_at"`

	// Translations is an additive, non-persisted field filled by the API layer
	// for every ticket: {"ru": {...}, "en": {...}}.
	Translations map[string]TicketTranslation `json:"translations,omitempty" db:"-"`

	// Transfers and Segments are additive, non-persisted fields set for
	// transfer itineraries returned by the connection fallback. Regular
	// tickets omit them, so the historical JSON contract is unchanged.
	Transfers int             `json:"transfers,omitempty" db:"-"`
	Segments  []TicketSegment `json:"segments,omitempty" db:"-"`
}

// TicketSegment describes one leg of a transfer itinerary. It mirrors the
// ticket fields so clients can render the full route without extra requests.
type TicketSegment struct {
	TicketID           uuid.UUID `json:"ticket_id"`
	Type               string    `json:"type"`
	Provider           string    `json:"provider,omitempty"`
	OriginCity         string    `json:"origin_city"`
	OriginCountry      string    `json:"origin_country"`
	DestinationCity    string    `json:"destination_city"`
	DestinationCountry string    `json:"destination_country"`
	DepartureAt        time.Time `json:"departure_at"`
	ArrivalAt          time.Time `json:"arrival_at"`
	Price              float64   `json:"price"`
	Currency           string    `json:"currency"`
	Carrier            string    `json:"carrier"`
	Number             string    `json:"number"`
	Class              string    `json:"class"`
	AvailableSeats     int       `json:"available_seats"`
	Source             string    `json:"source"`
	ExternalID         string    `json:"external_id"`
	ImageURL           string    `json:"image_url,omitempty"`
	Photos             []string  `json:"photos,omitempty"`
	LayoverMinutes     int       `json:"layover_minutes,omitempty"`
}

// TicketTranslation is one localized view of a ticket's human-readable fields.
type TicketTranslation struct {
	OriginCity         string `json:"origin_city"`
	OriginCountry      string `json:"origin_country"`
	DestinationCity    string `json:"destination_city"`
	DestinationCountry string `json:"destination_country"`
	Carrier            string `json:"carrier"`
	Class              string `json:"class"`
}

// TicketFilter narrows the ticket list. Zero values mean "no filter".
type TicketFilter struct {
	Type               string
	Origin             string
	Destination        string
	From               *time.Time
	Source             string
	Currency           string
	Country            string // matches origin_country OR destination_country
	OriginCountry      string
	DestinationCountry string
	Carrier            string
	Class              string
	RussianOnly        bool
	Query              string
	Sort               string // price_asc | price_desc | departure_asc | departure_desc | duration_asc
}

type DeviceToken struct {
	ID         uuid.UUID `json:"id" db:"id"`
	UserID     uuid.UUID `json:"user_id" db:"user_id"`
	Platform   string    `json:"platform" db:"platform" validate:"required,oneof=ios android web"`
	Token      string    `json:"token" db:"token" binding:"required"`
	AppVersion string    `json:"app_version" db:"app_version"`
	IsActive   bool      `json:"is_active" db:"is_active"`
	CreatedAt  time.Time `json:"created_at" db:"created_at"`
	UpdatedAt  time.Time `json:"updated_at" db:"updated_at"`
}

type PushNotification struct {
	ID          uuid.UUID `json:"id" db:"id"`
	UserID      uuid.UUID `json:"user_id" db:"user_id"`
	Title       string    `json:"title" db:"title"`
	Body        string    `json:"body" db:"body"`
	Data        string    `json:"data" db:"data"`
	Platform    string    `json:"platform" db:"platform"`
	Status      string    `json:"status" db:"status"`
	SentCount   int       `json:"sent_count" db:"sent_count"`
	FailedCount int       `json:"failed_count" db:"failed_count"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
}
