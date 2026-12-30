package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/google/uuid"
	"go-travel/internal/model"
	"go-travel/internal/repository"
)

var (
	// ErrFeatureNotFound is returned when a favorite, alert or catalog entity
	// does not exist (or belongs to another user).
	ErrFeatureNotFound = errors.New("not found")
	// ErrFeatureValidation marks invalid user input for feature endpoints.
	ErrFeatureValidation = errors.New("validation error")
)

// FeaturesService implements additive user features: favorites, price alerts
// and the ticket price calendar. It never changes the response contract of the
// existing catalog endpoints.
type FeaturesService struct {
	repo *repository.TravelRepository
	push *PushService
}

func NewFeaturesService(repo *repository.TravelRepository, push *PushService) *FeaturesService {
	return &FeaturesService{repo: repo, push: push}
}

// --- Favorites --------------------------------------------------------------

func validFavoriteType(entityType string) bool {
	switch strings.ToLower(strings.TrimSpace(entityType)) {
	case "ticket", "hotel", "tour", "destination":
		return true
	default:
		return false
	}
}

func featureNotFound(err error, what string, id uuid.UUID) error {
	if errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("%w: %s %s", ErrFeatureNotFound, what, id)
	}
	return err
}

// resolveFavorite fills the additive snapshot fields and Entity payload. A
// missing catalog item is not an error for list responses: the favorite stays
// visible with empty snapshot fields.
func (s *FeaturesService) resolveFavorite(ctx context.Context, f *model.Favorite) error {
	switch f.EntityType {
	case "ticket":
		t, err := s.repo.GetTicket(ctx, f.EntityID)
		if err != nil {
			return err
		}
		f.Name = t.OriginCity + " → " + t.DestinationCity
		f.ImageURL = t.ImageURL
		f.Price = t.Price
		f.Currency = t.Currency
		f.Entity = t
	case "hotel":
		h, err := s.repo.GetHotelByID(ctx, f.EntityID)
		if err != nil {
			return err
		}
		f.Name = h.Name
		f.ImageURL = h.ImageURL
		f.Price = h.PricePerNight
		f.Currency = h.Currency
		f.Entity = h
	case "tour":
		t, err := s.repo.GetTourByID(ctx, f.EntityID)
		if err != nil {
			return err
		}
		f.Name = t.Title
		f.ImageURL = t.ImageURL
		f.Price = t.Price
		f.Currency = t.Currency
		f.Entity = t
	case "destination":
		d, err := s.repo.GetDestinationByID(ctx, f.EntityID)
		if err != nil {
			return err
		}
		f.Name = d.Name
		f.ImageURL = d.ImageURL
		f.Price = d.PriceFrom
		f.Currency = d.Currency
		f.Entity = d
	default:
		return fmt.Errorf("%w: unsupported entity_type %q", ErrFeatureValidation, f.EntityType)
	}
	return nil
}

// AddFavorite validates the entity, stores the favorite (idempotently) and
// returns it with its snapshot fields filled.
func (s *FeaturesService) AddFavorite(ctx context.Context, userID uuid.UUID, entityType string, entityID uuid.UUID) (*model.Favorite, bool, error) {
	entityType = strings.ToLower(strings.TrimSpace(entityType))
	if !validFavoriteType(entityType) {
		return nil, false, fmt.Errorf("%w: entity_type must be one of ticket, hotel, tour, destination", ErrFeatureValidation)
	}
	if entityID == uuid.Nil {
		return nil, false, fmt.Errorf("%w: entity_id is required", ErrFeatureValidation)
	}
	probe := &model.Favorite{EntityType: entityType, EntityID: entityID}
	if err := s.resolveFavorite(ctx, probe); err != nil {
		return nil, false, featureNotFound(err, entityType, entityID)
	}
	f := &model.Favorite{
		ID:         uuid.New(),
		UserID:     userID,
		EntityType: entityType,
		EntityID:   entityID,
	}
	created, err := s.repo.CreateFavorite(ctx, f)
	if err != nil {
		return nil, false, err
	}
	if err := s.resolveFavorite(ctx, f); err != nil {
		return nil, false, err
	}
	return f, created, nil
}

