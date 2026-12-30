package repository

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"go-travel/internal/i18n"
	"go-travel/internal/model"
)

// CreateHotel upserts a hotel by (source, external_id).
func (r *TravelRepository) CreateHotel(ctx context.Context, h *model.Hotel) error {
	query := `
		INSERT INTO hotels (id, name, city, country, address, stars, rating, price_per_night, currency,
			description, image_url, photos, amenities, source, external_id)
		VALUES (:id, :name, :city, :country, :address, :stars, :rating, :price_per_night, :currency,
			:description, :image_url, :photos, :amenities, :source, :external_id)
		ON CONFLICT (source, external_id) DO UPDATE SET
			name = EXCLUDED.name,
			city = EXCLUDED.city,
			country = EXCLUDED.country,
			address = EXCLUDED.address,
			stars = EXCLUDED.stars,
			rating = EXCLUDED.rating,
			price_per_night = EXCLUDED.price_per_night,
			currency = EXCLUDED.currency,
			description = EXCLUDED.description,
			image_url = EXCLUDED.image_url,
			photos = EXCLUDED.photos,
			amenities = EXCLUDED.amenities,
			updated_at = NOW()
		RETURNING id, created_at, updated_at
	`
	rows, err := r.db.NamedQueryContext(ctx, query, h)
	if err != nil {
		return fmt.Errorf("create hotel: %w", err)
	}
	defer rows.Close()
	if rows.Next() {
		return rows.Scan(&h.ID, &h.CreatedAt, &h.UpdatedAt)
	}
	return fmt.Errorf("no row returned")
}

func hotelOrder(sort string) string {
	switch strings.ToLower(strings.TrimSpace(sort)) {
	case "price_asc":
		return "price_per_night ASC, rating DESC"
	case "price_desc":
		return "price_per_night DESC, rating DESC"
	case "rating_desc":
		return "rating DESC, price_per_night ASC"
	case "stars_desc":
		return "stars DESC, rating DESC"
	default:
		return "rating DESC, price_per_night ASC"
	}
}

// SearchHotels lists hotels with bilingual city/country/text filters.
func (r *TravelRepository) SearchHotels(ctx context.Context, f model.HotelFilter, p *model.Pagination) ([]model.Hotel, int, error) {
	where := []string{"1=1"}
	args := []interface{}{}
	idx := 1
	if f.City != "" {
		where = append(where, sqlLikeAny("city", i18n.SynonymsKind(f.City, i18n.KindCity), &idx, &args))
	}
	if f.Country != "" {
		where = append(where, sqlEqAny("country", i18n.SynonymsKind(f.Country, i18n.KindCountry), &idx, &args))
	}
	if f.Source != "" {
		i := addArg(&idx, &args, f.Source)
		where = append(where, fmt.Sprintf("LOWER(source) = LOWER($%d)", i))
	}
	if f.Query != "" {
		where = append(where, sqlLikeAnyFields(
			[]string{"name", "city", "country", "address", "description", "source"},
			i18n.Synonyms(f.Query), &idx, &args))
	}
	if f.MinStars > 0 {
		i := addArg(&idx, &args, f.MinStars)
		where = append(where, fmt.Sprintf("stars >= $%d", i))
	}
	if f.MinRating > 0 {
		i := addArg(&idx, &args, f.MinRating)
		where = append(where, fmt.Sprintf("rating >= $%d", i))
	}
	if f.MaxPrice > 0 {
		i := addArg(&idx, &args, f.MaxPrice)
		where = append(where, fmt.Sprintf("price_per_night <= $%d", i))
	}
	clause := strings.Join(where, " AND ")
	var total int
	if err := r.db.GetContext(ctx, &total, r.db.Rebind("SELECT COUNT(*) FROM hotels WHERE "+clause), args...); err != nil {
		return nil, 0, fmt.Errorf("count hotels: %w", err)
	}
	query := fmt.Sprintf("SELECT * FROM hotels WHERE %s ORDER BY %s LIMIT $%d OFFSET $%d", clause, hotelOrder(f.Sort), idx, idx+1)
	args = append(args, p.Limit(), p.Offset())
	var hotels []model.Hotel
	if err := r.db.SelectContext(ctx, &hotels, r.db.Rebind(query), args...); err != nil {
		return nil, 0, fmt.Errorf("select hotels: %w", err)
	}
	return hotels, total, nil
}

func (r *TravelRepository) GetHotelByID(ctx context.Context, id uuid.UUID) (*model.Hotel, error) {
	var h model.Hotel
	if err := r.db.GetContext(ctx, &h, r.db.Rebind("SELECT * FROM hotels WHERE id = $1"), id); err != nil {
		return nil, err
	}
	return &h, nil
}

// GetHotelsByCity returns hotels in a city (bilingual match), highest rated first.
func (r *TravelRepository) GetHotelsByCity(ctx context.Context, city string, limit int) ([]model.Hotel, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	values := i18n.SynonymsKind(city, i18n.KindCity)
	if len(values) == 0 {
		return []model.Hotel{}, nil
	}
	idx := 1
	args := []interface{}{}
	where := sqlEqAny("city", values, &idx, &args)
	limitIdx := addArg(&idx, &args, limit)
	query := fmt.Sprintf("SELECT * FROM hotels WHERE %s ORDER BY rating DESC, price_per_night ASC LIMIT $%d", where, limitIdx)
	var hotels []model.Hotel
	if err := r.db.SelectContext(ctx, &hotels, r.db.Rebind(query), args...); err != nil {
		return nil, err
	}
	return hotels, nil
}

func (r *TravelRepository) CountHotels(ctx context.Context) (int, error) {
	var n int
	err := r.db.GetContext(ctx, &n, "SELECT COUNT(*) FROM hotels")
	return n, err
}
