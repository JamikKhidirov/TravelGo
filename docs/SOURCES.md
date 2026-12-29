# Источники данных GoTravel

Каталог GoTravel собирается из нескольких источников. Все они работают **без
API-ключей**: публичные REST API не требуют авторизации, а MSP-агрегаторы
генерируют предложения локально. Это значит, что проект можно поднять и
показать без регистраций, токенов и платных тарифов.

Проверить актуальный список источников в запущенном сервисе:

```bash
curl http://localhost:8080/api/v1/sources
```

## Сводная таблица

| Источник | Тип | Внешний URL | Ключ | Что отдаёт |
|---|---|---|---|---|
| `cityapi_free` | public-api | `https://api.cityapi.org/v1/countries` | нет | страны и столицы |
| `countriesnow` | public-api | `https://countriesnow.space/api/v0.1/countries/capital` | нет | страны и столицы |
| `worldbank` | public-api | `https://api.worldbank.org/v2/country` | нет | страны, столицы, регион, доход |
| `mock_msp_server` | msp | — | нет | направления, туры, билеты |
| `msp2_server` | msp | — | нет | направления, туры, билеты |
| `flight_msp_server` | msp | — | нет | авиабилеты |
| `rail_msp_server` | msp | — | нет | ЖД-билеты |
| `hotel_msp_server` | msp | — | нет | гостиничные пакеты |
| `cruise_msp_server` | msp | — | нет | круизы |
| `excursion_msp_server` | msp | — | нет | экскурсии |
| `bus_msp_server` | msp | — | нет | автобусные билеты |
| `ru_rail_msp_server` | msp | — | нет | ЖД-билеты по России, RUB (РЖД, ФПК, Гранд Сервис Экспресс) |
| `ru_air_msp_server` | msp | — | нет | авиабилеты по России, RUB (Аэрофлот, Россия, Победа, S7, Уральские авиалинии и др.) |
| `ru_bus_msp_server` | msp | — | нет | автобусные билеты по России, RUB |
| `ru_resort_msp_server` | msp | — | нет | курорты России (Сочи, Анапа, Крым, Калининград): туры и ваучеры, RUB |
| `ru_golden_ring_msp_server` | msp | — | нет | Золотое кольцо России: туры, RUB |
| `ru_baikal_msp_server` | msp | — | нет | Байкал: туры, RUB |
| `ru_altai_msp_server` | msp | — | нет | Горный Алтай: туры, RUB |
| `ru_karelia_msp_server` | msp | — | нет | Карелия: туры, RUB |
| `ru_caucasus_msp_server` | msp | — | нет | Кавказ: санатории и туры, RUB |
| `cis_rail_msp_server` | msp | — | нет | ЖД-билеты по СНГ, USD |
| `intl_rail_msp_server` | msp | — | нет | ЖД-билеты по Европе, USD |
| `intl_bus_msp_server` | msp | — | нет | международные автобусные билеты, USD |
| `lowcost_air_msp_server` | msp | — | нет | лоукост-авиабилеты, USD |
| `charter_air_msp_server` | msp | — | нет | чартерные авиабилеты из России, RUB |
| `premium_air_msp_server` | msp | — | нет | премиальные авиабилеты (бизнес/первый класс), USD |

Типы:

- **public-api** — реальный HTTP-запрос к открытому API, парсинг JSON, запись в БД.
- **msp** — локальный генератор предложений, имитирующий MSP-партнёра. Нужен, чтобы
  показать агрегацию нескольких провайдеров и чтобы демо работало офлайн.

## Публичные API

### `cityapi_free`

- **Что тянет:** список стран и их столиц.
- **Запрос:** `GET https://api.cityapi.org/v1/countries?limit=100`
- **Ограничение бесплатного тарифа:** максимум `limit=100`, cursor-пагинация
  заблокирована (`Pagination depth limit reached`), поэтому за один синк
  загружается одна страница — до 100 стран.
- **Маппинг:**
  - destination: `name = capital`, `country = common_name`, `city = capital`;
  - tour: один тур на столицу.
- **External ID:** `cityapi_free:country:<ISO2>`, `cityapi_free:tour:<ISO2>`.
- **Особенность:** если API отдаёт `has_more=true`, адаптер пишет в лог
  `cityapi catalog truncated by free tier` и продолжает с одной страницей.

### `countriesnow`

