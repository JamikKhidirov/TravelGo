// Package i18n provides a small offline Russian <-> English dictionary used to
// enrich ticket responses with translations. It never calls external services:
// unknown words are returned as-is, so the API keeps working for any data that
// was created manually or came from a public source.
package i18n

import (
	"strings"

	"go-travel/internal/model"
)

const (
	LangRU = "ru"
	LangEN = "en"
)

// Kinds accepted by TranslateKind.
const (
	KindCity    = "city"
	KindCountry = "country"
	KindCarrier = "carrier"
	KindClass   = "class"
)

// pair is a Russian/English term pair.
type pair struct {
	RU string
	EN string
}

type dictionary struct {
	ruToEn  map[string]string
	enToRu  map[string]string
	ruCanon map[string]string
	enCanon map[string]string
}

func normalize(s string) string {
	s = strings.TrimSpace(strings.ToLower(s))
	s = strings.ReplaceAll(s, "ё", "е")
	return strings.Join(strings.Fields(s), " ")
}

func newDictionary(pairs []pair, aliases [][3]string) *dictionary {
	d := &dictionary{
		ruToEn:  make(map[string]string, len(pairs)),
		enToRu:  make(map[string]string, len(pairs)),
		ruCanon: make(map[string]string, len(pairs)),
		enCanon: make(map[string]string, len(pairs)),
	}
	for _, p := range pairs {
		rk, ek := normalize(p.RU), normalize(p.EN)
		d.ruToEn[rk] = p.EN
		d.enToRu[ek] = p.RU
		if _, ok := d.ruCanon[rk]; !ok {
			d.ruCanon[rk] = p.RU
		}
		if _, ok := d.enCanon[ek]; !ok {
			d.enCanon[ek] = p.EN
		}
	}
	// aliases: {canonical RU, canonical EN, alternate form}. Aliases can map
	// canonical pairs in both directions (e.g. {"Эмирейтс", "Emirates",
	// "Эмирейтс"}) as well as add spelling variants (St Petersburg).
	for _, a := range aliases {
		ru, en, rawAlt := a[0], a[1], a[2]
		rk, ek, alt := normalize(ru), normalize(en), normalize(rawAlt)
		d.ruToEn[rk] = en
		d.enToRu[ek] = ru
		d.ruCanon[rk] = ru
		d.enCanon[ek] = en
		if _, ok := d.ruToEn[alt]; !ok {
			d.ruToEn[alt] = en
		}
		if _, ok := d.enToRu[alt]; !ok {
			d.enToRu[alt] = ru
		}
		if _, ok := d.ruCanon[alt]; !ok {
			d.ruCanon[alt] = ru
		}
		if _, ok := d.enCanon[alt]; !ok {
			d.enCanon[alt] = en
		}
	}
	return d
}

func (d *dictionary) translate(text, lang string) (string, bool) {
	key := normalize(text)
	if key == "" {
		return text, false
	}
	switch NormalizeLang(lang) {
	case LangEN:
		if v, ok := d.ruToEn[key]; ok {
			return v, true
		}
		if v, ok := d.enCanon[key]; ok {
			return v, true
		}
	case LangRU:
		if v, ok := d.enToRu[key]; ok {
			return v, true
		}
		if v, ok := d.ruCanon[key]; ok {
			return v, true
		}
	}
	return text, false
}

// NormalizeLang converts "ru", "ru-RU", "RU" to "ru" and "en", "en-US" to
// "en". Anything else returns an empty string.
func NormalizeLang(lang string) string {
	lang = strings.ToLower(strings.TrimSpace(lang))
	switch {
	case lang == "":
		return ""
	case strings.HasPrefix(lang, "ru"):
		return LangRU
	case strings.HasPrefix(lang, "en"):
		return LangEN
	default:
		return ""
	}
}

var (
	cityDict    *dictionary
	countryDict *dictionary
	carrierDict *dictionary
	classDict   *dictionary
)

func init() {
	cityDict = newDictionary(cityPairs, cityAliases)
	countryDict = newDictionary(countryPairs, countryAliases)
	carrierDict = newDictionary(carrierPairs, carrierAliases)
	classDict = newDictionary(classPairs, nil)
}

