package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"go-travel/internal/i18n"
	"go-travel/internal/model"
)

// MigrateFeatures creates the tables used by favorites, price alerts and the
// price calendar. It is additive: existing tables and columns are untouched.
func (r *TravelRepository) MigrateFeatures(ctx context.Context) error {
	schema := `
	CREATE TABLE IF NOT EXISTS favorites (
		id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		entity_type VARCHAR(20) NOT NULL,
		entity_id UUID NOT NULL,
		created_at TIMESTAMPTZ DEFAULT NOW(),
		UNIQUE(user_id, entity_type, entity_id)
	);
	CREATE INDEX IF NOT EXISTS idx_favorites_user_created ON favorites(user_id, created_at DESC);

	CREATE TABLE IF NOT EXISTS price_alerts (
		id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		kind VARCHAR(20) NOT NULL,
		origin_city VARCHAR(100) NOT NULL DEFAULT '',
		destination_city VARCHAR(100) NOT NULL DEFAULT '',
		city VARCHAR(100) NOT NULL DEFAULT '',
		country VARCHAR(100) NOT NULL DEFAULT '',
		transport_type VARCHAR(20) NOT NULL DEFAULT '',
		currency VARCHAR(10) NOT NULL DEFAULT 'RUB',
		target_price NUMERIC(12,2) NOT NULL DEFAULT 0,
		active BOOLEAN NOT NULL DEFAULT TRUE,
		last_price NUMERIC(12,2) NOT NULL DEFAULT 0,
		last_checked_at TIMESTAMPTZ,
		last_notified_at TIMESTAMPTZ,
		last_notified_price NUMERIC(12,2) NOT NULL DEFAULT 0,
		created_at TIMESTAMPTZ DEFAULT NOW(),
		updated_at TIMESTAMPTZ DEFAULT NOW()
	);
	CREATE INDEX IF NOT EXISTS idx_price_alerts_user ON price_alerts(user_id, created_at DESC);
	CREATE INDEX IF NOT EXISTS idx_price_alerts_active ON price_alerts(active);
	`
	if _, err := r.db.ExecContext(ctx, schema); err != nil {
		return fmt.Errorf("migrate features: %w", err)
	}
	return nil
}

// --- Favorites --------------------------------------------------------------

// CreateFavorite inserts a favorite or returns the existing row. The boolean
// result is true when a new row was created.
func (r *TravelRepository) CreateFavorite(ctx context.Context, f *model.Favorite) (bool, error) {
	query := `
		INSERT INTO favorites (id, user_id, entity_type, entity_id)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (user_id, entity_type, entity_id) DO NOTHING
		RETURNING id, created_at`
	err := r.db.QueryRowxContext(ctx, r.db.Rebind(query), f.ID, f.UserID, f.EntityType, f.EntityID).Scan(&f.ID, &f.CreatedAt)
	if err == nil {
		return true, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return false, fmt.Errorf("create favorite: %w", err)
	}
	existing, err := r.GetFavoriteByEntity(ctx, f.UserID, f.EntityType, f.EntityID)
	if err != nil {
		return false, err
	}
	*f = *existing
	return false, nil
}

func (r *TravelRepository) GetFavoriteByEntity(ctx context.Context, userID uuid.UUID, entityType string, entityID uuid.UUID) (*model.Favorite, error) {
	var f model.Favorite
	query := `SELECT * FROM favorites WHERE user_id = $1 AND entity_type = $2 AND entity_id = $3`
	if err := r.db.GetContext(ctx, &f, r.db.Rebind(query), userID, entityType, entityID); err != nil {
		return nil, err
	}
	return &f, nil
}

func (r *TravelRepository) ListFavorites(ctx context.Context, userID uuid.UUID, entityType string) ([]model.Favorite, error) {
	args := []interface{}{userID}
	where := "user_id = $1"
	idx := 2
	if strings.TrimSpace(entityType) != "" {
		i := addArg(&idx, &args, strings.ToLower(strings.TrimSpace(entityType)))
		where += fmt.Sprintf(" AND entity_type = $%d", i)
	}
	query := "SELECT * FROM favorites WHERE " + where + " ORDER BY created_at DESC"
	items := []model.Favorite{}
	if err := r.db.SelectContext(ctx, &items, r.db.Rebind(query), args...); err != nil {
		return nil, fmt.Errorf("list favorites: %w", err)
	}
	return items, nil
}

