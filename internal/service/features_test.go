package service

import (
	"context"
	"errors"
	"testing"

	"go-travel/internal/model"
)

func TestTicketCalendarValidation(t *testing.T) {
	svc := NewFeaturesService(nil, nil)
	cases := []struct {
		name        string
		filter      model.TicketFilter
		month, from string
		to          string
	}{
		{name: "bad month", month: "2026-13"},
		{name: "month format", month: "2026/01"},
		{name: "from without to", from: "2026-01-01"},
		{name: "to without from", to: "2026-01-05"},
		{name: "bad from", from: "01-01-2026", to: "2026-01-05"},
		{name: "bad to", from: "2026-01-01", to: "nope"},
		{name: "reversed range", from: "2026-01-05", to: "2026-01-01"},
		{name: "too long range", from: "2026-01-01", to: "2026-12-31"},
		{name: "bad type", month: "2026-01", filter: model.TicketFilter{Type: "spaceship"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := svc.TicketCalendar(context.Background(), tc.filter, tc.month, tc.from, tc.to)
			if err == nil {
				t.Fatal("expected validation error")
			}
			if !errors.Is(err, ErrFeatureValidation) {
				t.Fatalf("error = %v, want ErrFeatureValidation", err)
			}
		})
	}
}

func TestNormalizeAlert(t *testing.T) {
	svc := NewFeaturesService(nil, nil)
	valid := []model.PriceAlert{
		{Kind: " TICKET ", OriginCity: " Москва ", DestinationCity: " Сочи ", TransportType: "FLIGHT", Currency: "rub", TargetPrice: 5000},
		{Kind: "hotel", City: "Казань", Country: "Россия", Currency: "", TargetPrice: 0},
	}
	for i, a := range valid {
		if err := svc.normalizeAlert(&a); err != nil {
			t.Fatalf("valid[%d] error: %v", i, err)
		}
	}
	a := model.PriceAlert{Kind: " TICKET ", OriginCity: " Москва ", DestinationCity: " Сочи ", TransportType: "FLIGHT", Currency: "rub"}
	if err := svc.normalizeAlert(&a); err != nil {
		t.Fatal(err)
	}
	if a.Kind != "ticket" || a.TransportType != "flight" || a.Currency != "RUB" || a.OriginCity != "Москва" {
		t.Fatalf("unexpected normalization: %+v", a)
	}

	invalid := []model.PriceAlert{
		{Kind: "tour", City: "Москва"},
		{Kind: "ticket", OriginCity: "Москва"},
		{Kind: "ticket", OriginCity: "Москва", DestinationCity: "Сочи", TransportType: "ship"},
		{Kind: "hotel"},
		{Kind: "hotel", City: "Москва", TargetPrice: -1},
		{Kind: "hotel", City: "Москва", Currency: "TOO-LONG-CURRENCY"},
	}
	for i, a := range invalid {
		if err := svc.normalizeAlert(&a); !errors.Is(err, ErrFeatureValidation) {
			t.Fatalf("invalid[%d] error = %v, want ErrFeatureValidation", i, err)
		}
	}
}

func TestAlertPushText(t *testing.T) {
	a := &model.PriceAlert{Kind: "ticket", OriginCity: "Москва", DestinationCity: "Сочи", Currency: "RUB", TargetPrice: 4000}
	title, body, data := alertPushText(a, 3500)
	if title == "" || body == "" || data["type"] != "price_alert" || data["kind"] != "ticket" {
		t.Fatalf("unexpected push text: %q %q %v", title, body, data)
	}
	if data["price"] != "3500.00" || data["currency"] != "RUB" {
		t.Fatalf("unexpected data: %v", data)
	}
}
