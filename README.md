# Практическое занятие №1. Разделение монолита на 2 микросервиса. Взаимодействие через HTTP

**Студент:** Ходыч Даниил Евгеньевич  
**Группа:** ЭФМО-02-25

---

## Цель работы

Целью работы является разделение учебного приложения на два отдельных микросервиса: `Auth service` и `Tasks service`, а также организация их синхронного взаимодействия по HTTP. В рамках задания необходимо реализовать межсервисный вызов с таймаутом, проброс `X-Request-ID`, базовое логирование и корректную обработку ошибок.

---

## Границы ответственности сервисов

- **Auth service** отвечает за упрощенную авторизацию пользователя. Сервис принимает логин и пароль, выдает учебный токен `demo-token`, а также проверяет валидность токена по отдельному HTTP-запросу.
- **Tasks service** отвечает за хранение и управление задачами. Задачи хранятся в памяти приложения. Перед выполнением любой CRUD-операции сервис обращается в `Auth service` для проверки токена.
- Взаимодействие между сервисами организовано через HTTP. Для трассировки запросов используется заголовок `X-Request-ID`, который передается от клиента в `Tasks service`, а затем пробрасывается в `Auth service`.

---

## Схема взаимодействия

```mermaid
sequenceDiagram
    participant C as Client
    participant T as Tasks service
    participant A as Auth service

    C->>T: Request with Authorization + X-Request-ID
    T->>A: GET /v1/auth/verify
    A-->>T: 200 OK / 401 Unauthorized
    T-->>C: 200 / 201 / 204 / 401 / 404 / 503
```

---

## Структура проекта

```text
tech-ip-sem2/
  services/
    auth/
      cmd/auth/main.go
      internal/handlers/auth.go
      internal/service/auth.go
    tasks/
      cmd/tasks/main.go
      internal/client/authclient.go
      internal/handlers/tasks.go
      internal/service/tasks.go
  shared/
    httpx/client.go
    logging/logger.go
    middleware/requestid.go
  docs/
    pz17_api.md
    pz17_diagram.md
  README.md
```

---

## Список эндпоинтов

### Auth service

| Метод | Путь | Описание |
|------|------|----------|
| POST | `/v1/auth/login` | Получение токена |
| GET | `/v1/auth/verify` | Проверка токена |

### Tasks service

| Метод | Путь | Описание |
|------|------|----------|
| POST | `/v1/tasks` | Создание задачи |
| GET | `/v1/tasks` | Получение списка задач |
| GET | `/v1/tasks/{id}` | Получение задачи по идентификатору |
| PATCH | `/v1/tasks/{id}` | Обновление задачи |
| DELETE | `/v1/tasks/{id}` | Удаление задачи |

Подробные примеры запросов и ответов приведены в [docs/pz17_api.md](/Users/danzemeow/Documents/Studies/2%20семестр/ТИП/pz2-1/docs/pz17_api.md).

---

## Примеры проверки работы

### Получение токена

```bash
curl -i -X POST http://localhost:8081/v1/auth/login \
  -H "Content-Type: application/json" \
  -H "X-Request-ID: req-001" \
  -d '{"username":"student","password":"student"}'
```

**Место для скриншота 1:** успешный запрос `POST /v1/auth/login` в Postman.

### Проверка токена

```bash
curl -i http://localhost:8081/v1/auth/verify \
  -H "Authorization: Bearer demo-token" \
  -H "X-Request-ID: req-002"
```

**Место для скриншота 2:** успешный запрос `GET /v1/auth/verify` в Postman.

### Создание задачи

```bash
curl -i -X POST http://localhost:8082/v1/tasks \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer demo-token" \
  -H "X-Request-ID: req-003" \
  -d '{"title":"Do PZ1","description":"split services","due_date":"2026-01-10"}'
```

**Место для скриншота 3:** успешный запрос `POST /v1/tasks` в Postman.

### Запрос без токена

```bash
curl -i http://localhost:8082/v1/tasks \
  -H "X-Request-ID: req-004"
```

**Место для скриншота 4:** ответ `401 Unauthorized` при запросе в `Tasks service` без токена.

---

## Подтверждение проброса request-id

При обращении клиента к `Tasks service` с заголовком `X-Request-ID` этот идентификатор сохраняется и передается дальше в `Auth service`. Благодаря этому в логах обоих сервисов можно увидеть один и тот же идентификатор запроса и проследить всю цепочку вызовов.

Пример:

```text
service=tasks method=POST path=/v1/tasks status=201 duration=1ms request_id=req-003 remote=[::1]:54321
service=auth method=GET path=/v1/auth/verify status=200 duration=0s request_id=req-003 remote=[::1]:54322
```

**Место для скриншота 5:** лог `Tasks service` с `request_id`.

**Место для скриншота 6:** лог `Auth service` с тем же `request_id`.

---

## Инструкция по запуску

### Локальный запуск

1. Перейти в корневую директорию проекта.
2. Запустить `Auth service`:

```bash
cd services/auth
export AUTH_PORT=8081
go run ./cmd/auth
```

3. В отдельном терминале запустить `Tasks service`:

```bash
cd services/tasks
export TASKS_PORT=8082
export AUTH_BASE_URL=http://127.0.0.1:8081
go run ./cmd/tasks
```

Если в системе `localhost` работает корректно, вместо `127.0.0.1` можно использовать `http://localhost:8081`.

### Сборка проекта

Из корня проекта:

```bash
go build ./...
```

---

## Коды ответов

### Auth service

- `200 OK` - токен успешно выдан или проверен
- `400 Bad Request` - некорректное тело запроса
- `401 Unauthorized` - неверные учетные данные или невалидный токен

### Tasks service

- `200 OK` - успешное чтение или обновление данных
- `201 Created` - задача успешно создана
- `204 No Content` - задача успешно удалена
- `400 Bad Request` - некорректные входные данные
- `401 Unauthorized` - токен отсутствует или невалиден
- `404 Not Found` - задача не найдена
- `503 Service Unavailable` - сервис авторизации недоступен

---

## Вывод

В ходе выполнения практического задания было реализовано разделение приложения на два микросервиса с четким распределением ответственности. Настроено взаимодействие между сервисами по HTTP, реализованы таймауты, передача `X-Request-ID`, базовое логирование и обработка ошибок. Также был реализован полный набор CRUD-операций для задач и подготовлена документация по запуску и использованию сервисов.
