# API для практического занятия

## Переменные окружения

### Auth service

- `AUTH_PORT=8081`

### Tasks service

- `TASKS_PORT=8082`
- `AUTH_BASE_URL=http://127.0.0.1:8081`
- `AUTH_TIMEOUT_MS=3000`

Если в вашей среде `localhost` работает корректно, можно использовать и `http://localhost:8081`.

## Auth service

### `POST /v1/auth/login`

Возвращает учебный токен по логину и паролю `student/student`.

Пример запроса:

```bash
curl -s -X POST http://localhost:8081/v1/auth/login \
  -H "Content-Type: application/json" \
  -H "X-Request-ID: req-001" \
  -d '{"username":"student","password":"student"}'
```

Успешный ответ:

```json
{
  "access_token": "demo-token",
  "token_type": "Bearer"
}
```

Коды ответов:

- `200 OK` - токен выдан
- `400 Bad Request` - некорректный JSON
- `401 Unauthorized` - неверные учетные данные

### `GET /v1/auth/verify`

Проверяет заголовок `Authorization: Bearer demo-token`.

Пример запроса:

```bash
curl -i http://localhost:8081/v1/auth/verify \
  -H "Authorization: Bearer demo-token" \
  -H "X-Request-ID: req-002"
```

Успешный ответ:

```json
{
  "valid": true,
  "subject": "student"
}
```

Ответ при невалидном токене:

```json
{
  "valid": false,
  "error": "unauthorized"
}
```

Коды ответов:

- `200 OK` - токен валиден
- `401 Unauthorized` - токен отсутствует или невалиден

## Tasks service

Все запросы требуют:

- `Authorization: Bearer <token>`
- `X-Request-ID` - опционально, если не передан, сервис сгенерирует его сам

### `POST /v1/tasks`

Пример:

```bash
curl -i -X POST http://localhost:8082/v1/tasks \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer demo-token" \
  -H "X-Request-ID: req-003" \
  -d '{"title":"Do PZ17","description":"split services","due_date":"2026-01-10"}'
```

Успешный ответ:

```json
{
  "id": "t_001",
  "title": "Do PZ17",
  "description": "split services",
  "due_date": "2026-01-10",
  "done": false
}
```

Коды ответов:

- `201 Created` - задача создана
- `400 Bad Request` - неверный JSON или неверный формат `due_date`
- `401 Unauthorized` - токен невалиден
- `503 Service Unavailable` - сервис авторизации недоступен

### `GET /v1/tasks`

Пример:

```bash
curl -i http://localhost:8082/v1/tasks \
  -H "Authorization: Bearer demo-token" \
  -H "X-Request-ID: req-004"
```

Ответ:

```json
[
  {
    "id": "t_001",
    "title": "Do PZ17",
    "done": false
  }
]
```

### `GET /v1/tasks/{id}`

Пример:

```bash
curl -i http://localhost:8082/v1/tasks/t_001 \
  -H "Authorization: Bearer demo-token" \
  -H "X-Request-ID: req-005"
```

Коды ответов:

- `200 OK` - задача найдена
- `401 Unauthorized` - токен невалиден
- `404 Not Found` - задача не найдена
- `503 Service Unavailable` - сервис авторизации недоступен

### `PATCH /v1/tasks/{id}`

Пример:

```bash
curl -i -X PATCH http://localhost:8082/v1/tasks/t_001 \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer demo-token" \
  -H "X-Request-ID: req-006" \
  -d '{"title":"Read lecture (updated)","done":true}'
```

### `DELETE /v1/tasks/{id}`

Пример:

```bash
curl -i -X DELETE http://localhost:8082/v1/tasks/t_001 \
  -H "Authorization: Bearer demo-token" \
  -H "X-Request-ID: req-007"
```

Коды ответов:

- `204 No Content` - задача удалена
- `401 Unauthorized` - токен невалиден
- `404 Not Found` - задача не найдена
- `503 Service Unavailable` - сервис авторизации недоступен
