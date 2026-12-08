# GoTravel WebSocket

WebSocket в GoTravel — это realtime-канал для геолокации, presence (кто сейчас
в комнате) и произвольных событий (чат, координация групп). Он **не заменяет
REST**: каталог, заказы, билеты и авторизация по-прежнему доступны через
`/api/v1/*`.

Типичные сценарии:

- показать на карте участников поездки/группы в реальном времени;
- делиться геопозицией гида или туриста;
- рассылать события комнаты (чат, статусы, договорённости);
- держать список онлайн-участников (presence).

## Подключение

```
ws://localhost:8080/ws?room=global&user_id=<uuid>&name=Traveler
wss://travel.example.com/ws?room=global&user_id=<uuid>&name=Traveler
```

Алиас с тем же обработчиком: `ws://localhost:8080/ws/events`.

Из локальной Wi-Fi сети используйте IP хоста:

```
ws://192.168.31.15:8080/ws?room=global&user_id=<uuid>&name=Traveler
```

### Параметры запроса

| Параметр | Обязательный | По умолчанию | Описание |
|---|---|---|---|
| `room` | нет | `global` | Комната. Участники видят только свою комнату. |
| `user_id` | нет | случайный UUID | Идентификатор пользователя. Можно передать заголовком `X-User-Id`. |
| `name` | нет | `Guest` | Отображаемое имя. |

`user_id` — это логический идентификатор, а не токен. WebSocket-эндпоинт сейчас
**публичный**: он не проверяет JWT и не читает БД. В production его стоит
закрыть авторизацией (например, проверять access token до upgrade) или
валидировать `user_id` на прокси/шлюзе.

### Что происходит при подключении

```mermaid
sequenceDiagram
    participant C as Client
    participant H as WS Hub
    participant R as Room(global)

    C->>H: GET /ws?room=global&user_id=u1&name=Tester
    H->>R: register(client)
    H-->>R: presence (обновлённый список)
    H-->>C: snapshot (все участники комнаты)
    R-->>C: presence
    Note over C,R: соединение открыто
```

1. Клиент подключается по `ws://`/`wss://`.
2. Сервер создаёт соединение с отдельным `id` (UUID подключения) и логическим
   `user_id`.
3. Клиент получает `snapshot` — снимок комнаты на момент входа.
4. Всем в комнате (включая нового участника) уходит `presence` с обновлённым
   списком.

## Формат сообщений

Все сообщения — JSON-объекты с полем `type`. Неизвестные или битые JSON
игнорируются. Максимальный размер входящего сообщения — **64 KB**.

### Геолокация

Клиент → сервер:

```json
{
  "type": "location",
  "location": {
    "lat": 55.7558,
    "lng": 37.6173,
    "accuracy": 10
  }
}
```

Сервер обновляет позицию отправителя и рассылает **всем в комнате, включая
отправителя**:

```json
{
  "type": "location",
  "room": "global",
  "user_id": "u1",
  "name": "Tester",
  "location": { "lat": 55.7558, "lng": 37.6173, "accuracy": 10 }
}
```

Поля `location`:

| Поле | Тип | Описание |
|---|---|---|
| `lat` | number | Широта |
| `lng` | number | Долгота |
| `accuracy` | number, optional | Точность в метрах |

### Смена комнаты

Клиент → сервер:

```json
{ "type": "join", "room": "room-1" }
```

Сервер:

1. убирает соединение из старой комнаты и рассылает туда `presence`;
2. добавляет в новую комнату;
3. рассылает `presence` новой комнате;
4. отправляет клиенту `snapshot` новой комнаты.

Если `room` пустой или совпадает с текущей — ничего не происходит.

### Чат и произвольные события

Клиент → сервер:

```json
{ "type": "chat", "message": "Привет!" }
```

Сервер перезаписывает `user_id`, `name`, `room` и рассылает сообщение всем в
комнате, **кроме отправителя**:

```json
{
  "type": "chat",
  "room": "global",
  "user_id": "u1",
  "name": "Tester",
  "message": "Привет!"
}
```

Любой `type`, кроме `location` и `join`, обрабатывается как широковещательное
событие. Так можно сделать `typing`, `status`, `ping-custom` и т.п.

### Сообщения сервера

`snapshot` — снимок комнаты при входе или после `join`:

```json
{
  "type": "snapshot",
  "room": "global",
  "payload": [
    {
      "id": "connection-uuid",
      "user_id": "u1",
      "name": "Tester",
      "location": { "lat": 55.75, "lng": 37.62, "accuracy": 5 }
    }
  ]
}
```

`presence` — обновлённый список участников (при входе, выходе, смене комнаты):

```json
{
  "type": "presence",
  "room": "global",
  "payload": [
    { "id": "connection-uuid", "user_id": "u1", "name": "Tester", "location": {} }
  ]
}
```

> `id` — UUID конкретного соединения. У одного `user_id` может быть несколько
> соединений (телефон + ноутбук), и это нормально.

### Сводка типов

| Направление | `type` | Кто получает | Назначение |
|---|---|---|---|
| клиент → сервер | `location` | — | обновить позицию |
| клиент → сервер | `join` | — | перейти в другую комнату |
| клиент → сервер | любой другой | — | broadcast-событие |
| сервер → клиент | `snapshot` | только вошедший | снимок комнаты |
| сервер → клиент | `presence` | вся комната | список участников |
| сервер → клиент | `location` | вся комната | позиция участника |
| сервер → клиент | `<type>` | вся комната, кроме автора | чат/событие |

## Тайминги и лимиты