- **Что тянет:** страны и их столицы.
- **Запрос:** `GET https://countriesnow.space/api/v0.1/countries/capital`
- **Ключ:** не нужен.
- **Почему не `/countries`:** полный список стран с городами отдаёт около 1 МБ
  и на бесплатном тарифе сильно тормозит (загрузка может занимать минуты).
  Компактный `/countries/capital` — ~17 КБ и отвечает меньше секунды.
- **Маппинг:** столица → destination, плюс один тур на столицу. Записи с пустой
  столицей пропускаются.
- **External ID:** `countriesnow:city:<ISO2>:<City>`, `countriesnow:tour:<ISO2>:<City>`.
- **Объём:** около 230 направлений (по одному на страну).

### `worldbank`

- **Что тянет:** страны, столицы, регион, уровень дохода, координаты.
- **Запрос:** `GET https://api.worldbank.org/v2/country?format=json&per_page=400`
- **Ключ:** не нужен.
- **Фильтр:** записи без `capitalCity` (региональные агрегаты вроде
  «Africa Eastern and Southern») пропускаются.
- **Маппинг:** столица → destination, регион и доход попадают в `description`,
  плюс один тур на столицу.
- **External ID:** `worldbank:city:<ISO2>:<Capital>`, `worldbank:tour:<ISO2>:<Capital>`.
- **Объём:** около 218 стран с столицами.

> REST Countries (`restcountries.com`) больше не подходит: версии v1–v4 отключены,
> а v5 требует API-ключ. Поэтому вместо него используется World Bank — тоже
> открытый и без ключа.

## MSP-агрегаторы (без ключей)

Эти источники не делают HTTP-запросов: они детерминированно генерируют
предложения и нужны для демонстрации агрегации. Все они помечены
`kind: "msp"` и `requires_api_key: false`.

| Источник | Направления | Туры | Билеты | Комментарий |
|---|---|---|---|---|
| `mock_msp_server` | 34 | 30 | 24 | демо-набор: flight/train/bus |
| `msp2_server` | 18 | 20 | 16 | второй MSP |
| `flight_msp_server` | — | — | 28 | только авиабилеты |
| `rail_msp_server` | — | — | 24 | только ЖД |
| `hotel_msp_server` | 6 | 18 | — | отель + перелёт + трансфер |
| `cruise_msp_server` | 6 | 12 | — | морские круизы |
| `excursion_msp_server` | 6 | 18 | — | городские экскурсии |
| `bus_msp_server` | — | — | 20 | автобусные билеты |

`mock_msp_server` можно отключить через `mock.enabled: false` или
`MOCK_ENABLED=false`. Остальные MSP-агрегаторы включены всегда.

### Российские и региональные MSP-серверы (45 серверов)

Пакет `internal/adapter/regional` добавляет 45 MSP-серверов: 15 базовых
(`regional.go`) и 30 дополнительных (`extra.go`). Они не делают
HTTP-запросов, работают офлайн, не требуют ключей и регистрируются в
`cmd/server/main.go` через `regional.AllSources()`. Данные российских серверов
хранятся на русском языке и в рублях (`RUB`); международные — на английском и в
долларах (`USD`). Для всех билетов API отдаёт перевод RU/EN (см. ниже).

#### Базовые 15 серверов

| Источник | Тип билета / данные | Валюта | Кол-во | Примеры |
|---|---|---|---|---|
| `ru_rail_msp_server` | `train` | RUB | 40 | Москва → Санкт-Петербург, Москва → Казань, Иркутск → Владивосток |
| `ru_air_msp_server` | `flight` | RUB | 40 | Москва → Сочи, Москва → Владивосток, Казань → Симферополь |
| `ru_bus_msp_server` | `bus` | RUB | 36 | Москва → Тула, Краснодар → Сочи, Махачкала → Дербент |
| `charter_air_msp_server` | `flight` | RUB | 30 | Москва → Анталья, Москва → Пхукет, Казань → Дубай |
| `cis_rail_msp_server` | `train` | USD | 28 | Москва → Минск, Ташкент → Самарканд, Баку → Тбилиси |
| `intl_rail_msp_server` | `train` | USD | 32 | Париж → Берлин, Рим → Милан, Лондон → Париж |
| `intl_bus_msp_server` | `bus` | USD | 30 | Прага → Вена, Барселона → Мадрид, Варшава → Берлин |
| `lowcost_air_msp_server` | `flight` | USD | 36 | Лондон → Барселона, Берлин → Мадрид, Дублин → Амстердам |
| `premium_air_msp_server` | `flight` | USD | 28 | Дубай → Лондон, Доха → Париж, Сингапур → Сидней |
| `ru_resort_msp_server` | 9 направлений + 24 тура | RUB | 33 | Сочи, Анапа, Геленджик, Ялта, Калининград |
| `ru_golden_ring_msp_server` | 8 направлений + 20 туров | RUB | 28 | Ярославль, Кострома, Владимир, Суздаль |
| `ru_baikal_msp_server` | 5 направлений + 15 туров | RUB | 20 | Иркутск, Листвянка, Ольхон, Улан-Удэ |
| `ru_altai_msp_server` | 5 направлений + 15 туров | RUB | 20 | Барнаул, Горно-Алтайск, Белокуриха, Чемал |
| `ru_karelia_msp_server` | 5 направлений + 15 туров | RUB | 20 | Петрозаводск, Сортавала, Рускеала, Кем |
| `ru_caucasus_msp_server` | 8 направлений + 20 туров | RUB | 28 | Пятигорск, Кисловодск, Ессентуки, Владикавказ |