// TranslateTo translates a single term to the target language. kind can be one
// of KindCity, KindCountry, KindCarrier, KindClass; an empty kind searches all
// dictionaries in that order. The second return value reports whether the term
// was found in the dictionary (false means the original text is returned).
func TranslateTo(text, target, kind string) (string, bool) {
	lang := NormalizeLang(target)
	if lang == "" {
		lang = LangEN
	}
	var dicts []*dictionary
	switch strings.ToLower(strings.TrimSpace(kind)) {
	case KindCity:
		dicts = []*dictionary{cityDict}
	case KindCountry:
		dicts = []*dictionary{countryDict}
	case KindCarrier:
		dicts = []*dictionary{carrierDict}
	case KindClass:
		dicts = []*dictionary{classDict}
	default:
		dicts = []*dictionary{classDict, cityDict, countryDict, carrierDict}
	}
	for _, d := range dicts {
		if v, ok := d.translate(text, lang); ok {
			return v, true
		}
	}
	return text, false
}

// DetectKind returns the dictionary kind that knows the term, or "".
func DetectKind(text string) string {
	for _, k := range []string{KindClass, KindCity, KindCountry, KindCarrier} {
		if _, ok := TranslateTo(text, LangEN, k); ok {
			return k
		}
	}
	return ""
}

// SynonymsKind returns the original term plus its known RU/EN equivalents in
// the given dictionary, deduplicated. The original value is always first and
// unknown terms produce a single-element slice. It lets list/search filters
// match records that are stored in the other language (e.g. "Moscow" finds
// tickets stored as "Москва").
func SynonymsKind(text, kind string) []string {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil
	}
	out := []string{text}
	seen := map[string]bool{normalize(text): true}
	for _, lang := range SupportedLanguages() {
		if v, ok := TranslateTo(text, lang, kind); ok {
			key := normalize(v)
			if !seen[key] {
				seen[key] = true
				out = append(out, v)
			}
		}
	}
	return out
}

// Synonyms returns the term plus its known equivalents across all dictionaries
// (cities, countries, carriers and travel classes).
func Synonyms(text string) []string {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil
	}
	out := []string{text}
	seen := map[string]bool{normalize(text): true}
	for _, kind := range []string{KindClass, KindCity, KindCountry, KindCarrier} {
		for _, lang := range SupportedLanguages() {
			if v, ok := TranslateTo(text, lang, kind); ok {
				key := normalize(v)
				if !seen[key] {
					seen[key] = true
					out = append(out, v)
				}
			}
		}
	}
	return out
}

// CanonicalCity returns a normalized key equal for the RU and EN names of the
// same city. It is used to match transfer hubs between legs stored in
// different languages.
func CanonicalCity(city string) string {
	if v, ok := TranslateTo(city, LangEN, KindCity); ok {
		return normalize(v)
	}
	return normalize(city)
}

func translateKind(v, kind, lang string) string {
	out, _ := TranslateTo(v, lang, kind)
	return out
}

// translateComposite translates carriers joined with " + " (transfer offers)
// part by part so every leg gets localized while unknown names are kept.
func translateComposite(v, kind, lang string) string {
	if !strings.Contains(v, " + ") {
		return translateKind(v, kind, lang)
	}
	parts := strings.Split(v, " + ")
	for i, p := range parts {
		parts[i] = translateKind(strings.TrimSpace(p), kind, lang)
	}
	return strings.Join(parts, " + ")
}

func ticketTranslation(t model.Ticket, lang string) model.TicketTranslation {
	return model.TicketTranslation{
		OriginCity:         translateKind(t.OriginCity, KindCity, lang),
		OriginCountry:      translateKind(t.OriginCountry, KindCountry, lang),
		DestinationCity:    translateKind(t.DestinationCity, KindCity, lang),
		DestinationCountry: translateKind(t.DestinationCountry, KindCountry, lang),
		Carrier:            translateComposite(t.Carrier, KindCarrier, lang),
		Class:              translateKind(t.Class, KindClass, lang),
	}
}

// EnrichTicket fills Translations with both RU and EN representations. When
// lang is "ru" or "en" the main fields are replaced with the localized copy,
// making the response ready to display; without lang the stored fields stay
// untouched (backwards compatible) and only the additive Translations object is
// added. If no translation is requested, original values are preserved even
// for terms missing from the dictionary.
func EnrichTicket(t *model.Ticket, lang string) {
	if t == nil {
		return
	}
	raw := *t
	ru := ticketTranslation(raw, LangRU)
	en := ticketTranslation(raw, LangEN)
	t.Translations = map[string]model.TicketTranslation{
		LangRU: ru,
		LangEN: en,
	}
	switch l := NormalizeLang(lang); l {
	case LangRU:
		applyTicketTranslation(t, ru)
		localizeSegments(t.Segments, l)
	case LangEN:
		applyTicketTranslation(t, en)
		localizeSegments(t.Segments, l)
	}
}