func (s *FeaturesService) ListFavorites(ctx context.Context, userID uuid.UUID, entityType string) ([]model.Favorite, error) {
	entityType = strings.ToLower(strings.TrimSpace(entityType))
	if entityType != "" && !validFavoriteType(entityType) {
		return nil, fmt.Errorf("%w: entity_type must be one of ticket, hotel, tour, destination", ErrFeatureValidation)
	}
	items, err := s.repo.ListFavorites(ctx, userID, entityType)
	if err != nil {
		return nil, err
	}
	for i := range items {
		if err := s.resolveFavorite(ctx, &items[i]); err != nil && !errors.Is(err, sql.ErrNoRows) {
			slog.Warn("favorite snapshot failed", "id", items[i].ID, "err", err)
		}
	}
	return items, nil
}

func (s *FeaturesService) DeleteFavorite(ctx context.Context, userID, id uuid.UUID) error {
	ok, err := s.repo.DeleteFavorite(ctx, userID, id)
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("%w: favorite %s", ErrFeatureNotFound, id)
	}
	return nil
}

func (s *FeaturesService) DeleteFavoriteByEntity(ctx context.Context, userID uuid.UUID, entityType string, entityID uuid.UUID) error {
	entityType = strings.ToLower(strings.TrimSpace(entityType))
	if !validFavoriteType(entityType) {
		return fmt.Errorf("%w: entity_type must be one of ticket, hotel, tour, destination", ErrFeatureValidation)
	}
	if entityID == uuid.Nil {
		return fmt.Errorf("%w: entity_id is required", ErrFeatureValidation)
	}
	ok, err := s.repo.DeleteFavoriteByEntity(ctx, userID, entityType, entityID)
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("%w: favorite %s %s", ErrFeatureNotFound, entityType, entityID)
	}
	return nil
}

// --- Price alerts -----------------------------------------------------------

func (s *FeaturesService) normalizeAlert(a *model.PriceAlert) error {
	a.Kind = strings.ToLower(strings.TrimSpace(a.Kind))
	a.OriginCity = strings.TrimSpace(a.OriginCity)
	a.DestinationCity = strings.TrimSpace(a.DestinationCity)
	a.City = strings.TrimSpace(a.City)
	a.Country = strings.TrimSpace(a.Country)
	a.TransportType = strings.ToLower(strings.TrimSpace(a.TransportType))
	a.Currency = strings.ToUpper(strings.TrimSpace(a.Currency))
	if a.Currency == "" {
		a.Currency = "RUB"
	}
	if len(a.Currency) > 10 {
		return fmt.Errorf("%w: currency is too long", ErrFeatureValidation)
	}
	if a.TargetPrice < 0 {
		return fmt.Errorf("%w: target_price must be >= 0", ErrFeatureValidation)
	}
	switch a.Kind {
	case "ticket":
		if a.OriginCity == "" || a.DestinationCity == "" {
			return fmt.Errorf("%w: origin_city and destination_city are required for ticket alerts", ErrFeatureValidation)
		}
		switch a.TransportType {
		case "", "flight", "train", "bus":
		default:
			return fmt.Errorf("%w: type must be flight, train or bus", ErrFeatureValidation)
		}
		a.City = ""
		a.Country = ""
	case "hotel":
		if a.City == "" {
			return fmt.Errorf("%w: city is required for hotel alerts", ErrFeatureValidation)
		}
		a.OriginCity = ""
		a.DestinationCity = ""
		a.TransportType = ""
	default:
		return fmt.Errorf("%w: kind must be ticket or hotel", ErrFeatureValidation)
	}
	return nil
}

func (s *FeaturesService) currentPrice(ctx context.Context, a *model.PriceAlert) (float64, error) {
	switch a.Kind {
	case "ticket":
		return s.repo.MinTicketPrice(ctx, a.OriginCity, a.DestinationCity, a.TransportType, a.Currency)
	case "hotel":
		return s.repo.MinHotelPrice(ctx, a.City, a.Country, a.Currency)
	default:
		return 0, fmt.Errorf("%w: kind must be ticket or hotel", ErrFeatureValidation)
	}
}

