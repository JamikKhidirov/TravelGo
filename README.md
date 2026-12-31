<div align="center">

<img src="https://capsule-render.vercel.app/api?type=waving&color=0:0f2027,45:203a43,100:2c5364&height=230&section=header&text=GoTravel&fontSize=78&fontColor=ffffff&animation=fadeIn&desc=Travel%20aggregator%20%C2%B7%20MSP%20middleware%20%C2%B7%20Go&descAlignY=64&descSize=18" alt="GoTravel header" />

<a href="https://github.com/JamikKhidirov/TravelGo">
  <img src="https://readme-typing-svg.demolab.com?font=Fira+Code&weight=600&size=22&pause=900&color=4F8CFF&center=true&vCenter=true&width=760&lines=Destinations+%2B+Tours+%2B+Vouchers;Flights+%2B+Trains+%2B+Buses;MSP+aggregation+layer+in+Go;REST+%2B+WebSocket+%2B+Push+notifications;Docker+%2B+CI%2FCD+%2B+Swagger" alt="Typing animation" />
</a>

<p>
  <a href="https://github.com/JamikKhidirov/TravelGo/actions/workflows/ci.yml"><img src="https://github.com/JamikKhidirov/TravelGo/actions/workflows/ci.yml/badge.svg" alt="CI" /></a>
  <a href="https://github.com/JamikKhidirov/TravelGo/releases/latest"><img src="https://img.shields.io/github/v/release/JamikKhidirov/TravelGo?display_name=tag&sort=semver" alt="Release" /></a>
  <img src="https://img.shields.io/badge/Go-1.22-00ADD8?logo=go&logoColor=white" alt="Go" />
  <img src="https://img.shields.io/badge/Docker-ready-2496ED?logo=docker&logoColor=white" alt="Docker" />
  <img src="https://img.shields.io/badge/PostgreSQL-16-4169E1?logo=postgresql&logoColor=white" alt="PostgreSQL" />
  <img src="https://img.shields.io/badge/Redis-7-DC382D?logo=redis&logoColor=white" alt="Redis" />
  <img src="https://img.shields.io/badge/WebSocket-realtime-4F8CFF" alt="WebSocket" />
  <img src="https://img.shields.io/badge/Swagger-OpenAPI_3.0-85EA2D?logo=swagger&logoColor=black" alt="Swagger" />
  <img src="https://img.shields.io/badge/Postman-collection-FF6C37?logo=postman&logoColor=white" alt="Postman" />
</p>

<p>
  <a href="#быстрый-старт">Быстрый старт</a> ·
  <a href="#документация">Документация</a> ·
  <a href="#api">API</a> ·
  <a href="#билеты-и-msp">Билеты</a> ·
  <a href="#push-уведомления">Push</a> ·
  <a href="#деплой-на-vps">VPS</a> ·
  <a href="#релизы">Релизы</a>
</p>

</div>

---

## О проекте

**GoTravel** — backend-прослойка между клиентами и несколькими travel-источниками: публичными REST API и MSP-агрегаторами. Сервис забирает направления, туры, ваучеры и билеты, нормализует и объединяет данные, хранит их в PostgreSQL и отдаёт клиенту через единый REST API, WebSocket и push-уведомления.

Клиенту не нужно знать про десятки MSP и API: он работает с одним интерфейсом. **Все встроенные источники работают без API-ключей** — проект можно поднять и показать без регистраций и платных тарифов. Дополнительно сервис интегрируется со сторонними MSP/API серверами по **REST и gRPC** (с опциональным API-ключом), а в комплекте уже есть два демо-сервера (`rest_demo_msp` и `grpc_demo_msp`), которые проходят полный цикл синхронизации.

```mermaid
flowchart LR
    subgraph S["Источники (все без API-ключей)"]
        A1["cityapi_free · public API"]
        A2["countriesnow · public API"]
        A3["worldbank · public API"]
        A4["mock / msp2 · MSP"]
        A5["flight / rail / bus · MSP"]
        A6["hotel / cruise / excursion · MSP"]
        A7["125 региональных MSP\nЖД · авиа · отели"]
        A8["external MSP\nREST / gRPC"]
        A9["wikivoyage / osm_overpass\npublic API"]
    end
    A1 --> SYNC["SyncService"]
    A2 --> SYNC
    A3 --> SYNC
    A4 --> SYNC
    A5 --> SYNC
    A6 --> SYNC
    A7 --> SYNC
    A8 --> SYNC
    A9 --> SYNC
    SYNC --> DB[("PostgreSQL")]
    DB --> API["REST API"]
    DB --> WS["WebSocket"]
    DB --> PUSH["Push Service"]
    API --> C["Web / Mobile / Partners"]
    WS --> C
    PUSH --> IOS["iOS"]
    PUSH --> ANDROID["Android"]
```

## Метрики проекта

Актуальные значения после полной синхронизации каталога (проверено на живом стенде):

| Метрика | Значение |
|---|---|
| Всего источников | **142** (7 public API + 135 MSP) |
| Источников без API-ключей | **142** |
| Региональных MSP-серверов | **125** (ЖД, авиа, автобусы, туры, отели) |
| Источников с отелями | **22** |
| Источников с билетами | **86** |
| Внешние интеграции | **3** (`rest_demo_msp`, `grpc_demo_msp`, `partner_rest`) |
| Направления | **1 406** |
| Туры | **1 741** |
| Билеты | **2 567** |
| Отели | **389** |
| Фото у билетов / сегментов | **3** на запись (`image_url` + `photos`) |
| Фото у отелей | **5** на запись (`image_url` + `photos`) |
| Языки каталога | RU / EN (`translations`, `lang=ru|en`, двуязычный поиск) |
| Базы данных | PostgreSQL 16 + Redis 7 |
| Realtime | WebSocket `/ws`, `/ws/events` |
| Документация | Swagger UI, OpenAPI 3.0 YAML, Postman, 7 markdown-документов |

