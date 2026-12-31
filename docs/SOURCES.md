# Источники данных GoTravel

Каталог GoTravel собирается из нескольких источников. Все встроенные источники
работают **без API-ключей**: публичные REST API не требуют авторизации, а
MSP-агрегаторы генерируют предложения локально. Это значит, что проект можно
поднять и показать без регистраций, токенов и платных тарифов. Дополнительно
можно подключить внешние MSP/API серверы по REST или gRPC (в том числе с
API-ключом) через секцию `integrations` — см. «Внешние интеграции».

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
| `countryjson` | public-api | `https://cdn.jsdelivr.net/npm/country-json/src/country-by-capital-city.json` | нет | страны и столицы (245) |
| `open_countries` | public-api | `https://cdn.jsdelivr.net/gh/mledoze/countries@master/countries.json` | нет | страны, столицы, ISO-коды, регионы и субрегионы (250) |
| `wikivoyage` | public-api | `https://en.wikivoyage.org/w/api.php` | нет | реальные путеводители, описания, координаты и фото 40 городов + 40 городских туров |
| `osm_overpass` | public-api | `https://overpass-api.de/api/interpreter` | нет | реальные POI в 10 городах: 10 направлений и 20 туров (ODbL) |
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
| `rest_demo_msp` | msp (external REST) | `http://127.0.0.1:9091` | нет | направления, туры, билеты, отели (фото) через REST |
| `grpc_demo_msp` | msp (external gRPC) | `127.0.0.1:9090` | нет | направления, туры, билеты, отели (фото) через gRPC |

Типы:

- **public-api** — реальный HTTP-запрос к открытому API, парсинг JSON, запись в БД.
- **msp** — локальный генератор предложений, имитирующий MSP-партнёра. Нужен, чтобы
  показать агрегацию нескольких провайдеров и чтобы демо работало офлайн.
- **msp (external REST/gRPC)** — внешний MSP/API сервер, подключённый через
  `internal/adapter/external`. В комплекте идут два демо-сервера
  (`rest_demo_msp`, `grpc_demo_msp`), которые поднимаются вместе с приложением и
  проходят весь путь синхронизации; реальные партнёры настраиваются в
  `integrations.connectors` (см. раздел «Внешние интеграции»).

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

### `countryjson`

- **Что тянет:** 245 стран и их столиц.
- **Запрос:** `GET https://cdn.jsdelivr.net/npm/country-json/src/country-by-capital-city.json`
- **Ключ:** не нужен (статический JSON на jsDelivr CDN).
- **Маппинг:** столица → destination, плюс один тур на столицу; записи с пустой
  столицей и дубликаты пропускаются.
- **External ID:** `countryjson:city:<City>`, `countryjson:tour:<City>`.

### `open_countries`

- **Что тянет:** 250 стран: общее название, столица, ISO2/ISO3, регион и
  субрегион.
- **Запрос:** `GET https://cdn.jsdelivr.net/gh/mledoze/countries@master/countries.json`
- **Ключ:** не нужен (открытый набор `mledoze/countries` на jsDelivr CDN).
- **Маппинг:** столица → destination (регион и субрегион попадают в
  `description`), плюс один тур на столицу. Записи без столицы пропускаются.
- **External ID:** `open_countries:city:<ISO2>:<Capital>`,
  `open_countries:tour:<ISO2>:<Capital>`.

### `wikivoyage`

- **Что тянет:** вступления реальных путеводителей Wikivoyage (MediaWiki API),
  координаты городов и главное фото страницы через `pageimages`.
- **Запрос:** два batch-запроса по 20 городов:
  `GET https://en.wikivoyage.org/w/api.php?action=query&format=json&formatversion=2&prop=extracts|pageimages|coordinates&exintro=1&explaintext=1&exlimit=max&piprop=thumbnail&pithumbsize=1200&colimit=max&redirects=1&titles=...`
- **Ключ:** не нужен. Обязателен информативный `User-Agent`
  (`GoTravel/1.6 (https://github.com/JamikKhidirov/TravelGo; travel aggregator)`),
  иначе Wikimedia ограничивает запросы.
