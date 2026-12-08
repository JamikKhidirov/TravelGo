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