// localizeSegments localizes each leg of a transfer offer when lang is set.
// Without lang the stored segment fields stay unchanged.
func localizeSegments(segments []model.TicketSegment, lang string) {
	for i := range segments {
		s := &segments[i]
		s.OriginCity = translateKind(s.OriginCity, KindCity, lang)
		s.OriginCountry = translateKind(s.OriginCountry, KindCountry, lang)
		s.DestinationCity = translateKind(s.DestinationCity, KindCity, lang)
		s.DestinationCountry = translateKind(s.DestinationCountry, KindCountry, lang)
		s.Carrier = translateKind(s.Carrier, KindCarrier, lang)
		s.Class = translateKind(s.Class, KindClass, lang)
	}
}

// EnrichTickets applies EnrichTicket to every element of the slice in place.
func EnrichTickets(tickets []model.Ticket, lang string) {
	for i := range tickets {
		EnrichTicket(&tickets[i], lang)
	}
}

func applyTicketTranslation(t *model.Ticket, tr model.TicketTranslation) {
	t.OriginCity = tr.OriginCity
	t.OriginCountry = tr.OriginCountry
	t.DestinationCity = tr.DestinationCity
	t.DestinationCountry = tr.DestinationCountry
	t.Carrier = tr.Carrier
	t.Class = tr.Class
}

// SupportedLanguages lists the languages available for ticket localization.
func SupportedLanguages() []string {
	return []string{LangRU, LangEN}
}

// --- Dictionaries -----------------------------------------------------------