- **Города:** 40 популярных направлений: Москва, Санкт-Петербург, Сочи, Казань,
  Екатеринбург, Новосибирск, Владивосток, Калининград, Иркутск, Мурманск,
  Париж, Лондон, Рим, Барселона, Амстердам, Прага, Вена, Венеция, Стамбул,
  Дубай, Абу-Даби, Каир, Марракеш, Кейптаун, Токио, Киото, Бангкок, Пхукет,
  Сингапур, Сеул, Пекин, Гонконг, Бали, Дели, Тбилиси, Ереван, Нью-Йорк,
  Лос-Анджелес, Рио-де-Жанейро и Сидней.
- **Маппинг:** одна страница → одно направление (`city = title`,
  `country` из закреплённой таблицы, `description` = очищенный экстракт +
  координаты) и один городской тур «City Highlights — <город>» с тем же фото.
  Редиректы и нормализация заголовков отслеживаются, отсутствующие страницы
  пропускаются.
- **Что реальное, а что оценка:** описание, координаты, название и фото — из
  Wikivoyage/Wikimedia; цена, рейтинг, длительность 3–6 дней и дата старта —
  детерминированные оценки каталога (`catalog.PriceFor`/`RatingFor`), потому что
  Wikivoyage не продаёт туры. Если у страницы нет `pageimages`, используется
  детерминированный `picsum.photos`.
- **External ID:** `wikivoyage:city:<pageid>`, `wikivoyage:tour:<pageid>`.
- **Лимиты и кеш:** клиент 15 секунд, 12 секунд на batch (два batch = максимум
  ~24 секунды), кеш 10 минут; при сбое обоих batch источник завершается ошибкой,
  но ранее сохранённые записи в PostgreSQL остаются.
- **Атрибуция:** текст Wikivoyage — CC BY-SA, фотографии — по лицензиям
  соответствующих файлов Wikimedia Commons.
- **Объём на чистой БД:** 40 направлений и 40 туров.

### `osm_overpass`

- **Что тянет:** реальные объекты OpenStreetMap с тегом
  `tourism=attraction|museum|viewpoint|gallery|theme_park|zoo` и непустым
  `name` в центрах 10 городов: Москва, Санкт-Петербург, Сочи, Париж, Рим,
  Барселона, Стамбул, Дубай, Токио, Бангкок.
- **Запрос:** один GET к
  `https://overpass-api.de/api/interpreter?data=<Overpass QL>`: для каждого города
  свой `nwr["tourism"~"^(attraction|museum|viewpoint|gallery|theme_park|zoo)$"]["name"](bbox); out center tags 2;`.
  Один запрос возвращает 20 элементов (~13 КБ JSON) — это укладывается в лимит
  публичного endpoint и не требует 10 отдельных запросов, которые он
  троттлит.
- **Ключ:** не нужен; отправляется тот же `User-Agent` `GoTravel/1.6 (...)`,
  retry на 429/5xx и сетевые ошибки — через `internal/adapter/httpx`.
- **Маппинг:** 10 bbox → 10 направлений; каждый именованный POI → тур на
  1 день «<название> (<город>)» с точной привязкой к своему направлению
  (sync сохраняет соответствие adapter UUID → ID в PostgreSQL). В описании:
  категория, город, страна, координаты, адрес (`addr:street`/`addr:housenumber`),
  ссылка Wikipedia при наличии тега и обязательная строка
  `Data: OpenStreetMap contributors (ODbL).`
- **Что реальное, а что оценка:** название, категория, координаты, адрес,
  Wikipedia-ссылка — реальные из OSM; цена (15–120 USD), рейтинг и дата старта
  (1–14 дней от текущей даты) — детерминированные оценки каталога, так как OSM
  не продаёт билеты. Фото: `image` (URL или имя файла) или
  `wikimedia_commons` → `https://commons.wikimedia.org/wiki/Special:FilePath/<file>?width=800`;
  если тегов нет — детерминированный `picsum.photos`.
- **External ID:** `osm_overpass:city:<slug>`, `osm_overpass:tour:<slug>:<type>-<id>`.
- **Лимиты и кеш:** таймаут 20 секунд на запрос, общий бюджет fetch 30 секунд,
  кеш 15 минут. При недоступности Overpass источник завершается ошибкой, не
  расходуя весь 120-секундный sync; уже сохранённые записи не удаляются.
