package repository

import (
	"context"
	"fmt"
	"strings"

	"go-travel/internal/i18n"
	"go-travel/internal/model"
)

// addArg registers one positional argument and returns its 1-based placeholder
// index. It keeps the $N numbering in sync across the dynamic WHERE builders.
func addArg(idx *int, args *[]interface{}, v interface{}) int {
	i := *idx
	*idx++
	*args = append(*args, v)
	return i
}

// sqlLikeAny builds "(LOWER(col) LIKE $n OR ...)" for every value. Matching is
// substring-based, mirroring the historical origin/destination/q filters.
func sqlLikeAny(col string, values []string, idx *int, args *[]interface{}) string {
	if len(values) == 0 {
		return "1=1"
	}
	parts := make([]string, 0, len(values))
	for _, v := range values {
		i := addArg(idx, args, "%"+strings.ToLower(strings.TrimSpace(v))+"%")
		parts = append(parts, fmt.Sprintf("LOWER(%s) LIKE $%d", col, i))
	}
	return "(" + strings.Join(parts, " OR ") + ")"
}

// sqlLikeAnyFields is like sqlLikeAny but matches any of the given columns with
// the same placeholder for each value.
func sqlLikeAnyFields(cols []string, values []string, idx *int, args *[]interface{}) string {
	if len(values) == 0 {
		return "1=1"
	}
	parts := make([]string, 0, len(values))
	for _, v := range values {
		i := addArg(idx, args, "%"+strings.ToLower(strings.TrimSpace(v))+"%")
		fieldParts := make([]string, 0, len(cols))
		for _, col := range cols {
			fieldParts = append(fieldParts, fmt.Sprintf("LOWER(%s) LIKE $%d", col, i))
		}
		parts = append(parts, "("+strings.Join(fieldParts, " OR ")+")")
	}
	return "(" + strings.Join(parts, " OR ") + ")"
}

// sqlEqAny builds a case-insensitive exact match against any value.
func sqlEqAny(col string, values []string, idx *int, args *[]interface{}) string {
	if len(values) == 0 {
		return "1=0"
	}
	parts := make([]string, 0, len(values))
	for _, v := range values {
		i := addArg(idx, args, v)
		parts = append(parts, fmt.Sprintf("LOWER(%s) = LOWER($%d)", col, i))
	}
	return "(" + strings.Join(parts, " OR ") + ")"
}

// sqlEqAnyPair matches any value against either of two columns.
func sqlEqAnyPair(colA, colB string, values []string, idx *int, args *[]interface{}) string {
	if len(values) == 0 {
		return "1=0"
	}
	parts := make([]string, 0, len(values))
	for _, v := range values {
		i := addArg(idx, args, v)
		parts = append(parts, fmt.Sprintf("(LOWER(%s) = LOWER($%d) OR LOWER(%s) = LOWER($%d))", colA, i, colB, i))
	}
	return "(" + strings.Join(parts, " OR ") + ")"
}

// GetConnectionLegs returns candidate legs for building transfer itineraries
// when a direct search for f.Origin -> f.Destination has no results:
//   - outbound legs start in origin and do not end in destination;
//   - inbound legs end in destination and do not start in origin.
//
// Only type and from are applied in SQL; the remaining filter constraints are
// validated by the service per leg / per journey, because origin and
// destination columns have different meanings for each leg.
func (r *TravelRepository) GetConnectionLegs(ctx context.Context, f model.TicketFilter) ([]model.Ticket, []model.Ticket, error) {
	originVals := i18n.SynonymsKind(f.Origin, i18n.KindCity)
	destVals := i18n.SynonymsKind(f.Destination, i18n.KindCity)
	if len(originVals) == 0 || len(destVals) == 0 {
		return nil, nil, nil
	}

	fetch := func(outbound bool) ([]model.Ticket, error) {
		idx := 1
		args := []interface{}{}
		where := []string{"1=1"}
		if outbound {
			where = append(where, sqlLikeAny("origin_city", originVals, &idx, &args))
			where = append(where, "NOT "+sqlLikeAny("destination_city", destVals, &idx, &args))
		} else {
			where = append(where, sqlLikeAny("destination_city", destVals, &idx, &args))
			where = append(where, "NOT "+sqlLikeAny("origin_city", originVals, &idx, &args))
		}
		if strings.TrimSpace(f.Type) != "" {
			i := addArg(&idx, &args, f.Type)
			where = append(where, fmt.Sprintf("type = $%d", i))
		}
		if f.From != nil {
			i := addArg(&idx, &args, *f.From)
			where = append(where, fmt.Sprintf("departure_at >= $%d", i))
		}
		query := fmt.Sprintf("SELECT * FROM tickets WHERE %s ORDER BY departure_at ASC LIMIT 500", strings.Join(where, " AND "))
		var tickets []model.Ticket
		if err := r.db.SelectContext(ctx, &tickets, r.db.Rebind(query), args...); err != nil {
			return nil, err
		}
		return tickets, nil
	}

	outbound, err := fetch(true)
	if err != nil {
		return nil, nil, fmt.Errorf("connection outbound legs: %w", err)
	}
	inbound, err := fetch(false)
	if err != nil {
		return nil, nil, fmt.Errorf("connection inbound legs: %w", err)
	}
	return outbound, inbound, nil
}