// CreatePriceAlert stores a new alert and records the current minimum price as
// a baseline without sending a notification.
func (s *FeaturesService) CreatePriceAlert(ctx context.Context, userID uuid.UUID, a *model.PriceAlert) (*model.PriceAlert, error) {
	if a == nil {
		return nil, fmt.Errorf("%w: request body is required", ErrFeatureValidation)
	}
	if err := s.normalizeAlert(a); err != nil {
		return nil, err
	}
	a.ID = uuid.New()
	a.UserID = userID
	a.Active = true
	a.LastNotifiedPrice = 0
	a.LastNotifiedAt = nil
	price, err := s.currentPrice(ctx, a)
	if err != nil {
		return nil, err
	}
	if price > 0 {
		a.LastPrice = price
		now := time.Now().UTC()
		a.LastCheckedAt = &now
	}
	if err := s.repo.CreatePriceAlert(ctx, a); err != nil {
		return nil, err
	}
	return a, nil
}

func (s *FeaturesService) ListPriceAlerts(ctx context.Context, userID uuid.UUID, kind string) ([]model.PriceAlert, error) {
	kind = strings.ToLower(strings.TrimSpace(kind))
	if kind != "" && kind != "ticket" && kind != "hotel" {
		return nil, fmt.Errorf("%w: kind must be ticket or hotel", ErrFeatureValidation)
	}
	return s.repo.ListPriceAlerts(ctx, userID, kind)
}

func (s *FeaturesService) GetPriceAlert(ctx context.Context, userID, id uuid.UUID) (*model.PriceAlert, error) {
	a, err := s.repo.GetPriceAlert(ctx, userID, id)
	if err != nil {
		return nil, featureNotFound(err, "price alert", id)
	}
	return a, nil
}

func (s *FeaturesService) DeletePriceAlert(ctx context.Context, userID, id uuid.UUID) error {
	ok, err := s.repo.DeletePriceAlert(ctx, userID, id)
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("%w: price alert %s", ErrFeatureNotFound, id)
	}
	return nil
}

// UpdatePriceAlert patches active/target_price/currency. Changing the target
// resets the notification marker so the new threshold can trigger again.
func (s *FeaturesService) UpdatePriceAlert(ctx context.Context, userID, id uuid.UUID, active *bool, targetPrice *float64, currency *string) (*model.PriceAlert, error) {
	a, err := s.GetPriceAlert(ctx, userID, id)
	if err != nil {
		return nil, err
	}
	if targetPrice != nil {
		if *targetPrice < 0 {
			return nil, fmt.Errorf("%w: target_price must be >= 0", ErrFeatureValidation)
		}
		if a.TargetPrice != *targetPrice {
			a.LastNotifiedPrice = 0
		}
		a.TargetPrice = *targetPrice
	}
	if currency != nil {
		c := strings.ToUpper(strings.TrimSpace(*currency))
		if c == "" {
			c = "RUB"
		}
		if len(c) > 10 {
			return nil, fmt.Errorf("%w: currency is too long", ErrFeatureValidation)
		}
		if a.Currency != c {
			a.LastNotifiedPrice = 0
			a.LastPrice = 0
		}
		a.Currency = c
	}
	if active != nil {
		a.Active = *active
		if a.Active {
			a.LastNotifiedPrice = 0
		}
	}
	if err := s.repo.UpdatePriceAlert(ctx, a); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("%w: price alert %s", ErrFeatureNotFound, id)
		}
		return nil, err
	}
	return a, nil
}

