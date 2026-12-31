# GoTravel REST API

Базовый URL:

- локально: `http://localhost:8080`
- Docker: `http://localhost:8080`
-production: `https://your-domain.example`

Все ответы имеют общий конверт:

```json
{
  "success": true,
  "data": {},
  "meta": {},
  "error": ""
}
```

`error` возвращается только при ошибке, `meta` — для пагинации.

## Авторизация

Защищённые эндпоинты принимают JWT access token:

```http
Authorization: Bearer <access_token>
```

Для локальной разработки можно включить fallback через заголовки (`security.allow_header_auth: true`).
По умолчанию он выключен и принудительно отключается в production:

```http
X-User-Id: <uuid>
X-User-Role: user|guide|partner|admin
```

Токен выдаётся при регистрации или логине вместе с refresh-токеном:

```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -H "X-Device-Name: MacBook Pro" \
  -H "X-Device-Platform: web" \
  -d '{
    "email": "user@example.com",
    "password": "password123",
    "first_name": "John",
    "last_name": "Doe",
    "phone": "+1234567890",
    "role": "user"
  }'
```

```json
{
  "success": true,
  "data": {
    "user": { "id": "uuid", "email": "user@example.com", "role": "user" },
    "token": "<access_token>",
    "tokens": {
      "access_token": "<JWT HS256>",
      "refresh_token": "<opaque rotating token>",
      "id_token": "<OIDC ID token>",
      "token_type": "Bearer",
      "expires_in": 1800,
      "session_id": "uuid",
      "device_id": "uuid",
      "scope": "openid profile email"
    }
  }
}
```

Логин:

```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -H "X-Device-Name: iPhone 15" \
  -H "X-Device-Platform: ios" \
  -d '{"email":"user@example.com","password":"password123"}'
```

Если у аккаунта включена MFA, логин возвращает `mfa_required: true` и `mfa_token`.
Завершите вход по TOTP-коду:

```bash
curl -X POST http://localhost:8080/api/v1/auth/login/mfa \
  -H "Content-Type: application/json" \
  -d '{"mfa_token":"<mfa_token>","code":"123456"}'
```

Refresh-токены одноразовые: каждый `/auth/refresh` возвращает новую пару, старый refresh
инвалидируется атомарно по хешу. Access-токен привязан к сессии (`sid`) и перестаёт работать
после revoke-сессии, блокировки пользователя/устройства или `logout-all`.

Защита от подбора: после `security.max_failed_logins` неудачных попыток за
`security.lockout_minutes` логин возвращает `429 Too Many Requests`; заблокированный
аккаунт или устройство — `403 Forbidden`. Все попытки попадают в `auth_events`.

### Роли и RBAC/ABAC

| Роль | Права |
|---|---|
| `user` | свои корзина, заказы, платежи, отзывы, ваучеры |
| `guide` | создаёт/редактирует/удаляет только свои туры (`tours.owner_id`), в списке видит только свои |
| `partner` | видит и меняет статус только назначенных ему заказов (`orders.partner_id`) |
| `admin` | полный доступ к `/api/v1/admin/*`, назначение партнёров на заказ |

Публичная регистрация разрешает только `user`, `guide`, `partner`; `admin` заводится
оператором (SQL/миграция), чтобы нельзя было получить админку через `/auth/register`.

Назначение партнёра на заказ (admin):

```bash
curl -X POST http://localhost:8080/api/v1/admin/orders/$ORDER_ID/partner \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $ADMIN_TOKEN" \
  -d '{"partner_id":"<partner-uuid>"}'
```

## Пагинация

Query-параметры:

| Параметр | Тип | По умолчанию | Ограничение |
|---|---|---|---|
| `page` | int | 1 | >= 1 |
| `page_size` | int | 20 | 1..100 |

Пример:

```bash
curl "http://localhost:8080/api/v1/destinations?page=1&page_size=20"
```

## Эндпоинты

### Health

| Метод | Путь | Описание |
|---|---|---|
| GET | `/health` | Проверка здоровья |
| GET | `/api/v1/health` | Проверка здоровья (versioned) |

### Destinations

| Метод | Путь | Описание |
|---|---|---|
| GET | `/api/v1/destinations` | Список направлений |
| GET | `/api/v1/destinations/search` | Поиск (`q`, `country`, `city`, `min_rating`, `max_price`) |
| GET | `/api/v1/destinations/top` | Топ направлений (`limit`) |
| GET | `/api/v1/destinations/countries` | Список стран |
| GET | `/api/v1/destinations/{id}` | Направление по ID |
| POST | `/api/v1/destinations` | Создать направление |
| PUT | `/api/v1/destinations/{id}` | Обновить направление |
| DELETE | `/api/v1/destinations/{id}` | Удалить направление |

Пример создания:

```bash
curl -X POST http://localhost:8080/api/v1/destinations \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Rome",
    "country": "Italy",
    "city": "Rome",
    "description": "Eternal city",
    "rating": 4.8,
    "price_from": 1200,
    "currency": "USD"
  }'
```

### Tours

| Метод | Путь | Описание |
|---|---|---|
| GET | `/api/v1/tours` | Список туров (`destination_id`, `available`) |
| GET | `/api/v1/tours/search` | Поиск (`q`, цены, длительность) |
| GET | `/api/v1/tours/featured` | Популярные туры (`limit`) |
| GET | `/api/v1/tours/{id}` | Тур по ID |
| POST | `/api/v1/tours` | Создать тур |
| PUT | `/api/v1/tours/{id}` | Обновить тур |
| DELETE | `/api/v1/tours/{id}` | Удалить тур |

```bash
curl -X POST http://localhost:8080/api/v1/tours \
  -H "Content-Type: application/json" \
  -d '{
    "destination_id": "<destination-uuid>",
    "title": "Rome Weekend",
    "description": "3 days in Rome",
    "price": 500,
    "currency": "USD",
    "duration_days": 3,
    "start_date": "2026-12-01T00:00:00Z",
    "end_date": "2026-12-04T00:00:00Z",
    "available": true
  }'
```