- **Атрибуция:** данные OpenStreetMap contributors, лицензия ODbL.
- **Объём на чистой БД:** 10 направлений и 20 туров.

> REST Countries (`restcountries.com`) больше не подходит: версии v1–v4 отключены,
> а v5 требует API-ключ. Поэтому используются World Bank, CountryJSON и
> Open Countries — тоже открытые и без ключа.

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

### Российские и региональные MSP-серверы (125 серверов)

Пакет `internal/adapter/regional` добавляет 125 MSP-серверов: 15 базовых
(`regional.go`), 30 дополнительных (`extra.go`), ещё 30 (`extra2.go`) и 50 новых
(`extra3.go`: 15 ЖД, 15 авиа и 20 отельных серверов). Они не делают HTTP-запросов,
работают офлайн, не требуют ключей и регистрируются в `cmd/server/main.go` через
`regional.AllSources()`. Данные российских серверов хранятся на русском языке и в
рублях (`RUB`); международные — на английском и в долларах (`USD`). Для всех
билетов API отдаёт перевод RU/EN (см. ниже), а каждый билет и отель — фотографии
(`image_url` + галерея `photos`).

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

#### Дополнительные 30 серверов (extra2.go)

| Источник | Тип билета / данные | Валюта | Кол-во | Примеры |
|---|---|---|---|---|
| `ru_rail_caucasus_msp_server` | `train` | RUB | 36 | Москва → Грозный, Ростов-на-Дону → Махачкала, Грозный → Махачкала |
| `ru_rail_center_south_msp_server` | `train` | RUB | 30 | Москва → Воронеж, Курск → Белгород, Воронеж → Краснодар |
| `ru_rail_volga_south_msp_server` | `train` | RUB | 30 | Казань → Волгоград, Самара → Сочи, Волгоград → Махачкала |
| `ru_rail_ural_south_msp_server` | `train` | RUB | 28 | Екатеринбург → Самара, Уфа → Волгоград, Пермь → Казань |
| `ru_rail_siberia_south_msp_server` | `train` | RUB | 28 | Новосибирск → Москва, Иркутск → Красноярск, Казань → Москва |
| `ru_rail_crimea_extra_msp_server` | `train` | RUB | 26 | Москва → Симферополь, Симферополь → Ялта, Керчь → Феодосия |
| `ru_air_caucasus_msp_server` | `flight` | RUB | 32 | Москва → Махачкала, Санкт-Петербург → Минеральные Воды, Казань → Махачкала |
| `ru_air_crimea_msp_server` | `flight` | RUB | 32 | Москва → Симферополь, Екатеринбург → Сочи, Москва → Калининград |
| `ru_air_center_msp_server` | `flight` | RUB | 32 | Москва → Воронеж, Москва → Архангельск, Москва → Мурманск |
| `ru_air_volga_extra_msp_server` | `flight` | RUB | 32 | Москва → Казань, Казань → Екатеринбург, Волгоград → Ростов-на-Дону |
| `ru_bus_caucasus_extra_msp_server` | `bus` | RUB | 32 | Грозный → Махачкала, Пятигорск → Махачкала, Махачкала → Дербент |
| `ru_bus_volga_msp_server` | `bus` | RUB | 30 | Казань → Самара, Самара → Уфа, Пенза → Саратов |
| `ru_bus_center_extra_msp_server` | `bus` | RUB | 30 | Москва → Воронеж, Тула → Курск, Тверь → Санкт-Петербург |
| `ru_bus_south_extra_msp_server` | `bus` | RUB | 30 | Ростов-на-Дону → Махачкала, Краснодар → Сочи, Анапа → Симферополь |
| `ru_bus_siberia_extra_msp_server` | `bus` | RUB | 28 | Новосибирск → Красноярск, Иркутск → Улан-Удэ, Владивосток → Хабаровск |
| `cis_rail_extra_msp_server` | `train` | USD | 28 | Москва → Минск, Алматы → Ташкент, Баку → Тбилиси |
| `intl_rail_extra_msp_server` | `train` | USD | 30 | Париж → Лондон, Берлин → Прага, Рим → Флоренция |
| `intl_air_extra_msp_server` | `flight` | USD | 30 | Лондон → Дубай, Париж → Стамбул, Дубай → Бангкок |
| `intl_bus_extra_msp_server` | `bus` | USD | 30 | Париж → Лион, Берлин → Варшава, Лиссабон → Порто |
| `lowcost_air_extra_msp_server` | `flight` | USD | 30 | Лондон → Рим, Париж → Барселона, Афины → Рим |
| `ru_hotel_msp_server` | 10 направлений + 24 тура | RUB | 34 | Москва, Санкт-Петербург, Сочи, Казань, Мурманск |
| `ru_sanatorium_caucasus_msp_server` | 10 направлений + 24 тура | RUB | 34 | Кисловодск, Пятигорск, Ессентуки, Махачкала, Дербент |
| `ru_children_tour_msp_server` | 8 направлений + 18 туров | RUB | 26 | Москва, Казань, Сочи, Суздаль, Великий Устюг |
| `ru_weekend_tour_msp_server` | 10 направлений + 24 тура | RUB | 34 | Тула, Калуга, Тверь, Сергиев Посад, Переславль-Залесский |
| `ru_gastrotour_msp_server` | 10 направлений + 20 туров | RUB | 30 | Казань, Ростов-на-Дону, Уфа, Владикавказ, Ярославль |
| `ru_eco_tour_msp_server` | 10 направлений + 20 туров | RUB | 30 | Иркутск, Листвянка, Ольхон, Горно-Алтайск, Сортавала |
| `ru_active_tour_msp_server` | 10 направлений + 20 туров | RUB | 30 | Сочи, Красная Поляна, Шерегеш, Мурманск, Камчатка |
| `ru_culture_tour_msp_server` | 10 направлений + 24 тура | RUB | 34 | Москва, Санкт-Петербург, Суздаль, Великий Новгород, Псков |
| `cis_tour_extra_msp_server` | 12 направлений + 22 тура | RUB | 34 | Минск, Брест, Алматы, Ташкент, Самарканд, Баку, Тбилиси, Ереван |
| `intl_tour_extra_msp_server` | 20 направлений + 24 тура | RUB | 44 | Дубай, Стамбул, Париж, Рим, Барселона, Токио, Пхукет, Мале |

