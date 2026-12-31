package main

const swaggerSpec = `openapi: 3.0.3
info:
  title: GoTravel API
  description: |
    Travel service in Go. Aggregates destinations, tours and tickets from
    several sources, stores data in PostgreSQL, caches in Redis, streams
    realtime geolocation over WebSocket and exposes REST endpoints.

    Public API sources require no keys (CityAPI, CountriesNow, World Bank,
    CountryJSON, Open Countries, Wikivoyage, OpenStreetMap Overpass).
    Wikivoyage provides real city-guide extracts, coordinates and photos for
    40 cities (40 destinations + 40 self-guided tours); OpenStreetMap Overpass
    provides real named museums, galleries, attractions and viewpoints in
    10 cities (10 destinations + 20 tours, ODbL). Both are served through the
    regular public /api/v1/destinations and /api/v1/tours endpoints and are
    listed by GET /api/v1/sources. Wikivoyage/Overpass prices, ratings and
    start dates are deterministic catalogue estimates, while titles,
    descriptions, coordinates and photos are real source data.
    Additional MSP aggregators generate offers locally, so the demo works
    offline too: 125 regional servers, including Russian rail/air/bus tickets
    by region (ru_*_msp_server, RUB), regional Russian tour offers (resorts,
    Golden Ring, Baikal, Altai, Karelia, Caucasus, SPA, river cruises, winter,
    Siberia, Far East, Ural, Volga, Northwest, Center, CIS, hotels,
    sanatoriums, children/family, weekend, gastronomy, eco, active, culture
    and international tours), international transport (cis_rail, intl_rail,
    intl_bus, lowcost_air, charter_air, premium_air), 30 additional railway
    and air servers (15 rail + 15 air) and 20 hotel servers (15 Russian +
    5 international) that return bookable hotels with photo galleries.
    Every ticket and hotel also carries image_url and photos. External MSP/API
    servers are integrated over REST and gRPC (bundled rest_demo_msp and
    grpc_demo_msp connectors; real partners are configured under
    integrations.connectors), plus the base MSP servers (mock, msp2, flight,
    rail, bus, hotel, cruise, excursion): 142 sources total (141 without
    mock). Catalog sources and capabilities: GET /api/v1/sources. External
    connectors: GET /api/v1/integrations.

    Tickets support RU/EN translation: every ticket response includes a
    "translations" object with "ru" and "en" views, and the optional
    lang=ru|en query parameter localizes the main fields. Without lang the
    stored fields are returned unchanged (backwards compatible). Use
    GET /api/v1/translate or POST /api/v1/translate to translate individual
    terms (cities, countries, carriers, classes). Ticket, destination and
    tour search filters are bilingual: "Moscow" also matches records stored
    as "Москва" (and vice versa). For origin -> destination ticket queries
    the API also builds transfer itineraries through intermediate hubs and
    returns them in the same Ticket shape with additive "transfers" and
    "segments" fields. Direct tickets stay first in their original order;
    transfer options are appended after them (or returned alone when there
    are no direct tickets). With type=train it prefers train connections,
    otherwise it mixes available modes.

    User features (all additive): favorites for tickets/hotels/tours/destinations
    (GET/POST /api/v1/favorites, DELETE /api/v1/favorites/{id},
    DELETE /api/v1/favorites/entity/{entity_type}/{entity_id}), price alerts
    for ticket routes and hotel cities (GET/POST /api/v1/price-alerts,
    GET/PATCH/DELETE /api/v1/price-alerts/{id},
    POST /api/v1/price-alerts/{id}/check) with push notifications evaluated by
    a background worker, and a ticket price calendar
    (GET /api/v1/tickets/calendar?month=YYYY-MM or from/to dates) returning
    the cheapest offer per departure day.

    WebSocket: connect to /ws?room=global&user_id=<uuid>&name=<name>. See
    docs/WEBSOCKET.md for the full message protocol.
  version: 1.6.0
servers:
  - url: http://localhost:8080
    description: Local Docker
  - url: http://192.168.31.15:8080
    description: LAN (same Wi-Fi network, replace with your host IP)
  - url: http://travel-app:8080
    description: Docker network
tags:
  - name: health
  - name: destinations
  - name: tours
  - name: events
  - name: sources
  - name: sync
  - name: auth
  - name: sessions
  - name: security
  - name: mfa
  - name: passkeys
  - name: oauth
  - name: cart
  - name: orders
  - name: payments
  - name: reviews
  - name: vouchers
  - name: tickets
  - name: hotels
  - name: integrations
  - name: translate
  - name: favorites
  - name: price-alerts
  - name: push
  - name: admin
  - name: realtime
components:
  securitySchemes:
    bearerAuth:
      type: http
      scheme: bearer
    userHeader:
      type: apiKey
      in: header
      name: X-User-Id
  parameters:
    Page:
      name: page
      in: query
      schema: { type: integer, minimum: 1, default: 1 }
    PageSize:
      name: page_size
      in: query
      schema: { type: integer, minimum: 1, maximum: 100, default: 20 }
    IdPath:
      name: id
      in: path
      required: true
      schema: { type: string, format: uuid }
    ItemIdPath:
      name: item_id
      in: path
      required: true
      schema: { type: string, format: uuid }
    OrderIdPath:
      name: order_id
      in: path
      required: true
      schema: { type: string, format: uuid }
    TourIdPath:
      name: tour_id
      in: path
      required: true
      schema: { type: string, format: uuid }
    Lang:
      name: lang
      in: query
      required: false
      description: Localize ticket fields to the requested language. Omit to keep stored values untouched (translations object is still returned).
      schema: { type: string, enum: [ru, en] }
    TicketSort:
      name: sort
      in: query
      required: false
      description: Result ordering. Default for GET /tickets is departure_asc; for /tickets/search it is price_asc.
      schema: { type: string, enum: [price_asc, price_desc, departure_asc, departure_desc, duration_asc, duration_desc] }
  schemas:
    Response:
      type: object
      properties:
        success: { type: boolean }
        data: { type: object }
        error: { type: string }
        meta: { type: object }
    RegisterRequest:
      type: object
      required: [email, password, first_name, last_name]
      properties:
        email: { type: string, format: email, example: user@example.com }
        password: { type: string, minLength: 6, example: password123 }
        first_name: { type: string, example: John }
        last_name: { type: string, example: Doe }
        phone: { type: string, example: "+1234567890" }
        role: { type: string, enum: [user, guide, partner], default: user, description: Admin accounts are provisioned by the operator }
    LoginRequest:
      type: object
      required: [email, password]
      properties:
        email: { type: string, format: email, example: user@example.com }
        password: { type: string, example: password123 }
    TokenPair:
      type: object
      properties:
        access_token: { type: string, description: HS256 JWT access token }
        token: { type: string, description: Legacy alias of access_token }
        refresh_token: { type: string, description: Opaque rotating refresh token }
        id_token: { type: string, description: OIDC ID token (HS256) }
        token_type: { type: string, example: Bearer }
        expires_in: { type: integer, example: 1800 }
        session_id: { type: string, format: uuid }
    AuthResponse:
      type: object
      properties:
        user:
          $ref: '#/components/schemas/User'
        token:
          type: string
          description: Legacy alias of tokens.access_token
          example: eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...
        tokens:
          $ref: '#/components/schemas/TokenPair'
    MFALoginRequest:
      type: object
      required: [mfa_token, code]
      properties:
        mfa_token: { type: string, description: Short-lived token returned by /auth/login when MFA is enabled }
        code: { type: string, minLength: 6, maxLength: 6, example: "123456" }
    MFARequiredResponse:
      type: object
      properties:
        mfa_required: { type: boolean, example: true }
        mfa_token: { type: string }
        user_id: { type: string, format: uuid }
    MFAVerifyRequest:
      type: object
      required: [code]
      properties:
        code: { type: string, minLength: 6, maxLength: 6, example: "123456" }
    MFASetupResponse:
      type: object
      properties:
        secret: { type: string, example: JBSWY3DPEHPK3PXP }
        otpauth_url: { type: string, example: "otpauth://totp/GoTravel:user@example.com?secret=...&issuer=GoTravel" }
        issuer: { type: string, example: GoTravel }
        digits: { type: integer, example: 6 }
        period: { type: integer, example: 30 }
        algorithm: { type: string, example: SHA1 }
    SessionInfo:
      type: object
      properties:
        id: { type: string, format: uuid }
        session_id: { type: string, format: uuid }
        device: { type: string, example: iPhone 15 }
        device_name: { type: string }
        platform: { type: string, enum: [ios, android, web] }
        ip: { type: string, example: 203.0.113.10 }
        user_agent: { type: string }
        login_at: { type: string, format: date-time }
        last_seen_at: { type: string, format: date-time }
        expires_at: { type: string, format: date-time }
        revoked_at: { type: string, format: date-time, nullable: true }
        is_current: { type: boolean }
        is_active: { type: boolean }
    SessionsResponse:
      type: object
      properties:
        sessions:
          type: array
          items: { $ref: '#/components/schemas/SessionInfo' }
        summary:
          type: object
          properties:
            total_sessions: { type: integer }
            active_sessions: { type: integer }
            platforms: { type: object, additionalProperties: { type: integer } }
            unique_ips: { type: array, items: { type: string } }
            last_login_at: { type: string, format: date-time }
            last_activity_at: { type: string, format: date-time }
            current_session_id: { type: string, format: uuid }
    PasskeyRegistrationFinishRequest:
      type: object
      required: [credential_id, challenge_token]
      properties:
        credential_id: { type: string, description: Base64url credential ID }
        client_data_json: { type: string, description: Base64url clientDataJSON }
        attestation_object: { type: string }
        transports: { type: string, example: internal }
        challenge_token: { type: string, description: Token from passkeys/register/begin }
    PasskeyLoginFinishRequest:
      type: object
      required: [credential_id, challenge_token]
      properties:
        credential_id: { type: string }
        client_data_json: { type: string }
        challenge_token: { type: string }
    OAuthAuthorizeRequest:
      type: object
      required: [client_id, redirect_uri, code_challenge]
      properties:
        response_type: { type: string, enum: [code], default: code }
        client_id: { type: string, example: gotravel-mobile }
        redirect_uri: { type: string, example: "gotravel://callback" }
        scope: { type: string, example: "openid profile email offline_access" }
        state: { type: string }
        code_challenge: { type: string, description: Base64url SHA-256 of the PKCE verifier }
        code_challenge_method: { type: string, enum: [S256], default: S256 }
        nonce: { type: string }
        email: { type: string, description: Optional when a Bearer token is supplied }
        password: { type: string }
    OAuthTokenRequest:
      type: object
      required: [grant_type]
      properties:
        grant_type: { type: string, enum: [authorization_code, refresh_token] }
        code: { type: string }
        redirect_uri: { type: string }
        client_id: { type: string }
        code_verifier: { type: string }
        refresh_token: { type: string }
    ChangePasswordRequest:
      type: object
      required: [old_password, new_password]
      properties:
        old_password: { type: string, example: password123 }
        new_password: { type: string, minLength: 6, example: newpass456 }
    UpdateProfileRequest:
      type: object
      properties:
        first_name: { type: string, example: John }
        last_name: { type: string, example: Doe }
        phone: { type: string, example: "+1234567890" }
    User:
      type: object
      properties:
        id: { type: string, format: uuid }
        email: { type: string, format: email }
        first_name: { type: string }
        last_name: { type: string }
        phone: { type: string }
        role: { type: string, enum: [user, admin] }
        created_at: { type: string, format: date-time }
        updated_at: { type: string, format: date-time }
    Destination:
      type: object
      required: [name, country, city]
      properties:
        id: { type: string, format: uuid, readOnly: true }
        name: { type: string, example: Rome }
        country: { type: string, example: Italy }
        city: { type: string, example: Rome }
        description: { type: string }
        image_url: { type: string }
        rating: { type: number, format: float, example: 4.8 }
        price_from: { type: number, format: float, example: 1200 }
        currency: { type: string, example: USD }
        source: { type: string, readOnly: true }
        external_id: { type: string, readOnly: true }
        created_at: { type: string, format: date-time, readOnly: true }
        updated_at: { type: string, format: date-time, readOnly: true }
    Tour:
      type: object
      required: [destination_id, title, price, duration_days]
      properties:
        id: { type: string, format: uuid, readOnly: true }
        destination_id: { type: string, format: uuid }
        title: { type: string, example: Rome Weekend }
        description: { type: string }
        price: { type: number, format: float, example: 500 }
        currency: { type: string, example: USD }
        duration_days: { type: integer, example: 3 }
        start_date: { type: string, format: date-time }
        end_date: { type: string, format: date-time }
        available: { type: boolean, default: true }
        image_url: { type: string }
        source: { type: string, readOnly: true }
        external_id: { type: string, readOnly: true }
        created_at: { type: string, format: date-time, readOnly: true }
        updated_at: { type: string, format: date-time, readOnly: true }
    Hotel:
      type: object
      description: Bookable accommodation with a photo gallery (image_url is the cover, photos holds all gallery images).
      properties:
        id: { type: string, format: uuid, readOnly: true }
        name: { type: string, example: "Отель «Москва Сити»" }
        city: { type: string, example: Москва }
        country: { type: string, example: Россия }
        address: { type: string }
        stars: { type: integer, minimum: 1, maximum: 5, example: 5 }
        rating: { type: number, format: float, example: 4.8 }
        price_per_night: { type: number, format: float, example: 9800 }
        currency: { type: string, example: RUB }
        description: { type: string }
        image_url: { type: string, format: uri, description: Cover photo URL. }
        photos:
          type: array
          description: Photo gallery; photos[0] equals image_url.
          items: { type: string, format: uri }
        amenities:
          type: array
          items: { type: string }
        source: { type: string, readOnly: true, example: ru_hotel_moscow_msp_server }
        external_id: { type: string, readOnly: true }
        created_at: { type: string, format: date-time, readOnly: true }
        updated_at: { type: string, format: date-time, readOnly: true }
    IntegrationInfo:
      type: object
      description: Configured external MSP/API connector (REST or gRPC).
      properties:
        name: { type: string, example: grpc_demo_msp }
        protocol: { type: string, enum: [rest, grpc] }
        url: { type: string }
        enabled: { type: boolean }
        api_key_configured: { type: boolean }
        capabilities:
          type: array
          items: { type: string, enum: [destinations, tours, tickets, hotels] }
    Voucher:
      type: object
      required: [title, destination_id, price]
      properties:
        id: { type: string, format: uuid, readOnly: true }
        title: { type: string, example: Summer Deal }
        description: { type: string }
        destination_id: { type: string, format: uuid }
        price: { type: number, format: float, example: 900 }
        currency: { type: string, example: USD }
        duration_nights: { type: integer, example: 7 }
        includes_flight: { type: boolean }
        includes_hotel: { type: boolean }
        includes_meal: { type: boolean }
        image_url: { type: string }
        is_active: { type: boolean, default: true }
        created_at: { type: string, format: date-time, readOnly: true }
    AddToCartRequest:
      type: object
      required: [tour_id, price]
      properties:
        tour_id: { type: string, format: uuid }
        quantity: { type: integer, minimum: 1, default: 1 }
        price: { type: number, format: float, example: 500 }
    UpdateCartItemRequest:
      type: object
      required: [quantity]
      properties:
        quantity: { type: integer, minimum: 1, example: 2 }
    CheckoutRequest:
      type: object
      required: [tour_id, destination_id, passenger_name, passenger_email]
      properties:
        tour_id: { type: string, format: uuid }
        destination_id: { type: string, format: uuid }
        passenger_name: { type: string, example: John Doe }
        passenger_email: { type: string, format: email, example: user@example.com }
        passenger_phone: { type: string, example: "+1234567890" }
        travel_date: { type: string, format: date-time }
        nights: { type: integer, minimum: 1, example: 5 }
        adults: { type: integer, minimum: 1, example: 2 }
        children: { type: integer, minimum: 0, example: 1 }
    OrderStatusRequest:
      type: object
      required: [status]
      properties:
        status: { type: string, enum: [pending, paid, cancelled, completed] }
    CreatePaymentRequest:
      type: object
      required: [order_id, amount, provider]
      properties:
        order_id: { type: string, format: uuid }
        amount: { type: number, format: float, example: 500 }
        currency: { type: string, example: USD }
        provider: { type: string, example: stripe }
    CreateReviewRequest:
      type: object
      required: [tour_id, rating]
      properties:
        tour_id: { type: string, format: uuid }
        rating: { type: integer, minimum: 1, maximum: 5, example: 5 }
        comment: { type: string, example: Great tour }
    Cart:
      type: object
      properties:
        cart: { type: object }
        items:
          type: array
          items:
            type: object
            properties:
              id: { type: string, format: uuid }
              tour_id: { type: string, format: uuid }
              quantity: { type: integer }
              price_at_add: { type: number, format: float }
    Order:
      type: object
      properties:
        id: { type: string, format: uuid }
        user_id: { type: string, format: uuid }
        tour_id: { type: string, format: uuid }
        destination_id: { type: string, format: uuid }
        status: { type: string }
        total_price: { type: number, format: float }
        currency: { type: string }
        passenger_name: { type: string }
        passenger_email: { type: string }
        travel_date: { type: string, format: date-time }
        nights: { type: integer }
        adults: { type: integer }
        children: { type: integer }
    Payment:
      type: object
      properties:
        id: { type: string, format: uuid }
        order_id: { type: string, format: uuid }
        amount: { type: number, format: float }
        currency: { type: string }
        status: { type: string, enum: [pending, success, failed] }
        provider: { type: string }
        transaction_id: { type: string }
    Review:
      type: object
      properties:
        id: { type: string, format: uuid }
        tour_id: { type: string, format: uuid }
        user_id: { type: string, format: uuid }
        rating: { type: integer }
        comment: { type: string }
        created_at: { type: string, format: date-time }
    SyncJob:
      type: object
      properties:
        id: { type: string, format: uuid }
        source: { type: string }
        status: { type: string, enum: [pending, running, completed, failed] }
        records: { type: integer }
        error: { type: string }
        created_at: { type: string, format: date-time }
        updated_at: { type: string, format: date-time }
    Ticket:
      type: object
      required: [type, origin_city, destination_city, departure_at, arrival_at, price]
      properties:
        id: { type: string, format: uuid, readOnly: true }
        type: { type: string, enum: [flight, train, bus] }
        provider: { type: string }
        origin_city: { type: string, example: Moscow }
        origin_country: { type: string, example: Russia }
        destination_city: { type: string, example: Istanbul }
        destination_country: { type: string, example: Turkey }
        departure_at: { type: string, format: date-time }
        arrival_at: { type: string, format: date-time }
        price: { type: number, format: float, example: 250 }
        currency: { type: string, example: USD }
        carrier: { type: string, example: Aeroflot }
        number: { type: string, example: FL501 }
        class: { type: string, example: economy }
        available_seats: { type: integer, example: 24 }
        source: { type: string, readOnly: true, example: ru_rail_msp_server }
        external_id: { type: string, readOnly: true, example: "ru_rail_msp_server:ticket:0" }
        image_url: { type: string, format: uri, readOnly: true, description: Additive cover photo of the ticket/route. }
        photos:
          type: array
          readOnly: true
          description: Additive photo gallery of the ticket/route.
          items: { type: string, format: uri }
        created_at: { type: string, format: date-time, readOnly: true }
        updated_at: { type: string, format: date-time, readOnly: true }
        translations:
          type: object
          readOnly: true
          description: Additive RU/EN translation of the human-readable fields. Always present in ticket list/search/get responses.
          additionalProperties:
            $ref: '#/components/schemas/TicketTranslation'
        transfers:
          type: integer
          readOnly: true
          description: Additive field present only on transfer itineraries built for origin -> destination queries (1 for a two-leg journey).
          example: 1
        segments:
          type: array
          readOnly: true
          description: Additive field present only on transfer itineraries; one entry per leg with its own schedule, price, carrier and layover.
          items:
            $ref: '#/components/schemas/TicketSegment'
    TicketSegment:
      type: object
      description: One leg of a transfer itinerary.
      properties:
        ticket_id: { type: string, format: uuid }
        type: { type: string, enum: [flight, train, bus] }
        provider: { type: string }
        origin_city: { type: string }
        origin_country: { type: string }
        destination_city: { type: string }
        destination_country: { type: string }
        departure_at: { type: string, format: date-time }
        arrival_at: { type: string, format: date-time }
        price: { type: number, format: float }
        currency: { type: string }
        carrier: { type: string }
        number: { type: string }
        class: { type: string }
        available_seats: { type: integer }
        source: { type: string }
        external_id: { type: string }
        image_url: { type: string, format: uri }
        photos:
          type: array
          items: { type: string, format: uri }
        layover_minutes: { type: integer, description: Wait before this leg departs (0 for the first leg). }
    TicketTranslation:
      type: object
      description: Localized view of a ticket (RU and EN are always provided).
      properties:
        origin_city: { type: string, example: Москва }
        origin_country: { type: string, example: Россия }
        destination_city: { type: string, example: Санкт-Петербург }
        destination_country: { type: string, example: Россия }
        carrier: { type: string, example: РЖД }
        class: { type: string, example: купе }
    TranslateResult:
      type: object
      properties:
        text: { type: string, example: Москва }
        translation: { type: string, example: Moscow }
        to: { type: string, enum: [ru, en] }
        found: { type: boolean, description: false when the term is unknown and returned as-is }
        kind: { type: string, enum: [city, country, carrier, class] }
        translations:
          type: object
          additionalProperties: { type: string }
          example: { ru: Москва, en: Moscow }
    TranslateBulkRequest:
      type: object
      properties:
        text: { type: string, example: Москва }
        texts:
          type: array
          maxItems: 200
          items: { type: string }
          example: [Москва, Санкт-Петербург, РЖД]
        to: { type: string, enum: [ru, en], default: en }
        lang: { type: string, enum: [ru, en], description: Alias of to }
        kind: { type: string, enum: [city, country, carrier, class] }
    DeviceToken:
      type: object
      required: [platform, token]
      properties:
        id: { type: string, format: uuid, readOnly: true }
        user_id: { type: string, format: uuid }
        platform: { type: string, enum: [ios, android, web] }
        token: { type: string, example: fcm-or-apns-token }
        app_version: { type: string, example: 1.0.0 }
        is_active: { type: boolean }
        created_at: { type: string, format: date-time, readOnly: true }
        updated_at: { type: string, format: date-time, readOnly: true }
    PushRequest:
      type: object
      required: [title, body]
      properties:
        user_id: { type: string, format: uuid, description: Empty means all devices }
        platform: { type: string, enum: [ios, android, web] }
        title: { type: string, example: GoTravel }
        body: { type: string, example: New tours are available }
        data: { type: object, additionalProperties: { type: string }, example: { screen: tours } }
    PushNotification:
      type: object
      properties:
        id: { type: string, format: uuid }
        user_id: { type: string, format: uuid }
        title: { type: string }
        body: { type: string }
        data: { type: string }
        platform: { type: string }
        status: { type: string }
        sent_count: { type: integer }
        failed_count: { type: integer }
        created_at: { type: string, format: date-time }
    UserDevice:
      type: object
      properties:
        id: { type: string, format: uuid }
        user_id: { type: string, format: uuid }
        fingerprint: { type: string }
        name: { type: string, example: Chrome on Windows }
        platform: { type: string, enum: [web, ios, android, desktop, api] }
        user_agent: { type: string }
        first_ip: { type: string, example: 203.0.113.10 }
        last_ip: { type: string, example: 203.0.113.10 }
        login_count: { type: integer }
        first_seen_at: { type: string, format: date-time }
        last_seen_at: { type: string, format: date-time }
        trusted: { type: boolean }
        blocked: { type: boolean }
        active_sessions: { type: integer }
        current: { type: boolean }
        ips:
          type: array
          items: { type: string }
        session_ids:
          type: array
          items: { type: string, format: uuid }
    SessionIP:
      type: object
      properties:
        session_id: { type: string, format: uuid }
        ip: { type: string, example: 203.0.113.10 }
        first_seen_at: { type: string, format: date-time }
        last_seen_at: { type: string, format: date-time }
        request_count: { type: integer }
    AuthEvent:
      type: object
      properties:
        id: { type: string, format: uuid }
        user_id: { type: string, format: uuid, nullable: true }
        email: { type: string, format: email }
        event: { type: string, example: login_success }
        success: { type: boolean }
        reason: { type: string }
        session_id: { type: string, format: uuid, nullable: true }
        device_id: { type: string, format: uuid, nullable: true }
        ip: { type: string }
        user_agent: { type: string }
        platform: { type: string }
        device_name: { type: string }
        request_id: { type: string }
        metadata: { type: object }
        created_at: { type: string, format: date-time }
    IPCount:
      type: object
      properties:
        ip: { type: string }
        count: { type: integer }
    SecuritySummary:
      type: object
      properties:
        total_devices: { type: integer }
        trusted_devices: { type: integer }
        blocked_devices: { type: integer }
        total_sessions: { type: integer }
        active_sessions: { type: integer }
        unique_ips:
          type: array
          items: { type: string }
        last_login_at: { type: string, format: date-time }
        last_failed_login_at: { type: string, format: date-time }
        successful_logins_24h: { type: integer }
        failed_logins_24h: { type: integer }
        mfa_enabled: { type: boolean }
        passkeys: { type: integer }
        account_blocked: { type: boolean }
        recent_events:
          type: array
          items: { $ref: '#/components/schemas/AuthEvent' }
        recent_ips:
          type: array
          items: { $ref: '#/components/schemas/IPCount' }
    AdminSecurityStats:
      type: object
      properties:
        events_24h: { type: integer }
        successful_logins_24h: { type: integer }
        failed_logins_24h: { type: integer }
        blocked_logins_24h: { type: integer }
        unique_ips_24h: { type: integer }
        active_sessions: { type: integer }
        total_devices: { type: integer }
        blocked_users: { type: integer }
        top_ips:
          type: array
          items: { $ref: '#/components/schemas/IPCount' }
        top_devices:
          type: array
          items:
            type: object
            properties:
              device: { type: string }
              platform: { type: string }
              count: { type: integer }
        events_by_day:
          type: array
          items:
            type: object
            properties:
              day: { type: string }
              success: { type: integer }
              failed: { type: integer }
    Favorite:
      type: object
      properties:
        id: { type: string, format: uuid }
        user_id: { type: string, format: uuid }
        entity_type: { type: string, enum: [ticket, hotel, tour, destination] }
        entity_id: { type: string, format: uuid }
        created_at: { type: string, format: date-time }
        name: { type: string, description: "Additive snapshot: ticket route, hotel/tour/destination name" }
        image_url: { type: string }
        price: { type: number }
        currency: { type: string }
        entity: { type: object, description: "Additive snapshot of the referenced catalog item (Ticket, Hotel, Tour or Destination)" }
    AddFavoriteRequest:
      type: object
      required: [entity_type, entity_id]
      properties:
        entity_type: { type: string, enum: [ticket, hotel, tour, destination] }
        entity_id: { type: string, format: uuid }
    PriceAlert:
      type: object
      required: [kind]
      properties:
        id: { type: string, format: uuid, readOnly: true }
        user_id: { type: string, format: uuid, readOnly: true }
        kind: { type: string, enum: [ticket, hotel] }
        origin_city: { type: string, description: Required for kind=ticket }
        destination_city: { type: string, description: Required for kind=ticket }
        city: { type: string, description: Required for kind=hotel }
        country: { type: string, description: Optional for kind=hotel }
        type: { type: string, enum: [flight, train, bus], description: Optional transport type for kind=ticket }
        currency: { type: string, default: RUB }
        target_price: { type: number, minimum: 0, description: "0 means notify on any price drop" }
        active: { type: boolean, default: true }
        last_price: { type: number }
        last_checked_at: { type: string, format: date-time, nullable: true }
        last_notified_at: { type: string, format: date-time, nullable: true }
        last_notified_price: { type: number }
        created_at: { type: string, format: date-time }
        updated_at: { type: string, format: date-time }
    UpdatePriceAlertRequest:
      type: object
      properties:
        active: { type: boolean }
        target_price: { type: number, minimum: 0 }
        currency: { type: string }
    PriceAlertResult:
      type: object
      properties:
        alert: { $ref: '#/components/schemas/PriceAlert' }
        current_price: { type: number }
        triggered: { type: boolean }
        notified: { type: boolean }
        message: { type: string }
    PriceAlertRun:
      type: object
      properties:
        checked: { type: integer }
        triggered: { type: integer }
        notified: { type: integer }
        errors: { type: integer }
    PriceCalendarDay:
      type: object
      properties:
        date: { type: string, format: date, example: "2026-01-15" }
        min_price: { type: number }
        currency: { type: string }
        offers: { type: integer }
    PriceCalendar:
      type: object
      properties:
        origin: { type: string }
        destination: { type: string }
        month: { type: string, example: "2026-01" }
        from: { type: string, format: date }
        to: { type: string, format: date }
        currency: { type: string }
        days:
          type: array
          items: { $ref: '#/components/schemas/PriceCalendarDay' }
        total_offers: { type: integer }
        cheapest: { $ref: '#/components/schemas/PriceCalendarDay' }
security:
  - bearerAuth: []
  - userHeader: []
paths:
  /health:
    get:
      tags: [health]
      summary: Health check
      security: []
      responses:
        '200': { description: OK, content: { application/json: { schema: { $ref: '#/components/schemas/Response' } } } }
  /api/v1/health:
    get:
      tags: [health]
      summary: Health check (versioned)
      security: []
      responses:
        '200': { description: OK }
  /api/v1/destinations:
    get:
      tags: [destinations]
      summary: List destinations
      security: []
      parameters:
        - { name: country, in: query, schema: { type: string } }
        - { name: city, in: query, schema: { type: string } }
        - $ref: '#/components/parameters/Page'
        - $ref: '#/components/parameters/PageSize'
      responses:
        '200': { description: OK }
    post:
      tags: [destinations]
      summary: Create destination
      requestBody:
        required: true
        content:
          application/json:
            schema: { $ref: '#/components/schemas/Destination' }
      responses:
        '201': { description: Created }
  /api/v1/destinations/search:
    get:
      tags: [destinations]
      summary: Search destinations
      description: Bilingual search — q/country/city match both Russian and English names (e.g. Sochi finds Сочи, Russia finds Россия).
      security: []
      parameters:
        - { name: q, in: query, schema: { type: string } }
        - { name: country, in: query, schema: { type: string } }
        - { name: city, in: query, schema: { type: string } }
        - { name: min_rating, in: query, schema: { type: number, format: float } }
        - { name: max_price, in: query, schema: { type: number, format: float } }
        - $ref: '#/components/parameters/Page'
        - $ref: '#/components/parameters/PageSize'
      responses:
        '200': { description: OK }
  /api/v1/destinations/top:
    get:
      tags: [destinations]
      summary: Top destinations
      security: []
      parameters:
        - { name: limit, in: query, schema: { type: integer, default: 10 } }
      responses:
        '200': { description: OK }
  /api/v1/destinations/countries:
    get:
      tags: [destinations]
      summary: List countries
      security: []
      responses:
        '200': { description: OK }
  /api/v1/destinations/{id}:
    parameters:
      - $ref: '#/components/parameters/IdPath'
    get:
      tags: [destinations]
      summary: Get destination
      security: []
      responses:
        '200': { description: OK }
        '404': { description: Not found }
    put:
      tags: [destinations]
      summary: Update destination
      requestBody:
        required: true
        content:
          application/json:
            schema: { $ref: '#/components/schemas/Destination' }
      responses:
        '200': { description: OK }
    delete:
      tags: [destinations]
      summary: Delete destination
      responses:
        '200': { description: OK }
  /api/v1/tours:
    get:
      tags: [tours]
      summary: List tours
      security: []
      parameters:
        - { name: destination_id, in: query, schema: { type: string, format: uuid } }
        - { name: available, in: query, schema: { type: boolean } }
        - $ref: '#/components/parameters/Page'
        - $ref: '#/components/parameters/PageSize'
      responses:
        '200': { description: OK }
    post:
      tags: [tours]
      summary: Create tour
      requestBody:
        required: true
        content:
          application/json:
            schema: { $ref: '#/components/schemas/Tour' }
      responses:
        '201': { description: Created }
  /api/v1/tours/search:
    get:
      tags: [tours]
      summary: Search tours
      description: Bilingual search — q matches tour titles/descriptions and destination city/country/name in both Russian and English.
      security: []
      parameters:
        - { name: q, in: query, schema: { type: string } }
        - { name: destination_id, in: query, schema: { type: string, format: uuid } }
        - { name: available, in: query, schema: { type: boolean } }
        - { name: min_price, in: query, schema: { type: number, format: float } }
        - { name: max_price, in: query, schema: { type: number, format: float } }
        - { name: min_duration, in: query, schema: { type: integer } }
        - { name: max_duration, in: query, schema: { type: integer } }
        - $ref: '#/components/parameters/Page'
        - $ref: '#/components/parameters/PageSize'
      responses:
        '200': { description: OK }
  /api/v1/tours/featured:
    get:
      tags: [tours]
      summary: Featured tours
      security: []
      parameters:
        - { name: limit, in: query, schema: { type: integer, default: 10 } }
      responses:
        '200': { description: OK }
  /api/v1/tours/{id}:
    parameters:
      - $ref: '#/components/parameters/IdPath'
    get:
      tags: [tours]
      summary: Get tour
      security: []
      responses:
        '200': { description: OK }
        '404': { description: Not found }
    put:
      tags: [tours]
      summary: Update tour
      requestBody:
        required: true
        content:
          application/json:
            schema: { $ref: '#/components/schemas/Tour' }
      responses:
        '200': { description: OK }
    delete:
      tags: [tours]
      summary: Delete tour
      responses:
        '200': { description: OK }
  /api/v1/events:
    get:
      tags: [events]
      summary: Travel events
      security: []
      parameters:
        - { name: aggregate, in: query, schema: { type: string } }
        - { name: aggregate_id, in: query, schema: { type: string, format: uuid } }
        - { name: limit, in: query, schema: { type: integer, default: 50 } }
      responses:
        '200': { description: OK }
  /api/v1/sources:
    get:
      tags: [sources]
      summary: List configured catalog sources
      description: Returns every source with kind (public-api/msp), data URL, whether it needs a key, and which entities it produces (destinations, tours, tickets, hotels).
      security: []
      responses:
        '200': { description: Source list }
        '501': { description: Sync is not configured }
  /api/v1/hotels:
    get:
      tags: [hotels]
      summary: List and filter hotels with photo galleries
      description: |
        Hotels from 20 hotel MSP servers (15 Russian, 5 international) plus the
        REST/gRPC demo connectors. Every hotel includes image_url (cover) and
        photos (gallery), amenities, stars, rating and price_per_night. City,
        country and q filters are bilingual (RU/EN).
      security: []
      parameters:
        - { name: city, in: query, schema: { type: string }, description: City name in RU or EN, example: Москва }
        - { name: country, in: query, schema: { type: string }, description: Country name in RU or EN, example: Россия }
        - { name: q, in: query, schema: { type: string }, description: "Free-text search over name, city, country, address, description and source" }
        - { name: source, in: query, schema: { type: string }, example: ru_hotel_moscow_msp_server }
        - { name: min_stars, in: query, schema: { type: integer, minimum: 1, maximum: 5 } }
        - { name: min_rating, in: query, schema: { type: number, format: float } }
        - { name: max_price, in: query, schema: { type: number, format: float } }
        - { name: sort, in: query, schema: { type: string, enum: [price_asc, price_desc, rating_desc, stars_desc], default: rating_desc } }
        - $ref: '#/components/parameters/Page'
        - $ref: '#/components/parameters/PageSize'
      responses:
        '200':
          description: OK
          content:
            application/json:
              schema:
                type: object
                properties:
                  success: { type: boolean }
                  data:
                    type: array
                    items: { $ref: '#/components/schemas/Hotel' }
                  meta: { type: object }
        '400': { description: Invalid pagination }
  /api/v1/hotels/search:
    get:
      tags: [hotels]
      summary: Search hotels (alias of GET /api/v1/hotels)
      description: Same bilingual filters and photo galleries as GET /api/v1/hotels.
      security: []
      parameters:
        - { name: q, in: query, schema: { type: string } }
        - { name: city, in: query, schema: { type: string } }
        - { name: country, in: query, schema: { type: string } }
        - { name: source, in: query, schema: { type: string } }
        - { name: min_stars, in: query, schema: { type: integer } }
        - { name: min_rating, in: query, schema: { type: number, format: float } }
        - { name: max_price, in: query, schema: { type: number, format: float } }
        - { name: sort, in: query, schema: { type: string, enum: [price_asc, price_desc, rating_desc, stars_desc] } }
        - $ref: '#/components/parameters/Page'
        - $ref: '#/components/parameters/PageSize'
      responses:
        '200': { description: OK }
  /api/v1/hotels/{id}:
    parameters:
      - $ref: '#/components/parameters/IdPath'
    get:
      tags: [hotels]
      summary: Get hotel by ID
      security: []
      responses:
        '200':
          description: OK
          content:
            application/json:
              schema:
                type: object
                properties:
                  success: { type: boolean }
                  data: { $ref: '#/components/schemas/Hotel' }
        '400': { description: Invalid id }
        '404': { description: Hotel not found }
  /api/v1/cities/{city}/hotels:
    get:
      tags: [hotels]
      summary: Hotels in a city (RU/EN city name)
      security: []
      parameters:
        - { name: city, in: path, required: true, schema: { type: string }, example: Сочи }
        - { name: limit, in: query, schema: { type: integer, default: 20, maximum: 100 } }
      responses:
        '200': { description: OK }
  /api/v1/integrations:
    get:
      tags: [integrations]
      summary: List configured external REST/gRPC MSP integrations
      description: |
        Returns connectors from integrations.connectors with protocol, URL,
        enabled flag, whether an API key is configured and supported
        capabilities. Bundled rest_demo_msp and grpc_demo_msp are enabled by
        default; real partners can be added in configs/config.yaml or via
        MSP_URL_<NAME> / MSP_API_KEY_<NAME> / MSP_ENABLED_<NAME> env vars.
      security: []
      responses:
        '200':
          description: OK
          content:
            application/json:
              schema:
                type: object
                properties:
                  success: { type: boolean }
                  data:
                    type: array
                    items: { $ref: '#/components/schemas/IntegrationInfo' }
                  meta: { type: object }
        '501': { description: Sync is not configured }
  /api/v1/integrations/{name}/test:
    parameters:
      - { name: name, in: path, required: true, schema: { type: string }, example: grpc_demo_msp }
    post:
      tags: [integrations]
      summary: Ping an external integration (admin)
      description: Calls REST GET /health or gRPC grpc.health.v1.Health/Check for the named source.
      responses:
        '200': { description: Integration reachable, status ok }
        '404': { description: Source not found }
        '409': { description: Integration is disabled }
        '502': { description: Ping failed }
  /api/v1/sync:
    post:
      tags: [sync]
      summary: Sync all MSP and public sources
      description: Fetches every configured source (142 sources incl. Wikivoyage and OpenStreetMap Overpass public APIs, 50 new rail/air/hotel MSP servers and REST/gRPC integrations), upserts records into PostgreSQL and returns a per-source report.
      responses:
        '200': { description: Sync completed, report in data }
        '409': { description: Another sync run is already in progress }
        '502': { description: All sources failed, zero records written }
  /api/v1/sync/jobs:
    get:
      tags: [sync]
      summary: List sync jobs
      responses:
        '200': { description: OK }
  /api/v1/sync/sources/{name}:
    parameters:
      - { name: name, in: path, required: true, schema: { type: string }, example: grpc_demo_msp }
    post:
      tags: [sync]
      summary: Sync one source by name (admin)
      description: Runs a sync for a single configured source (public API, MSP or external connector) and returns its per-source result.
      responses:
        '200': { description: Sync completed, result in data }
        '404': { description: Source not found }
        '409': { description: Another sync run is already in progress }
  /api/v1/auth/register:
    post:
      tags: [auth]
      summary: Register user
      security: []
      requestBody:
        required: true
        content:
          application/json:
            schema: { $ref: '#/components/schemas/RegisterRequest' }
      responses:
        '201':
          description: Created
          content:
            application/json:
              schema:
                allOf:
                  - $ref: '#/components/schemas/Response'
                  - type: object
                    properties:
                      data: { $ref: '#/components/schemas/AuthResponse' }
  /api/v1/auth/login:
    post:
      tags: [auth]
      summary: Login
      security: []
      requestBody:
        required: true
        content:
          application/json:
            schema: { $ref: '#/components/schemas/LoginRequest' }
      responses:
        '200':
          description: OK
          content:
            application/json:
              schema:
                allOf:
                  - $ref: '#/components/schemas/Response'
                  - type: object
                    properties:
                      data: { $ref: '#/components/schemas/AuthResponse' }
        '401': { description: Invalid credentials }
  /api/v1/auth/me:
    get:
      tags: [auth]
      summary: Current user from headers or token
      responses:
        '200': { description: OK }
  /api/v1/auth/profile:
    get:
      tags: [auth]
      summary: Get profile
      responses:
        '200': { description: OK }
    put:
      tags: [auth]
      summary: Update profile
      requestBody:
        required: true
        content:
          application/json:
            schema: { $ref: '#/components/schemas/UpdateProfileRequest' }
      responses:
        '200': { description: OK }
  /api/v1/auth/change-password:
    post:
      tags: [auth]
      summary: Change password
      requestBody:
        required: true
        content:
          application/json:
            schema: { $ref: '#/components/schemas/ChangePasswordRequest' }
      responses:
        '200': { description: OK }
        '400': { description: Invalid old password }
  /api/v1/auth/refresh:
    post:
      tags: [auth]
      summary: Rotate refresh token
      description: Rotates the opaque refresh token and returns a fresh token pair bound to the same session.
      requestBody:
        required: true
        content:
          application/json:
            schema:
              type: object
              required: [refresh_token]
              properties:
                refresh_token: { type: string }
      responses:
        '200': { description: OK }
        '401': { description: Invalid or expired refresh token }
  /api/v1/auth/login/mfa:
    post:
      tags: [auth, mfa]
      summary: Complete login with a TOTP code
      security: []
      requestBody:
        required: true
        content:
          application/json:
            schema: { $ref: '#/components/schemas/MFALoginRequest' }
      responses:
        '200':
          description: OK
          content:
            application/json:
              schema:
                allOf:
                  - $ref: '#/components/schemas/Response'
                  - type: object
                    properties:
                      data: { $ref: '#/components/schemas/AuthResponse' }
        '401': { description: Invalid MFA code or token }
  /api/v1/auth/logout:
    post:
      tags: [auth, sessions]
      summary: Revoke the current session
      responses:
        '200': { description: Session revoked }
        '401': { description: Unauthorized }
  /api/v1/auth/logout-all:
    post:
      tags: [auth, sessions]
      summary: Log out on all devices
      description: Revokes every active session and refresh token of the current user.
      responses:
        '200': { description: All sessions revoked }
        '401': { description: Unauthorized }
  /api/v1/auth/sessions:
    get:
      tags: [sessions]
      summary: List sessions and devices of the current account
      description: Returns per-session device, platform, IP and login time plus a summary with device counts.
      responses:
        '200':
          description: OK
          content:
            application/json:
              schema:
                allOf:
                  - $ref: '#/components/schemas/Response'
                  - type: object
                    properties:
                      data: { $ref: '#/components/schemas/SessionsResponse' }
        '401': { description: Unauthorized }
  /api/v1/auth/devices:
    get:
      tags: [sessions, security]
      summary: List known devices of the current account
      description: Aggregated device profiles with first/last IP, login count, trust/block flags, IP history and active session IDs.
      responses:
        '200':
          description: OK
          content:
            application/json:
              schema:
                allOf:
                  - $ref: '#/components/schemas/Response'
                  - type: object
                    properties:
                      data:
                        type: object
                        properties:
                          devices:
                            type: array
                            items: { $ref: '#/components/schemas/UserDevice' }
                          total: { type: integer }
        '401': { description: Unauthorized }
  /api/v1/auth/devices/{id}:
    parameters:
      - $ref: '#/components/parameters/IdPath'
    get:
      tags: [sessions, security]
      summary: Get one device with its IP history
      responses:
        '200': { description: OK }
        '404': { description: Device not found }
    delete:
      tags: [sessions, security]
      summary: Remove a device and revoke all its sessions
      responses:
        '200': { description: Device removed }
        '404': { description: Device not found }
  /api/v1/auth/devices/{id}/trust:
    parameters:
      - $ref: '#/components/parameters/IdPath'
    post:
      tags: [sessions, security]
      summary: Mark a device as trusted or untrusted
      requestBody:
        content:
          application/json:
            schema:
              type: object
              properties:
                trusted: { type: boolean, default: true }
      responses:
        '200': { description: Trust flag updated }
        '404': { description: Device not found }
  /api/v1/auth/devices/{id}/block:
    parameters:
      - $ref: '#/components/parameters/IdPath'
    post:
      tags: [sessions, security]
      summary: Block a device and revoke its sessions
      requestBody:
        content:
          application/json:
            schema:
              type: object
              properties:
                blocked: { type: boolean, default: true }
      responses:
        '200': { description: Block flag updated }
        '404': { description: Device not found }
  /api/v1/auth/login-history:
    get:
      tags: [security]
      summary: Login and security event history of the current account
      parameters:
        - $ref: '#/components/parameters/Page'
        - $ref: '#/components/parameters/PageSize'
      responses:
        '200':
          description: OK
          content:
            application/json:
              schema:
                allOf:
                  - $ref: '#/components/schemas/Response'
                  - type: object
                    properties:
                      data:
                        type: array
                        items: { $ref: '#/components/schemas/AuthEvent' }
        '401': { description: Unauthorized }
  /api/v1/auth/security/summary:
    get:
      tags: [security]
      summary: Security dashboard for the current account
      description: Devices, sessions, unique IPs, recent events, 24h login counters, MFA and passkey status.
      responses:
        '200':
          description: OK
          content:
            application/json:
              schema:
                allOf:
                  - $ref: '#/components/schemas/Response'
                  - type: object
                    properties:
                      data: { $ref: '#/components/schemas/SecuritySummary' }
        '401': { description: Unauthorized }
  /api/v1/auth/logout-others:
    post:
      tags: [sessions, security]
      summary: Revoke all sessions except the current one
      responses:
        '200': { description: Other sessions revoked }
        '401': { description: Unauthorized }
  /api/v1/auth/sessions/{id}/ips:
    parameters:
      - $ref: '#/components/parameters/IdPath'
    get:
      tags: [sessions, security]
      summary: IP history of one session
      responses:
        '200':
          description: OK
          content:
            application/json:
              schema:
                allOf:
                  - $ref: '#/components/schemas/Response'
                  - type: object
                    properties:
                      data:
                        type: object
                        properties:
                          session_id: { type: string, format: uuid }
                          ips:
                            type: array
                            items: { $ref: '#/components/schemas/SessionIP' }
        '401': { description: Unauthorized }
  /api/v1/auth/sessions/{id}:
    parameters:
      - $ref: '#/components/parameters/IdPath'
    delete:
      tags: [sessions]
      summary: Revoke a specific session
      responses:
        '200': { description: Session revoked }
        '401': { description: Unauthorized }
        '404': { description: Session not found }
  /api/v1/auth/mfa/status:
    get:
      tags: [mfa]
      summary: MFA status of the current user
      responses:
        '200': { description: OK }
        '401': { description: Unauthorized }
  /api/v1/auth/mfa/setup:
    post:
      tags: [mfa]
      summary: Start TOTP enrollment
      description: Returns a base32 secret and otpauth URL compatible with Google Authenticator.
      responses:
        '200':
          description: OK
          content:
            application/json:
              schema:
                allOf:
                  - $ref: '#/components/schemas/Response'
                  - type: object
                    properties:
                      data: { $ref: '#/components/schemas/MFASetupResponse' }
        '401': { description: Unauthorized }
  /api/v1/auth/mfa/enable:
    post:
      tags: [mfa]
      summary: Confirm TOTP enrollment
      requestBody:
        required: true
        content:
          application/json:
            schema: { $ref: '#/components/schemas/MFAVerifyRequest' }
      responses:
        '200': { description: MFA enabled }
        '400': { description: Invalid code }
  /api/v1/auth/mfa/disable:
    post:
      tags: [mfa]
      summary: Disable TOTP for the current user
      requestBody:
        required: true
        content:
          application/json:
            schema: { $ref: '#/components/schemas/MFAVerifyRequest' }
      responses:
        '200': { description: MFA disabled }
        '400': { description: Invalid code }
  /api/v1/auth/passkeys/register/begin:
    post:
      tags: [mfa, passkeys]
      summary: Begin WebAuthn passkey registration
      responses:
        '200': { description: PublicKeyCredentialCreationOptions with challenge_token }
        '401': { description: Unauthorized }
  /api/v1/auth/passkeys/register/finish:
    post:
      tags: [mfa, passkeys]
      summary: Finish WebAuthn passkey registration
      requestBody:
        required: true
        content:
          application/json:
            schema: { $ref: '#/components/schemas/PasskeyRegistrationFinishRequest' }
      responses:
        '201': { description: Passkey stored }
        '400': { description: Invalid challenge or client data }
  /api/v1/auth/passkeys:
    get:
      tags: [mfa, passkeys]
      summary: List passkeys of the current user
      responses:
        '200': { description: OK }
        '401': { description: Unauthorized }
  /api/v1/auth/passkeys/{id}:
    parameters:
      - $ref: '#/components/parameters/IdPath'
    delete:
      tags: [mfa, passkeys]
      summary: Delete a passkey
      responses:
        '200': { description: Passkey deleted }
        '401': { description: Unauthorized }
  /api/v1/auth/passkeys/login/begin:
    post:
      tags: [passkeys]
      summary: Begin WebAuthn passkey login
      security: []
      requestBody:
        content:
          application/json:
            schema:
              type: object
              properties:
                email: { type: string, format: email }
      responses:
        '200': { description: PublicKeyCredentialRequestOptions with challenge_token }
        '404': { description: No passkeys for this account }
  /api/v1/auth/passkeys/login/finish:
    post:
      tags: [passkeys]
      summary: Finish WebAuthn passkey login
      security: []
      requestBody:
        required: true
        content:
          application/json:
            schema: { $ref: '#/components/schemas/PasskeyLoginFinishRequest' }
      responses:
        '200':
          description: OK
          content:
            application/json:
              schema:
                allOf:
                  - $ref: '#/components/schemas/Response'
                  - type: object
                    properties:
                      data: { $ref: '#/components/schemas/AuthResponse' }
        '401': { description: Invalid assertion }
  /api/v1/oauth/authorize:
    get:
      tags: [oauth]
      summary: OAuth2 authorize (redirect flow)
      security: []
      parameters:
        - { name: client_id, in: query, required: true, schema: { type: string } }
        - { name: redirect_uri, in: query, required: true, schema: { type: string } }
        - { name: response_type, in: query, schema: { type: string, default: code } }
        - { name: scope, in: query, schema: { type: string } }
        - { name: state, in: query, schema: { type: string } }
        - { name: code_challenge, in: query, required: true, schema: { type: string } }
        - { name: code_challenge_method, in: query, schema: { type: string, enum: [S256] } }
      responses:
        '302': { description: Redirect to redirect_uri with code and state }
        '400': { description: Invalid request }
    post:
      tags: [oauth]
      summary: OAuth2 authorize (JSON flow)
      description: Requires a Bearer token, or email/password for a direct grant.
      security:
        - bearerAuth: []
      requestBody:
        required: true
        content:
          application/json:
            schema: { $ref: '#/components/schemas/OAuthAuthorizeRequest' }
      responses:
        '200': { description: Authorization code issued }
        '400': { description: Invalid request }
        '401': { description: Unauthorized }
  /api/v1/oauth/token:
    post:
      tags: [oauth]
      summary: Exchange authorization code or refresh token
      description: PKCE verifiers are required for public mobile clients using S256.
      security: []
      requestBody:
        required: true
        content:
          application/json:
            schema: { $ref: '#/components/schemas/OAuthTokenRequest' }
      responses:
        '200':
          description: OK
          content:
            application/json:
              schema:
                allOf:
                  - $ref: '#/components/schemas/TokenPair'
                  - type: object
                    properties:
                      id_token: { type: string }
        '400': { description: Invalid grant }
  /api/v1/oauth/userinfo:
    get:
      tags: [oauth]
      summary: OIDC userinfo
      responses:
        '200': { description: Standard OIDC claims (sub, email, name, role) }
        '401': { description: Unauthorized }
    post:
      tags: [oauth]
      summary: OIDC userinfo (POST)
      responses:
        '200': { description: Standard OIDC claims }
        '401': { description: Unauthorized }
  /api/v1/oauth/revoke:
    post:
      tags: [oauth]
      summary: Revoke a refresh token
      requestBody:
        required: true
        content:
          application/json:
            schema:
              type: object
              required: [token]
              properties:
                token: { type: string }
                token_type_hint: { type: string, example: refresh_token }
      responses:
        '200': { description: Token revoked }
        '401': { description: Unauthorized }
  /api/v1/oauth/jwks:
    get:
      tags: [oauth]
      summary: JWKS document
      description: HS256 signing is used, so this returns an empty key set with an explanatory note.
      security: []
      responses:
        '200': { description: OK }
  /api/v1/.well-known/openid-configuration:
    get:
      tags: [oauth]
      summary: OIDC discovery document
      security: []
      responses:
        '200': { description: OK }
  /api/v1/cart:
    get:
      tags: [cart]
      summary: Get cart
      responses:
        '200':
          description: OK
          content:
            application/json:
              schema:
                allOf:
                  - $ref: '#/components/schemas/Response'
                  - type: object
                    properties:
                      data: { $ref: '#/components/schemas/Cart' }
  /api/v1/cart/add:
    post:
      tags: [cart]
      summary: Add tour to cart
      requestBody:
        required: true
        content:
          application/json:
            schema: { $ref: '#/components/schemas/AddToCartRequest' }
      responses:
        '200': { description: OK }
  /api/v1/cart/item/{item_id}:
    parameters:
      - $ref: '#/components/parameters/ItemIdPath'
    put:
      tags: [cart]
      summary: Update cart item quantity
      requestBody:
        required: true
        content:
          application/json:
            schema: { $ref: '#/components/schemas/UpdateCartItemRequest' }
      responses:
        '200': { description: OK }
    delete:
      tags: [cart]
      summary: Remove cart item
      responses:
        '200': { description: OK }
  /api/v1/cart/checkout:
    post:
      tags: [cart]
      summary: Checkout cart into order
      requestBody:
        required: true
        content:
          application/json:
            schema: { $ref: '#/components/schemas/CheckoutRequest' }
      responses:
        '201': { description: Order created }
  /api/v1/cart/clear:
    post:
      tags: [cart]
      summary: Clear cart
      responses:
        '200': { description: OK }
  /api/v1/orders:
    get:
      tags: [orders]
      summary: List current user orders
      parameters:
        - $ref: '#/components/parameters/Page'
        - $ref: '#/components/parameters/PageSize'
      responses:
        '200': { description: OK }
  /api/v1/orders/{id}:
    parameters:
      - $ref: '#/components/parameters/IdPath'
    get:
      tags: [orders]
      summary: Get order
      responses:
        '200': { description: OK }
        '404': { description: Not found }
  /api/v1/orders/{id}/cancel:
    parameters:
      - $ref: '#/components/parameters/IdPath'
    post:
      tags: [orders]
      summary: Cancel order
      responses:
        '200': { description: OK }
  /api/v1/orders/{id}/status:
    parameters:
      - $ref: '#/components/parameters/IdPath'
    put:
      tags: [orders]
      summary: Update order status
      requestBody:
        required: true
        content:
          application/json:
            schema: { $ref: '#/components/schemas/OrderStatusRequest' }
      responses:
        '200': { description: OK }
  /api/v1/payments:
    post:
      tags: [payments]
      summary: Create payment
      requestBody:
        required: true
        content:
          application/json:
            schema: { $ref: '#/components/schemas/CreatePaymentRequest' }
      responses:
        '201': { description: Created }
  /api/v1/payments/{id}:
    parameters:
      - $ref: '#/components/parameters/IdPath'
    get:
      tags: [payments]
      summary: Get payment
      responses:
        '200': { description: OK }
  /api/v1/payments/order/{order_id}:
    parameters:
      - $ref: '#/components/parameters/OrderIdPath'
    get:
      tags: [payments]
      summary: Get payments by order
      responses:
        '200': { description: OK }
  /api/v1/payments/{id}/confirm:
    parameters:
      - $ref: '#/components/parameters/IdPath'
    post:
      tags: [payments]
      summary: Confirm payment
      responses:
        '200': { description: OK }
  /api/v1/reviews:
    post:
      tags: [reviews]
      summary: Add review
      requestBody:
        required: true
        content:
          application/json:
            schema: { $ref: '#/components/schemas/CreateReviewRequest' }
      responses:
        '201': { description: Created }
  /api/v1/reviews/tour/{tour_id}:
    parameters:
      - $ref: '#/components/parameters/TourIdPath'
    get:
      tags: [reviews]
      summary: List reviews for tour
      security: []
      responses:
        '200': { description: OK }
  /api/v1/reviews/{id}:
    parameters:
      - $ref: '#/components/parameters/IdPath'
    delete:
      tags: [reviews]
      summary: Delete review
      responses:
        '200': { description: OK }
  /api/v1/vouchers:
    get:
      tags: [vouchers]
      summary: List vouchers
      security: []
      parameters:
        - { name: destination_id, in: query, schema: { type: string, format: uuid } }
        - $ref: '#/components/parameters/Page'
        - $ref: '#/components/parameters/PageSize'
      responses:
        '200': { description: OK }
    post:
      tags: [vouchers]
      summary: Create voucher
      requestBody:
        required: true
        content:
          application/json:
            schema: { $ref: '#/components/schemas/Voucher' }
      responses:
        '201': { description: Created }
  /api/v1/vouchers/{id}:
    parameters:
      - $ref: '#/components/parameters/IdPath'
    get:
      tags: [vouchers]
      summary: Get voucher
      security: []
      responses:
        '200': { description: OK }
    put:
      tags: [vouchers]
      summary: Update voucher
      requestBody:
        required: true
        content:
          application/json:
            schema: { $ref: '#/components/schemas/Voucher' }
      responses:
        '200': { description: OK }
    delete:
      tags: [vouchers]
      summary: Delete voucher
      responses:
        '200': { description: OK }
  /api/v1/admin/stats:
    get:
      tags: [admin]
      summary: Admin statistics
      responses:
        '200': { description: OK }
  /api/v1/admin/sync:
    post:
      tags: [admin]
      summary: Trigger sync
      responses:
        '200': { description: OK }
  /api/v1/admin/users:
    get:
      tags: [admin]
      summary: List users
      parameters:
        - $ref: '#/components/parameters/Page'
        - $ref: '#/components/parameters/PageSize'
      responses:
        '200': { description: OK }
  /api/v1/admin/security/events:
    get:
      tags: [admin, security]
      summary: Search the global authentication audit trail
      parameters:
        - { name: user_id, in: query, schema: { type: string, format: uuid } }
        - { name: email, in: query, schema: { type: string, format: email } }
        - { name: event, in: query, schema: { type: string, example: login_failed } }
        - { name: ip, in: query, schema: { type: string } }
        - { name: success, in: query, schema: { type: boolean } }
        - { name: from, in: query, schema: { type: string, format: date-time } }
        - { name: to, in: query, schema: { type: string, format: date-time } }
        - { name: limit, in: query, schema: { type: integer, default: 50, maximum: 500 } }
        - { name: offset, in: query, schema: { type: integer, default: 0 } }
      responses:
        '200':
          description: OK
          content:
            application/json:
              schema:
                allOf:
                  - $ref: '#/components/schemas/Response'
                  - type: object
                    properties:
                      data:
                        type: array
                        items: { $ref: '#/components/schemas/AuthEvent' }
        '401': { description: Unauthorized }
        '403': { description: Admin role required }
  /api/v1/admin/security/stats:
    get:
      tags: [admin, security]
      summary: Aggregated security statistics
      parameters:
        - { name: hours, in: query, schema: { type: integer, default: 24, maximum: 2160 } }
      responses:
        '200':
          description: OK
          content:
            application/json:
              schema:
                allOf:
                  - $ref: '#/components/schemas/Response'
                  - type: object
                    properties:
                      data:
                        type: object
                        properties:
                          window_hours: { type: integer }
                          since: { type: string, format: date-time }
                          stats: { $ref: '#/components/schemas/AdminSecurityStats' }
  /api/v1/admin/sessions:
    get:
      tags: [admin, security, sessions]
      summary: List all active and revoked sessions
      parameters:
        - { name: limit, in: query, schema: { type: integer, default: 100, maximum: 500 } }
        - { name: offset, in: query, schema: { type: integer, default: 0 } }
      responses:
        '200': { description: OK }
  /api/v1/admin/users/{id}/sessions:
    parameters:
      - $ref: '#/components/parameters/IdPath'
    get:
      tags: [admin, security, sessions]
      summary: Sessions of a specific user
      responses:
        '200': { description: OK }
        '404': { description: User not found }
  /api/v1/admin/users/{id}/devices:
    parameters:
      - $ref: '#/components/parameters/IdPath'
    get:
      tags: [admin, security]
      summary: Devices of a specific user
      responses:
        '200': { description: OK }
  /api/v1/admin/users/{id}/events:
    parameters:
      - $ref: '#/components/parameters/IdPath'
    get:
      tags: [admin, security]
      summary: Audit events of a specific user
      parameters:
        - { name: limit, in: query, schema: { type: integer, default: 50, maximum: 500 } }
        - { name: offset, in: query, schema: { type: integer, default: 0 } }
      responses:
        '200': { description: OK }
  /api/v1/admin/users/{id}/block:
    parameters:
      - $ref: '#/components/parameters/IdPath'
    post:
      tags: [admin, security]
      summary: Block a user and revoke all sessions
      requestBody:
        content:
          application/json:
            schema:
              type: object
              properties:
                reason: { type: string, example: suspicious activity }
      responses:
        '200': { description: User blocked }
        '400': { description: Cannot block your own account }
        '404': { description: User not found }
  /api/v1/admin/users/{id}/unblock:
    parameters:
      - $ref: '#/components/parameters/IdPath'
    post:
      tags: [admin, security]
      summary: Unblock a user
      responses:
        '200': { description: User unblocked }
        '404': { description: User not found }
  /api/v1/admin/users/{id}/logout-all:
    parameters:
      - $ref: '#/components/parameters/IdPath'
    post:
      tags: [admin, security, sessions]
      summary: Revoke all sessions of a user
      responses:
        '200': { description: Sessions revoked }
        '404': { description: User not found }
  /api/v1/admin/orders:
    get:
      tags: [admin]
      summary: List all orders
      parameters:
        - $ref: '#/components/parameters/Page'
        - $ref: '#/components/parameters/PageSize'
      responses:
        '200': { description: OK }
  /api/v1/admin/orders/{id}/status:
    parameters:
      - $ref: '#/components/parameters/IdPath'
    post:
      tags: [admin]
      summary: Update order status
      requestBody:
        required: true
        content:
          application/json:
            schema: { $ref: '#/components/schemas/OrderStatusRequest' }
      responses:
        '200': { description: OK }
  /api/v1/admin/orders/{id}/partner:
    parameters:
      - $ref: '#/components/parameters/IdPath'
    post:
      tags: [admin]
      summary: Assign an order to a partner
      description: ABAC hook - the assigned partner then sees the order in /orders.
      requestBody:
        required: true
        content:
          application/json:
            schema:
              type: object
              required: [partner_id]
              properties:
                partner_id: { type: string, format: uuid }
      responses:
        '200': { description: Partner assigned }
        '400': { description: Invalid partner }
  /api/v1/admin/destinations:
    post:
      tags: [admin]
      summary: Create destination
      requestBody:
        required: true
        content:
          application/json:
            schema: { $ref: '#/components/schemas/Destination' }
      responses:
        '201': { description: Created }
  /api/v1/admin/tours:
    post:
      tags: [admin]
      summary: Create tour
      requestBody:
        required: true
        content:
          application/json:
            schema: { $ref: '#/components/schemas/Tour' }
      responses:
        '201': { description: Created }
  /api/v1/admin/vouchers:
    post:
      tags: [admin]
      summary: Create voucher
      requestBody:
        required: true
        content:
          application/json:
            schema: { $ref: '#/components/schemas/Voucher' }
      responses:
        '201': { description: Created }
  /api/v1/admin/sync-jobs:
    get:
      tags: [admin]
      summary: List sync jobs
      responses:
        '200': { description: OK }
  /api/v1/tickets:
    get:
      tags: [tickets]
      summary: List and filter tickets
      description: |
        Returns tickets from all connected MSP servers (Russian rail/air/bus,
        international flights/trains/buses, demo servers). Every item contains
        "translations" with RU and EN views. Historical query parameters keep
        working exactly as before; new filters are additive and bilingual:
        origin/destination/country/carrier/class/q match both Russian and
        English spellings. When origin and destination are both provided,
        transfer itineraries through intermediate hubs are appended after
        direct tickets (or returned alone when there are no direct tickets) in
        the same Ticket shape plus additive transfers/segments; type=train
        prefers all-train connections, while an empty type mixes trains,
        flights and buses.
      security: []
      parameters:
        - { name: type, in: query, schema: { type: string, enum: [flight, train, bus] } }
        - { name: origin, in: query, schema: { type: string } }
        - { name: destination, in: query, schema: { type: string } }
        - { name: from, in: query, schema: { type: string, format: date-time } }
        - { name: source, in: query, schema: { type: string }, description: "Exact source name, e.g. ru_rail_msp_server", example: ru_rail_msp_server }
        - { name: currency, in: query, schema: { type: string }, example: RUB }
        - { name: country, in: query, schema: { type: string }, description: "Matches origin_country OR destination_country", example: Россия }
        - { name: origin_country, in: query, schema: { type: string } }
        - { name: destination_country, in: query, schema: { type: string } }
        - { name: carrier, in: query, schema: { type: string }, example: РЖД }
        - { name: class, in: query, schema: { type: string }, example: купе }
        - { name: q, in: query, schema: { type: string }, description: "Free-text search over cities, countries, carrier, number" }
        - $ref: '#/components/parameters/TicketSort'
        - $ref: '#/components/parameters/Lang'
        - $ref: '#/components/parameters/Page'
        - $ref: '#/components/parameters/PageSize'
      responses:
        '200':
          description: OK
          content:
            application/json:
              schema:
                type: object
                properties:
                  success: { type: boolean }
                  data:
                    type: array
                    items: { $ref: '#/components/schemas/Ticket' }
                  meta: { type: object }
        '400': { description: Invalid filter, from, sort or lang }
  /api/v1/tickets/search:
    get:
      tags: [tickets]
      summary: Search tickets by city, carrier, country or number
      description: Same bilingual filters and origin/destination transfer fallback as GET /api/v1/tickets; default order is price ASC when sort is omitted.
      security: []
      parameters:
        - { name: q, in: query, schema: { type: string } }
        - { name: type, in: query, schema: { type: string, enum: [flight, train, bus] } }
        - { name: origin, in: query, schema: { type: string }, description: Origin city; matches RU and EN names; enables transfer fallback with destination }
        - { name: destination, in: query, schema: { type: string }, description: Destination city; matches RU and EN names; enables transfer fallback with origin }
        - { name: from, in: query, schema: { type: string, format: date-time } }
        - { name: source, in: query, schema: { type: string } }
        - { name: currency, in: query, schema: { type: string } }
        - { name: country, in: query, schema: { type: string } }
        - { name: origin_country, in: query, schema: { type: string } }
        - { name: destination_country, in: query, schema: { type: string } }
        - { name: carrier, in: query, schema: { type: string } }
        - { name: class, in: query, schema: { type: string } }
        - $ref: '#/components/parameters/TicketSort'
        - $ref: '#/components/parameters/Lang'
        - $ref: '#/components/parameters/Page'
        - $ref: '#/components/parameters/PageSize'
      responses:
        '200': { description: OK }
        '400': { description: Invalid filter, sort or lang }
  /api/v1/tickets/russian:
    get:
      tags: [tickets]
      summary: Russian tickets (departure or arrival in Russia)
      description: |
        Convenience filter over the ticket catalog: origin_country or
        destination_country equals Россия/Russia. Includes Russian rail
        (ru_rail_msp_server), air (ru_air_msp_server), bus
        (ru_bus_msp_server), charter (charter_air_msp_server) and demo
        tickets that touch Russia. Supports the same type/origin/destination/
        q/source/currency/carrier/class/sort/lang parameters as GET
        /api/v1/tickets, including bilingual filters and transfer fallback.
      security: []
      parameters:
        - { name: type, in: query, schema: { type: string, enum: [flight, train, bus] } }
        - { name: origin, in: query, schema: { type: string } }
        - { name: destination, in: query, schema: { type: string } }
        - { name: q, in: query, schema: { type: string } }
        - { name: source, in: query, schema: { type: string } }
        - { name: currency, in: query, schema: { type: string } }
        - { name: carrier, in: query, schema: { type: string } }
        - { name: class, in: query, schema: { type: string } }
        - $ref: '#/components/parameters/TicketSort'
        - $ref: '#/components/parameters/Lang'
        - $ref: '#/components/parameters/Page'
        - $ref: '#/components/parameters/PageSize'
      responses:
        '200':
          description: OK
          content:
            application/json:
              schema:
                type: object
                properties:
                  success: { type: boolean }
                  data:
                    type: array
                    items: { $ref: '#/components/schemas/Ticket' }
                  meta: { type: object }
        '400': { description: Invalid filter, sort or lang }
  /api/v1/tickets/calendar:
    get:
      tags: [tickets]
      summary: Cheapest ticket price per departure day (price calendar)
      description: |
        Groups future tickets by UTC departure date and currency. Provide
        either month=YYYY-MM (defaults to the current month) or an explicit
        from/to pair of YYYY-MM-DD dates (inclusive, up to 62 days). Supports
        the same additive ticket filters as GET /api/v1/tickets (type, origin,
        destination, currency, source, country, carrier, class, q) with
        bilingual city/country matching. When several currencies are returned
        the top-level cheapest field is omitted.
      security: []
      parameters:
        - { name: month, in: query, schema: { type: string }, example: "2026-01", description: "Month in YYYY-MM format; ignored when from/to are set" }
        - { name: from, in: query, schema: { type: string, format: date }, example: "2026-01-01", description: "Range start YYYY-MM-DD (requires to)" }
        - { name: to, in: query, schema: { type: string, format: date }, example: "2026-01-31", description: "Range end YYYY-MM-DD, inclusive (requires from)" }
        - { name: type, in: query, schema: { type: string, enum: [flight, train, bus] } }
        - { name: origin, in: query, schema: { type: string }, description: Origin city; matches RU and EN names }
        - { name: destination, in: query, schema: { type: string }, description: Destination city; matches RU and EN names }
        - { name: source, in: query, schema: { type: string } }
        - { name: currency, in: query, schema: { type: string }, example: RUB }
        - { name: country, in: query, schema: { type: string } }
        - { name: origin_country, in: query, schema: { type: string } }
        - { name: destination_country, in: query, schema: { type: string } }
        - { name: carrier, in: query, schema: { type: string } }
        - { name: class, in: query, schema: { type: string } }
        - { name: q, in: query, schema: { type: string } }
      responses:
        '200':
          description: OK
          content:
            application/json:
              schema:
                type: object
                properties:
                  success: { type: boolean }
                  data: { $ref: '#/components/schemas/PriceCalendar' }
        '400': { description: Invalid month/from/to, filter, sort or lang }
  /api/v1/tickets/{id}:
    parameters:
      - $ref: '#/components/parameters/IdPath'
    get:
      tags: [tickets]
      summary: Get ticket by ID
      security: []
      parameters:
        - $ref: '#/components/parameters/Lang'
      responses:
        '200':
          description: OK
          content:
            application/json:
              schema:
                type: object
                properties:
                  success: { type: boolean }
                  data: { $ref: '#/components/schemas/Ticket' }
        '400': { description: Invalid id or lang }
        '404': { description: Not found }
  /api/v1/cities/{city}/packages:
    get:
      tags: [tickets]
      summary: City travel packages (destinations, tours, vouchers, tickets, hotels)
      security: []
      parameters:
        - { name: city, in: path, required: true, schema: { type: string } }
        - $ref: '#/components/parameters/Lang'
      responses:
        '200': { description: OK }
  /api/v1/translate:
    get:
      tags: [translate]
      summary: Translate a single travel term (RU <-> EN)
      description: Offline dictionary of cities, countries, carriers and ticket classes. Unknown terms are returned as-is with found=false.
      security: []
      parameters:
        - { name: text, in: query, required: true, schema: { type: string }, example: Москва }
        - { name: to, in: query, schema: { type: string, enum: [ru, en], default: en }, description: "Target language; lang is accepted as an alias" }
        - { name: lang, in: query, schema: { type: string, enum: [ru, en] }, description: Alias of to }
        - { name: kind, in: query, schema: { type: string, enum: [city, country, carrier, class] }, description: Optional dictionary hint; without it all dictionaries are checked }
      responses:
        '200':
          description: OK
          content:
            application/json:
              schema:
                type: object
                properties:
                  success: { type: boolean }
                  data: { $ref: '#/components/schemas/TranslateResult' }
        '400': { description: Missing text, unsupported language or kind }
    post:
      tags: [translate]
      summary: Translate up to 200 travel terms (RU <-> EN)
      security: []
      requestBody:
        required: true
        content:
          application/json:
            schema: { $ref: '#/components/schemas/TranslateBulkRequest' }
      responses:
        '200':
          description: OK
          content:
            application/json:
              schema:
                type: object
                properties:
                  success: { type: boolean }
                  data:
                    type: object
                    properties:
                      to: { type: string, enum: [ru, en] }
                      count: { type: integer }
                      items:
                        type: array
                        items: { $ref: '#/components/schemas/TranslateResult' }
        '400': { description: Invalid request, too many texts or unsupported language }
  /api/v1/favorites:
    get:
      tags: [favorites]
      summary: List current user favorites
      parameters:
        - { name: entity_type, in: query, schema: { type: string, enum: [ticket, hotel, tour, destination] } }
      responses:
        '200':
          description: OK
          content:
            application/json:
              schema:
                type: object
                properties:
                  success: { type: boolean }
                  data:
                    type: array
                    items: { $ref: '#/components/schemas/Favorite' }
                  meta:
                    type: object
                    properties:
                      total: { type: integer }
        '400': { description: Invalid entity_type }
        '401': { description: Authorization required }
    post:
      tags: [favorites]
      summary: Add a catalog item to favorites (idempotent)
      description: Returns 201 when a new favorite is created and 200 with the existing favorite otherwise. The response includes additive snapshot fields (name, image_url, price, currency, entity) resolved from the catalog.
      requestBody:
        required: true
        content:
          application/json:
            schema: { $ref: '#/components/schemas/AddFavoriteRequest' }
      responses:
        '200':
          description: Already in favorites
          content:
            application/json:
              schema:
                type: object
                properties:
                  success: { type: boolean }
                  data: { $ref: '#/components/schemas/Favorite' }
        '201':
          description: Created
          content:
            application/json:
              schema:
                type: object
                properties:
                  success: { type: boolean }
                  data: { $ref: '#/components/schemas/Favorite' }
        '400': { description: Invalid request body or entity_id }
        '401': { description: Authorization required }
        '404': { description: Catalog entity not found }
  /api/v1/favorites/{id}:
    parameters:
      - $ref: '#/components/parameters/IdPath'
    delete:
      tags: [favorites]
      summary: Remove a favorite by favorite ID
      responses:
        '200':
          description: Deleted
          content:
            application/json:
              schema:
                type: object
                properties:
                  success: { type: boolean }
                  data:
                    type: object
                    properties:
                      deleted: { type: boolean }
                      id: { type: string, format: uuid }
        '400': { description: Invalid id }
        '401': { description: Authorization required }
        '404': { description: Favorite not found }
  /api/v1/favorites/entity/{entity_type}/{entity_id}:
    delete:
      tags: [favorites]
      summary: Remove a favorite by entity type and entity ID
      parameters:
        - { name: entity_type, in: path, required: true, schema: { type: string, enum: [ticket, hotel, tour, destination] } }
        - { name: entity_id, in: path, required: true, schema: { type: string, format: uuid } }
      responses:
        '200':
          description: Deleted
          content:
            application/json:
              schema:
                type: object
                properties:
                  success: { type: boolean }
                  data:
                    type: object
                    properties:
                      deleted: { type: boolean }
                      entity_type: { type: string }
                      entity_id: { type: string, format: uuid }
        '400': { description: Invalid entity_type or entity_id }
        '401': { description: Authorization required }
        '404': { description: Favorite not found }
  /api/v1/price-alerts:
    get:
      tags: [price-alerts]
      summary: List current user price alerts
      parameters:
        - { name: kind, in: query, schema: { type: string, enum: [ticket, hotel] } }
      responses:
        '200':
          description: OK
          content:
            application/json:
              schema:
                type: object
                properties:
                  success: { type: boolean }
                  data:
                    type: array
                    items: { $ref: '#/components/schemas/PriceAlert' }
                  meta:
                    type: object
                    properties:
                      total: { type: integer }
        '400': { description: Invalid kind }
        '401': { description: Authorization required }
    post:
      tags: [price-alerts]
      summary: Create a price alert
      description: |
        Creates an alert for a ticket route (kind=ticket, origin_city and
        destination_city required) or a hotel city (kind=hotel, city required).
        target_price > 0 notifies when the minimum price reaches the target;
        target_price = 0 notifies on any price drop. The current minimum price
        is stored as a baseline without sending a notification.
      requestBody:
        required: true
        content:
          application/json:
            schema: { $ref: '#/components/schemas/PriceAlert' }
      responses:
        '201':
          description: Created
          content:
            application/json:
              schema:
                type: object
                properties:
                  success: { type: boolean }
                  data: { $ref: '#/components/schemas/PriceAlert' }
        '400': { description: Validation error }
        '401': { description: Authorization required }
  /api/v1/price-alerts/{id}:
    parameters:
      - $ref: '#/components/parameters/IdPath'
    get:
      tags: [price-alerts]
      summary: Get a price alert by ID
      responses:
        '200':
          description: OK
          content:
            application/json:
              schema:
                type: object
                properties:
                  success: { type: boolean }
                  data: { $ref: '#/components/schemas/PriceAlert' }
        '400': { description: Invalid id }
        '401': { description: Authorization required }
        '404': { description: Not found }
    patch:
      tags: [price-alerts]
      summary: Update active flag, target price or currency
      requestBody:
        required: true
        content:
          application/json:
            schema: { $ref: '#/components/schemas/UpdatePriceAlertRequest' }
      responses:
        '200':
          description: Updated
          content:
            application/json:
              schema:
                type: object
                properties:
                  success: { type: boolean }
                  data: { $ref: '#/components/schemas/PriceAlert' }
        '400': { description: Invalid id or body }
        '401': { description: Authorization required }
        '404': { description: Not found }
    delete:
      tags: [price-alerts]
      summary: Delete a price alert
      responses:
        '200':
          description: Deleted
          content:
            application/json:
              schema:
                type: object
                properties:
                  success: { type: boolean }
                  data:
                    type: object
                    properties:
                      deleted: { type: boolean }
                      id: { type: string, format: uuid }
        '400': { description: Invalid id }
        '401': { description: Authorization required }
        '404': { description: Not found }
  /api/v1/price-alerts/{id}/check:
    parameters:
      - $ref: '#/components/parameters/IdPath'
    post:
      tags: [price-alerts]
      summary: Evaluate a price alert immediately
      description: Recomputes the current minimum price and sends a push notification if the alert is active and its rule triggers.
      responses:
        '200':
          description: Evaluation result
          content:
            application/json:
              schema:
                type: object
                properties:
                  success: { type: boolean }
                  data: { $ref: '#/components/schemas/PriceAlertResult' }
        '400': { description: Invalid id }
        '401': { description: Authorization required }
        '404': { description: Not found }
  /api/v1/devices:
    get:
      tags: [push]
      summary: List current user devices
      responses:
        '200': { description: OK }
  /api/v1/devices/register:
    post:
      tags: [push]
      summary: Register iOS or Android device token
      requestBody:
        required: true
        content:
          application/json:
            schema: { $ref: '#/components/schemas/DeviceToken' }
      responses:
        '201': { description: Registered }
  /api/v1/devices/{token}:
    delete:
      tags: [push]
      summary: Unregister device token
      parameters:
        - { name: token, in: path, required: true, schema: { type: string } }
      responses:
        '200': { description: OK }
  /api/v1/admin/push:
    get:
      tags: [push]
      summary: Push notification history
      responses:
        '200': { description: OK }
    post:
      tags: [push]
      summary: Send push to one user or all devices
      requestBody:
        required: true
        content:
          application/json:
            schema: { $ref: '#/components/schemas/PushRequest' }
      responses:
        '200': { description: Sent }
  /api/v1/admin/push/provider:
    get:
      tags: [push]
      summary: Current push provider
      responses:
        '200': { description: OK }
  /api/v1/admin/price-alerts/check:
    post:
      tags: [price-alerts, admin]
      summary: Evaluate all active price alerts (admin)
      description: Runs one evaluation pass over every active price alert and sends push notifications for triggered alerts. The same pass runs in the background every PRICE_ALERT_INTERVAL (default 5m).
      responses:
        '200':
          description: Run summary
          content:
            application/json:
              schema:
                type: object
                properties:
                  success: { type: boolean }
                  data: { $ref: '#/components/schemas/PriceAlertRun' }
        '401': { description: Authorization required }
        '403': { description: Admin role required }
  /api/v1/admin/tickets:
    post:
      tags: [admin]
      summary: Create ticket
      requestBody:
        required: true
        content:
          application/json:
            schema: { $ref: '#/components/schemas/Ticket' }
      responses:
        '201': { description: Created }
  /ws:
    get:
      tags: [realtime]
      summary: WebSocket geolocation
      description: |
        Upgrade to WebSocket. Query parameters: room, user_id, name.
        Client messages:
        {"type":"location","location":{"lat":55.75,"lng":37.62,"accuracy":5}}
        {"type":"join","room":"global"}
        {"type":"chat","message":"hello"}
        Server messages: snapshot, presence, location.
      security: []
      parameters:
        - { name: room, in: query, schema: { type: string, default: global } }
        - { name: user_id, in: query, schema: { type: string, format: uuid } }
        - { name: name, in: query, schema: { type: string } }
      responses:
        '101': { description: Switching Protocols }
`
