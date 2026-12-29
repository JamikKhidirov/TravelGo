package i18n

import (
	"testing"

	"go-travel/internal/model"
)

func TestTranslateDirections(t *testing.T) {
	cases := []struct {
		text, target, kind, want string
		found                    bool
	}{
		{"Москва", "en", KindCity, "Moscow", true},
		{"Moscow", "ru", KindCity, "Москва", true},
		{"Санкт-Петербург", "en", KindCity, "Saint Petersburg", true},
		{"St Petersburg", "ru", KindCity, "Санкт-Петербург", true},
		{"Россия", "en", KindCountry, "Russia", true},
		{"Russia", "ru", KindCountry, "Россия", true},
		{"РЖД", "en", KindCarrier, "Russian Railways", true},
		{"Russian Railways", "ru", KindCarrier, "РЖД", true},
		{"Аэрофлот", "en", KindCarrier, "Aeroflot", true},
		{"Emirates", "ru", KindCarrier, "Эмирейтс", true},
		{"плацкарт", "en", KindClass, "platzkart", true},
		{"economics", "en", KindClass, "economics", false},
	}
	for _, tc := range cases {
		got, found := TranslateTo(tc.text, tc.target, tc.kind)
		if got != tc.want || found != tc.found {
			t.Errorf("TranslateTo(%q, %q, %q) = %q, %v; want %q, %v", tc.text, tc.target, tc.kind, got, found, tc.want, tc.found)
		}
	}
}

func TestTranslateGenericFindsKind(t *testing.T) {
	if got, ok := TranslateTo("Казань", "en", ""); !ok || got != "Kazan" {
		t.Fatalf("generic translate = %q, %v", got, ok)
	}
	if kind := DetectKind("Казань"); kind != KindCity {
		t.Fatalf("DetectKind = %q, want city", kind)
	}
	if kind := DetectKind("РЖД"); kind != KindCarrier {
		t.Fatalf("DetectKind = %q, want carrier", kind)
	}
	if _, ok := TranslateTo("Неизвестное слово", "en", ""); ok {
		t.Fatal("unknown word must not be reported as found")
	}
}

func TestNormalizeLang(t *testing.T) {
	for in, want := range map[string]string{
		"ru": "ru", "RU": "ru", "ru-RU": "ru",
		"en": "en", "en-US": "en", "": "", "de": "",
	} {
		if got := NormalizeLang(in); got != want {
			t.Errorf("NormalizeLang(%q) = %q, want %q", in, got, want)
		}
	}
}

func ticketFixture() model.Ticket {
	return model.Ticket{
		Type:               "train",
		OriginCity:         "Москва",
		OriginCountry:      "Россия",
		DestinationCity:    "Санкт-Петербург",
		DestinationCountry: "Россия",
		Carrier:            "РЖД",
		Class:              "купе",
	}
}

func TestEnrichTicketWithoutLangKeepsStoredFields(t *testing.T) {
	tk := ticketFixture()
	EnrichTicket(&tk, "")
	if tk.OriginCity != "Москва" || tk.DestinationCity != "Санкт-Петербург" || tk.Carrier != "РЖД" || tk.Class != "купе" {
		t.Fatalf("stored fields changed: %+v", tk)
	}
	en := tk.Translations[LangEN]
	if en.OriginCity != "Moscow" || en.DestinationCity != "Saint Petersburg" || en.OriginCountry != "Russia" || en.Carrier != "Russian Railways" || en.Class != "coupe" {
		t.Fatalf("en translation = %+v", en)
	}
	ru := tk.Translations[LangRU]
	if ru.OriginCity != "Москва" || ru.Carrier != "РЖД" || ru.Class != "купе" {
		t.Fatalf("ru translation = %+v", ru)
	}
}

func TestEnrichTicketWithLangLocalizes(t *testing.T) {
	tk := ticketFixture()
	EnrichTicket(&tk, "en-US")
	if tk.OriginCity != "Moscow" || tk.DestinationCity != "Saint Petersburg" || tk.OriginCountry != "Russia" || tk.Carrier != "Russian Railways" || tk.Class != "coupe" {
		t.Fatalf("localized ticket = %+v", tk)
	}
	if tk.Translations[LangRU].OriginCity != "Москва" {
		t.Fatalf("ru translation lost: %+v", tk.Translations)
	}

	enTicket := model.Ticket{
		OriginCity: "Moscow", OriginCountry: "Russia",
		DestinationCity: "Istanbul", DestinationCountry: "Turkey",
		Carrier: "Turkish Airlines", Class: "economy",
	}
	EnrichTicket(&enTicket, "ru")
	if enTicket.OriginCity != "Москва" || enTicket.DestinationCity != "Стамбул" || enTicket.OriginCountry != "Россия" ||
		enTicket.DestinationCountry != "Турция" || enTicket.Carrier != "Турецкие авиалинии" || enTicket.Class != "эконом" {
		t.Fatalf("ru localized ticket = %+v", enTicket)
	}
}

func TestEnrichTicketsPreservesUnknownValues(t *testing.T) {
	tickets := []model.Ticket{{OriginCity: "Атлантида", DestinationCity: "Moscow", OriginCountry: "Атлантида", DestinationCountry: "Russia", Carrier: "Unknown Air", Class: "economy"}}
	EnrichTickets(tickets, "en")
	if tickets[0].OriginCity != "Атлантида" || tickets[0].DestinationCity != "Moscow" || tickets[0].Carrier != "Unknown Air" {
		t.Fatalf("unknown values must be preserved: %+v", tickets[0])
	}
	if tickets[0].Translations[LangRU].DestinationCity != "Москва" {
		t.Fatalf("known destination must be translated: %+v", tickets[0].Translations)
	}
}