## Возможности

- **Агрегатор без ключей:** публичные CityAPI, CountriesNow, World Bank, CountryJSON, Open Countries, Wikivoyage и OpenStreetMap Overpass + 125 региональных MSP-серверов (ЖД, авиа, автобусы, туры, отели).
- **Реальные путеводители и достопримечательности:** `wikivoyage` приносит описания, координаты и фото 40 городов мира, `osm_overpass` — 20 реальных музеев, галерей и достопримечательностей в 10 городах; оба источника отдают направления и туры через общие публичные `/api/v1/destinations` и `/api/v1/tours`.
- **Внешние интеграции REST и gRPC:** конфигурируемые коннекторы в `integrations.connectors` (API-ключ опционально), встроенные демо-серверы `rest_demo_msp`/`grpc_demo_msp`, проверка связи `POST /api/v1/integrations/{name}/test`, синхронизация одного источника `POST /api/v1/sync/sources/{name}`.
- **Отели с фотографиями:** 20 отельных MSP-серверов (15 российских + 5 международных) и демо-интеграции; `GET /api/v1/hotels` с фильтрами, сортировкой и билингвальным поиском; у каждого отеля `image_url`, галерея `photos` и `amenities`.
- **Фотографии билетов:** каждый билет и сегмент пересадки содержит `image_url` и галерею `photos`.
- **Избранное:** `GET/POST /api/v1/favorites`, `DELETE /api/v1/favorites/{id}`, `DELETE /api/v1/favorites/entity/{entity_type}/{entity_id}` для билетов, отелей, туров и направлений; в ответе — снимки каталога (`name`, `image_url`, `price`, `currency`, `entity`).
- **Отслеживание цен:** `GET/POST /api/v1/price-alerts`, `GET/PATCH/DELETE /api/v1/price-alerts/{id}`, `POST /api/v1/price-alerts/{id}/check`, `POST /api/v1/admin/price-alerts/check`; push при достижении цели или снижении цены и фоновый воркер (`PRICE_ALERT_INTERVAL`, по умолчанию 5 минут).
- **Календарь низких цен:** `GET /api/v1/tickets/calendar?month=YYYY-MM` или `from`/`to` (до 62 дней) — минимальная цена по дням вылета с билингвальными фильтрами.
- **Метаданные источников:** `GET /api/v1/sources` показывает, что тянет каждый источник, нужен ли ключ и какие сущности он отдаёт (destinations, tours, tickets, hotels).
- **Направления и туры:** CRUD, поиск, топ, страны, пагинация.
- **Билеты:** авиа, ЖД и автобусы; фильтры по городу, направлению, типу, дате, источнику, валюте, стране, перевозчику, классу и свободный поиск; RU/EN переводы и пересадочные маршруты.
- **Городские пакеты:** `GET /api/v1/cities/{city}/packages` — направления, туры, ваучеры, билеты и отели по городу.
- **Корзина и заказы:** добавление туров, checkout, статусы, отмена.
- **Оплаты:** создание и подтверждение платежа.
- **Отзывы и ваучеры:** рейтинг, комментарии, CRUD ваучеров.
- **Аутентификация:** JWT HS256 access token + ротируемые refresh-токены, сессии в БД.
- **MFA:** TOTP для Google Authenticator (с защитой от replay) и WebAuthn/passkeys.
- **Устройства и сессии:** агрегированные устройства, IP-история каждой сессии, время входа, отзыв сессии и «выйти на всех устройствах».
- **История входов и аудит:** таблица `auth_events` хранит успешные/неуспешные входы, MFA, OAuth, смену пароля, действия с устройствами и админские блокировки.
- **Anti-bruteforce:** rate limiting по IP, временная блокировка после серии неудачных попыток, блокировка аккаунта и устройства администратором.
- **OAuth2/OIDC:** authorization code + PKCE (S256) для мобильных клиентов, userinfo и discovery.
- **RBAC/ABAC:** гид видит только свои туры, партнёр — только назначенные заказы.
- **WebSocket:** геолокация, комнаты, presence, live-обновления.
- **Push:** регистрация iOS/Android устройств и админская рассылка через FCM.
- **Админка:** встроенная панель `/admin` со статистикой, push и разделом Security (события, IP, устройства, блокировки).
- **Swagger + Postman:** полная OpenAPI-спецификация и готовая коллекция.
- **Docker + CI/CD:** compose, GitHub Actions, релизные бинарники.

## Быстрый старт

### Docker (рекомендуется)

```bash
git clone https://github.com/JamikKhidirov/TravelGo.git
cd TravelGo
docker compose up -d --build
```

Откройте:

| Сервис | URL |
|---|---|
| API | http://localhost:8080 |
| Swagger UI | http://localhost:8080/swagger/index.html |
| Admin panel | http://localhost:8080/admin |
| Health | http://localhost:8080/health |
| WebSocket | ws://localhost:8080/ws?room=global |

### Доступ с телефона по Wi-Fi

API уже слушает все интерфейсы (`0.0.0.0:8080`), поэтому телефон в той же
Wi-Fi-сети может открыть его по IP компьютера.

1. Подключите телефон и компьютер к **одной и той же Wi-Fi-сети**.
2. Запустите стек: `docker compose up -d`.
3. Один раз запустите скрипт от имени администратора — он создаст правило
   брандмауэра и покажет актуальный адрес:

```powershell
powershell -ExecutionPolicy Bypass -File .\scripts\enable-lan.ps1
```

Скрипт выведет что-то вроде:

```text
LAN address     : 192.168.31.15
Listener        : 0.0.0.0:8080
Health check    : HTTP 200

Open on your phone (same Wi-Fi):
  API      http://192.168.31.15:8080
  Swagger  http://192.168.31.15:8080/swagger/index.html
  WebSocket ws://192.168.31.15:8080/ws?room=global&name=Phone
```

Откройте на телефоне:

| Что | Адрес |
|---|---|
| API | `http://192.168.31.15:8080` |
| Swagger UI | `http://192.168.31.15:8080/swagger/index.html` |
| Health | `http://192.168.31.15:8080/health` |
| WebSocket | `ws://192.168.31.15:8080/ws?room=global&name=Phone` |

IP может отличаться — скрипт всегда печатает текущий. В Docker наружу
опубликован только API (`0.0.0.0:8080`); PostgreSQL и Redis привязаны к
`127.0.0.1`, чтобы их нельзя было открыть из Wi-Fi.

Если телефон всё равно не подключается:

- проверьте, что он не в мобильном интернете и не через VPN;
- разрешите входящие для `GoTravel API (TCP 8080)` в брандмауэре Windows;
- в роутере не должен быть включён «AP/client isolation»;
- профиль Wi-Fi на компьютере можно переключить на **Private**:
  `Set-NetConnectionProfile -InterfaceAlias "Wi-Fi" -NetworkCategory Private`.

#### Автозапуск при входе в Windows

Чтобы стек поднимался сам после перезагрузки/входа в систему, один раз
запустите от имени администратора:

```powershell
powershell -ExecutionPolicy Bypass -File .\scripts\install-autostart.ps1
```

Создаётся задача планировщика **GoTravel Stack**. При входе пользователя она:

1. запускает Docker Desktop, если он закрыт;
2. ждёт готовности Docker engine;
3. выполняет `docker compose up -d`;
4. ждёт `200` от `/health`;
5. создаёт/обновляет правило брандмауэра и печатает адрес для телефона.

Проверить задачу и лог:

```powershell
Start-ScheduledTask -TaskName "GoTravel Stack"
Get-Content "$env:LOCALAPPDATA\GoTravel\startup.log" -Tail 30
```

Удалить автозапуск:

```powershell
Unregister-ScheduledTask -TaskName "GoTravel Stack" -Confirm:$false
```

У `postgres`, `redis` и `app` стоит `restart: unless-stopped`, поэтому после
перезапуска Docker Desktop контейнеры поднимаются сами.

CORS настраивается в `configs/config.yaml` (или `SERVER_ORIGIN`):

```yaml
server:
  origin: "*"   # или список: "http://localhost:3000,http://192.168.31.15:5173"
```

`*` разрешает любой origin без credentials; явный список возвращает origin
вызывающего и включает `Access-Control-Allow-Credentials`.

### Синхронизация данных

Каталог (направления, туры, билеты) наполняется фоновой синхронизацией из
источников. По умолчанию она включена, запускается при старте и повторяется
каждые 60 минут:

```yaml
sync:
  enabled: true
  interval_minutes: 60
  on_start: true
  timeout_seconds: 120
```

Переопределяется переменными `SYNC_ENABLED`, `SYNC_INTERVAL_MINUTES`,
`SYNC_ON_START`, `SYNC_TIMEOUT_SECONDS`. Ручной запуск (нужен admin-токен):

```bash
curl -X POST http://localhost:8080/api/v1/admin/sync \
  -H "Authorization: Bearer $ADMIN_TOKEN"
```

Посмотреть, какие источники подключены и что они отдают:

```bash
curl http://localhost:8080/api/v1/sources
```

Ответ содержит отчёт по источникам (`records`, `failed`, `sources`). Параллельный
запуск возвращает `409`, полный отказ всех источников — `502`. Данные пишутся в
PostgreSQL с upsert по `(source, external_id)`, поэтому повторный sync обновляет
записи, а не дублирует их. Подробный разбор источников — в
[docs/SOURCES.md](docs/SOURCES.md).

`/health` проверяет подключение к БД: `200` при `db: ok`, `503` при `db: down`
(используется в healthcheck Docker).

Остановка:

```bash
docker compose down
```

### Локально

```bash
go mod tidy
go run ./cmd/server
```

Нужны PostgreSQL и Redis, параметры — в `configs/config.yaml` или через переменные окружения.

Пул подключений PostgreSQL настраивается в `configs/config.yaml`:

```yaml
db:
  max_open_conns: 25
  max_idle_conns: 10
  conn_max_lifetime: 5m
```

или переменными `DB_MAX_OPEN_CONNS`, `DB_MAX_IDLE_CONNS`, `DB_CONN_MAX_LIFETIME`.
Время жизни idle-соединения — 2 минуты. При старте сервер пишет в лог
`db pool configured` с фактическими значениями.

Секрет для JWT задаётся переменной `JWT_SECRET`. В production сервер не стартует без
неё; в dev/docker используется значение по умолчанию (только для разработки).

Безопасность и rate limiting настраиваются в `configs/config.yaml`:

```yaml
security:
  trusted_proxies: []          # список IP/CIDR прокси; пусто = не доверять X-Forwarded-For
  allow_header_auth: false     # X-User-Id/X-User-Role только для dev; в production всегда off
  event_retention_days: 180    # срок хранения auth_events
  session_cleanup_minutes: 30  # период janitor-а
  max_failed_logins: 5         # lockout после N ошибок
  lockout_minutes: 15

rate_limit:
  enabled: true
  requests_per_minute: 120
  auth_requests_per_minute: 10
```

Переменные окружения: `TRUSTED_PROXIES`, `ALLOW_HEADER_AUTH`,
`AUTH_EVENT_RETENTION_DAYS`, `SESSION_CLEANUP_MINUTES`, `AUTH_MAX_FAILED_LOGINS`,
`AUTH_LOCKOUT_MINUTES`, `RATE_LIMIT_ENABLED`, `RATE_LIMIT_PER_MINUTE`,
`AUTH_RATE_LIMIT_PER_MINUTE`.

## Документация