#### Новые 50 серверов (extra3.go): 15 ЖД, 15 авиа, 20 отелей

Все 50 серверов отдают фотографии: билеты — `image_url` и `photos` (3 фото),
отели — `image_url` (обложка) и `photos` (5 фото), плюс удобства (`amenities`),
звёздность, рейтинг и цену за ночь.

**ЖД (15 серверов):**

| Источник | Валюта | Кол-во | Примеры |
|---|---|---|---|
| `ru_rail_center_extra_msp_server` | RUB | 32 | Москва → Владимир, Иваново, Кострома, Ярославль, Смоленск, Псков |
| `ru_rail_blacksoil_msp_server` | RUB | 32 | Воронеж → Липецк, Тамбов, Курск, Белгород, Ростов-на-Дону, Краснодар |
| `ru_rail_north_extra_msp_server` | RUB | 32 | Санкт-Петербург → Мурманск, Петрозаводск, Архангельск, Калининград |
| `ru_rail_volga_extra_msp_server` | RUB | 32 | Казань → Самара, Ульяновск, Чебоксары, Самара → Уфа, Оренбург |
| `ru_rail_south_extra_msp_server` | RUB | 32 | Ростов-на-Дону → Сочи, Анапа, Геленджик, Пятигорск, Кисловодск |
| `ru_rail_ural_extra_msp_server` | RUB | 32 | Екатеринбург → Челябинск, Уфа, Пермь, Тюмень, Сургут, Салехард |
| `ru_rail_siberia_extra_msp_server` | RUB | 32 | Новосибирск → Красноярск, Иркутск, Омск, Томск, Норильск |
| `ru_rail_fareast_extra_msp_server` | RUB | 32 | Владивосток → Хабаровск, Якутск, Магадан, Анадырь, Петропавловск-Камчатский |
| `ru_rail_caucasus_extra_msp_server` | RUB | 32 | Грозный → Владикавказ, Нальчик, Махачкала, Дербент, Магас |
| `ru_rail_tourist_msp_server` | RUB | 30 | Золотое кольцо, Москва → Суздаль, Великий Новгород, Псков, Сортавала |
| `ru_rail_express_msp_server` | RUB | 30 | Сапсан/Ласточка: Москва → Санкт-Петербург, Тверь, Владимир, Казань |
| `ru_rail_night_msp_server` | RUB | 32 | Ночные поезда: Москва → Мурманск, Архангельск, Сочи, Анапа, Калининград |
| `cis_rail_extra2_msp_server` | USD | 30 | Москва → Минск, Алматы, Ташкент, Баку, Тбилиси, Ереван |
| `intl_rail_extra2_msp_server` | USD | 32 | Париж → Лондон, Берлин → Прага, Вена → Будапешт, Рим → Флоренция |
| `eu_rail_extra_msp_server` | USD | 32 | Лондон → Дублин, Стокгольм → Осло, Афины → София, Загреб → Сплит |

