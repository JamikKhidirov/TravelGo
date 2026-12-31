# GoTravel __VERSION__

**Дата сборки:** __DATE__  
**Коммит:** `__COMMIT__` (`__SHORT_SHA__`)  
**Платформа:** Windows amd64 (`.exe`) + Linux amd64  
**Версия API:** 1.6.0

GoTravel — backend-агрегатор путешествий на Go: единый REST API, WebSocket и push-уведомления поверх PostgreSQL, Redis и 142 источников данных (7 публичных API, 125 региональных MSP-серверов, 8 базовых MSP и 2 внешние REST/gRPC-интеграции). Все встроенные источники работают без API-ключей.

## Что нового в этой сборке

- **Публичные API о турах и поездках:** добавлены два keyless-адаптера — `wikivoyage` (Wikimedia Wikivoyage API: реальные описания, координаты и фото 40 городов + 40 городских туров) и `osm_overpass` (OpenStreetMap Overpass API: реальные музеи, галереи, достопримечательности и смотровые площадки в 10 городах — 10 направлений и 20 туров, ODbL). Данные доступны через публичные `GET /api/v1/destinations`, `GET /api/v1/tours`, `GET /api/v1/tours/search`; метаданные — через `GET /api/v1/sources` (142 источника, 7 public API).
- **Синхронизация:** адаптеры с несколькими турами на одно направление теперь точно связывают тур с городом (UUID адаптера маппится в ID PostgreSQL после upsert); таймауты Wikivoyage/Overpass ограничены, а sync-job помечается `failed` даже при истёкшем контексте.
- **Избранное:** `GET/POST /api/v1/favorites`, `DELETE /api/v1/favorites/{id}`, `DELETE /api/v1/favorites/entity/{entity_type}/{entity_id}` для билетов, отелей, туров и направлений. Снимки каталога (`name`, `image_url`, `price`, `currency`, `entity`) заполняются автоматически.
- **Отслеживание цен:** `GET/POST /api/v1/price-alerts`, `GET/PATCH/DELETE /api/v1/price-alerts/{id}`, `POST /api/v1/price-alerts/{id}/check`, `POST /api/v1/admin/price-alerts/check`. Алерты для маршрутов и городов отелей, push при достижении цели или снижении цены, фоновый воркер (`PRICE_ALERT_INTERVAL`, по умолчанию 5 минут).
- **Календарь низких цен:** `GET /api/v1/tickets/calendar?month=YYYY-MM` или `from`/`to` (до 62 дней) с билингвальными фильтрами и группировкой по датам.
- **Каталог:** 142 источника, 1 406 направлений, 1 741 тур, 2567 билетов, 389 отелей; у каждого билета и отеля `image_url` и галерея `photos` (3 фото у билетов/сегментов, 5 у отелей).
- **Билеты:** RU/EN переводы, билингвальный поиск, фильтры, пересадочные маршруты с сегментами и фотографиями.
- **Отели:** 20 отельных MSP-серверов (15 российских + 5 международных), фильтры, сортировка, `GET /api/v1/cities/{city}/hotels`, городские пакеты.
- **Внешние интеграции:** REST и gRPC коннекторы, демо-серверы `rest_demo_msp` и `grpc_demo_msp`, проверка связи и синхронизация одного источника.
- **Безопасность:** JWT + refresh-ротация, MFA (TOTP), passkeys (WebAuthn), OAuth2/OIDC PKCE, сессии/устройства/IP-история, аудит, rate limiting, RBAC/ABAC.
- **Push и WebSocket:** FCM/APNs токены, история push, геолокация, комнаты и presence.
- **Документация:** Swagger UI `/swagger/index.html`, OpenAPI YAML, Postman-коллекция, README, docs/REST.md, docs/ARCHITECTURE.md, docs/SOURCES.md, docs/WEBSOCKET.md, docs/DEPLOYMENT.md.

## Быстрый запуск Windows EXE

1. Скачайте `go-travel-server-windows-amd64.exe` из этого релиза.
2. Запустите PostgreSQL и Redis (например, `docker compose up -d postgres redis`) или укажите свои параметры через переменные окружения `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD`, `DB_NAME`, `REDIS_ADDR`.
3. Запустите сервер:

```powershell
.\go-travel-server-windows-amd64.exe -config configs\config.yaml
```

4. Проверьте:

```powershell
Invoke-RestMethod http://localhost:8080/health
Invoke-RestMethod http://localhost:8080/api/v1/sources
```

Swagger UI: http://localhost:8080/swagger/index.html  
Админ-панель: http://localhost:8080/admin

## Быстрый запуск Docker

```bash
git clone https://github.com/JamikKhidirov/TravelGo.git
cd TravelGo
docker compose up -d --build
```

## Основные группы API

| Группа | Префикс |
|---|---|
| Направления | `/api/v1/destinations` |
| Туры | `/api/v1/tours` |
| Билеты и календарь цен | `/api/v1/tickets`, `/api/v1/tickets/calendar` |
| Отели | `/api/v1/hotels`, `/api/v1/cities/{city}/hotels` |
| Городские пакеты | `/api/v1/cities/{city}/packages` |
| Избранное | `/api/v1/favorites` |
| Отслеживание цен | `/api/v1/price-alerts` |
| Источники и интеграции | `/api/v1/sources`, `/api/v1/integrations` |
| Синхронизация | `/api/v1/sync`, `/api/v1/sync/jobs`, `/api/v1/sync/sources/{name}` |
| Auth / MFA / Passkeys / OAuth2 | `/api/v1/auth`, `/api/v1/oauth` |
| Корзина, заказы, оплаты, отзывы, ваучеры | `/api/v1/cart`, `/orders`, `/payments`, `/reviews`, `/vouchers` |
| Push и WebSocket | `/api/v1/devices`, `/api/v1/admin/push`, `/ws` |
| Админка и безопасность | `/api/v1/admin/*` |

## Проверка релиза

- `go build ./...`
- `go vet ./...`
- `go test ./...`
- `GET /health` → `{"success":true,"data":{"status":"ok","db":"ok",...}}`
- `GET /version` → версия, коммит и дата сборки
- `GET /swagger/doc.yaml` → OpenAPI 3.0 спецификация
- Smoke-проверка: `scripts/smoke.ps1` (Windows PowerShell)

Полная документация: [README.md](https://github.com/JamikKhidirov/TravelGo/blob/master/README.md), [docs/REST.md](https://github.com/JamikKhidirov/TravelGo/blob/master/docs/REST.md), [docs/ARCHITECTURE.md](https://github.com/JamikKhidirov/TravelGo/blob/master/docs/ARCHITECTURE.md).
