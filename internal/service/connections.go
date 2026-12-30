package service

import (
	"context"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"go-travel/internal/i18n"
	"go-travel/internal/model"
)

const (
	// connectionMinLayover is the minimum time between the arrival of the
	// first leg and the departure of the second leg.
	connectionMinLayover = 15 * time.Minute
	// connectionMaxLayover keeps transfer offers realistic (up to 3 days).
	connectionMaxLayover = 72 * time.Hour
	// maxConnectionPairs bounds the number of transfer itineraries considered
	// for one request.
	maxConnectionPairs = 3000
)

// connectionFallbackAllowed reports whether a ticket query can fall back to
// transfer itineraries. Without both origin and destination there is nothing
// to connect, so the historical response (including empty results) is kept.
func connectionFallbackAllowed(f model.TicketFilter) bool {
	return strings.TrimSpace(f.Origin) != "" && strings.TrimSpace(f.Destination) != ""
}

// connections builds transfer itineraries for queries whose direct search
// returned no tickets. If the query restricts the transport type, the first
// attempt keeps every leg of that type; when no such itinerary exists it
// retries with mixed modes but requires at least one leg of the requested type.
func (s *TicketService) connections(ctx context.Context, f model.TicketFilter, defaultSort string) ([]model.Ticket, error) {
	requestedType := strings.ToLower(strings.TrimSpace(f.Type))
	outbound, inbound, err := s.repo.GetConnectionLegs(ctx, f)
	if err != nil {
		return nil, err
	}
	journeys := composeConnections(outbound, inbound, f, defaultSort, requestedType, true)
	if len(journeys) == 0 && requestedType != "" {
		relaxed := f
		relaxed.Type = ""
		outbound, inbound, err = s.repo.GetConnectionLegs(ctx, relaxed)
		if err != nil {
			return nil, err
		}
		journeys = composeConnections(outbound, inbound, f, defaultSort, requestedType, false)
	}
	return journeys, nil
}

// composeConnections pairs outbound and inbound legs through a common hub and
// returns complete Ticket objects (same JSON contract as regular tickets plus
// additive transfers/segments fields).
func composeConnections(outbound, inbound []model.Ticket, f model.TicketFilter, defaultSort, requestedType string, strictType bool) []model.Ticket {
	originKey := i18n.CanonicalCity(f.Origin)
	destKey := i18n.CanonicalCity(f.Destination)

	usableOutbound := make([]model.Ticket, 0, len(outbound))
	for _, leg := range outbound {
		if !legMatchesFilters(leg, f) {
			continue
		}
		hub := i18n.CanonicalCity(leg.DestinationCity)
		if hub == "" || hub == originKey || hub == destKey {
			continue
		}
		usableOutbound = append(usableOutbound, leg)
	}

	inboundByHub := make(map[string][]model.Ticket, len(inbound))
	for _, leg := range inbound {
		if !legMatchesFilters(leg, f) {
			continue
		}
		hub := i18n.CanonicalCity(leg.OriginCity)
		if hub == "" || hub == originKey || hub == destKey {
			continue
		}
		inboundByHub[hub] = append(inboundByHub[hub], leg)
	}

	seen := make(map[string]bool)
	journeys := make([]model.Ticket, 0, 32)
	for _, leg1 := range usableOutbound {
		hub := i18n.CanonicalCity(leg1.DestinationCity)
		candidates := inboundByHub[hub]
		for _, leg2 := range candidates {
			if len(journeys) >= maxConnectionPairs {
				break
			}
			// Currency must match so the total price is meaningful.
			if !strings.EqualFold(leg1.Currency, leg2.Currency) {
				continue
			}
			if requestedType != "" && !strictType && !strings.EqualFold(leg1.Type, requestedType) && !strings.EqualFold(leg2.Type, requestedType) {
				continue
			}
			layover := leg2.DepartureAt.Sub(leg1.ArrivalAt)
			if layover < connectionMinLayover || layover > connectionMaxLayover {
				continue
			}
			key := leg1.ID.String() + "|" + leg2.ID.String()
			if seen[key] {
				continue
			}
			seen[key] = true
			journey := buildConnectionTicket(leg1, leg2, layover, requestedType)
			if !journeyMatchesFilters(journey, f) {
				continue
			}
			journeys = append(journeys, journey)
		}
		if len(journeys) >= maxConnectionPairs {
			break
		}
	}
	if len(journeys) == 0 {
		return nil
	}
	sort.SliceStable(journeys, func(i, j int) bool {
		return connectionLess(journeys[i], journeys[j], effectiveSort(f.Sort, defaultSort))
	})
	// With an unrestricted transport type, interleave mode combinations
	// (train+train, flight+bus, ...) so the first page contains trains and
	// other transport options instead of a single mode.
	if strings.TrimSpace(f.Type) == "" {
		journeys = diversifyConnections(journeys)
	}
	return journeys
}