#### Дополнительные 30 серверов

| Источник | Тип билета / данные | Валюта | Кол-во | Примеры |
|---|---|---|---|---|
| `ru_rail_south_msp_server` | `train` | RUB | 32 | Москва → Сочи, Ростов-на-Дону → Краснодар, Краснодар → Анапа |
| `ru_rail_siberia_msp_server` | `train` | RUB | 32 | Новосибирск → Красноярск, Иркутск → Улан-Удэ, Иркутск → Чита |
| `ru_rail_ural_msp_server` | `train` | RUB | 30 | Екатеринбург → Челябинск, Уфа → Оренбург, Пермь → Ижевск |
| `ru_rail_northwest_msp_server` | `train` | RUB | 30 | Санкт-Петербург → Мурманск, Москва → Архангельск, Петрозаводск → Мурманск |
| `ru_rail_volga_msp_server` | `train` | RUB | 30 | Казань → Самара, Самара → Волгоград, Киров → Казань |
| `ru_rail_crimea_msp_server` | `train` | RUB | 28 | Симферополь → Севастополь, Москва → Симферополь, Анапа → Симферополь |
| `ru_rail_center_msp_server` | `train` | RUB | 30 | Москва → Тула, Москва → Воронеж, Тула → Курск |
| `ru_air_south_msp_server` | `flight` | RUB | 32 | Москва → Сочи, Санкт-Петербург → Краснодар, Казань → Симферополь |
| `ru_air_siberia_msp_server` | `flight` | RUB | 30 | Новосибирск → Иркутск, Красноярск → Томск, Москва → Иркутск |
| `ru_air_far_east_msp_server` | `flight` | RUB | 28 | Владивосток → Хабаровск, Якутск → Магадан, Москва → Петропавловск-Камчатский |
| `ru_air_northwest_msp_server` | `flight` | RUB | 28 | Санкт-Петербург → Калининград, Москва → Мурманск, Архангельск → Сыктывкар |
| `ru_air_volga_msp_server` | `flight` | RUB | 28 | Казань → Уфа, Самара → Пермь, Москва → Ульяновск |
| `ru_bus_south_msp_server` | `bus` | RUB | 30 | Краснодар → Сочи, Анапа → Новороссийск, Пятигорск → Кисловодск |
| `ru_bus_siberia_msp_server` | `bus` | RUB | 28 | Новосибирск → Томск, Иркутск → Листвянка, Улан-Удэ → Чита |
| `ru_bus_center_msp_server` | `bus` | RUB | 30 | Москва → Суздаль, Москва → Кострома, Владимир → Иваново |
| `ru_bus_ural_msp_server` | `bus` | RUB | 28 | Екатеринбург → Тюмень, Челябинск → Магнитогорск, Уфа → Ижевск |
| `ru_bus_caucasus_msp_server` | `bus` | RUB | 28 | Нальчик → Владикавказ, Грозный → Махачкала, Махачкала → Дербент |
| `ru_bus_crimea_msp_server` | `bus` | RUB | 28 | Симферополь → Ялта, Симферополь → Керчь, Краснодар → Керчь |
| `ru_rail_premium_msp_server` | `train` | RUB | 28 | Москва → Санкт-Петербург (Сапсан), Санкт-Петербург → Выборг, Москва → Казань |
| `ru_bus_golden_ring_msp_server` | `bus` | RUB | 26 | Москва → Сергиев Посад, Ярославль → Кострома, Суздаль → Владимир |
| `ru_spa_msp_server` | 8 направлений + 24 тура | RUB | 32 | Сочи, Анапа, Кисловодск, Пятигорск, Белокуриха |
| `ru_cruise_river_msp_server` | 10 направлений + 24 тура | RUB | 34 | Москва, Казань, Самара, Волгоград, Ярославль |
| `ru_winter_msp_server` | 8 направлений + 24 тура | RUB | 32 | Красная Поляна, Кировск, Шерегеш, Мурманск, Великий Устюг |
| `ru_siberia_tour_msp_server` | 9 направлений + 18 туров | RUB | 27 | Новосибирск, Красноярск, Томск, Иркутск, Чита |
| `ru_far_east_tour_msp_server` | 8 направлений + 18 туров | RUB | 26 | Владивосток, Хабаровск, Камчатка, Якутск, Магадан |
| `ru_ural_tour_msp_server` | 9 направлений + 18 туров | RUB | 27 | Екатеринбург, Челябинск, Тюмень, Уфа, Ижевск |
| `ru_volga_tour_msp_server` | 10 направлений + 20 туров | RUB | 30 | Казань, Самара, Саратов, Ульяновск, Чебоксары |
| `ru_northwest_tour_msp_server` | 10 направлений + 20 туров | RUB | 30 | Санкт-Петербург, Калининград, Мурманск, Петрозаводск |
| `ru_center_tour_msp_server` | 12 направлений + 20 туров | RUB | 32 | Москва, Тула, Калуга, Рязань, Суздаль, Ярославль |
| `ru_cis_tour_msp_server` | 11 направлений + 22 тура | RUB | 33 | Минск, Алматы, Ташкент, Самарканд, Баку, Тбилиси, Ереван |