**Авиа (15 серверов):**

| Источник | Валюта | Кол-во | Примеры |
|---|---|---|---|
| `ru_air_center_extra_msp_server` | RUB | 32 | Москва → Воронеж, Белгород, Курск, Орёл, Вологда, Архангельск |
| `ru_air_northwest_extra_msp_server` | RUB | 32 | Санкт-Петербург → Мурманск, Архангельск, Калининград, Сыктывкар |
| `ru_air_south_extra_msp_server` | RUB | 32 | Ростов-на-Дону → Сочи, Анапа, Геленджик, Симферополь, Севастополь |
| `ru_air_ural_extra_msp_server` | RUB | 32 | Екатеринбург → Челябинск, Уфа, Пермь, Тюмень, Сургут, Салехард |
| `ru_air_siberia_extra_msp_server` | RUB | 32 | Новосибирск → Красноярск, Иркутск, Омск, Томск, Норильск, Якутск |
| `ru_air_fareast_extra_msp_server` | RUB | 32 | Владивосток → Хабаровск, Южно-Сахалинск, Магадан, Анадырь, Москва |
| `ru_air_caucasus_extra_msp_server` | RUB | 32 | Махачкала → Грозный, Владикавказ, Нальчик, Дербент, Минеральные Воды |
| `ru_air_crimea_extra_msp_server` | RUB | 32 | Симферополь → Севастополь, Ялта, Керчь, Москва, Санкт-Петербург |
| `ru_air_lowcost_msp_server` | RUB | 32 | Победа/Smartavia/Red Wings/UTair: Москва → Казань, Сочи, Махачкала |
| `ru_air_regional_msp_server` | RUB | 32 | Казань → Самара, Уфа, Пермь, Екатеринбург, Тюмень, Сургут |
| `cis_air_extra_msp_server` | USD | 30 | Москва → Минск, Алматы, Астана, Ташкент, Баку, Тбилиси, Ереван |
| `intl_air_extra2_msp_server` | USD | 32 | Лондон → Дубай, Париж → Стамбул, Дубай → Бангкок, Нью-Йорк → Майами |
| `intl_air_asia_msp_server` | USD | 30 | Токио → Сеул, Пекин, Шанхай, Бангкок, Сингапур, Дели, Мале |
| `intl_air_middleeast_msp_server` | USD | 32 | Дубай → Доха, Эр-Рияд, Маскат, Каир, Стамбул, Анталья, Хургада |
| `intl_air_europe_msp_server` | USD | 32 | Париж → Лондон, Рим, Мадрид, Барселона, Берлин → Прага, Вена, Рим |

**Отели (20 серверов, фото галереи):**