func buildConnectionTicket(leg1, leg2 model.Ticket, layover time.Duration, requestedType string) model.Ticket {
	now := time.Now().UTC()
	journeyType := leg1.Type
	if requestedType != "" && (strings.EqualFold(leg1.Type, requestedType) || strings.EqualFold(leg2.Type, requestedType)) {
		journeyType = requestedType
	}
	seats := leg1.AvailableSeats
	if leg2.AvailableSeats < seats {
		seats = leg2.AvailableSeats
	}
	price := math.Round((leg1.Price+leg2.Price)*100) / 100
	photos := model.PhotoGallery(fmt.Sprintf("connection:%s:%s", leg1.ID, leg2.ID), 3)
	return model.Ticket{
		ID:                 uuid.NewSHA1(uuid.NameSpaceOID, []byte("gotravel:connection:"+leg1.ID.String()+":"+leg2.ID.String())),
		Type:               journeyType,
		Provider:           "gotravel_connections",
		OriginCity:         leg1.OriginCity,
		OriginCountry:      leg1.OriginCountry,
		DestinationCity:    leg2.DestinationCity,
		DestinationCountry: leg2.DestinationCountry,
		DepartureAt:        leg1.DepartureAt,
		ArrivalAt:          leg2.ArrivalAt,
		Price:              price,
		Currency:           leg1.Currency,
		Carrier:            leg1.Carrier + " + " + leg2.Carrier,
		Number:             leg1.Number + " + " + leg2.Number,
		Class:              leg1.Class,
		AvailableSeats:     seats,
		Source:             leg1.Source + "+" + leg2.Source,
		ExternalID:         fmt.Sprintf("connection:%s+%s", leg1.ExternalID, leg2.ExternalID),
		ImageURL:           photos[0],
		Photos:             photos,
		CreatedAt:          now,
		UpdatedAt:          now,
		Transfers:          1,
		Segments: []model.TicketSegment{
			segmentFromTicket(leg1, 0),
			segmentFromTicket(leg2, int(layover.Minutes())),
		},
	}
}

func segmentFromTicket(t model.Ticket, layoverMinutes int) model.TicketSegment {
	cover, photos := t.ImageURL, t.Photos
	if cover == "" || len(photos) == 0 {
		gallery := model.PhotoGallery(fmt.Sprintf("leg:%s:%s", t.ExternalID, t.ID), 3)
		if cover == "" {
			cover = gallery[0]
		}
		if len(photos) == 0 {
			photos = gallery
		}
	}
	return model.TicketSegment{
		TicketID:           t.ID,
		Type:               t.Type,
		Provider:           t.Provider,
		OriginCity:         t.OriginCity,
		OriginCountry:      t.OriginCountry,
		DestinationCity:    t.DestinationCity,
		DestinationCountry: t.DestinationCountry,
		DepartureAt:        t.DepartureAt,
		ArrivalAt:          t.ArrivalAt,
		Price:              t.Price,
		Currency:           t.Currency,
		Carrier:            t.Carrier,
		Number:             t.Number,
		Class:              t.Class,
		AvailableSeats:     t.AvailableSeats,
		Source:             t.Source,
		ExternalID:         t.ExternalID,
		ImageURL:           cover,
		Photos:             append([]string(nil), photos...),
		LayoverMinutes:     layoverMinutes,
	}
}

func legMatchesFilters(leg model.Ticket, f model.TicketFilter) bool {
	if f.Source != "" && !strings.EqualFold(leg.Source, f.Source) {
		return false
	}
	if f.Currency != "" && !strings.EqualFold(leg.Currency, f.Currency) {
		return false
	}
	if f.Carrier != "" && !containsAnyFold(leg.Carrier, i18n.SynonymsKind(f.Carrier, i18n.KindCarrier)) {
		return false
	}
	if f.Class != "" && !eqAnyFold(leg.Class, i18n.SynonymsKind(f.Class, i18n.KindClass)) {
		return false
	}
	return true
}

func journeyMatchesFilters(j model.Ticket, f model.TicketFilter) bool {
	if f.Country != "" {
		values := i18n.SynonymsKind(f.Country, i18n.KindCountry)
		if !eqAnyFold(j.OriginCountry, values) && !eqAnyFold(j.DestinationCountry, values) {
			return false
		}
	}
	if f.OriginCountry != "" && !eqAnyFold(j.OriginCountry, i18n.SynonymsKind(f.OriginCountry, i18n.KindCountry)) {
		return false
	}
	if f.DestinationCountry != "" && !eqAnyFold(j.DestinationCountry, i18n.SynonymsKind(f.DestinationCountry, i18n.KindCountry)) {
		return false
	}
	if f.RussianOnly {
		values := i18n.SynonymsKind("Россия", i18n.KindCountry)
		if !eqAnyFold(j.OriginCountry, values) && !eqAnyFold(j.DestinationCountry, values) {
			return false
		}
	}
	if f.From != nil && j.DepartureAt.Before(*f.From) {
		return false
	}
	if f.Query != "" && !connectionMatchesQuery(j, f.Query) {
		return false
	}
	return true
}