var cityPairs = []pair{
	// Russia
	{"Москва", "Moscow"},
	{"Санкт-Петербург", "Saint Petersburg"},
	{"Казань", "Kazan"},
	{"Сочи", "Sochi"},
	{"Новосибирск", "Novosibirsk"},
	{"Екатеринбург", "Yekaterinburg"},
	{"Нижний Новгород", "Nizhny Novgorod"},
	{"Самара", "Samara"},
	{"Ростов-на-Дону", "Rostov-on-Don"},
	{"Краснодар", "Krasnodar"},
	{"Уфа", "Ufa"},
	{"Красноярск", "Krasnoyarsk"},
	{"Воронеж", "Voronezh"},
	{"Пермь", "Perm"},
	{"Волгоград", "Volgograd"},
	{"Саратов", "Saratov"},
	{"Тюмень", "Tyumen"},
	{"Иркутск", "Irkutsk"},
	{"Владивосток", "Vladivostok"},
	{"Калининград", "Kaliningrad"},
	{"Мурманск", "Murmansk"},
	{"Архангельск", "Arkhangelsk"},
	{"Ярославль", "Yaroslavl"},
	{"Тула", "Tula"},
	{"Рязань", "Ryazan"},
	{"Тверь", "Tver"},
	{"Калуга", "Kaluga"},
	{"Ялта", "Yalta"},
	{"Севастополь", "Sevastopol"},
	{"Симферополь", "Simferopol"},
	{"Керчь", "Kerch"},
	{"Феодосия", "Feodosia"},
	{"Евпатория", "Yevpatoria"},
	{"Анапа", "Anapa"},
	{"Геленджик", "Gelendzhik"},
	{"Туапсе", "Tuapse"},
	{"Светлогорск", "Svetlogorsk"},
	{"Зеленоградск", "Zelenogradsk"},
	{"Новороссийск", "Novorossiysk"},
	{"Чита", "Chita"},
	{"Кемерово", "Kemerovo"},
	{"Курган", "Kurgan"},
	{"Ульяновск", "Ulyanovsk"},
	{"Магадан", "Magadan"},
	{"Анадырь", "Anadyr"},
	{"Ижевск", "Izhevsk"},
	{"Выборг", "Vyborg"},
	{"Красная Поляна", "Krasnaya Polyana"},
	{"Кировск", "Kirovsk"},
	{"Шерегеш", "Sheregesh"},
	{"Великий Устюг", "Veliky Ustyug"},
	{"Кострома", "Kostroma"},
	{"Владимир", "Vladimir"},
	{"Суздаль", "Suzdal"},
	{"Иваново", "Ivanovo"},
	{"Ростов Великий", "Rostov Veliky"},
	{"Сергиев Посад", "Sergiyev Posad"},
	{"Переславль-Залесский", "Pereslavl-Zalessky"},
	{"Листвянка", "Listvyanka"},
	{"Ольхон", "Olkhon"},
	{"Улан-Удэ", "Ulan-Ude"},
	{"Северобайкальск", "Severobaykalsk"},
	{"Барнаул", "Barnaul"},
	{"Горно-Алтайск", "Gorno-Altaysk"},
	{"Белокуриха", "Belokurikha"},
	{"Чемал", "Chemal"},
	{"Акташ", "Aktash"},
	{"Петрозаводск", "Petrozavodsk"},
	{"Сортавала", "Sortavala"},
	{"Рускеала", "Ruskeala"},
	{"Кондопога", "Kondopoga"},
	{"Кемь", "Kem"},
	{"Пятигорск", "Pyatigorsk"},
	{"Кисловодск", "Kislovodsk"},
	{"Ессентуки", "Essentuki"},
	{"Нальчик", "Nalchik"},
	{"Владикавказ", "Vladikavkaz"},
	{"Дербент", "Derbent"},
	{"Махачкала", "Makhachkala"},
	{"Грозный", "Grozny"},
	{"Магас", "Magas"},
	{"Минеральные Воды", "Mineralnye Vody"},
	{"Томск", "Tomsk"},
	{"Омск", "Omsk"},
	{"Челябинск", "Chelyabinsk"},
	{"Астрахань", "Astrakhan"},
	{"Оренбург", "Orenburg"},
	{"Пенза", "Penza"},
	{"Липецк", "Lipetsk"},
	{"Киров", "Kirov"},
	{"Чебоксары", "Cheboksary"},
	{"Йошкар-Ола", "Yoshkar-Ola"},
	{"Саранск", "Saransk"},
	{"Тамбов", "Tambov"},
	{"Курск", "Kursk"},
	{"Белгород", "Belgorod"},
	{"Орёл", "Oryol"},
	{"Смоленск", "Smolensk"},
	{"Псков", "Pskov"},
	{"Великий Новгород", "Veliky Novgorod"},
	{"Вологда", "Vologda"},
	{"Сыктывкар", "Syktyvkar"},
	{"Салехард", "Salekhard"},
	{"Сургут", "Surgut"},
	{"Ханты-Мансийск", "Khanty-Mansiysk"},
	{"Норильск", "Norilsk"},
	{"Якутск", "Yakutsk"},
	{"Хабаровск", "Khabarovsk"},
	{"Южно-Сахалинск", "Yuzhno-Sakhalinsk"},
	{"Петропавловск-Камчатский", "Petropavlovsk-Kamchatsky"},
	{"Магнитогорск", "Magnitogorsk"},
	{"Ставрополь", "Stavropol"},
	{"Черкесск", "Cherkessk"},
	{"Элиста", "Elista"},
	{"Майкоп", "Maykop"},
	// CIS
	{"Минск", "Minsk"},
	{"Брест", "Brest"},
	{"Гомель", "Gomel"},
	{"Алматы", "Almaty"},
	{"Астана", "Astana"},
	{"Бишкек", "Bishkek"},
	{"Ташкент", "Tashkent"},
	{"Самарканд", "Samarkand"},
	{"Бухара", "Bukhara"},
	{"Баку", "Baku"},
	{"Тбилиси", "Tbilisi"},
	{"Ереван", "Yerevan"},
	// Europe
	{"Париж", "Paris"},
	{"Лондон", "London"},
	{"Берлин", "Berlin"},
	{"Рим", "Rome"},
	{"Милан", "Milan"},
	{"Венеция", "Venice"},
	{"Флоренция", "Florence"},
	{"Неаполь", "Naples"},
	{"Мадрид", "Madrid"},
	{"Барселона", "Barcelona"},
	{"Валенсия", "Valencia"},
	{"Севилья", "Seville"},
	{"Лиссабон", "Lisbon"},
	{"Порту", "Porto"},
	{"Амстердам", "Amsterdam"},
	{"Брюссель", "Brussels"},
	{"Прага", "Prague"},
	{"Вена", "Vienna"},
	{"Будапешт", "Budapest"},
	{"Варшава", "Warsaw"},
	{"Мюнхен", "Munich"},
	{"Франкфурт", "Frankfurt"},
	{"Цюрих", "Zurich"},
	{"Женева", "Geneva"},
	{"Дублин", "Dublin"},
	{"Стокгольм", "Stockholm"},
	{"Осло", "Oslo"},
	{"Копенгаген", "Copenhagen"},
	{"Хельсинки", "Helsinki"},
	{"Афины", "Athens"},
	{"Санторини", "Santorini"},
	{"Миконос", "Mykonos"},
	{"Крит", "Crete"},
	{"Ницца", "Nice"},
	{"Лион", "Lyon"},
	{"Марсель", "Marseille"},
	{"Бухарест", "Bucharest"},
	{"София", "Sofia"},
	{"Белград", "Belgrade"},
	{"Загреб", "Zagreb"},
	{"Сплит", "Split"},
	{"Дубровник", "Dubrovnik"},
	{"Любляна", "Ljubljana"},
	{"Братислава", "Bratislava"},
	{"Таллин", "Tallinn"},
	{"Рига", "Riga"},
	{"Вильнюс", "Vilnius"},
	{"Кишинёв", "Chisinau"},
	// Asia / Middle East / other
	{"Стамбул", "Istanbul"},
	{"Анталья", "Antalya"},
	{"Бодрум", "Bodrum"},
	{"Кемер", "Kemer"},
	{"Анкара", "Ankara"},
	{"Дубай", "Dubai"},
	{"Абу-Даби", "Abu Dhabi"},
	{"Шарджа", "Sharjah"},
	{"Доха", "Doha"},
	{"Эр-Рияд", "Riyadh"},
	{"Тель-Авив", "Tel Aviv"},
	{"Токио", "Tokyo"},
	{"Киото", "Kyoto"},
	{"Осака", "Osaka"},
	{"Хиросима", "Hiroshima"},
	{"Сеул", "Seoul"},
	{"Пекин", "Beijing"},
	{"Шанхай", "Shanghai"},
	{"Бангкок", "Bangkok"},
	{"Пхукет", "Phuket"},
	{"Чиангмай", "Chiang Mai"},
	{"Паттайя", "Pattaya"},
	{"Сингапур", "Singapore"},
	{"Куала-Лумпур", "Kuala Lumpur"},
	{"Дели", "Delhi"},
	{"Мумбаи", "Mumbai"},
	{"Гоа", "Goa"},
	{"Мале", "Male"},
	{"Хургада", "Hurghada"},
	{"Шарм-Эль-Шейх", "Sharm El Sheikh"},
	{"Луксор", "Luxor"},
	{"Каир", "Cairo"},
	{"Марса-Алам", "Marsa Alam"},
	{"Нью-Йорк", "New York"},
	{"Майами", "Miami"},
	{"Лос-Анджелес", "Los Angeles"},
	{"Сан-Франциско", "San Francisco"},
	{"Торонто", "Toronto"},
	{"Сидней", "Sydney"},
	{"Мельбурн", "Melbourne"},
	{"Окленд", "Auckland"},
	{"Рио-де-Жанейро", "Rio de Janeiro"},
	{"Сан-Паулу", "Sao Paulo"},
	{"Мехико", "Mexico City"},
	{"Кейптаун", "Cape Town"},
	{"Касабланка", "Casablanca"},
	{"Маскат", "Muscat"},
}