| Параметр | Значение | Что означает |
|---|---|---|
| Максимальный размер сообщения | 64 KB | Крупные сообщения отклоняются |
| Ping сервера | каждые 54 с | Проверка живости соединения |
| Pong/read deadline | 120 с | Нет pong или сообщений — соединение закрывается |
| Write deadline | 10 с | Зависшая запись обрывает соединение |
| Буфер отправки | 256 сообщений | Переполнение отключает медленного клиента |
| Комнаты | в памяти процесса | Для нескольких инстансов нужен общий pub/sub |
| Хранение истории | нет | `snapshot`/`presence` живут только в памяти |

WebSocket-хаб хранит подключения и позиции **в памяти процесса**. После
рестарта сервиса комнаты и позиции очищаются. Для нескольких экземпляров
приложения (replicas, Kubernetes) нужен общий брокер: Redis pub/sub, NATS или
Kafka — иначе клиенты, подключённые к разным инстансам, не увидят друг друга.

## Пример на JavaScript (браузер)

```js
const params = new URLSearchParams({
  room: "global",
  user_id: "11111111-2222-3333-4444-555555555555",
  name: "Traveler",
});

const ws = new WebSocket(`ws://localhost:8080/ws?${params}`);

ws.onopen = () => {
  console.log("connected");
  setInterval(() => {
    if (ws.readyState === WebSocket.OPEN) {
      ws.send(JSON.stringify({
        type: "location",
        location: { lat: 55.7558, lng: 37.6173, accuracy: 10 },
      }));
    }
  }, 3000);
};

ws.onmessage = (event) => {
  const msg = JSON.parse(event.data);
  switch (msg.type) {
    case "snapshot":
      console.log("room snapshot:", msg.payload);
      break;
    case "presence":
      console.log("online now:", msg.payload.map((u) => u.name));
      break;
    case "location":
      console.log("moved:", msg.user_id, msg.location);
      break;
    case "chat":
      console.log(`${msg.name}: ${msg.message}`);
      break;
  }
};

ws.onclose = (event) => console.log("closed", event.code, event.reason);
ws.onerror = (event) => console.error("ws error", event);
```

Переподключение с backoff:

```js
let ws;
let attempt = 0;

function connect() {
  ws = new WebSocket("ws://localhost:8080/ws?room=global&name=Traveler");
  ws.onopen = () => { attempt = 0; };
  ws.onclose = () => {
    const delay = Math.min(30000, 1000 * 2 ** attempt++);
    setTimeout(connect, delay);
  };
  ws.onmessage = (event) => console.log(JSON.parse(event.data));
}

connect();
```

## Пример на Python

```python
import json
import websocket  # pip install websocket-client

ws = websocket.create_connection(
    "ws://localhost:8080/ws?room=global&user_id=u1&name=Tester"

print(ws.recv())  # snapshot

ws.send(json.dumps({
    "type": "location",
    "location": {"lat": 55.75, "lng": 37.62, "accuracy": 5},
}))

for _ in range(3):
    print(ws.recv())  # presence / location

ws.send(json.dumps({"type": "join", "room": "room-1"}))
print(ws.recv())  # snapshot новой комнаты

ws.close()
```

## Проверка вручную

### Вариант 1: два клиента в браузере

1. Откройте два окна/вкладки с одинаковым `room`, но разными `user_id`.
2. В первом окне отправьте `location`.
3. Во втором окне должно появиться `location` с `user_id` первого.
4. При закрытии вкладки второй клиент получит обновлённый `presence`.

### Вариант 2: `wscat`

```bash
npm install -g wscat
wscat -c "ws://localhost:8080/ws?room=global&user_id=u1&name=Tester"
```

Введите:

```json
{"type":"location","location":{"lat":55.75,"lng":37.62,"accuracy":5}}
```

### Вариант 3: Postman

1. New → WebSocket.
2. URL: `ws://localhost:8080/ws?room=global&user_id=u1&name=Traveler`.
3. Connect — придёт `snapshot`.
4. Отправьте сообщение `location` из примера выше.
5. Проверьте входящие `location`/`presence`.

Готовая папка **WebSocket** с описанием сообщений есть в
`postman/go-travel.postman_collection.json`.

## Диагностика

| Симптом | Причина | Решение |
|---|---|---|
| Сразу закрывается | Неверный URL/схема | Используйте `ws://` для HTTP и `wss://` для HTTPS |
| Нет `snapshot` | Прокси не поддерживает Upgrade | Разрешите WebSocket в Nginx/Caddy |
| Не видно других участников | Разные `room` или разные инстансы | Проверьте `room`, при нескольких репликах настройте pub/sub |
| Соединение рвётся через ~2 минуты | Клиент не отвечает на ping/pong | Используйте библиотеку с поддержкой ping или шлите сообщения |
| Сообщения теряются | Переполнен буфер (медленный клиент) | Читайте входящие сразу, не блокируйте event loop |
| `user_id` подделан | Эндпоинт публичный | Закройте WS авторизацией на шлюзе/в приложении |

## Безопасность

- Сейчас `CheckOrigin` разрешает все origin, а JWT не проверяется. Это удобно
  для локальной разработки и демо, но в production закройте эндпоинт.
- Не передавайте в WS секреты и платёжные данные: сообщения видят все в комнате.
- Для `wss://` используйте reverse proxy с TLS (см. `docs/DEPLOYMENT.md`).
- Ограничивайте частоту `location` на клиенте (например, раз в 3–5 секунд),
  чтобы не перегружать комнату.

## Связанные документы

- [REST API](REST.md) — каталог, заказы, билеты, авторизация.
- [Источники данных](SOURCES.md) — откуда берутся направления, туры и билеты.
- [Архитектура](ARCHITECTURE.md) — слои и поток данных.