Итого после синхронизации в каталоге **56 источников** (55 без
`mock_msp_server`), из них 45 региональных MSP-серверов: 29 транспортных
серверов дают **884 билета** только из новых региональных источников, а
16 туристических — **135 направлений и 317 туров** (все цены в `RUB`, ваучеры
оформляются штатным `VoucherService`). Вместе с билетами из
`mock_msp_server`, `msp2_server`, `flight_msp_server`, `rail_msp_server` и
`bus_msp_server` в каталоге около **1000 билетов**. Все билеты доступны через
`GET /api/v1/tickets`, `GET /api/v1/tickets/search`,
`GET /api/v1/tickets/russian` и `GET /api/v1/tickets/{id}`.

### Перевод билетов (RU/EN)

Перевод работает офлайн, без внешних сервисов (`internal/i18n`):

- каждый билет в ответах `/tickets`, `/tickets/search`, `/tickets/russian`,
  `/tickets/{id}` и `/cities/{city}/packages` содержит дополнительное поле
  `translations: {"ru": {...}, "en": {...}}` с городами, странами,
  перевозчиком и классом;
- необязательный query-параметр `lang=ru|en` заменяет основные поля
  (`origin_city`, `origin_country`, `destination_city`, `destination_country`,
  `carrier`, `class`) на выбранный язык. Без `lang` основные поля остаются
  ровно такими, как сохранены в БД — существующие клиенты ничего не теряют;
- `GET /api/v1/translate?text=Москва&to=en` и `POST /api/v1/translate`
  переводят отдельные термины (города, страны, перевозчики, классы). Если
  термин не найден в словаре, возвращается исходный текст и `found: false`;
- словарь покрывает все города, страны, перевозчиков и классы, которые
  генерируют встроенные источники (проверяется тестом
  `internal/adapter/regional/regional_test.go`).

Пример:

```bash
curl "http://localhost:8080/api/v1/tickets/russian?source=ru_rail_msp_server&lang=en&page_size=2"
curl "http://localhost:8080/api/v1/tickets?source=ru_air_msp_server&currency=RUB"
curl "http://localhost:8080/api/v1/translate?text=%D0%9C%D0%BE%D1%81%D0%BA%D0%B2%D0%B0&to=en"
```

## Как это сохраняется в БД

| Сущность | Таблица | Ключ upsert | Основные поля |
|---|---|---|---|
| Направление | `destinations` | `(source, external_id)` | name, country, city, description, rating, price_from |
| Тур | `tours` | `(source, external_id)` | destination_id, title, price, duration_days, start/end |
| Билет | `tickets` | `(source, external_id)` | type, origin/destination, departure/arrival, price, carrier |
| История синка | `sync_jobs` | `id` | source, status, records, error, created_at |