var cityAliases = [][3]string{
	{"Санкт-Петербург", "Saint Petersburg", "St Petersburg"},
	{"Санкт-Петербург", "Saint Petersburg", "St. Petersburg"},
	{"Нижний Новгород", "Nizhny Novgorod", "Nizhniy Novgorod"},
	{"Екатеринбург", "Yekaterinburg", "Ekaterinburg"},
	{"Ростов-на-Дону", "Rostov-on-Don", "Rostov on Don"},
	{"Улан-Удэ", "Ulan-Ude", "Ulan Ude"},
	{"Петропавловск-Камчатский", "Petropavlovsk-Kamchatsky", "Petropavlovsk-Kamchatskiy"},
	{"Орёл", "Oryol", "Orel"},
	{"Кишинёв", "Chisinau", "Kishinev"},
	{"Шарм-Эль-Шейх", "Sharm El Sheikh", "Sharm el-Sheikh"},
	{"Нью-Йорк", "New York", "New York City"},
	{"Махачкала", "Makhachkala", "Mahachkala"},
	{"Йошкар-Ола", "Yoshkar-Ola", "Yoshkar Ola"},
}

var countryPairs = []pair{
	{"Россия", "Russia"},
	{"Беларусь", "Belarus"},
	{"Казахстан", "Kazakhstan"},
	{"Узбекистан", "Uzbekistan"},
	{"Кыргызстан", "Kyrgyzstan"},
	{"Азербайджан", "Azerbaijan"},
	{"Грузия", "Georgia"},
	{"Армения", "Armenia"},
	{"Молдова", "Moldova"},
	{"Турция", "Turkey"},
	{"ОАЭ", "UAE"},
	{"Катар", "Qatar"},
	{"Саудовская Аравия", "Saudi Arabia"},
	{"Израиль", "Israel"},
	{"Иордания", "Jordan"},
	{"Италия", "Italy"},
	{"Франция", "France"},
	{"Германия", "Germany"},
	{"Испания", "Spain"},
	{"Португалия", "Portugal"},
	{"Великобритания", "United Kingdom"},
	{"Ирландия", "Ireland"},
	{"Нидерланды", "Netherlands"},
	{"Бельгия", "Belgium"},
	{"Швейцария", "Switzerland"},
	{"Австрия", "Austria"},
	{"Чехия", "Czech Republic"},
	{"Словакия", "Slovakia"},
	{"Польша", "Poland"},
	{"Венгрия", "Hungary"},
	{"Румыния", "Romania"},
	{"Болгария", "Bulgaria"},
	{"Сербия", "Serbia"},
	{"Хорватия", "Croatia"},
	{"Черногория", "Montenegro"},
	{"Словения", "Slovenia"},
	{"Греция", "Greece"},
	{"Кипр", "Cyprus"},
	{"Мальта", "Malta"},
	{"Финляндия", "Finland"},
	{"Швеция", "Sweden"},
	{"Норвегия", "Norway"},
	{"Дания", "Denmark"},
	{"Эстония", "Estonia"},
	{"Латвия", "Latvia"},
	{"Литва", "Lithuania"},
	{"Исландия", "Iceland"},
	{"США", "USA"},
	{"Канада", "Canada"},
	{"Мексика", "Mexico"},
	{"Бразилия", "Brazil"},
	{"Аргентина", "Argentina"},
	{"Чили", "Chile"},
	{"Япония", "Japan"},
	{"Китай", "China"},
	{"Южная Корея", "South Korea"},
	{"Таиланд", "Thailand"},
	{"Вьетнам", "Vietnam"},
	{"Индонезия", "Indonesia"},
	{"Малайзия", "Malaysia"},
	{"Сингапур", "Singapore"},
	{"Филиппины", "Philippines"},
	{"Индия", "India"},
	{"Шри-Ланка", "Sri Lanka"},
	{"Мальдивы", "Maldives"},
	{"Египет", "Egypt"},
	{"Марокко", "Morocco"},
	{"Тунис", "Tunisia"},
	{"ЮАР", "South Africa"},
	{"Австралия", "Australia"},
	{"Новая Зеландия", "New Zealand"},
	{"Монголия", "Mongolia"},
}