### Sources, Events и Sync

| Метод | Путь | Описание |
|---|---|---|
| GET | `/api/v1/sources` | Подключённые источники, их тип, URL и возможности (публичный): `destinations`, `tours`, `tickets`, `hotels` |
| GET | `/api/v1/events` | События (`aggregate`, `aggregate_id`, `limit`) |
| GET | `/api/v1/integrations` | Настроенные внешние REST/gRPC интеграции (публичный) |
| POST | `/api/v1/integrations/{name}/test` | Проверить связь с интеграцией (admin) |
| POST | `/api/v1/sync` | Синхронизация всех источников (admin) |
| POST | `/api/v1/sync/sources/{name}` | Синхронизация одного источника по имени (admin) |
| GET | `/api/v1/sync/jobs` | История синхронизаций (admin) |

`GET /api/v1/sources` не требует авторизации и помогает понять, откуда в каталоге
появляются данные:

```bash
curl http://localhost:8080/api/v1/sources
```

```json
{
  "success": true,
  "data": [
    {
      "name": "countriesnow",
      "kind": "public-api",
      "description": "Страны и столицы из открытого CountriesNow API (без ключа).",
      "url": "https://countriesnow.space/api/v0.1/countries/capital",
      "requires_api_key": false,
      "destinations": true,
      "tours": true,
      "tickets": false,
      "hotels": false
    },
    {
      "name": "ru_hotel_moscow_msp_server",
      "kind": "msp",
      "description": "Синтетический MSP отелей Москвы: фото, удобства, цены в RUB.",
      "requires_api_key": false,
      "destinations": false,
      "tours": false,
      "tickets": false,
      "hotels": true
    }
  ],
  "meta": { "count": 142 }
}
```

`kind` принимает значения `public-api` (реальный HTTP-источник) и `msp`
(локальный агрегатор или внешний MSP через REST/gRPC). В каталоге 142
источника (141 без `mock_msp_server`): 7 публичных API (CityAPI, CountriesNow,
World Bank, CountryJSON, Open Countries, Wikivoyage, OpenStreetMap Overpass),
125 региональных MSP, 8 базовых MSP и 2 внешние интеграции (`rest_demo_msp`,
`grpc_demo_msp`). Полный справочник источников, лимитов и маппинга в БД —
[docs/SOURCES.md](SOURCES.md).

### Публичные данные о турах и поездках

Новые публичные адаптеры не требуют ключей и складывают данные в общий каталог:

- `wikivoyage` (`kind=public-api`) — 40 направлений и 40 городских туров:
  реальные описания, координаты и фото из Wikivoyage API.
- `osm_overpass` (`kind=public-api`) — 10 направлений и 20 туров: реальные
  достопримечательности, музеи, галереи и смотровые площадки из OpenStreetMap
  Overpass API с координатами, адресами и ODbL-атрибуцией.

Оба источника отдают данные через уже существующие публичные эндпоинты
`GET /api/v1/destinations`, `GET /api/v1/destinations/{id}`,
`GET /api/v1/tours`, `GET /api/v1/tours/search`, `GET /api/v1/tours/featured`.
В каждом объекте есть поля `source` (`wikivoyage` / `osm_overpass`) и
`external_id`, по которым можно отфильтровать выдачу на клиенте:

```bash
curl "http://localhost:8080/api/v1/tours/search?q=Moscow"
curl "http://localhost:8080/api/v1/destinations?page_size=100"
curl "http://localhost:8080/api/v1/sources"
```

`POST /api/v1/sync` (и `/api/v1/admin/sync`) требует роль `admin` и возвращает отчёт:

```json
{
  "success": true,
  "data": {
    "started_at": "2026-12-04T20:58:58Z",
    "finished_at": "2026-12-04T20:58:59Z",
    "duration_ms": 1325,
    "records": 6000,
    "failed": 0,
    "sources": [
      {"source": "cityapi_free", "destinations": 97, "tours": 97, "tickets": 0, "hotels": 0, "records": 194, "failed": 0, "duration_ms": 644},
      {"source": "countriesnow", "destinations": 242, "tours": 242, "tickets": 0, "hotels": 0, "records": 484, "failed": 0, "duration_ms": 820},
      {"source": "ru_hotel_moscow_msp_server", "destinations": 0, "tours": 0, "tickets": 0, "hotels": 18, "records": 18, "failed": 0, "duration_ms": 3},
      {"source": "grpc_demo_msp", "destinations": 5, "tours": 6, "tickets": 8, "hotels": 6, "records": 25, "failed": 0, "duration_ms": 12}
    ]
  }
}
```

Статусы:

| Код | Значение |
|---|---|
| `200` | синхронизация выполнена (частичные ошибки видны в `failed`/`sources[].error`) |
| `409` | уже идёт другая синхронизация (фоновая или ручная) |
| `502` | все источники упали, `records = 0` |
| `501` | sync не сконфигурирован |

### Auth

