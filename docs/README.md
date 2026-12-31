# Документация GoTravel

- [REST API](REST.md) — все эндпоинты (включая публичные данные Wikivoyage/OpenStreetMap Overpass, избранное, алерты цен и календарь низких цен), авторизация, пагинация, примеры `curl`.
- [WebSocket](WEBSOCKET.md) — геолокация, presence, комнаты, форматы сообщений.
- [Архитектура](ARCHITECTURE.md) — слои, синхронизация MSP и публичных API (Wikivoyage, Overpass), билеты, отели, избранное/алерты/календарь, push, трекинг аутентификации (устройства, IP, аудит, rate limit).
- [Деплой на VPS](DEPLOYMENT.md) — Docker, Nginx/Caddy, TLS, backup, systemd.
- [Swagger UI](http://localhost:8080/swagger/index.html) — интерактивная документация (локально).
- [OpenAPI YAML](../api/swagger/swagger.yaml) — спецификация.
- [Postman collection](../postman/go-travel.postman_collection.json) — готовая коллекция (Health, Tickets + Calendar, Hotels, Favorites, Price Alerts, Integrations, Auth, Admin, WebSocket).
- [Скриншоты и медиа](images/) — Landing, Swagger UI, Admin panel и примеры фотографий каталога.
- [README проекта](../README.md) — метрики, возможности, быстрый старт, релизы и CI/CD.
- [Шаблон описания релиза](../.github/release-notes.md) — полное описание каждого GitHub Release.