func connectionMatchesQuery(j model.Ticket, q string) bool {
	values := i18n.Synonyms(q)
	fields := []string{
		j.OriginCity, j.OriginCountry, j.DestinationCity, j.DestinationCountry,
		j.Carrier, j.Number, j.Class,
	}
	for _, seg := range j.Segments {
		fields = append(fields, seg.OriginCity, seg.OriginCountry, seg.DestinationCity, seg.DestinationCountry, seg.Carrier, seg.Number, seg.Class)
	}
	for _, field := range fields {
		if containsAnyFold(field, values) {
			return true
		}
	}
	return false
}

func eqAnyFold(s string, values []string) bool {
	s = strings.TrimSpace(s)
	for _, v := range values {
		if strings.EqualFold(s, strings.TrimSpace(v)) {
			return true
		}
	}
	return false
}

func containsAnyFold(s string, values []string) bool {
	s = strings.ToLower(s)
	for _, v := range values {
		v = strings.ToLower(strings.TrimSpace(v))
		if v != "" && strings.Contains(s, v) {
			return true
		}
	}
	return false
}

func effectiveSort(requested, fallback string) string {
	if strings.TrimSpace(requested) != "" {
		return strings.ToLower(strings.TrimSpace(requested))
	}
	return fallback
}

func connectionLess(a, b model.Ticket, sortKey string) bool {
	switch sortKey {
	case "price_desc":
		if a.Price != b.Price {
			return a.Price > b.Price
		}
		return a.DepartureAt.Before(b.DepartureAt)
	case "departure_desc":
		if !a.DepartureAt.Equal(b.DepartureAt) {
			return a.DepartureAt.After(b.DepartureAt)
		}
		return a.Price < b.Price
	case "duration_asc", "duration_desc":
		da := a.ArrivalAt.Sub(a.DepartureAt)
		db := b.ArrivalAt.Sub(b.DepartureAt)
		if da != db {
			if sortKey == "duration_asc" {
				return da < db
			}
			return da > db
		}
		return a.DepartureAt.Before(b.DepartureAt)
	case "price_asc":
		if a.Price != b.Price {
			return a.Price < b.Price
		}
		return a.DepartureAt.Before(b.DepartureAt)
	default: // departure_asc
		if !a.DepartureAt.Equal(b.DepartureAt) {
			return a.DepartureAt.Before(b.DepartureAt)
		}
		return a.Price < b.Price
	}
}

func connectionCombo(t model.Ticket) string {
	if len(t.Segments) < 2 {
		return t.Type
	}
	return t.Segments[0].Type + "+" + t.Segments[1].Type
}

// diversifyConnections interleaves already sorted journeys by mode combination
// while preserving the relative order inside each combination.
func diversifyConnections(journeys []model.Ticket) []model.Ticket {
	if len(journeys) < 2 {
		return journeys
	}
	groups := make(map[string][]model.Ticket)
	order := make([]string, 0, 4)
	for _, j := range journeys {
		combo := connectionCombo(j)
		if _, ok := groups[combo]; !ok {
			order = append(order, combo)
		}
		groups[combo] = append(groups[combo], j)
	}
	if len(order) < 2 {
		return journeys
	}
	out := make([]model.Ticket, 0, len(journeys))
	for {
		added := false
		for _, combo := range order {
			items := groups[combo]
			if len(items) == 0 {
				continue
			}
			out = append(out, items[0])
			groups[combo] = items[1:]
			added = true
		}
		if !added {
			break
		}
	}
	return out
}

func paginateTickets(items []model.Ticket, p *model.Pagination) []model.Ticket {
	offset := p.Offset()
	limit := p.Limit()
	if offset >= len(items) {
		return []model.Ticket{}
	}
	end := offset + limit
	if end > len(items) {
		end = len(items)
	}
	out := make([]model.Ticket, end-offset)
	copy(out, items[offset:end])
	return out
}

// combineWithConnections merges a page of direct tickets with the full list of
// transfer itineraries. Direct tickets keep their original order and always
// come first; connections fill the rest of the page and subsequent pages.
// directItems is the direct page already fetched for p (offset/limit applied),
// directTotal is the total number of direct matches.
func combineWithConnections(directItems []model.Ticket, directTotal int, journeys []model.Ticket, p *model.Pagination) ([]model.Ticket, int) {
	total := directTotal + len(journeys)
	offset := p.Offset()
	limit := p.Limit()
	if offset < directTotal {
		out := make([]model.Ticket, 0, len(directItems)+limit)
		out = append(out, directItems...)
		remaining := limit - len(directItems)
		if remaining > 0 && len(journeys) > 0 {
			end := remaining
			if end > len(journeys) {
				end = len(journeys)
			}
			out = append(out, journeys[:end]...)
		}
		return out, total
	}
	connOffset := offset - directTotal
	if connOffset >= len(journeys) {
		return []model.Ticket{}, total
	}
	end := connOffset + limit
	if end > len(journeys) {
		end = len(journeys)
	}
	out := make([]model.Ticket, end-connOffset)
	copy(out, journeys[connOffset:end])
	return out, total
}