func alertPushText(a *model.PriceAlert, current float64) (string, string, map[string]string) {
	price := fmt.Sprintf("%.0f %s", current, a.Currency)
	var title, body string
	if a.Kind == "hotel" {
		title = fmt.Sprintf("Цена отелей: %s", a.City)
		if a.TargetPrice > 0 {
			body = fmt.Sprintf("Минимальная цена за ночь — %s (цель %.0f %s).", price, a.TargetPrice, a.Currency)
		} else {
			body = fmt.Sprintf("Цена за ночь снизилась до %s (было %.0f %s).", price, a.LastPrice, a.Currency)
		}
	} else {
		title = fmt.Sprintf("Цена билета: %s → %s", a.OriginCity, a.DestinationCity)
		if a.TargetPrice > 0 {
			body = fmt.Sprintf("Минимальная цена — %s (цель %.0f %s).", price, a.TargetPrice, a.Currency)
		} else {
			body = fmt.Sprintf("Цена снизилась до %s (было %.0f %s).", price, a.LastPrice, a.Currency)
		}
	}
	data := map[string]string{
		"type":        "price_alert",
		"alert_id":    a.ID.String(),
		"kind":        a.Kind,
		"price":       fmt.Sprintf("%.2f", current),
		"currency":    a.Currency,
		"target":      fmt.Sprintf("%.2f", a.TargetPrice),
		"origin_city": a.OriginCity,
		"destination": a.DestinationCity,
		"city":        a.City,
	}
	return title, body, data
}

// evaluateAlert checks the current minimum price against the alert rules,
// optionally sends a push notification and persists the new state.
func (s *FeaturesService) evaluateAlert(ctx context.Context, a *model.PriceAlert, notify bool) (model.PriceAlertResult, error) {
	current, err := s.currentPrice(ctx, a)
	if err != nil {
		return model.PriceAlertResult{}, err
	}
	now := time.Now().UTC()
	res := model.PriceAlertResult{Alert: a, CurrentPrice: current}
	if current <= 0 {
		a.LastCheckedAt = &now
		if err := s.repo.UpdatePriceAlertState(ctx, a); err != nil {
			return res, err
		}
		res.Message = "no offers found"
		return res, nil
	}

	triggered := false
	if notify {
		if a.TargetPrice > 0 {
			triggered = current <= a.TargetPrice && (a.LastNotifiedPrice == 0 || current < a.LastNotifiedPrice)
			if current > a.TargetPrice {
				a.LastNotifiedPrice = 0
			}
		} else {
			triggered = a.LastPrice > 0 && current < a.LastPrice
		}
	}
	if triggered {
		title, body, data := alertPushText(a, current)
		if s.push != nil {
			if _, err := s.push.Send(ctx, &a.UserID, "", title, body, data); err != nil {
				slog.Warn("price alert push failed", "alert_id", a.ID, "err", err)
			} else {
				res.Notified = true
			}
		}
		if res.Notified {
			a.LastNotifiedAt = &now
			a.LastNotifiedPrice = current
		}
	}
	res.Triggered = triggered
	a.LastPrice = current
	a.LastCheckedAt = &now
	if err := s.repo.UpdatePriceAlertState(ctx, a); err != nil {
		return res, err
	}
	switch {
	case triggered && res.Notified:
		if a.TargetPrice > 0 {
			res.Message = "target price reached"
		} else {
			res.Message = "price dropped"
		}
	case triggered:
		res.Message = "triggered, notification was not sent"
	default:
		res.Message = "no change"
	}
	return res, nil
}

// CheckPriceAlert evaluates one alert immediately (and notifies if active and
// the rule triggers).
func (s *FeaturesService) CheckPriceAlert(ctx context.Context, userID, id uuid.UUID) (model.PriceAlertResult, error) {
	a, err := s.GetPriceAlert(ctx, userID, id)
	if err != nil {
		return model.PriceAlertResult{}, err
	}
	return s.evaluateAlert(ctx, a, a.Active)
}

// EvaluateAllPriceAlerts runs one background pass over every active alert.
func (s *FeaturesService) EvaluateAllPriceAlerts(ctx context.Context) model.PriceAlertRun {
	run := model.PriceAlertRun{}
	alerts, err := s.repo.ListActivePriceAlerts(ctx)
	if err != nil {
		slog.Warn("price alerts load failed", "err", err)
		run.Errors++
		return run
	}
	for i := range alerts {
		run.Checked++
		res, err := s.evaluateAlert(ctx, &alerts[i], true)
		if err != nil {
			run.Errors++
			slog.Warn("price alert check failed", "alert_id", alerts[i].ID, "err", err)
			continue
		}
		if res.Triggered {
			run.Triggered++
		}
		if res.Notified {
			run.Notified++
		}
	}
	return run
}