| Источник | Валюта | Отелей | Города |
|---|---|---|---|
| `ru_hotel_moscow_msp_server` | RUB | 18 | Москва (центр, Арбат, Тверская, Сити, ВДНХ, Сокольники) |
| `ru_hotel_spb_msp_server` | RUB | 18 | Санкт-Петербург, Выборг |
| `ru_hotel_sochi_msp_server` | RUB | 20 | Сочи, Красная Поляна, Анапа, Геленджик, Туапсе, Новороссийск |
| `ru_hotel_crimea_msp_server` | RUB | 18 | Ялта, Севастополь, Симферополь, Керчь, Феодосия, Евпатория |
| `ru_hotel_caucasus_msp_server` | RUB | 22 | Пятигорск, Кисловодск, Ессентуки, Нальчик, Владикавказ, Грозный, Махачкала, Дербент, Магас, Черкесск, Ставрополь |
| `ru_hotel_golden_ring_msp_server` | RUB | 20 | Ярославль, Кострома, Владимир, Суздаль, Иваново, Ростов Великий, Сергиев Посад, Переславль-Залесский |
| `ru_hotel_volga_msp_server` | RUB | 22 | Казань, Самара, Нижний Новгород, Саратов, Волгоград, Ульяновск, Чебоксары, Йошкар-Ола, Пенза, Киров, Саранск, Астрахань |
| `ru_hotel_ural_msp_server` | RUB | 22 | Екатеринбург, Челябинск, Уфа, Пермь, Тюмень, Курган, Магнитогорск, Оренбург, Ижевск, Сургут, Ханты-Мансийск, Салехард |
| `ru_hotel_siberia_msp_server` | RUB | 20 | Новосибирск, Красноярск, Иркутск, Омск, Томск, Кемерово, Барнаул, Улан-Удэ, Чита, Норильск |
| `ru_hotel_baikal_msp_server` | RUB | 15 | Иркутск, Листвянка, Ольхон, Улан-Удэ, Северобайкальск |
| `ru_hotel_altai_msp_server` | RUB | 15 | Барнаул, Горно-Алтайск, Белокуриха, Чемал, Акташ |
| `ru_hotel_karelia_msp_server` | RUB | 15 | Петрозаводск, Сортавала, Рускеала, Кондопога, Кемь |
| `ru_hotel_kaliningrad_msp_server` | RUB | 14 | Калининград, Светлогорск, Зеленоградск, Выборг |
| `ru_hotel_fareast_msp_server` | RUB | 16 | Владивосток, Хабаровск, Южно-Сахалинск, Якутск, Магадан, Анадырь, Петропавловск-Камчатский |
| `ru_hotel_sanatorium_msp_server` | RUB | 20 | Санатории и спа-отели: Сочи, Анапа, Кисловодск, Пятигорск, Ессентуки, Белокуриха, Светлогорск |
| `intl_hotel_turkey_msp_server` | USD | 20 | Стамбул, Анталья, Бодрум, Кемер, Анкара |
| `intl_hotel_uae_msp_server` | USD | 18 | Дубай, Абу-Даби, Шарджа |
| `intl_hotel_europe_msp_server` | USD | 24 | Париж, Лондон, Берлин, Рим, Милан, Венеция, Мадрид, Барселона, Амстердам, Прага, Вена, Варшава, Будапешт, Цюрих, Женева, Лиссабон, Порто, Афины, Стокгольм, Осло, Копенгаген, Хельсинки, Дублин |
| `intl_hotel_asia_msp_server` | USD | 22 | Токио, Сеул, Пекин, Шанхай, Бангкок, Пхукет, Чиангмай, Паттайя, Сингапур, Куала-Лумпур, Дели, Мумбаи, Гоа, Мале |
| `intl_hotel_egypt_msp_server` | USD | 18 | Каир, Хургада, Шарм-эль-Шейх, Луксор, Марса-Алам |

Итого после синхронизации в каталоге **142 источника** (141 без
`mock_msp_server`): 7 публичных API, 125 региональных MSP-серверов, 8 базовых
MSP и 2 внешних REST/gRPC интеграции. Региональные источники дают **2210+ билетов**
(60 транспортных серверов, включая 30 новых ЖД/авиа), **245 направлений и 537
туров**, а также **377 отелей** с фото галереями (20 отельных серверов: 15
российских и 5 международных). Вместе с базовыми MSP, публичными API и внешними
интеграциями в каталоге **1 406 направлений, 1 741 тур, более 2300 билетов и
389 отелей**; все цены в `RUB`/`USD`.
Билеты доступны через `GET /api/v1/tickets`, `GET /api/v1/tickets/search`,
`GET /api/v1/tickets/russian` и `GET /api/v1/tickets/{id}`, отели — через
`GET /api/v1/hotels`, `GET /api/v1/hotels/search`, `GET /api/v1/hotels/{id}` и
`GET /api/v1/cities/{city}/hotels`.