var countryAliases = [][3]string{
	{"Таиланд", "Thailand", "Тайланд"},
	{"Великобритания", "United Kingdom", "UK"},
	{"США", "USA", "United States"},
	{"США", "USA", "United States of America"},
	{"ОАЭ", "UAE", "United Arab Emirates"},
	{"Чехия", "Czech Republic", "Czechia"},
	{"ЮАР", "South Africa", "South African Republic"},
	{"Южная Корея", "South Korea", "Republic of Korea"},
}

var carrierPairs = []pair{
	// Russian rail
	{"РЖД", "Russian Railways"},
	{"ФПК", "FPK"},
	{"Гранд Сервис Экспресс", "Grand Service Express"},
	{"Сапсан", "Sapsan"},
	{"Ласточка", "Lastochka"},
	// Russian air
	{"Аэрофлот", "Aeroflot"},
	{"Россия", "Rossiya Airlines"},
	{"Победа", "Pobeda"},
	{"S7 Airlines", "S7 Airlines"},
	{"Уральские авиалинии", "Ural Airlines"},
	{"Smartavia", "Smartavia"},
	{"Nordwind Airlines", "Nordwind Airlines"},
	{"Red Wings", "Red Wings"},
	{"ЮВТ Аэро", "UVT Aero"},
	{"ИрАэро", "IrAero"},
	{"Якутия", "Yakutia Airlines"},
	{"Аврора", "Aurora Airlines"},
	{"UTair", "UTair"},
	// Russian bus
	{"РусЛайн", "RusLine"},
	{"Экспресс-Авто", "Express-Avto"},
	{"Междугородние линии", "Intercity Lines"},
	{"Кавказ-Транс", "Kavkaz-Trans"},
	{"Сибирь-Экспресс", "Sibir-Express"},
	{"АвтоЛайн", "AvtoLine"},
	// Charters
	{"Azur Air", "Azur Air"},
	{"Royal Flight", "Royal Flight"},
	{"Pegas Fly", "Pegas Fly"},
	{"iFly", "iFly"},
	{"Corendon Airlines", "Corendon Airlines"},
	{"Southwind Airlines", "Southwind Airlines"},
	// Premium
	{"Emirates", "Emirates"},
	{"Qatar Airways", "Qatar Airways"},
	{"Singapore Airlines", "Singapore Airlines"},
	{"Turkish Airlines", "Turkish Airlines"},
	{"Lufthansa", "Lufthansa"},
	{"British Airways", "British Airways"},
	{"Air France", "Air France"},
	{"KLM", "KLM"},
	// Low-cost
	{"Ryanair", "Ryanair"},
	{"EasyJet", "EasyJet"},
	{"Wizz Air", "Wizz Air"},
	{"Vueling", "Vueling"},
	{"Eurowings", "Eurowings"},
	{"Transavia", "Transavia"},
	// International rail
	{"EuroRail", "EuroRail"},
	{"Eurostar", "Eurostar"},
	{"TGV", "TGV"},
	{"ICE", "ICE"},
	{"Frecciarossa", "Frecciarossa"},
	{"AVE", "AVE"},
	{"Railjet", "Railjet"},
	{"Thalys", "Thalys"},
	{"Night Express", "Night Express"},
	{"HighSpeed Rail", "HighSpeed Rail"},
	// CIS rail
	{"Kazakhstan Temir Zholy", "Kazakhstan Temir Zholy"},
	{"Uzbekistan Railways", "Uzbekistan Railways"},
	{"Georgian Railway", "Georgian Railway"},
	{"Armenian Railways", "Armenian Railways"},
	{"Belarusian Railway", "Belarusian Railway"},
	{"Air Astana", "Air Astana"},
	{"Uzbekistan Airways", "Uzbekistan Airways"},
	// International buses
	{"FlixBus", "FlixBus"},
	{"Eurolines", "Eurolines"},
	{"EuroLines", "EuroLines"},
	{"RegioJet", "RegioJet"},
	{"BlaBlaCar Bus", "BlaBlaCar Bus"},
	{"ALSA", "ALSA"},
	{"Itabus", "Itabus"},
	{"EcoBus", "EcoBus"},
	{"CityCoach", "CityCoach"},
	{"MetroBus", "MetroBus"},
	// Demo MSP carriers
	{"Mock Airways", "Mock Airways"},
	{"SkyLine", "SkyLine"},
	{"AeroMock", "AeroMock"},
	{"Mock Rail", "Mock Rail"},
	{"ExpressRail", "ExpressRail"},
	{"NightTrain", "NightTrain"},
	{"MockBus", "MockBus"},
	{"MSP2 Air", "MSP2 Air"},
	{"MSP2 Rail", "MSP2 Rail"},
}