| Метод | Путь | Описание |
|---|---|---|
| POST | `/api/v1/auth/register` | Регистрация (`user`, `guide`, `partner`) |
| POST | `/api/v1/auth/login` | Логин, возвращает токены и сессию |
| POST | `/api/v1/auth/login/mfa` | Завершить логин TOTP-кодом |
| POST | `/api/v1/auth/refresh` | Ротация refresh-токена |
| POST | `/api/v1/auth/logout` | Выйти на текущем устройстве |
| POST | `/api/v1/auth/logout-all` | Выйти на всех устройствах |
| POST | `/api/v1/auth/logout-others` | Выйти на всех, кроме текущей сессии |
| GET | `/api/v1/auth/sessions` | Сессии, устройства, IP, время входа + сводка |
| GET | `/api/v1/auth/sessions/{id}/ips` | История IP конкретной сессии |
| DELETE | `/api/v1/auth/sessions/{id}` | Отозвать конкретную сессию (404 если чужая) |
| GET | `/api/v1/auth/devices` | Агрегированные устройства аккаунта |
| GET | `/api/v1/auth/devices/{id}` | Устройство и его IP-история |
| POST | `/api/v1/auth/devices/{id}/trust` | Пометить устройство доверенным |
| POST | `/api/v1/auth/devices/{id}/block` | Заблокировать устройство и его сессии |
| DELETE | `/api/v1/auth/devices/{id}` | Удалить устройство и отозвать сессии |
| GET | `/api/v1/auth/login-history` | История входов и security-событий |
| GET | `/api/v1/auth/security/summary` | Сводка безопасности аккаунта |
| GET | `/api/v1/auth/me` | Текущий пользователь и `session_id` |
| GET | `/api/v1/auth/profile` | Профиль |
| PUT | `/api/v1/auth/profile` | Обновить профиль |
| POST | `/api/v1/auth/change-password` | Сменить пароль |
| GET | `/api/v1/auth/mfa/status` | Статус MFA |
| POST | `/api/v1/auth/mfa/setup` | Начать подключение TOTP |
| POST | `/api/v1/auth/mfa/enable` | Подтвердить и включить TOTP |
| POST | `/api/v1/auth/mfa/disable` | Отключить TOTP |
| POST | `/api/v1/auth/passkeys/register/begin` | Начать регистрацию passkey |
| POST | `/api/v1/auth/passkeys/register/finish` | Завершить регистрацию passkey |
| GET | `/api/v1/auth/passkeys` | Список passkey |
| DELETE | `/api/v1/auth/passkeys/{id}` | Удалить passkey |
| POST | `/api/v1/auth/passkeys/login/begin` | Начать вход по passkey |
| POST | `/api/v1/auth/passkeys/login/finish` | Завершить вход по passkey |

Смена пароля:

```bash
curl -X POST http://localhost:8080/api/v1/auth/change-password \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"old_password":"password123","new_password":"newpass456"}'
```

### Сессии и устройства

`GET /auth/sessions` отдаёт список устройств и сводку:

```json
{
  "success": true,
  "data": {
    "sessions": [
      {
        "session_id": "uuid",
        "device": "iPhone 15",
        "platform": "ios",
        "ip": "203.0.113.10",
        "user_agent": "Mozilla/5.0 (iPhone; ...)",
        "login_at": "2026-10-27T12:00:07Z",
        "last_seen_at": "2026-10-27T12:05:11Z",
        "expires_at": "2026-11-26T12:00:07Z",
        "is_current": true,
        "is_active": true
      }
    ],
    "summary": {
      "total_sessions": 2,
      "active_sessions": 2,
      "platforms": { "ios": 1, "web": 1 },
      "unique_ips": ["203.0.113.10"],
      "last_login_at": "2026-10-27T12:00:07Z",
      "last_activity_at": "2026-10-27T12:05:11Z",
      "current_session_id": "uuid"
    }
  }
}
```

Название и платформа устройства берутся из заголовков `X-Device-Name` /
`X-Device-Platform`, иначе определяются из `User-Agent`. IP фиксируется при логине и
дополнительно накапливается в `session_ips` при каждом запросе; `last_seen_at`
обновляется не чаще раза в минуту.

`GET /auth/devices` группирует сессии в устройства по fingerprint:

```json
{
  "success": true,
  "data": {
    "devices": [
      {
        "id": "uuid",
        "fingerprint": "9f2c...",
        "name": "iPhone 15",
        "platform": "ios",
        "first_ip": "203.0.113.10",
        "last_ip": "203.0.113.11",
        "login_count": 4,
        "first_seen_at": "2026-10-01T10:00:00Z",
        "last_seen_at": "2026-10-27T12:05:11Z",
        "trusted": true,
        "blocked": false,
        "active_sessions": 1,
        "current": true,
        "ips": ["203.0.113.10", "203.0.113.11"],
        "session_ids": ["uuid"]
      }
    ],
    "total": 1
  }
}
```

История IP конкретной сессии:

```bash
curl http://localhost:8080/api/v1/auth/sessions/$SESSION_ID/ips \
  -H "Authorization: Bearer $TOKEN"
```

Управление устройством:

```bash
curl -X POST http://localhost:8080/api/v1/auth/devices/$DEVICE_ID/trust \
  -H "Content-Type: application/json" -H "Authorization: Bearer $TOKEN" \
  -d '{"trusted":true}'

curl -X POST http://localhost:8080/api/v1/auth/devices/$DEVICE_ID/block \
  -H "Content-Type: application/json" -H "Authorization: Bearer $TOKEN" \
  -d '{"blocked":true}'

curl -X DELETE http://localhost:8080/api/v1/auth/devices/$DEVICE_ID \
  -H "Authorization: Bearer $TOKEN"
```

Выйти на всех устройствах или на всех, кроме текущего:

```bash
curl -X POST http://localhost:8080/api/v1/auth/logout-all \
  -H "Authorization: Bearer $TOKEN"

curl -X POST http://localhost:8080/api/v1/auth/logout-others \
  -H "Authorization: Bearer $TOKEN"
```

### История входов и аудит

Все события аутентификации пишутся в `auth_events`: `register`, `login_success`,
`login_failed`, `login_blocked`, `mfa_required`, `mfa_success`, `mfa_failed`,
`passkey_login`, `oauth_login`, `oauth_code_issued`, `token_refresh`, `refresh_failed`,
`logout`, `logout_all`, `password_changed`, `device_trusted`, `device_blocked`,
`admin_user_blocked` и другие.

```bash
curl "http://localhost:8080/api/v1/auth/login-history?limit=50&offset=0" \
  -H "Authorization: Bearer $TOKEN"
```

Событие содержит `event`, `success`, `reason`, `ip`, `user_agent`, `platform`,
`device_name`, `session_id`, `device_id`, `request_id`, `metadata`, `created_at`.
Неудачные попытки видны владельцу аккаунта и администратору.

Сводка безопасности:

```bash
curl http://localhost:8080/api/v1/auth/security/summary \
  -H "Authorization: Bearer $TOKEN"
```

