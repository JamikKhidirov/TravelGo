package external

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"go-travel/internal/model"
)

// decodeList accepts either a plain JSON array or an envelope object with a
// "data"/"items" field holding the array. Both REST APIs and gRPC JSON
// responses use this helper.
func decodeList(body []byte, out interface{}) error {
	trimmed := strings.TrimSpace(string(body))
	if trimmed == "" || trimmed == "null" {
		return nil
	}
	if strings.HasPrefix(trimmed, "[") {
		return json.Unmarshal(body, out)
	}
	var envelope struct {
		Data  json.RawMessage `json:"data"`
		Items json.RawMessage `json:"items"`
	}
	if err := json.Unmarshal(body, &envelope); err != nil {
		return err
	}
	raw := envelope.Data
	if len(raw) == 0 || string(raw) == "null" {
		raw = envelope.Items
	}
	if len(raw) == 0 || string(raw) == "null" {
		return nil
	}
	if strings.HasPrefix(strings.TrimSpace(string(raw)), "[") {
		return json.Unmarshal(raw, out)
	}
	return fmt.Errorf("response does not contain an array")
}

func normalizeDestinations(source string, in []model.Destination) []model.Destination {
	out := make([]model.Destination, 0, len(in))
	for i, d := range in {
		if d.ID == uuid.Nil {
			d.ID = uuid.New()
		}
		if d.Source == "" {
			d.Source = source
		}
		if d.ExternalID == "" {
			d.ExternalID = fmt.Sprintf("%s:destination:%s:%d", source, d.ID, i)
		}
		if d.Currency == "" {
			d.Currency = "USD"
		}
		if d.ImageURL == "" {
			d.ImageURL = model.PhotoGallery(fmt.Sprintf("%s-%s-%d", source, d.City, i), 1)[0]
		}
		out = append(out, d)
	}
	return out
}

func normalizeTours(source string, in []model.Tour) []model.Tour {
	out := make([]model.Tour, 0, len(in))
	for i, t := range in {
		if t.ID == uuid.Nil {
			t.ID = uuid.New()
		}
		if t.Source == "" {
			t.Source = source
		}
		if t.ExternalID == "" {
			t.ExternalID = fmt.Sprintf("%s:tour:%s:%d", source, t.ID, i)
		}
		if t.Currency == "" {
			t.Currency = "USD"
		}
		if t.ImageURL == "" {
			t.ImageURL = model.PhotoGallery(fmt.Sprintf("%s-%s-%d", source, t.Title, i), 1)[0]
		}
		// DestinationID is assigned by the sync service from the source's
		// own destinations, exactly like built-in adapters.
		t.DestinationID = uuid.Nil
		out = append(out, t)
	}
	return out
}

func normalizeTickets(source string, in []model.Ticket) []model.Ticket {
	out := make([]model.Ticket, 0, len(in))
	for i, t := range in {
		if t.ID == uuid.Nil {
			t.ID = uuid.New()
		}
		t.Source = source
		if t.Provider == "" {
			t.Provider = source
		}
		if t.ExternalID == "" {
			t.ExternalID = fmt.Sprintf("%s:ticket:%s:%d", source, t.ID, i)
		}
		if t.Currency == "" {
			t.Currency = "USD"
		}
		if t.Type == "" {
			t.Type = "flight"
		}
		if t.ImageURL == "" || len(t.Photos) == 0 {
			gallery := model.PhotoGallery(fmt.Sprintf("%s-%d", source, i), 3)
			if t.ImageURL == "" {
				t.ImageURL = gallery[0]
			}
			if len(t.Photos) == 0 {
				t.Photos = gallery
			}
		}
		// Never trust pre-filled translations from external servers; the
		// service enriches every ticket with its own offline dictionaries.
		t.Translations = nil
		out = append(out, t)
	}
	return out
}

func normalizeHotels(source string, in []model.Hotel) []model.Hotel {
	out := make([]model.Hotel, 0, len(in))
	for i, h := range in {
		if h.ID == uuid.Nil {
			h.ID = uuid.New()
		}
		if h.Source == "" {
			h.Source = source
		}
		if h.ExternalID == "" {
			h.ExternalID = fmt.Sprintf("%s:hotel:%s:%d", source, h.ID, i)
		}
		if h.Currency == "" {
			h.Currency = "USD"
		}
		if len(h.Photos) == 0 {
			h.Photos = model.PhotoGallery(fmt.Sprintf("%s-%d", source, i), 5)
		}
		if h.ImageURL == "" {
			h.ImageURL = h.Photos[0]
		}
		out = append(out, h)
	}
	return out
}