// Russian display names for English/demo carriers. Data coming from Russian
// sources keeps its Russian name and is translated to English through
// carrierPairs above; data coming from English sources is translated to Russian
// through these aliases (the dictionary is symmetric, so an alias with RU text
// on the right side registers both directions).
var carrierAliases = [][3]string{
	{"Аэрофлот", "Aeroflot", "Аэрофлот — Российские авиалинии"},
	{"РЖД", "Russian Railways", "Российские железные дороги"},
	{"Турецкие авиалинии", "Turkish Airlines", "Турецкие авиалинии"},
	{"Эмирейтс", "Emirates", "Эмирейтс"},
	{"Люфтганза", "Lufthansa", "Люфтганза"},
	{"Эйр Астана", "Air Astana", "Эйр Астана"},
	{"Узбекистанские авиалинии", "Uzbekistan Airways", "Узбекистанские авиалинии"},
	{"Райанэйр", "Ryanair", "Райанэйр"},
	{"ИзиДжет", "EasyJet", "ИзиДжет"},
	{"Визз Эйр", "Wizz Air", "Визз Эйр"},
	{"Вуэлинг", "Vueling", "Вуэлинг"},
	{"Юровингс", "Eurowings", "Юровингс"},
	{"Трансавия", "Transavia", "Трансавия"},
	{"Катарские авиалинии", "Qatar Airways", "Катарские авиалинии"},
	{"Сингапурские авиалинии", "Singapore Airlines", "Сингапурские авиалинии"},
	{"Бритиш Аэруэйз", "British Airways", "Бритиш Аэруэйз"},
	{"Эйр Франс", "Air France", "Эйр Франс"},
	{"КЛМ", "KLM", "КЛМ"},
	{"Азур Эйр", "Azur Air", "Азур Эйр"},
	{"Роял Флайт", "Royal Flight", "Роял Флайт"},
	{"Пегас Флай", "Pegas Fly", "Пегас Флай"},
	{"АйФлай", "iFly", "АйФлай"},
	{"Корендон Авиалинии", "Corendon Airlines", "Корендон Авиалинии"},
	{"Саусвинд Авиалинии", "Southwind Airlines", "Саусвинд Авиалинии"},
	{"ЮТэйр", "UTair", "ЮТэйр"},
	{"Нордвинд Авиалинии", "Nordwind Airlines", "Нордвинд Авиалинии"},
	{"ЕвроРейл", "EuroRail", "ЕвроРейл"},
	{"Евростар", "Eurostar", "Евростар"},
	{"ТЖВ", "TGV", "ТЖВ"},
	{"ИЦЭ", "ICE", "ИЦЭ"},
	{"Фрекчаросса", "Frecciarossa", "Фрекчаросса"},
	{"АВЭ", "AVE", "АВЭ"},
	{"Рейлджет", "Railjet", "Рейлджет"},
	{"Талис", "Thalys", "Талис"},
	{"Найт Экспресс", "Night Express", "Найт Экспресс"},
	{"ХайСпид Рейл", "HighSpeed Rail", "ХайСпид Рейл"},
	{"Казахстан Темир Жолы", "Kazakhstan Temir Zholy", "Казахстан Темир Жолы"},
	{"Узбекистанские железные дороги", "Uzbekistan Railways", "Узбекистанские железные дороги"},
	{"Грузинская железная дорога", "Georgian Railway", "Грузинская железная дорога"},
	{"Армянская железная дорога", "Armenian Railways", "Армянская железная дорога"},
	{"Белорусская железная дорога", "Belarusian Railway", "Белорусская железная дорога"},
	{"ФликсБас", "FlixBus", "ФликсБас"},
	{"Евролайнс", "Eurolines", "Евролайнс"},
	{"ЕвроЛайнс", "EuroLines", "ЕвроЛайнс"},
	{"РегиоДжет", "RegioJet", "РегиоДжет"},
	{"Блаблакар Бас", "BlaBlaCar Bus", "Блаблакар Бас"},
	{"АЛСА", "ALSA", "АЛСА"},
	{"Итабус", "Itabus", "Итабус"},
	{"ЭкоБас", "EcoBus", "ЭкоБас"},
	{"СитиКоуч", "CityCoach", "СитиКоуч"},
	{"МетроБас", "MetroBus", "МетроБас"},
	{"Мок Эйруэйз", "Mock Airways", "Мок Эйруэйз"},
	{"СкайЛайн", "SkyLine", "СкайЛайн"},
	{"АэроМок", "AeroMock", "АэроМок"},
	{"Мок Рейл", "Mock Rail", "Мок Рейл"},
	{"ЭкспрессРейл", "ExpressRail", "ЭкспрессРейл"},
	{"НайтТрейн", "NightTrain", "НайтТрейн"},
	{"МокБас", "MockBus", "МокБас"},
	{"ЭмЭсПи2 Эйр", "MSP2 Air", "ЭмЭсПи2 Эйр"},
	{"ЭмЭсПи2 Рейл", "MSP2 Rail", "ЭмЭсПи2 Рейл"},
}

var classPairs = []pair{
	{"эконом", "economy"},
	{"комфорт", "comfort"},
	{"бизнес", "business"},
	{"первый", "first"},
	{"второй", "second"},
	{"спальный", "sleeper"},
	{"стандарт", "standard"},
	{"плацкарт", "platzkart"},
	{"купе", "coupe"},
	{"СВ", "SV"},
	{"сидячий", "seated"},
	{"люкс", "luxury"},
	{"премиум", "premium"},
	{"приоритет", "priority"},
}