func (r *TravelRepository) DeleteFavorite(ctx context.Context, userID, id uuid.UUID) (bool, error) {
	res, err := r.db.ExecContext(ctx, r.db.Rebind("DELETE FROM favorites WHERE id = $1 AND user_id = $2"), id, userID)
	if err != nil {
		return false, fmt.Errorf("delete favorite: %w", err)
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

func (r *TravelRepository) DeleteFavoriteByEntity(ctx context.Context, userID uuid.UUID, entityType string, entityID uuid.UUID) (bool, error) {
	res, err := r.db.ExecContext(ctx, r.db.Rebind(
		"DELETE FROM favorites WHERE user_id = $1 AND entity_type = $2 AND entity_id = $3"),
		userID, entityType, entityID)
	if err != nil {
		return false, fmt.Errorf("delete favorite by entity: %w", err)
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

// --- Price alerts -----------------------------------------------------------

func (r *TravelRepository) CreatePriceAlert(ctx context.Context, a *model.PriceAlert) error {
	query := `
		INSERT INTO price_alerts (id, user_id, kind, origin_city, destination_city, city, country,
			transport_type, currency, target_price, active, last_price, last_checked_at,
			last_notified_at, last_notified_price)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15)
		RETURNING created_at, updated_at`
	return r.db.QueryRowxContext(ctx, r.db.Rebind(query),
		a.ID, a.UserID, a.Kind, a.OriginCity, a.DestinationCity, a.City, a.Country,
		a.TransportType, a.Currency, a.TargetPrice, a.Active, a.LastPrice, a.LastCheckedAt,
		a.LastNotifiedAt, a.LastNotifiedPrice,
	).Scan(&a.CreatedAt, &a.UpdatedAt)
}

func (r *TravelRepository) GetPriceAlert(ctx context.Context, userID, id uuid.UUID) (*model.PriceAlert, error) {
	var a model.PriceAlert
	query := `SELECT * FROM price_alerts WHERE id = $1 AND user_id = $2`
	if err := r.db.GetContext(ctx, &a, r.db.Rebind(query), id, userID); err != nil {
		return nil, err
	}
	return &a, nil
}

func (r *TravelRepository) ListPriceAlerts(ctx context.Context, userID uuid.UUID, kind string) ([]model.PriceAlert, error) {
	args := []interface{}{userID}
	where := "user_id = $1"
	idx := 2
	if strings.TrimSpace(kind) != "" {
		i := addArg(&idx, &args, strings.ToLower(strings.TrimSpace(kind)))
		where += fmt.Sprintf(" AND kind = $%d", i)
	}
	query := "SELECT * FROM price_alerts WHERE " + where + " ORDER BY created_at DESC"
	items := []model.PriceAlert{}
	if err := r.db.SelectContext(ctx, &items, r.db.Rebind(query), args...); err != nil {
		return nil, fmt.Errorf("list price alerts: %w", err)
	}
	return items, nil
}

func (r *TravelRepository) ListActivePriceAlerts(ctx context.Context) ([]model.PriceAlert, error) {
	items := []model.PriceAlert{}
	if err := r.db.SelectContext(ctx, &items, "SELECT * FROM price_alerts WHERE active = TRUE ORDER BY created_at ASC"); err != nil {
		return nil, fmt.Errorf("list active price alerts: %w", err)
	}
	return items, nil
}

func (r *TravelRepository) UpdatePriceAlert(ctx context.Context, a *model.PriceAlert) error {
	query := `
		UPDATE price_alerts SET
			currency = $1, target_price = $2, active = $3, last_notified_price = $4, updated_at = NOW()
		WHERE id = $5 AND user_id = $6
		RETURNING updated_at`
	err := r.db.QueryRowxContext(ctx, r.db.Rebind(query),
		a.Currency, a.TargetPrice, a.Active, a.LastNotifiedPrice, a.ID, a.UserID,
	).Scan(&a.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return sql.ErrNoRows
	}
	return err
}

func (r *TravelRepository) UpdatePriceAlertState(ctx context.Context, a *model.PriceAlert) error {
	query := `
		UPDATE price_alerts SET
			last_price = $1, last_checked_at = $2, last_notified_at = $3,
			last_notified_price = $4, updated_at = NOW()
		WHERE id = $5 AND user_id = $6
		RETURNING updated_at`
	return r.db.QueryRowxContext(ctx, r.db.Rebind(query),
		a.LastPrice, a.LastCheckedAt, a.LastNotifiedAt, a.LastNotifiedPrice, a.ID, a.UserID,
	).Scan(&a.UpdatedAt)
}

func (r *TravelRepository) DeletePriceAlert(ctx context.Context, userID, id uuid.UUID) (bool, error) {
	res, err := r.db.ExecContext(ctx, r.db.Rebind("DELETE FROM price_alerts WHERE id = $1 AND user_id = $2"), id, userID)
	if err != nil {
		return false, fmt.Errorf("delete price alert: %w", err)
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

// MinTicketPrice returns the cheapest future ticket matching the route,
// optional transport type and currency. Zero means no matching offers.
func (r *TravelRepository) MinTicketPrice(ctx context.Context, origin, destination, transportType, currency string) (float64, error) {
	where := []string{"departure_at >= NOW()"}
	args := []interface{}{}
	idx := 1
	where = append(where, sqlLikeAny("origin_city", i18n.SynonymsKind(origin, i18n.KindCity), &idx, &args))
	where = append(where, sqlLikeAny("destination_city", i18n.SynonymsKind(destination, i18n.KindCity), &idx, &args))
	if strings.TrimSpace(transportType) != "" {
		i := addArg(&idx, &args, strings.ToLower(strings.TrimSpace(transportType)))
		where = append(where, fmt.Sprintf("LOWER(type) = $%d", i))
	}
	if strings.TrimSpace(currency) != "" {
		i := addArg(&idx, &args, strings.TrimSpace(currency))
		where = append(where, fmt.Sprintf("UPPER(currency) = UPPER($%d)", i))
	}
	var price float64
	query := "SELECT COALESCE(MIN(price), 0) FROM tickets WHERE " + strings.Join(where, " AND ")
	if err := r.db.GetContext(ctx, &price, r.db.Rebind(query), args...); err != nil {
		return 0, fmt.Errorf("min ticket price: %w", err)
	}
	return price, nil
}

// MinHotelPrice returns the cheapest hotel in a city (bilingual match),
// optionally restricted by country and currency. Zero means no offers.
func (r *TravelRepository) MinHotelPrice(ctx context.Context, city, country, currency string) (float64, error) {
	where := []string{"1=1"}
	args := []interface{}{}
	idx := 1
	where = append(where, sqlLikeAny("city", i18n.SynonymsKind(city, i18n.KindCity), &idx, &args))
	if strings.TrimSpace(country) != "" {
		where = append(where, sqlEqAny("country", i18n.SynonymsKind(country, i18n.KindCountry), &idx, &args))
	}
	if strings.TrimSpace(currency) != "" {
		i := addArg(&idx, &args, strings.TrimSpace(currency))
		where = append(where, fmt.Sprintf("UPPER(currency) = UPPER($%d)", i))
	}
	var price float64
	query := "SELECT COALESCE(MIN(price_per_night), 0) FROM hotels WHERE " + strings.Join(where, " AND ")
	if err := r.db.GetContext(ctx, &price, r.db.Rebind(query), args...); err != nil {
		return 0, fmt.Errorf("min hotel price: %w", err)
	}
	return price, nil
}

// TicketPriceCalendar groups future tickets by UTC departure date and currency
// returning the minimum price and offer count for every day.
func (r *TravelRepository) TicketPriceCalendar(ctx context.Context, f model.TicketFilter, start, end time.Time) ([]model.PriceCalendarDay, error) {
	where := []string{"departure_at >= $1", "departure_at < $2"}
	args := []interface{}{start, end}
	idx := 3
	if strings.TrimSpace(f.Type) != "" {
		i := addArg(&idx, &args, strings.ToLower(strings.TrimSpace(f.Type)))
		where = append(where, fmt.Sprintf("LOWER(type) = $%d", i))
	}
	if strings.TrimSpace(f.Origin) != "" {
		where = append(where, sqlLikeAny("origin_city", i18n.SynonymsKind(f.Origin, i18n.KindCity), &idx, &args))
	}
	if strings.TrimSpace(f.Destination) != "" {
		where = append(where, sqlLikeAny("destination_city", i18n.SynonymsKind(f.Destination, i18n.KindCity), &idx, &args))
	}
	if strings.TrimSpace(f.Currency) != "" {
		i := addArg(&idx, &args, strings.TrimSpace(f.Currency))
		where = append(where, fmt.Sprintf("UPPER(currency) = UPPER($%d)", i))
	}
	if strings.TrimSpace(f.Source) != "" {
		i := addArg(&idx, &args, strings.TrimSpace(f.Source))
		where = append(where, fmt.Sprintf("LOWER(source) = LOWER($%d)", i))
	}
	query := fmt.Sprintf(`
		SELECT TO_CHAR((departure_at AT TIME ZONE 'UTC')::date, 'YYYY-MM-DD') AS "date",
		       currency,
		       MIN(price)::float8 AS min_price,
		       COUNT(*)::int AS offers
		FROM tickets
		WHERE %s
		GROUP BY 1, currency
		ORDER BY 1 ASC, min_price ASC`, strings.Join(where, " AND "))
	days := []model.PriceCalendarDay{}
	if err := r.db.SelectContext(ctx, &days, r.db.Rebind(query), args...); err != nil {
		return nil, fmt.Errorf("ticket price calendar: %w", err)
	}
	return days, nil
}