Возвращает `total_devices`, `trusted_devices`, `blocked_devices`, `active_sessions`,
`unique_ips`, `last_login_at`, `last_failed_login_at`, `successful_logins_24h`,
`failed_logins_24h`, `mfa_enabled`, `passkeys`, `account_blocked`, `recent_events`,
`recent_ips`.

### MFA (TOTP)

`POST /auth/mfa/setup` возвращает `secret` и `otpauth_url` — добавьте его в Google
Authenticator / 1Password / Aegis. Затем подтвердите кодом:

```bash
curl -X POST http://localhost:8080/api/v1/auth/mfa/enable \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"code":"123456"}'
```

Параметры: SHA1, 6 цифр, период 30 секунд, issuer `GoTravel`. Сервер принимает
текущий шаг ±1, но каждый успешно использованный шаг сохраняется в `user_mfa.last_step`,
поэтому повторно отправить тот же код нельзя.

### Passkeys (WebAuthn)

Поток регистрации: `passkeys/register/begin` → нативный WebAuthn API → `passkeys/register/finish`.
Поток входа: `passkeys/login/begin` (email) → `passkeys/login/finish` → токены и новая сессия.
Сервер проверяет challenge, `clientDataJSON.type` и origin; подпись assertion
проверяется на клиенте/платформе — это задокументированное ограничение текущей реализации.

### OAuth2 / OIDC

| Метод | Путь | Описание |
|---|---|---|
| GET/POST | `/api/v1/oauth/authorize` | Выдача authorization code |
| POST | `/api/v1/oauth/token` | Обмен code/refresh на токены |
| GET/POST | `/api/v1/oauth/userinfo` | OIDC claims: `sub`, `email`, `name`, `role` |
| POST | `/api/v1/oauth/revoke` | Отзыв refresh-токена |
| GET | `/api/v1/oauth/jwks` | JWKS (HS256 — пустой набор ключей) |
| GET | `/api/v1/.well-known/openid-configuration` | OIDC discovery |

`GET /oauth/authorize` с браузерным клиентом отвечает `302` на `redirect_uri` с
параметрами `code` и `state`; `POST /oauth/authorize` возвращает JSON. Ответы
`/oauth/token` содержат `scope` и `device_id` и отдаются с `Cache-Control: no-store`.

Мобильные клиенты используют Authorization Code + PKCE (`S256`):

```bash
# 1. code_challenge = base64url(sha256(verifier))
curl -X POST http://localhost:8080/api/v1/oauth/authorize \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{
    "client_id":"gotravel-mobile",
    "redirect_uri":"gotravel://callback",
    "response_type":"code",
    "scope":"openid profile email offline_access",
    "state":"xyz",
    "nonce":"nonce-123",
    "code_challenge":"<challenge>",
    "code_challenge_method":"S256"
  }'

# 2. Обмен кода
curl -X POST http://localhost:8080/api/v1/oauth/token \
  -H "Content-Type: application/json" \
  -d '{
    "grant_type":"authorization_code",
    "code":"<code>",
    "redirect_uri":"gotravel://callback",
    "client_id":"gotravel-mobile",
    "code_verifier":"<verifier>"
  }'
```

Код одноразовый и живёт 5 минут. `id_token` подписан HS256 тем же секретом, что и
access token, поэтому `/oauth/jwks` возвращает пустой набор ключей с пояснением.

### Cart

| Метод | Путь | Описание |
|---|---|---|
| GET | `/api/v1/cart` | Корзина пользователя |
| POST | `/api/v1/cart/add` | Добавить тур |
| PUT | `/api/v1/cart/item/{item_id}` | Изменить количество |
| DELETE | `/api/v1/cart/item/{item_id}` | Удалить позицию |
| POST | `/api/v1/cart/checkout` | Оформить заказ |
| POST | `/api/v1/cart/clear` | Очистить корзину |

```bash
curl -X POST http://localhost:8080/api/v1/cart/add \
  -H "Content-Type: application/json" \
  -H "X-User-Id: $USER_ID" \
  -d '{"tour_id":"<tour-uuid>","quantity":2,"price":500}'
```

### Orders

| Метод | Путь | Описание |
|---|---|---|
| GET | `/api/v1/orders` | Заказы пользователя; для `partner` — только назначенные ему |
| GET | `/api/v1/orders/{id}` | Заказ по ID (с проверкой владельца/партнёра) |
| POST | `/api/v1/orders/{id}/cancel` | Отменить заказ (владелец или admin) |
| PUT | `/api/v1/orders/{id}/status` | Изменить статус (партнёр — только свой заказ) |

### Payments

| Метод | Путь | Описание |
|---|---|---|
| POST | `/api/v1/payments` | Создать платёж |
| GET | `/api/v1/payments/{id}` | Платёж по ID |
| GET | `/api/v1/payments/order/{order_id}` | Платежи по заказу |
| POST | `/api/v1/payments/{id}/confirm` | Подтвердить платёж |

```bash
curl -X POST http://localhost:8080/api/v1/payments \
  -H "Content-Type: application/json" \
  -d '{"order_id":"<order-uuid>","amount":500,"currency":"USD","provider":"stripe"}'
```

### Reviews

| Метод | Путь | Описание |
|---|---|---|
| POST | `/api/v1/reviews` | Добавить отзыв |
| GET | `/api/v1/reviews/tour/{tour_id}` | Отзывы тура |
| DELETE | `/api/v1/reviews/{id}` | Удалить отзыв |

```bash
curl -X POST http://localhost:8080/api/v1/reviews \
  -H "Content-Type: application/json" \
  -H "X-User-Id: $USER_ID" \
  -d '{"tour_id":"<tour-uuid>","rating":5,"comment":"Great tour"}'
```

### Vouchers

| Метод | Путь | Описание |
|---|---|---|
| GET | `/api/v1/vouchers` | Список ваучеров |
| GET | `/api/v1/vouchers/{id}` | Ваучер по ID |
| POST | `/api/v1/vouchers` | Создать ваучер |
| PUT | `/api/v1/vouchers/{id}` | Обновить ваучер |
| DELETE | `/api/v1/vouchers/{id}` | Удалить ваучер |