## Внешние интеграции (REST и gRPC)

Пакет `internal/adapter/external` подключает сторонние MSP/API серверы по двум
протоколам. Каждый коннектор реализует те же интерфейсы, что и встроенные
источники (`Source`, `FetchTickets`, `FetchHotels`, `Ping`), поэтому его данные
попадают в PostgreSQL обычным синком и отдаются всеми штатными эндпоинтами.

Конфигурация — `integrations` в `configs/config.yaml`:

```yaml
integrations:
  demo_rest: { enabled: true, addr: 127.0.0.1:9091 }
  demo_grpc: { enabled: true, addr: 127.0.0.1:9090 }
  connectors:
    - name: rest_demo_msp
      protocol: rest
      url: http://127.0.0.1:9091
      enabled: true
      capabilities: [destinations, tours, tickets, hotels]
    - name: grpc_demo_msp
      protocol: grpc
      url: 127.0.0.1:9090
      grpc_method: /gotravel.msp.v1.MSP
      enabled: true
      capabilities: [destinations, tours, tickets, hotels]
    - name: partner_rest          # пример реального партнёра (выключен)
      protocol: rest
      url: https://partner.example.com/api/msp
      api_key: ""
      enabled: false
      capabilities: [tickets, hotels]
```

Переменные окружения: `EXTERNAL_INTEGRATIONS_ENABLED=false` (выключить все
коннекторы и демо-серверы), `MSP_REST_DEMO_ADDR`, `MSP_GRPC_DEMO_ADDR`, а для
каждого коннектора — `MSP_URL_<NAME>`, `MSP_API_KEY_<NAME>`,
`MSP_ENABLED_<NAME>` (имя в верхнем регистре, не-буквы заменяются на `_`,
например `partner_rest` → `MSP_URL_PARTNER_REST`).

### REST-контракт

`protocol: rest`, `url` — базовый URL. Коннектор делает `GET`:

| Путь | Ответ |
|---|---|
| `/health` | `2xx` — здоров (если 404, проверяется базовый URL) |
| `/destinations` | JSON-массив `Destination` или `{"success":true,"data":[...]}` |
| `/tours` | JSON-массив `Tour` или `{"items":[...]}` |
| `/tickets` | JSON-массив `Ticket` |
| `/hotels` | JSON-массив `Hotel` |

Если `api_key` задан, он отправляется в `Authorization: Bearer <key>` (или в
заголовке `api_key_header`). `404` на ресурс означает «нет данных» для этой
возможности; возможности вне `capabilities` не запрашиваются. Ответы
нормализуются: `source`/`provider` = имя коннектора, пустые `external_id`,
`image_url` и `photos` заполняются автоматически, `translations` не принимаются
от внешнего сервера (переводы делает `internal/i18n`).

### gRPC-контракт

`protocol: grpc`, `url` — `host:port` (поддерживаются префиксы `grpc://`,
`grpcs://`, `http://`, `https://`; TLS для `grpcs://`/`https://`). Проверка
здоровья — стандартный `grpc.health.v1.Health/Check`; если health-сервис не
зарегистрирован, `Ping` вызывает каталог. Данные запрашиваются унарными
методами сервиса `grpc_method` (по умолчанию `/gotravel.msp.v1.MSP`):
`GetDestinations`, `GetTours`, `GetTickets`, `GetHotels`. Запрос — `{}`,
ответ — `{"items":[...]}` или `{"data":[...]}` (или просто массив). Вызовы идут
с content-subtype `json` (`application/grpc+json`), поэтому сервер может быть
написан на любом языке — достаточно зарегистрировать JSON-кодек с именем
`json`. Демо-сервер `external.NewGRPCDemoServer` показывает эталонную
реализацию.

### Эндпоинты интеграций

| Метод | Путь | Доступ | Назначение |
|---|---|---|---|
| GET | `/api/v1/integrations` | публичный | список коннекторов: протокол, URL, enabled, наличие ключа, capabilities |
| POST | `/api/v1/integrations/{name}/test` | admin | ping коннектора (REST `/health` или gRPC Health/Check) |
| POST | `/api/v1/sync/sources/{name}` | admin | синхронизировать один источник по имени |