// StartPriceAlertWorker periodically evaluates active price alerts. The first
// pass runs shortly after startup (after the initial catalog sync) and then
// every interval.
func StartPriceAlertWorker(ctx context.Context, svc *FeaturesService, interval time.Duration) {
	if svc == nil {
		return
	}
	if interval <= 0 {
		interval = 5 * time.Minute
	}
	timer := time.NewTimer(45 * time.Second)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
			runCtx, cancel := context.WithTimeout(ctx, time.Minute)
			run := svc.EvaluateAllPriceAlerts(runCtx)
			cancel()
			slog.Info("price alert check finished",
				"checked", run.Checked, "triggered", run.Triggered,
				"notified", run.Notified, "errors", run.Errors)
			timer.Reset(interval)
		}
	}
}

// --- Ticket price calendar --------------------------------------------------

// TicketCalendar returns the minimum price per departure day for a month
// (YYYY-MM) or an explicit from/to date range (YYYY-MM-DD, inclusive, up to 62
// days). Text filters are bilingual like the regular ticket search.
func (s *FeaturesService) TicketCalendar(ctx context.Context, f model.TicketFilter, month, from, to string) (*model.PriceCalendar, error) {
	now := time.Now().UTC()
	var start, end time.Time
	from = strings.TrimSpace(from)
	to = strings.TrimSpace(to)
	month = strings.TrimSpace(month)

	if from != "" || to != "" {
		if from == "" || to == "" {
			return nil, fmt.Errorf("%w: from and to must be provided together", ErrFeatureValidation)
		}
		var err error
		start, err = time.Parse("2006-01-02", from)
		if err != nil {
			return nil, fmt.Errorf("%w: from must be YYYY-MM-DD", ErrFeatureValidation)
		}
		toDay, err := time.Parse("2006-01-02", to)
		if err != nil {
			return nil, fmt.Errorf("%w: to must be YYYY-MM-DD", ErrFeatureValidation)
		}
		end = toDay.AddDate(0, 0, 1)
		if !end.After(start) {
			return nil, fmt.Errorf("%w: to must be on or after from", ErrFeatureValidation)
		}
		if end.Sub(start) > 62*24*time.Hour {
			return nil, fmt.Errorf("%w: date range must not exceed 62 days", ErrFeatureValidation)
		}
	} else {
		if month == "" {
			month = now.Format("2006-01")
		}
		var err error
		start, err = time.Parse("2006-01", month)
		if err != nil {
			return nil, fmt.Errorf("%w: month must be YYYY-MM", ErrFeatureValidation)
		}
		end = start.AddDate(0, 1, 0)
	}

	f.Type = strings.ToLower(strings.TrimSpace(f.Type))
	switch f.Type {
	case "", "flight", "train", "bus":
	default:
		return nil, fmt.Errorf("%w: type must be flight, train or bus", ErrFeatureValidation)
	}
	days, err := s.repo.TicketPriceCalendar(ctx, f, start, end)
	if err != nil {
		return nil, err
	}
	if days == nil {
		days = []model.PriceCalendarDay{}
	}
	cal := &model.PriceCalendar{
		Origin:      f.Origin,
		Destination: f.Destination,
		From:        start.Format("2006-01-02"),
		To:          end.AddDate(0, 0, -1).Format("2006-01-02"),
		Currency:    strings.ToUpper(f.Currency),
		Days:        days,
	}
	if from == "" && to == "" {
		cal.Month = start.Format("2006-01")
	}
	currencies := map[string]bool{}
	var cheapest *model.PriceCalendarDay
	for i := range days {
		cal.TotalOffers += days[i].Offers
		currencies[days[i].Currency] = true
		if cheapest == nil || days[i].MinPrice < cheapest.MinPrice {
			day := days[i]
			cheapest = &day
		}
	}
	if len(currencies) == 1 {
		cal.Cheapest = cheapest
	}
	return cal, nil
}