### Tickets (flights, trains, buses)

Backend acts as an aggregation layer: tickets are collected from several MSP sources (all keyless) and merged into PostgreSQL, then returned to clients from one API. Which sources produce tickets is visible in `GET /api/v1/sources` and described in [docs/SOURCES.md](SOURCES.md).

| Метод | Путь | Описание |
|---|---|---|
| GET | `/api/v1/tickets` | Список билетов (`type`, `origin`, `destination`, `from`, `source`, `currency`, `country`, `origin_country`, `destination_country`, `carrier`, `class`, `q`, `sort`, `lang`) |
| GET | `/api/v1/tickets/search` | Поиск (`q`, `type` + все фильтры `/tickets`; по умолчанию сортировка по цене) |
| GET | `/api/v1/tickets/russian` | Билеты, вылетающие/прибывающие в Россию (`Россия`/`Russia`); поддерживает `type`, `origin`, `destination`, `from`, `q`, `source`, `currency`, `country`, `origin_country`, `destination_country`, `carrier`, `class`, `sort`, `lang` |
| GET | `/api/v1/tickets/{id}` | Билет по ID (необязательный `lang=ru|en`) |
| GET | `/api/v1/cities/{city}/packages` | Пакеты по городу: destinations + tours + vouchers + tickets (необязательный `lang`) |
| GET | `/api/v1/translate` | Перевод термина RU↔EN: `text` (обязательно), `to`/`lang` (`ru`/`en`, по умолчанию `en`), `kind` (`city`/`country`/`carrier`/`class`) |
| POST | `/api/v1/translate` | Массовый перевод до 200 терминов: `{"texts":["Москва","РЖД"],"to":"en"}` |

Существующие параметры и их поведение не изменились: без новых параметров
`/tickets` по-прежнему сортирует по `departure_at ASC`, `/tickets/search` — по
цене, а поля билета остаются в исходном виде. `sort`: `price_asc`,
`price_desc`, `departure_asc`, `departure_desc`, `duration_asc`,
`duration_desc`. `source` — точное имя источника (например,
`ru_rail_msp_server`, `ru_air_msp_server`, `ru_bus_msp_server`,
`charter_air_msp_server`, `lowcost_air_msp_server`).

#### Двуязычный поиск

Фильтры `origin`, `destination`, `country`, `origin_country`,
`destination_country`, `carrier`, `class`, `q`, а также `q`/`country`/`city`
в `/destinations/search` и `/tours/search` понимают и русские, и английские
названия: `origin=Moscow` находит билеты, сохранённые как `Москва`, а
`country=Russia` — записи с `Россия`. Для неизвестных слов используется
исходное значение, поэтому поведение старых запросов не меняется. То же
работает для `/cities/{city}/packages` (`Moscow` и `Москва` возвращают одни и
те же пакеты).

#### Пересадочные варианты (transfer fallback)

Если в запросе `/tickets`, `/tickets/search` или `/tickets/russian` указаны и
`origin`, и `destination`, API подбирает маршруты из двух плеч через промежуточный
хаб (время ожидания от 15 минут до 72 часов, валюта плеч совпадает). Ответ
остаётся массивом билетов в прежнем контракте, плюс аддитивные поля `transfers` и
`segments` (у обычных прямых билетов они отсутствуют). Если задан `type=train`,
сначала ищутся полностью поездные варианты, а при их отсутствии — смешанные, где
хотя бы одно плечо поезд. Без `type` варианты разных видов транспорта чередуются,
чтобы на первой странице были и поезда, и самолёты/автобусы. Прямые билеты,
если они есть, всегда идут первыми в прежнем порядке, а пересадочные варианты
добавляются после них (например, для Москвы → Махачкалы сначала вернутся прямые
рейсы, затем поезда и смешанные маршруты через Ростов-на-Дону, Грозный и другие
хабы). `meta.total` учитывает и прямые, и пересадочные варианты.

```json
{
  "id": "uuid",
  "type": "train",
  "provider": "gotravel_connections",
  "origin_city": "Москва",
  "destination_city": "Махачкала",
  "price": 5200.5,
  "currency": "RUB",
  "carrier": "РЖД + РЖД",
  "number": "КАВ-101 + КАВ-112",
  "transfers": 1,
  "segments": [
    {"ticket_id": "uuid-1", "type": "train", "origin_city": "Москва", "destination_city": "Грозный", "departure_at": "...", "arrival_at": "...", "price": 2600.25, "currency": "RUB", "carrier": "РЖД", "number": "КАВ-101", "class": "купе", "layover_minutes": 0},
    {"ticket_id": "uuid-2", "type": "train", "origin_city": "Грозный", "destination_city": "Махачкала", "departure_at": "...", "arrival_at": "...", "price": 2600.25, "currency": "RUB", "carrier": "РЖД", "number": "КАВ-112", "class": "купе", "layover_minutes": 95}
  ]
}
```

Каждый билет в ответах содержит дополнительное поле `translations` с двумя
языками (`ru` и `en`); при `lang=en` или `lang=ru` основные поля
(`origin_city`, `origin_country`, `destination_city`, `destination_country`,
`carrier`, `class`) заменяются локализованными значениями:

```json
{
  "origin_city": "Москва",
  "destination_city": "Санкт-Петербург",
  "carrier": "РЖД",
  "class": "купе",
  "translations": {
    "ru": {"origin_city": "Москва", "origin_country": "Россия", "destination_city": "Санкт-Петербург", "destination_country": "Россия", "carrier": "РЖД", "class": "купе"},
    "en": {"origin_city": "Moscow", "origin_country": "Russia", "destination_city": "Saint Petersburg", "destination_country": "Russia", "carrier": "Russian Railways", "class": "coupe"}
  }
}
```

Примеры:

```bash
curl "http://localhost:8080/api/v1/tickets?type=flight&origin=Moscow&destination=Istanbul"
curl "http://localhost:8080/api/v1/tickets?type=train&page=1&page_size=20"
curl "http://localhost:8080/api/v1/tickets?origin=Moscow&destination=Makhachkala&type=train&lang=en"
curl "http://localhost:8080/api/v1/tickets?origin=Moscow&destination=Derbent&page_size=10"
curl "http://localhost:8080/api/v1/tickets/search?origin=Moscow&destination=Makhachkala"
curl "http://localhost:8080/api/v1/tickets/search?q=Paris"
curl "http://localhost:8080/api/v1/tickets/russian?page_size=20"
curl "http://localhost:8080/api/v1/destinations/search?q=Sochi&country=Russia"
curl "http://localhost:8080/api/v1/tours/search?q=Moscow"
curl "http://localhost:8080/api/v1/tours?page_size=50"
curl "http://localhost:8080/api/v1/tickets?source=ru_rail_msp_server&currency=RUB&sort=price_asc"
curl "http://localhost:8080/api/v1/tickets/russian?source=ru_air_msp_server&lang=en&page_size=10"
curl "http://localhost:8080/api/v1/tickets?country=%D0%A0%D0%BE%D1%81%D1%81%D0%B8%D1%8F&carrier=%D0%A0%D0%96%D0%94"
curl "http://localhost:8080/api/v1/translate?text=%D0%9C%D0%BE%D1%81%D0%BA%D0%B2%D0%B0&to=en"
curl -X POST http://localhost:8080/api/v1/translate -H "Content-Type: application/json" \
  -d '{"texts":["Москва","Санкт-Петербург","РЖД","купе"],"to":"en"}'
curl "http://localhost:8080/api/v1/cities/Moscow/packages?lang=en"
```

Типы билетов: `flight`, `train`, `bus`. Ошибки валидации (`from` не RFC3339,
неизвестный `sort`, `lang` не `ru`/`en`, пустой `text` в `/translate`)
возвращают `400`.

Каждый билет (включая пересадочные сегменты) дополнительно содержит `image_url`
и `photos` — галерею изображений маршрута.

### Hotels (отели и фотографии)

20 отельных MSP-серверов (15 российских, 5 международных) и внешние демо-интеграции
поставляют отели с фотографиями. Все эндпоинты публичные, ответ — стандартный
конверт `{success, data, meta}`.

| Метод | Путь | Описание |
|---|---|---|
| GET | `/api/v1/hotels` | Список и фильтрация отелей |
| GET | `/api/v1/hotels/search` | Алиас `/api/v1/hotels` |
| GET | `/api/v1/hotels/{id}` | Отель по UUID |
| GET | `/api/v1/cities/{city}/hotels` | Отели города (RU/EN название, `limit` до 100) |

Фильтры `/api/v1/hotels`: `city`, `country`, `q` (билингвально RU/EN),
`source`, `min_stars` (1–5), `min_rating`, `max_price`, `sort`
(`price_asc`, `price_desc`, `rating_desc`, `stars_desc`; по умолчанию
`rating_desc`), `page`, `page_size`. Неизвестные значения `sort` игнорируются и
используется сортировка по умолчанию. `GET /api/v1/cities/{city}/packages`
дополнительно содержит ключ `hotels`.

```json
{
  "success": true,
  "data": [
    {
      "id": "uuid",
      "name": "Отель «Москва Сити»",
      "city": "Москва",
      "country": "Россия",
      "address": "Москва, ул. Тверская, 7",
      "stars": 5,
      "rating": 4.8,
      "price_per_night": 9800,
      "currency": "RUB",
      "description": "...",
      "image_url": "https://picsum.photos/seed/.../800/600",
      "photos": ["https://picsum.photos/seed/.../800/600", "..."],
      "amenities": ["Wi-Fi", "Завтрак", "Спа"],
      "source": "ru_hotel_moscow_msp_server",
      "external_id": "ru_hotel_moscow_msp_server:hotel:0"
    }
  ],
  "meta": { "page": 1, "page_size": 20, "total": 18, "total_pages": 1 }
}
```

```bash
curl "http://localhost:8080/api/v1/hotels?city=Москва&min_stars=4&sort=price_asc"
curl "http://localhost:8080/api/v1/hotels/search?q=Sochi&max_price=15000"
curl "http://localhost:8080/api/v1/hotels?country=Turkey&min_rating=4.5"
curl "http://localhost:8080/api/v1/hotels?source=rest_demo_msp"
curl "http://localhost:8080/api/v1/cities/Moscow/hotels?limit=10"
```

`image_url` — обложка, `photos` — галерея (у отелей 5 изображений,
`photos[0] == image_url`).

### Внешние интеграции (REST и gRPC)

| Метод | Путь | Доступ | Описание |
|---|---|---|---|
| GET | `/api/v1/integrations` | публичный | Список коннекторов: `name`, `protocol` (`rest`/`grpc`), `url`, `enabled`, `api_key_configured`, `capabilities` |
| POST | `/api/v1/integrations/{name}/test` | admin | Ping: REST `GET /health` или gRPC `grpc.health.v1.Health/Check` (fallback на каталог) |
| POST | `/api/v1/sync/sources/{name}` | admin | Синхронизация одного источника по имени (включая внешние интеграции) |

```json
{
  "success": true,
  "data": [
    {"name": "rest_demo_msp", "protocol": "rest", "url": "http://127.0.0.1:9091", "enabled": true, "api_key_configured": false, "capabilities": ["destinations", "tours", "tickets", "hotels"]},
    {"name": "grpc_demo_msp", "protocol": "grpc", "url": "127.0.0.1:9090", "enabled": true, "api_key_configured": false, "capabilities": ["destinations", "tours", "tickets", "hotels"]}
  ],
  "meta": {"count": 2}
}
```

```bash
curl http://localhost:8080/api/v1/integrations
curl -X POST http://localhost:8080/api/v1/integrations/grpc_demo_msp/test \
  -H "Authorization: Bearer <admin-token>"
curl -X POST http://localhost:8080/api/v1/sync/sources/rest_demo_msp \
  -H "Authorization: Bearer <admin-token>"
```