| Документ | Описание |
|---|---|
| [REST API](docs/REST.md) | Все эндпоинты, авторизация, пагинация, примеры `curl` |
| [WebSocket](docs/WEBSOCKET.md) | Подключение, протокол сообщений, presence, лимиты, примеры JS/Python, диагностика |
| [Источники данных](docs/SOURCES.md) | Что тянет каждый источник, внешние URL, лимиты, маппинг в БД |
| [Архитектура](docs/ARCHITECTURE.md) | Слои, синхронизация, билеты, push |
| [Деплой на VPS](docs/DEPLOYMENT.md) | Ubuntu, Docker, Nginx/Caddy, TLS, backup, systemd |
| [Swagger UI](http://localhost:8080/swagger/index.html) | Интерактивная документация локально |
| [OpenAPI YAML](api/swagger/swagger.yaml) | Спецификация OpenAPI 3.0 |
| [Postman](postman/go-travel.postman_collection.json) | Коллекция запросов |
| [docs/README.md](docs/README.md) | Индекс документации |

## API

Базовый URL: `http://localhost:8080/api/v1`

Авторизация:

```http
Authorization: Bearer <access_token>
```

JWT access token (HS256) дополняется одноразовым refresh-токеном; каждая сессия
хранится в БД и привязана к устройству, IP и времени входа. При ротации refresh
используется атомарная замена по старому хешу, поэтому повторное использование
токена отклоняется. Legacy-fallback `X-User-Id` / `X-User-Role` выключен по
умолчанию и принудительно отключается в production.

Роли: `user`, `guide`, `partner`, `admin`. Гид видит и редактирует только свои туры,
партнёр — только назначенные ему заказы, админ-маршруты `/admin/*` требуют роль `admin`.

Основные группы:

| Группа | Префикс |
|---|---|
| Направления | `/destinations` |
| Туры | `/tours` |
| Билеты | `/tickets` |
| Календарь низких цен | `/tickets/calendar` |
| Отели | `/hotels`, `/cities/{city}/hotels` |
| Городские пакеты | `/cities/{city}/packages` |
| Избранное | `/favorites` |
| Отслеживание цен | `/price-alerts` |
| Источники | `/sources` |
| Внешние интеграции | `/integrations` |
| Синхронизация | `/sync`, `/sync/sources/{name}` |
| Auth | `/auth` |
| OAuth2/OIDC | `/oauth`, `/.well-known/openid-configuration` |
| Корзина | `/cart` |
| Заказы | `/orders` |
| Оплаты | `/payments` |
| Отзывы | `/reviews` |
| Ваучеры | `/vouchers` |
| Устройства и сессии | `/auth/sessions`, `/auth/devices` |
| Безопасность и аудит | `/auth/login-history`, `/auth/security/summary`, `/admin/security/*` |
| Админ | `/admin` |

Пример регистрации и логина:

```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -H "X-Device-Name: MacBook Pro" \
  -H "X-Device-Platform: web" \
  -d '{"email":"user@example.com","password":"password123","first_name":"John","last_name":"Doe"}'

curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -H "X-Device-Name: iPhone 15" \
  -H "X-Device-Platform: ios" \
  -d '{"email":"user@example.com","password":"password123"}'
```

Список сессий и устройств, IP-история и сводка безопасности:

```bash
curl http://localhost:8080/api/v1/auth/sessions \
  -H "Authorization: Bearer $TOKEN"

curl http://localhost:8080/api/v1/auth/devices \
  -H "Authorization: Bearer $TOKEN"

curl http://localhost:8080/api/v1/auth/devices/<device_id> \
  -H "Authorization: Bearer $TOKEN"

curl http://localhost:8080/api/v1/auth/sessions/<session_id>/ips \
  -H "Authorization: Bearer $TOKEN"

curl http://localhost:8080/api/v1/auth/login-history?limit=50 \
  -H "Authorization: Bearer $TOKEN"

curl http://localhost:8080/api/v1/auth/security/summary \
  -H "Authorization: Bearer $TOKEN"
```

Доверие/блокировка устройства и выход на всех остальных устройствах:

```bash
curl -X POST http://localhost:8080/api/v1/auth/devices/<device_id>/trust \
  -H "Content-Type: application/json" -H "Authorization: Bearer $TOKEN" \
  -d '{"trusted":true}'

curl -X POST http://localhost:8080/api/v1/auth/devices/<device_id>/block \
  -H "Content-Type: application/json" -H "Authorization: Bearer $TOKEN" \
  -d '{"blocked":true}'

curl -X POST http://localhost:8080/api/v1/auth/logout-others \
  -H "Authorization: Bearer $TOKEN"
```

Выход на всех устройствах:

```bash
curl -X POST http://localhost:8080/api/v1/auth/logout-all \
  -H "Authorization: Bearer $TOKEN"
```

MFA (TOTP, Google Authenticator):

```bash
curl -X POST http://localhost:8080/api/v1/auth/mfa/setup -H "Authorization: Bearer $TOKEN"
curl -X POST http://localhost:8080/api/v1/auth/mfa/enable \
  -H "Content-Type: application/json" -H "Authorization: Bearer $TOKEN" \
  -d '{"code":"123456"}'
```

OAuth2/OIDC с PKCE для мобильных клиентов:

```bash
curl -X POST http://localhost:8080/api/v1/oauth/authorize \
  -H "Content-Type: application/json" -H "Authorization: Bearer $TOKEN" \
  -d '{"client_id":"gotravel-mobile","redirect_uri":"gotravel://callback","scope":"openid profile email","code_challenge":"<S256>","code_challenge_method":"S256"}'

curl -X POST http://localhost:8080/api/v1/oauth/token \
  -H "Content-Type: application/json" \
  -d '{"grant_type":"authorization_code","code":"<code>","redirect_uri":"gotravel://callback","client_id":"gotravel-mobile","code_verifier":"<verifier>"}'
```

Подробные примеры — в [docs/REST.md](docs/REST.md).

Пример билетов (включая российские и перевод RU/EN):

```bash
curl "http://localhost:8080/api/v1/tickets?type=flight&origin=Moscow&destination=Istanbul"
curl "http://localhost:8080/api/v1/tickets?type=train&page_size=20"
curl "http://localhost:8080/api/v1/tickets/russian?page_size=20"
curl "http://localhost:8080/api/v1/tickets?source=ru_rail_msp_server&currency=RUB&sort=price_asc"
curl "http://localhost:8080/api/v1/tickets/russian?source=ru_air_msp_server&lang=en&page_size=10"
curl "http://localhost:8080/api/v1/tickets?origin=Moscow&destination=Makhachkala&lang=en&page_size=20"
curl "http://localhost:8080/api/v1/tickets?origin=Moscow&destination=Makhachkala&type=train&page_size=10"
curl "http://localhost:8080/api/v1/tickets?origin=Moscow&destination=Derbent&page_size=10"
curl "http://localhost:8080/api/v1/destinations/search?q=Sochi&country=Russia"
curl "http://localhost:8080/api/v1/translate?text=%D0%9C%D0%BE%D1%81%D0%BA%D0%B2%D0%B0&to=en"
curl "http://localhost:8080/api/v1/cities/Moscow/packages?lang=en"

# Отели с фото, фильтрами и билингвальным поиском
curl "http://localhost:8080/api/v1/hotels?city=Москва&min_stars=4&sort=price_asc"
curl "http://localhost:8080/api/v1/hotels/search?q=Sochi&max_price=15000"
curl "http://localhost:8080/api/v1/hotels?source=intl_hotel_turkey_msp_server"
curl "http://localhost:8080/api/v1/cities/Moscow/hotels"

# Внешние интеграции REST/gRPC
curl "http://localhost:8080/api/v1/integrations"

# Календарь низких цен (месяц или диапазон дат)
curl "http://localhost:8080/api/v1/tickets/calendar?month=2027-01&currency=RUB"
curl "http://localhost:8080/api/v1/tickets/calendar?from=2027-01-01&to=2027-01-07&origin=Moscow&destination=Sochi"

# Избранное (нужен Bearer-токен)
curl -X POST http://localhost:8080/api/v1/favorites \
  -H "Content-Type: application/json" -H "Authorization: Bearer $TOKEN" \
  -d '{"entity_type":"hotel","entity_id":"<hotel-uuid>"}'
curl http://localhost:8080/api/v1/favorites -H "Authorization: Bearer $TOKEN"
curl -X DELETE http://localhost:8080/api/v1/favorites/entity/hotel/<hotel-uuid> -H "Authorization: Bearer $TOKEN"

# Отслеживание цен (нужен Bearer-токен)
curl -X POST http://localhost:8080/api/v1/price-alerts \
  -H "Content-Type: application/json" -H "Authorization: Bearer $TOKEN" \
  -d '{"kind":"ticket","origin_city":"Moscow","destination_city":"Sochi","type":"flight","currency":"RUB","target_price":5000}'
curl http://localhost:8080/api/v1/price-alerts -H "Authorization: Bearer $TOKEN"
curl -X POST http://localhost:8080/api/v1/price-alerts/<alert-uuid>/check -H "Authorization: Bearer $TOKEN"
```

Каждый билет содержит `translations: {ru: {...}, en: {...}}`; параметр
`lang=ru|en` локализует основные поля, а без него они остаются как в БД
(обратная совместимость). Новые фильтры `/tickets`: `source`, `currency`,
`country`, `origin_country`, `destination_country`, `carrier`, `class`, `q`,
`sort`. Поиск двуязычный (`Moscow` находит `Москва`), а для маршрутов
`origin` → `destination` после прямых билетов добавляются пересадочные варианты
с полями `transfers` и `segments` (поезда, самолёты, автобусы). Подробнее —
[docs/REST.md](docs/REST.md).

## Источники, билеты и MSP

Все источники работают **без API-ключей**. Публичные API опрашиваются по HTTP,
MSP-агрегаторы генерируют предложения локально — поэтому каталог наполняется даже
без интернета.

| Источник | Тип | Ключ | Данные |
|---|---|---|---|
| `cityapi_free` | public API | нет | страны и столицы (`api.cityapi.org`) |
| `countriesnow` | public API | нет | страны и столицы (`countriesnow.space`) |
| `worldbank` | public API | нет | страны, столицы, регион, доход (`api.worldbank.org`) |
| `countryjson` | public API | нет | страны и столицы (`country-json` на jsDelivr CDN) |
| `open_countries` | public API | нет | страны, столицы, ISO-коды, регионы (`mledoze/countries` на jsDelivr CDN) |
| `wikivoyage` | public API | нет | реальные путеводители, координаты и фото 40 городов + 40 городских туров (`en.wikivoyage.org`) |
| `osm_overpass` | public API | нет | реальные POI (музеи, галереи, смотровые, парки) в 10 городах: 10 направлений и 20 туров (`overpass-api.de`, ODbL) |
| `hotel_msp_server` | MSP | нет | гостиничные пакеты |
| `cruise_msp_server` | MSP | нет | круизы |
| `excursion_msp_server` | MSP | нет | экскурсионные туры |
| `bus_msp_server` | MSP | нет | автобусные билеты |
| `mock_msp_server` | MSP | нет | демо-направления, туры, билеты (flight/train/bus) |
| `msp2_server` | MSP | нет | второй MSP: туры и билеты |
| `flight_msp_server` | MSP | нет | авиабилеты |
| `rail_msp_server` | MSP | нет | ЖД-билеты |
| `ru_rail_msp_server`, `ru_air_msp_server`, `ru_bus_msp_server` | MSP | нет | российские ЖД (РЖД/ФПК), авиа и автобусные билеты, RUB |
| `charter_air_msp_server`, `lowcost_air_msp_server`, `premium_air_msp_server` | MSP | нет | чартеры из России (RUB), лоукост и премиум-рейсы (USD) |
| `cis_rail_msp_server`, `intl_rail_msp_server`, `intl_bus_msp_server` | MSP | нет | ЖД по СНГ/Европе и международные автобусы |
| `ru_resort_msp_server`, `ru_golden_ring_msp_server`, `ru_baikal_msp_server`, `ru_altai_msp_server`, `ru_karelia_msp_server`, `ru_caucasus_msp_server` | MSP | нет | туры и ваучеры по России, RUB |
| Ещё 30 региональных MSP (`ru_rail_south/siberia/ural/northwest/volga/crimea/center/premium`, `ru_air_south/siberia/far_east/northwest/volga`, `ru_bus_south/siberia/center/ural/caucasus/crimea/golden_ring`, `ru_spa`, `ru_cruise_river`, `ru_winter`, `ru_siberia/far_east/ural/volga/northwest/center_tour`, `ru_cis_tour`) | MSP | нет | 584 билета по регионам России, 95 направлений и 208 туров (RUB) |
| Новые 30 MSP (`ru_rail_caucasus/center_south/volga_south/ural_south/siberia_south/crimea_extra`, `ru_air_caucasus/crimea/center/volga_extra`, `ru_bus_caucasus_extra/volga/center_extra/south_extra/siberia_extra`, `cis_rail_extra`, `intl_rail_extra`, `intl_air_extra`, `intl_bus_extra`, `lowcost_air_extra`, `ru_hotel`, `ru_sanatorium_caucasus`, `ru_children_tour`, `ru_weekend_tour`, `ru_gastrotour`, `ru_eco_tour`, `ru_active_tour`, `ru_culture_tour`, `cis_tour_extra`, `intl_tour_extra`) | MSP | нет | 604 билета (RUB/USD), 110 направлений и 220 туров (RUB) |
| Новые 15 ЖД MSP (`ru_rail_center/blacksoil/north/volga/south/ural/siberia/fareast/caucasus_extra`, `ru_rail_tourist/express/night`, `cis_rail_extra2`, `intl_rail_extra2`, `eu_rail_extra`) | MSP | нет | 478 ЖД-билетов (RUB/USD), у каждого `image_url` и 3 фото |
| Новые 15 авиа MSP (`ru_air_center/northwest/south/ural/siberia/fareast/caucasus/crimea/lowcost/regional_extra`, `cis_air_extra`, `intl_air_extra2/asia/middleeast/europe`) | MSP | нет | 472 авиабилета (RUB/USD), у каждого `image_url` и 3 фото |
| Новые 20 отельных MSP (`ru_hotel_moscow/spb/sochi/crimea/caucasus/golden_ring/volga/ural/siberia/baikal/altai/karelia/kaliningrad/fareast/sanatorium`, `intl_hotel_turkey/uae/europe/asia/egypt`) | MSP | нет | 377 отелей (RUB/USD) с `image_url`, галереей из 5 фото, `amenities`, звёздами и рейтингом |
| `rest_demo_msp` | MSP (external REST) | нет | направления, туры, билеты и отели (с фото) по REST `http://127.0.0.1:9091` |
| `grpc_demo_msp` | MSP (external gRPC) | нет | направления, туры, билеты и отели (с фото) по gRPC `127.0.0.1:9090` |

Всего **142 источника** (141 без `mock_msp_server`): 125 региональных MSP-серверов
(60 транспортных дают 2210+ билетов, 30 туристических — 245 направлений и 537 туров,
20 отельных — 377 отелей), 8 базовых MSP, 7 публичных API (CityAPI, CountriesNow,
World Bank, CountryJSON, Open Countries, Wikivoyage, OpenStreetMap Overpass) и
2 внешние REST/gRPC интеграции. В каталоге **1 406 направлений, 1 741 тур**,
2300+ билетов и 389 отелей; полный список — в [docs/SOURCES.md](docs/SOURCES.md).

Публичные адаптеры используют общий HTTP-клиент с retry, таймаутами и лимитом
тела ответа. CountriesNow берёт компактный список столиц (а не тяжёлый
`/countries` с миллионом городов), World Bank пропускает региональные агрегаты
без столицы. CityAPI на бесплатном тарифе отдаёт одну страницу (`?limit=100`),
cursor-пагинация заблокирована.

`wikivoyage` делает два batch-запроса по 20 городов (`prop=extracts|pageimages|coordinates`,
`exintro=1`, `explaintext=1`, `pithumbsize=1200`, `redirects=1`) с User-Agent
`GoTravel/1.6 (...)`, таймаутом 12 секунд на batch и кешем 10 минут. Описания,
координаты и фото городов — реальные из Wikivoyage/Wikimedia; цена, рейтинг и
длительность тура — детерминированные оценки каталога, потому что Wikivoyage не
продаёт туры. `osm_overpass` одним запросом Overpass QL получает по 2 именованных
POI (`tourism=attraction|museum|viewpoint|gallery|theme_park|zoo`) в 10 городах
(20 туров, ~13 КБ JSON), кеширует снимок на 15 минут и ограничивает fetch 30
секундами. Названия, категории, координаты, адреса и ссылки Wikipedia — реальные
из OpenStreetMap (ODbL); фото берутся из тегов `image`/`wikimedia_commons` через
Wikimedia Commons, а при их отсутствии используется детерминированный
`picsum.photos`. Цены, даты старта и рейтинги OSM-туров — оценки каталога, так
как OSM не продаёт билеты. Примеры:

```bash
curl "http://localhost:8080/api/v1/tours/search?q=Moscow"
curl "http://localhost:8080/api/v1/destinations?page_size=100"
curl "http://localhost:8080/api/v1/sources"
```

`mock_msp_server` отключается через `mock.enabled: false` (или
`MOCK_ENABLED=false`), остальные источники включены всегда. Все билеты
сохраняются в `tickets` с уникальностью `(source, external_id)`, поэтому повторный
sync обновляет данные, а не плодит дубликаты. Клиент получает объединённый список
из `/api/v1/tickets`, а список источников — из `/api/v1/sources`.

Подробное описание каждого источника, внешних URL, лимитов и маппинга в БД:
[docs/SOURCES.md](docs/SOURCES.md).

Внешние MSP/API серверы подключаются без кода — секция `integrations` в
`configs/config.yaml`:

```yaml
integrations:
  demo_rest: { enabled: true, addr: 127.0.0.1:9091 }
  demo_grpc: { enabled: true, addr: 127.0.0.1:9090 }
  connectors:
    - name: partner_rest
      protocol: rest          # rest | grpc
      url: https://partner.example.com/api/msp
      api_key: ""             # опционально; env MSP_API_KEY_PARTNER_REST
      enabled: true
      capabilities: [destinations, tours, tickets, hotels]
```

REST-контракт: `GET /health`, `/destinations`, `/tours`, `/tickets`, `/hotels`
(массив или `{"success":true,"data":[...]}`). gRPC-контракт: стандартный
`grpc.health.v1.Health/Check` и методы `GetDestinations`, `GetTours`,
`GetTickets`, `GetHotels` сервиса `/gotravel.msp.v1.MSP` с JSON-кодеком
(`application/grpc+json`). Переменные окружения: `EXTERNAL_INTEGRATIONS_ENABLED`,
`MSP_REST_DEMO_ADDR`, `MSP_GRPC_DEMO_ADDR`, `MSP_URL_<NAME>`,
`MSP_API_KEY_<NAME>`, `MSP_ENABLED_<NAME>`. Подробности и примеры — в
[docs/SOURCES.md](docs/SOURCES.md#внешние-интеграции-rest-и-grpc).

Добавление нового встроенного MSP:

1. Реализуйте `Name`, `FetchDestinations`, `FetchTours`.
2. Для билетов дополнительно реализуйте `FetchTickets`, для отелей — `FetchHotels`
   и флаг `Hotels: true` в `Describe()`.
3. Для описания в `/api/v1/sources` реализуйте `Describe() model.SourceInfo`.
4. Добавьте источник в `service.NewSyncService(...)` в `cmd/server/main.go`.

## WebSocket

```js
const ws = new WebSocket(
  "ws://localhost:8080/ws?room=global&user_id=11111111-2222-3333-4444-555555555555&name=Traveler"
);

ws.onopen = () => {
  ws.send(JSON.stringify({
    type: "location",
    location: { lat: 55.7558, lng: 37.6173, accuracy: 10 }
  }));
};

ws.onmessage = (event) => {
  const msg = JSON.parse(event.data);
  if (msg.type === "presence") console.log("online:", msg.payload);
  if (msg.type === "location") console.log("moved:", msg.user_id, msg.location);
};
```

Подробнее: [docs/WEBSOCKET.md](docs/WEBSOCKET.md).

## Медиа и скриншоты

### Интерфейсы

| Landing | Swagger UI | Admin panel |
|---|---|---|
| <img src="docs/images/landing.png" alt="GoTravel landing" width="280" /> | <img src="docs/images/swagger-ui.png" alt="Swagger UI" width="280" /> | <img src="docs/images/admin-panel.png" alt="Admin panel" width="280" /> |

### Примеры фотографий из каталога

Каждый отель отдаёт галерею из 5 фото (`image_url` = `photos[0]`):

| Фото 1 | Фото 2 | Фото 3 | Фото 4 | Фото 5 |
|---|---|---|---|---|
| <img src="https://picsum.photos/seed/intl_hotel_uae_msp_server-8-1/800/600" alt="Hotel photo 1" width="150" /> | <img src="https://picsum.photos/seed/intl_hotel_uae_msp_server-8-2/800/600" alt="Hotel photo 2" width="150" /> | <img src="https://picsum.photos/seed/intl_hotel_uae_msp_server-8-3/800/600" alt="Hotel photo 3" width="150" /> | <img src="https://picsum.photos/seed/intl_hotel_uae_msp_server-8-4/800/600" alt="Hotel photo 4" width="150" /> | <img src="https://picsum.photos/seed/intl_hotel_uae_msp_server-8-5/800/600" alt="Hotel photo 5" width="150" /> |

Каждый билет (и каждый сегмент пересадки) отдаёт галерею из 3 фото:

| Фото 1 | Фото 2 | Фото 3 |
|---|---|---|
| <img src="https://picsum.photos/seed/gotravel-e2dc4b10-72d1-4d4d-a56b-0a1561be5194-1/800/600" alt="Ticket photo 1" width="220" /> | <img src="https://picsum.photos/seed/gotravel-e2dc4b10-72d1-4d4d-a56b-0a1561be5194-2/800/600" alt="Ticket photo 2" width="220" /> | <img src="https://picsum.photos/seed/gotravel-e2dc4b10-72d1-4d4d-a56b-0a1561be5194-3/800/600" alt="Ticket photo 3" width="220" /> |

## Push-уведомления

1. Мобильное приложение получает FCM/APNs токен.
2. Регистрирует его:

```bash
curl -X POST http://localhost:8080/api/v1/devices/register \
  -H "Content-Type: application/json" \
  -H "X-User-Id: $USER_ID" \
  -d '{"platform":"android","token":"fcm-token","app_version":"1.0.0"}'
```

3. Админ отправляет push из панели `http://localhost:8080/admin` или через API:

```bash
curl -X POST http://localhost:8080/api/v1/admin/push \
  -H "Content-Type: application/json" \
  -d '{"user_id":"<uuid>","title":"GoTravel","body":"New tours","data":{"screen":"tours"}}'
```

Для реальной доставки задайте `FCM_SERVER_KEY` (Firebase Cloud Messaging доставляет и на Android, и на iOS). Без ключа используется `log`-провайдер.

## Админский security-раздел

Админ видит глобальный аудит и может управлять доступом:

```bash
curl "http://localhost:8080/api/v1/admin/security/stats?hours=24" \
  -H "Authorization: Bearer $ADMIN_TOKEN"

curl "http://localhost:8080/api/v1/admin/security/events?event=login_failed&limit=100" \
  -H "Authorization: Bearer $ADMIN_TOKEN"

curl "http://localhost:8080/api/v1/admin/users/<user_id>/sessions" \
  -H "Authorization: Bearer $ADMIN_TOKEN"

curl "http://localhost:8080/api/v1/admin/users/<user_id>/devices" \
  -H "Authorization: Bearer $ADMIN_TOKEN"

curl -X POST "http://localhost:8080/api/v1/admin/users/<user_id>/block" \
  -H "Content-Type: application/json" -H "Authorization: Bearer $ADMIN_TOKEN" \
  -d '{"reason":"suspicious activity"}'

curl -X POST "http://localhost:8080/api/v1/admin/users/<user_id>/logout-all" \
  -H "Authorization: Bearer $ADMIN_TOKEN"
```

Блокировка аккаунта автоматически отзывает все его сессии. Те же данные доступны
в панели `/admin` в карточке «Security & audit».

## Деплой на VPS

Кратко:

```bash
sudo apt update && sudo apt install -y docker.io docker-compose-plugin git
git clone https://github.com/JamikKhidirov/TravelGo.git
cd TravelGo
docker compose up -d --build
```

Затем настройте Nginx/Caddy, TLS и `wss://`. Полная инструкция: [docs/DEPLOYMENT.md](docs/DEPLOYMENT.md).

## Релизы

GitHub Actions создаёт новый релиз с Windows `.exe` **на каждый push в `master`/`main`, на тег `v*` и при ручном запуске `workflow_dispatch`**:

- для ветки — версия `v1.6.0-build.<номер_запуска>`;
- для тега — версия тега (например, `v1.6.0`).

К каждому релизу прикладываются:

- `go-travel-server-windows-amd64.exe` — готовый сервер для Windows x64;
- `go-travel-server-linux-amd64` — бинарник для Linux x64;
- `checksums.txt` — SHA-256 контрольные суммы;
- `RELEASE_NOTES.md` — полное описание релиза (фичи, API, источники, метрики, инструкции запуска, checksums).

Шаблон полного описания релиза: [.github/release-notes.md](.github/release-notes.md).

Скачать последний `.exe`:

[![Download Windows EXE](https://img.shields.io/badge/Download-Windows%20EXE-0078D4?logo=windows&logoColor=white)](https://github.com/JamikKhidirov/TravelGo/releases/latest/download/go-travel-server-windows-amd64.exe)

Локальная сборка Windows `.exe` с версией, коммитом и датой сборки:

```powershell
go build -trimpath -ldflags "-s -w -X main.Version=1.6.0 -X main.Commit=$(git rev-parse --short HEAD) -X main.BuildDate=$(Get-Date -Format o)" -o dist/go-travel-server-windows-amd64.exe ./cmd/server
```

Проверить версию бинарника после запуска: `GET /version` и `GET /health` (поля `version`, `commit`, `build_date`).

## Структура проекта

```text
cmd/server/                 точка входа, версия сборки, Swagger UI, WebSocket, admin panel
internal/adapter/           публичные API (wikivoyage, overpass, countriesnow, worldbank, cityapi) и MSP-агрегаторы
internal/handler/           REST, WebSocket, push, admin, features (favorites/alerts/calendar)
internal/service/           бизнес-логика, синхронизация, избранное, алерты цен, календарь
internal/repository/        PostgreSQL, upsert, пагинация, favorites/price_alerts
internal/model/             доменные модели (включая Favorite, PriceAlert, PriceCalendar)
internal/security/          JWT, PKCE, TOTP (replay-safe), WebAuthn, device fingerprint
internal/middleware/        auth, RBAC/ABAC, rate limit, request ID, security headers
configs/                    конфигурация
api/swagger/                OpenAPI YAML
docs/                       REST, WebSocket, источники, архитектура, VPS, скриншоты (docs/images)
postman/                    Postman collection (включая Favorites, Price Alerts, Calendar)
scripts/                    Wi-Fi доступ, автозапуск, smoke-проверка API (smoke.ps1)
.github/workflows/          CI (тесты, сборка, Docker, exe-артефакт) и Release (релиз .exe)
.github/release-notes.md    шаблон полного описания релиза
```

## Проверка

```bash
go build ./...
go vet ./...
go test ./...
curl http://localhost:8080/health
curl http://localhost:8080/api/v1/sources
curl "http://localhost:8080/api/v1/tickets?page_size=5"
curl "http://localhost:8080/api/v1/hotels?page_size=5"
curl "http://localhost:8080/api/v1/tickets/calendar?month=2027-01&currency=RUB"
curl -X POST http://localhost:8080/api/v1/admin/sync -H "Authorization: Bearer $ADMIN_TOKEN"
```

Полная smoke-проверка всех ключевых групп API (включая фотографии, календарь, избранное и алерты цен):

```powershell
powershell -ExecutionPolicy Bypass -File .\scripts\smoke.ps1
```

## CI/CD

- **CI** (`ci.yml`) — на каждый push/PR: проверка `gofmt`, `go vet`, `go test`, `go build`, сборка Windows `.exe` и загрузка артефакта, Docker build образа.
- **Release** (`release.yml`) — на каждый push в `master`/`main`, тег `v*` и `workflow_dispatch`: тесты, сборка Windows `.exe` и Linux-бинарника с версией/коммитом/датой, SHA-256 checksums, генерация полного `RELEASE_NOTES.md` и публикация GitHub Release.

<div align="center">

<img src="https://capsule-render.vercel.app/api?type=waving&color=0:2c5364,50:203a43,100:0f2027&height=140&section=footer&text=GoTravel&fontSize=38&fontColor=ffffff&animation=fadeIn" alt="footer" />

<sub>GoTravel · Go · PostgreSQL · Redis · WebSocket · Docker · CI/CD</sub>

</div>