Туры привязываются к направлениям того же источника. Если у источника нет
направлений (например, `bus_msp_server`), тур не создаётся, а билеты пишутся
самостоятельно. `CreateTour` использует `NULLIF(destination_id, zero-uuid)`,
поэтому тур без направления не нарушает FK.

## Как запускается синхронизация

Фоновая синхронизация включена по умолчанию:

```yaml
sync:
  enabled: true
  interval_minutes: 60
  on_start: true
  timeout_seconds: 120
```

Переменные окружения: `SYNC_ENABLED`, `SYNC_INTERVAL_MINUTES`, `SYNC_ON_START`,
`SYNC_TIMEOUT_SECONDS`.

Ручной запуск:

```bash
# нужен admin-токен
curl -X POST http://localhost:8080/api/v1/admin/sync \
  -H "Authorization: Bearer <token>"
```

Поведение:

- ручной и фоновый запуск защищены общим мьютексом;
- параллельный запуск возвращает `409`;
- если все источники упали и записей нет — `502`;
- частичные ошибки видны в `data.failed` и `data.sources[].error`;
- каждая попытка пишется в `sync_jobs`, старые записи (30 дней) чистит janitor.

Пример ответа:

```json
{
  "success": true,
  "data": {
    "records": 1600,
    "failed": 0,
    "duration_ms": 4200,
    "sources": [
      {"source": "cityapi_free", "destinations": 97, "tours": 97, "records": 194, "failed": 0},
      {"source": "countriesnow", "destinations": 242, "tours": 242, "records": 484, "failed": 0},
      {"source": "worldbank", "destinations": 218, "tours": 218, "records": 436, "failed": 0}
    ]
  }
}
```

Точные числа зависят от ответа внешних API.

## Как посмотреть, что реально пришло

```bash
# список источников и их возможности
curl http://localhost:8080/api/v1/sources

# данные по источнику
curl "http://localhost:8080/api/v1/destinations?page_size=5"
curl "http://localhost:8080/api/v1/tours?page_size=5"
curl "http://localhost:8080/api/v1/tickets?page_size=5"

# история синхронизаций (admin)
curl http://localhost:8080/api/v1/admin/sync-jobs -H "Authorization: Bearer <token>"
```

SQL:

```sql
SELECT source, COUNT(*) FROM destinations GROUP BY source ORDER BY 2 DESC;
SELECT source, COUNT(*) FROM tours GROUP BY source ORDER BY 2 DESC;
SELECT source, COUNT(*) FROM tickets GROUP BY source ORDER BY 2 DESC;
SELECT source, status, records, error, created_at
FROM sync_jobs ORDER BY created_at DESC LIMIT 15;
```

## Как добавить новый источник

1. Создайте пакет в `internal/adapter/<name>`.
2. Реализуйте интерфейс:

```go
type Source interface {
    Name() string
    FetchDestinations(context.Context) ([]model.Destination, error)
    FetchTours(context.Context) ([]model.Tour, error)
}
```

3. Для билетов дополнительно реализуйте `FetchTickets`.
4. Для красивого описания в `/api/v1/sources` реализуйте:

```go
func (s *MySource) Describe() model.SourceInfo {
    return model.SourceInfo{
        Name:           s.Name(),
        Kind:           "public-api", // или "msp"
        Description:    "Что и откуда тянет источник",
        URL:            "https://api.example.com/...",
        RequiresAPIKey: false,
        Destinations:   true,
        Tours:          true,
    }
}
```

5. Зарегистрируйте источник в `cmd/server/main.go` в срезе `sources`.
6. Добавьте тест с `httptest` (примеры: `countriesnow_test.go`,
   `worldbank_test.go`), чтобы парсинг не сломался при изменении API.

## Ограничения и честные оговорки

- Публичные API могут менять формат, вводить лимиты или требовать ключ. Адаптеры
  делают retry на 5xx/сетевых ошибках, но не «лечат» изменившуюся схему JSON.
- Ключевые платные/регистрационные API (AviationStack, Amadeus, Skyscanner,
  Travelpayouts и т.п.) **намеренно не подключены**, потому что задача — работать
  без ключей.
- Реальные «билеты» без ключа получить нельзя: крупные авиа/ЖД API требуют
  регистрацию. Поэтому билеты в демо приходят из MSP-агрегаторов.
- Данные публичных API кешируются в памяти на 5 минут, чтобы `FetchDestinations`
  и `FetchTours` не делали два одинаковых запроса за один синк.