Коды `POST /integrations/{name}/test`: `200` — источник доступен (`{"name":...,"status":"ok"}`),
`404` — источник не найден, `409` — выключен, `502` — ping не прошёл.
Конфигурация и контракты REST/gRPC описаны в
[docs/SOURCES.md](SOURCES.md#внешние-интеграции-rest-и-grpc).

### Календарь низких цен

Публичный эндпоинт возвращает минимальную цену билета по каждому дню вылета.
Данные группируются по UTC-дате и валюте; поддерживаются те же фильтры, что и у
`GET /api/v1/tickets` (`type`, `origin`, `destination`, `source`, `currency`,
`country`, `origin_country`, `destination_country`, `carrier`, `class`, `q`), с
билингвальным поиском городов и стран.

| Метод | Путь | Доступ | Описание |
|---|---|---|---|
| GET | `/api/v1/tickets/calendar` | публичный | Минимальная цена по дням за месяц или диапазон дат |

Параметры периода:

- `month=YYYY-MM` — месяц (по умолчанию текущий месяц); игнорируется, если заданы `from`/`to`;
- `from` и `to` — пара дат `YYYY-MM-DD` (включительно), обязательны вместе, диапазон не более 62 дней.

```bash
curl "http://localhost:8080/api/v1/tickets/calendar?month=2027-01&currency=RUB"
curl "http://localhost:8080/api/v1/tickets/calendar?from=2027-01-01&to=2027-01-07&origin=Moscow&destination=Sochi&type=flight"
```

Пример ответа:

```json
{
  "success": true,
  "data": {
    "origin": "Moscow",
    "destination": "Sochi",
    "month": "2027-01",
    "from": "2027-01-01",
    "to": "2027-01-31",
    "currency": "RUB",
    "days": [
      { "date": "2027-01-03", "min_price": 272.31, "currency": "RUB", "offers": 141 }
    ],
    "total_offers": 1042,
    "cheapest": { "date": "2027-01-03", "min_price": 272.31, "currency": "RUB", "offers": 141 }
  }
}
```

Если в выборке несколько валют, поле `cheapest` не заполняется. Некорректный
`month`/`from`/`to`, неизвестный `type` или `sort` возвращают `400`.

### Избранное

Все эндпоинты требуют Bearer-токен. Поддерживаются сущности `ticket`, `hotel`,
`tour`, `destination`. Добавление идемпотентно: `201` — создано, `200` — уже в
избранном. В ответе есть снимки каталога: `name`, `image_url`, `price`,
`currency` и `entity` (полный объект сущности).

| Метод | Путь | Описание |
|---|---|---|
| GET | `/api/v1/favorites` | Список избранного (фильтр `entity_type`) |
| POST | `/api/v1/favorites` | Добавить `{entity_type, entity_id}` |
| DELETE | `/api/v1/favorites/{id}` | Удалить по ID записи избранного |
| DELETE | `/api/v1/favorites/entity/{entity_type}/{entity_id}` | Удалить по типу и ID сущности |

```bash
curl -X POST http://localhost:8080/api/v1/favorites \
  -H "Content-Type: application/json" -H "Authorization: Bearer $TOKEN" \
  -d '{"entity_type":"hotel","entity_id":"<hotel-uuid>"}'

curl "http://localhost:8080/api/v1/favorites?entity_type=hotel" \
  -H "Authorization: Bearer $TOKEN"

curl -X DELETE "http://localhost:8080/api/v1/favorites/entity/hotel/<hotel-uuid>" \
  -H "Authorization: Bearer $TOKEN"
```

Пример элемента списка:

```json
{
  "id": "uuid",
  "user_id": "uuid",
  "entity_type": "hotel",
  "entity_id": "uuid",
  "created_at": "2026-12-30T12:00:00Z",
  "name": "Отель «Москва Сити»",
  "image_url": "https://picsum.photos/seed/.../800/600",
  "price": 9800,
  "currency": "RUB",
  "entity": { "id": "uuid", "photos": ["...", "..."] }
}
```

Ошибки: `400` — неверный `entity_type`/UUID, `401` — нет авторизации,
`404` — сущность или запись избранного не найдена.

### Отслеживание цен (price alerts)

Пользователь создаёт алерт на маршрут (`kind=ticket`) или город отелей
(`kind=hotel`). Сервер хранит текущую минимальную цену и при достижении
`target_price` (или любом снижении, если `target_price=0`) отправляет push
через `PushService`. Фоновый воркер проверяет активные алерты раз в
`PRICE_ALERT_INTERVAL` (по умолчанию `5m`, первый проход через ~45 секунд после
старта). Все эндпоинты требуют Bearer-токен.

| Метод | Путь | Описание |
|---|---|---|
| GET | `/api/v1/price-alerts` | Список алертов (фильтр `kind=ticket|hotel`) |
| POST | `/api/v1/price-alerts` | Создать алерт (текущая минимальная цена сохраняется как baseline) |
| GET | `/api/v1/price-alerts/{id}` | Получить алерт |
| PATCH | `/api/v1/price-alerts/{id}` | Изменить `active`, `target_price`, `currency` |
| DELETE | `/api/v1/price-alerts/{id}` | Удалить алерт |
| POST | `/api/v1/price-alerts/{id}/check` | Проверить алерт сразу (с push при срабатывании) |
| POST | `/api/v1/admin/price-alerts/check` | Admin: проверить все активные алерты, вернуть сводку |

```bash
curl -X POST http://localhost:8080/api/v1/price-alerts \
  -H "Content-Type: application/json" -H "Authorization: Bearer $TOKEN" \
  -d '{"kind":"ticket","origin_city":"Moscow","destination_city":"Sochi","type":"flight","currency":"RUB","target_price":5000}'

curl -X POST http://localhost:8080/api/v1/price-alerts \
  -H "Content-Type: application/json" -H "Authorization: Bearer $TOKEN" \
  -d '{"kind":"hotel","city":"Moscow","country":"Russia","currency":"RUB","target_price":0}'

curl -X PATCH http://localhost:8080/api/v1/price-alerts/<alert-uuid> \
  -H "Content-Type: application/json" -H "Authorization: Bearer $TOKEN" \
  -d '{"active":true,"target_price":4500}'

curl -X POST http://localhost:8080/api/v1/price-alerts/<alert-uuid>/check \
  -H "Authorization: Bearer $TOKEN"
```

Поля алерта: `kind` (`ticket`/`hotel`), `origin_city`, `destination_city`,
`city`, `country`, `type` (`flight`/`train`/`bus`), `currency` (по умолчанию
`RUB`), `target_price` (>= 0), `active`, `last_price`, `last_checked_at`,
`last_notified_at`, `last_notified_price`. Ответ проверки:

```json
{
  "success": true,
  "data": {
    "alert": { "id": "uuid", "kind": "ticket", "last_price": 2213.82, "currency": "RUB" },
    "current_price": 2213.82,
    "triggered": true,
    "notified": true,
    "message": "target price reached"
  }
}
```

Ошибки: `400` — ошибка валидации, `401` — нет авторизации, `403` — админский
эндпоинт вызван не админом, `404` — алерт не найден или принадлежит другому
пользователю. При изменении `target_price`/`currency` или повторной активации
алерта маркер уведомления сбрасывается, чтобы новое условие могло сработать
снова.

### Devices и push-уведомления

Регистрация устройства iOS/Android (FCM/APNs token):

```bash
curl -X POST http://localhost:8080/api/v1/devices/register \
  -H "Content-Type: application/json" \
  -H "X-User-Id: $USER_ID" \
  -d '{"platform":"android","token":"fcm-token","app_version":"1.0.0"}'
```

| Метод | Путь | Описание |
|---|---|---|
| POST | `/api/v1/devices/register` | Зарегистрировать iOS/Android/Web токен |
| GET | `/api/v1/devices` | Устройства пользователя |
| DELETE | `/api/v1/devices/{token}` | Отключить устройство |
| POST | `/api/v1/admin/push` | Отправить push одному пользователю или всем |
| GET | `/api/v1/admin/push` | История push-уведомлений |
| GET | `/api/v1/admin/push/provider` | Активный провайдер (`fcm` или `log`) |

Отправка push:

```bash
curl -X POST http://localhost:8080/api/v1/admin/push \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": "<uuid or empty for all>",
    "platform": "android",
    "title": "GoTravel",
    "body": "New tours available",
    "data": {"screen": "tours"}
  }'
```

Если задан `FCM_SERVER_KEY`, используется Firebase Cloud Messaging (Android и iOS). Без ключа работает `log`-провайдер — уведомления пишутся в лог, что удобно для разработки.

Админ-панель: [http://localhost:8080/admin](http://localhost:8080/admin)

### Admin

| Метод | Путь | Описание |
|---|---|---|
| GET | `/api/v1/admin/stats` | Статистика |
| GET | `/api/v1/admin/users` | Пользователи |
| GET | `/api/v1/admin/orders` | Все заказы |
| POST | `/api/v1/admin/orders/{id}/status` | Статус заказа |
| POST | `/api/v1/admin/orders/{id}/partner` | Назначить партнёра на заказ |
| POST | `/api/v1/admin/destinations` | Создать направление |
| POST | `/api/v1/admin/tours` | Создать тур |
| POST | `/api/v1/admin/vouchers` | Создать ваучер |
| POST | `/api/v1/admin/tickets` | Создать билет |
| POST | `/api/v1/admin/push` | Отправить push |
| POST | `/api/v1/admin/price-alerts/check` | Проверить все активные алерты цен |
| POST | `/api/v1/admin/sync` | Запустить синхронизацию |
| GET | `/api/v1/admin/sync-jobs` | История синхронизаций |
| GET | `/api/v1/admin/security/events` | Глобальный аудит с фильтрами |
| GET | `/api/v1/admin/security/stats` | Статистика безопасности |
| GET | `/api/v1/admin/sessions` | Все сессии |
| GET | `/api/v1/admin/users/{id}/sessions` | Сессии пользователя |
| GET | `/api/v1/admin/users/{id}/devices` | Устройства пользователя |
| GET | `/api/v1/admin/users/{id}/events` | События пользователя |
| POST | `/api/v1/admin/users/{id}/block` | Заблокировать пользователя |
| POST | `/api/v1/admin/users/{id}/unblock` | Разблокировать пользователя |
| POST | `/api/v1/admin/users/{id}/logout-all` | Отозвать все сессии пользователя |

Фильтры `/admin/security/events`: `user_id`, `email`, `event`, `ip`, `success`,
`from`, `to` (RFC3339 или `YYYY-MM-DD`), `limit` (<=500), `offset`.
`/admin/security/stats?hours=24` возвращает счётчики, топ IP/устройств и разбивку по дням.

## Swagger, Postman и WebSocket

- Swagger UI: [http://localhost:8080/swagger/index.html](http://localhost:8080/swagger/index.html)
- OpenAPI YAML: [api/swagger/swagger.yaml](../api/swagger/swagger.yaml)
- Postman collection: [postman/go-travel.postman_collection.json](../postman/go-travel.postman_collection.json)
- WebSocket-протокол: [docs/WEBSOCKET.md](WEBSOCKET.md) — подключение, типы сообщений, presence, лимиты и примеры.
- Источники данных: [docs/SOURCES.md](SOURCES.md) — что и откуда тянется, без API-ключей.

## Коды ответов

| Код | Значение |
|---|---|
| 200 | OK |
| 201 | Created |
| 400 | Некорректные параметры |
| 401 | Неверные credentials |
| 403 | Недостаточно прав / аккаунт или устройство заблокированы |
| 404 | Не найдено |
| 409 | Синхронизация уже выполняется |
| 429 | Превышен rate limit или lockout после неудачных входов |
| 500 | Внутренняя ошибка |
| 501 | Функция не сконфигурирована (например, sync) |
| 502 | Все источники синхронизации недоступны |