Демо-серверы поднимаются в том же процессе на `127.0.0.1:9091` (REST) и
`127.0.0.1:9090` (gRPC); их можно выключить (`enabled: false` или
`EXTERNAL_INTEGRATIONS_ENABLED=false`) и заменить реальными партнёрами.

### Отели и фотографии

- `GET /api/v1/hotels` — фильтры `city`, `country`, `q` (билингвально RU/EN),
  `source`, `min_stars`, `min_rating`, `max_price`, `sort` (`price_asc`,
  `price_desc`, `rating_desc`, `stars_desc`), `page`, `page_size`;
- `GET /api/v1/hotels/search` — алиас с теми же фильтрами;
- `GET /api/v1/hotels/{id}` — отель по UUID;
- `GET /api/v1/cities/{city}/hotels` — отели города (RU/EN название);
- `GET /api/v1/cities/{city}/packages` дополнительно содержит ключ `hotels`.

Каждый отель содержит `image_url` (обложка) и `photos` (галерея, `photos[0] ==
image_url`), `amenities`, `stars`, `rating`, `price_per_night`, `currency`.
Каждый билет и сегмент пересадки содержит `image_url` и `photos`.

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
| Билет | `tickets` | `(source, external_id)` | type, origin/destination, departure/arrival, price, carrier, image_url, photos |
| Отель | `hotels` | `(source, external_id)` | name, city, country, stars, rating, price_per_night, currency, image_url, photos, amenities |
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

# синхронизация одного источника (например, внешней интеграции)
curl -X POST http://localhost:8080/api/v1/sync/sources/grpc_demo_msp \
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

# внешние интеграции и проверка связи (admin для POST)
curl http://localhost:8080/api/v1/integrations
curl -X POST http://localhost:8080/api/v1/integrations/grpc_demo_msp/test \
  -H "Authorization: Bearer <token>"

# данные по источнику
curl "http://localhost:8080/api/v1/destinations?page_size=5"
curl "http://localhost:8080/api/v1/tours?page_size=5"
curl "http://localhost:8080/api/v1/tickets?page_size=5"
curl "http://localhost:8080/api/v1/hotels?city=Москва&page_size=5"
curl "http://localhost:8080/api/v1/hotels?source=rest_demo_msp"

# история синхронизаций (admin)
curl http://localhost:8080/api/v1/admin/sync-jobs -H "Authorization: Bearer <token>"
```

SQL:

```sql
SELECT source, COUNT(*) FROM destinations GROUP BY source ORDER BY 2 DESC;
SELECT source, COUNT(*) FROM tours GROUP BY source ORDER BY 2 DESC;
SELECT source, COUNT(*) FROM tickets GROUP BY source ORDER BY 2 DESC;
SELECT source, COUNT(*) FROM hotels GROUP BY source ORDER BY 2 DESC;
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

3. Для билетов дополнительно реализуйте `FetchTickets`, для отелей —
   `FetchHotels(context.Context) ([]model.Hotel, error)` и флаг `Hotels: true`
   в `Describe()`; для внешних серверов можно не писать адаптер вручную, а
   добавить коннектор в `integrations.connectors` (REST или gRPC).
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
        Hotels:         false,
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
  Travelpayouts и т.п.) **не входят в комплект по умолчанию**, потому что
  встроенные источники должны работать без ключей. Любой такой сервис можно
  подключить как внешний коннектор (`integrations.connectors`) с `api_key`.
- Реальные «билеты» без ключа получить нельзя: крупные авиа/ЖД API требуют
  регистрацию. Поэтому билеты в демо приходят из MSP-агрегаторов.
- Данные публичных API кешируются в памяти на 5–15 минут (Wikivoyage — 10 минут,
  Overpass — 15 минут, остальные — 5 минут), чтобы `FetchDestinations` и
  `FetchTours` не делали два одинаковых запроса за один синк.
- Внешние публичные API (Wikivoyage, Overpass, CityAPI, World Bank и др.) могут
  быть временно недоступны или ограничивать частоту запросов. Адаптеры ограничивают
  время запросов и сохраняют ранее загруженные записи в PostgreSQL, но не могут
  гарантировать свежесть данных без доступа к источнику.
