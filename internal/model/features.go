package model

import (
	"time"

	"github.com/google/uuid"
)

// Favorite is a saved catalog item of a signed-in user. EntityType is one of
// ticket, hotel, tour or destination. The snapshot fields and Entity are
// additive, non-persisted values resolved when the list is returned.
type Favorite struct {
	ID         uuid.UUID `json:"id" db:"id"`
	UserID     uuid.UUID `json:"user_id" db:"user_id"`
	EntityType string    `json:"entity_type" db:"entity_type"`
	EntityID   uuid.UUID `json:"entity_id" db:"entity_id"`
	CreatedAt  time.Time `json:"created_at" db:"created_at"`

	Name     string      `json:"name,omitempty" db:"-"`
	ImageURL string      `json:"image_url,omitempty" db:"-"`
	Price    float64     `json:"price,omitempty" db:"-"`
	Currency string      `json:"currency,omitempty" db:"-"`
	Entity   interface{} `json:"entity,omitempty" db:"-"`
}

// PriceAlert tracks the minimum price for a ticket route (kind=ticket) or a
// hotel city (kind=hotel). TargetPrice > 0 triggers when the price reaches the
// target; TargetPrice == 0 triggers on any price decrease compared to the
// previous check.
type PriceAlert struct {
	ID                uuid.UUID  `json:"id" db:"id"`
	UserID            uuid.UUID  `json:"user_id" db:"user_id"`
	Kind              string     `json:"kind" db:"kind"`
	OriginCity        string     `json:"origin_city,omitempty" db:"origin_city"`
	DestinationCity   string     `json:"destination_city,omitempty" db:"destination_city"`
	City              string     `json:"city,omitempty" db:"city"`
	Country           string     `json:"country,omitempty" db:"country"`
	TransportType     string     `json:"type,omitempty" db:"transport_type"`
	Currency          string     `json:"currency" db:"currency"`
	TargetPrice       float64    `json:"target_price" db:"target_price"`
	Active            bool       `json:"active" db:"active"`
	LastPrice         float64    `json:"last_price" db:"last_price"`
	LastCheckedAt     *time.Time `json:"last_checked_at,omitempty" db:"last_checked_at"`
	LastNotifiedAt    *time.Time `json:"last_notified_at,omitempty" db:"last_notified_at"`
	LastNotifiedPrice float64    `json:"last_notified_price,omitempty" db:"last_notified_price"`
	CreatedAt         time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at" db:"updated_at"`
}

// PriceAlertResult is returned by POST /api/v1/price-alerts/{id}/check.
type PriceAlertResult struct {
	Alert        *PriceAlert `json:"alert"`
	CurrentPrice float64     `json:"current_price"`
	Triggered    bool        `json:"triggered"`
	Notified     bool        `json:"notified"`
	Message      string      `json:"message,omitempty"`
}

// PriceAlertRun summarizes one background evaluation pass.
type PriceAlertRun struct {
	Checked   int `json:"checked"`
	Triggered int `json:"triggered"`
	Notified  int `json:"notified"`
	Errors    int `json:"errors"`
}

// PriceCalendarDay is the cheapest offer for one departure date and currency.
type PriceCalendarDay struct {
	Date     string  `json:"date" db:"date"`
	MinPrice float64 `json:"min_price" db:"min_price"`
	Currency string  `json:"currency" db:"currency"`
	Offers   int     `json:"offers" db:"offers"`
}

// PriceCalendar is the response of GET /api/v1/tickets/calendar.
type PriceCalendar struct {
	Origin      string             `json:"origin,omitempty"`
	Destination string             `json:"destination,omitempty"`
	Month       string             `json:"month,omitempty"`
	From        string             `json:"from"`
	To          string             `json:"to"`
	Currency    string             `json:"currency,omitempty"`
	Days        []PriceCalendarDay `json:"days"`
	TotalOffers int                `json:"total_offers"`
	Cheapest    *PriceCalendarDay  `json:"cheapest,omitempty"`
}
