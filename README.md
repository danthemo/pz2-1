# Практическое занятие №4. Настройка Prometheus + Grafana для метрик. Интеграция с приложением

**Студент:** Ходыч Даниил Евгеньевич  
**Группа:** ЭФМО-02-25

---

## Цель работы

Целью работы является разработка учебного backend-приложения на Go с экспортом метрик для Prometheus и последующей визуализацией этих метрик в Grafana. В рамках задания необходимо реализовать HTTP-сервис, добавить endpoint `/metrics`, настроить сбор количества запросов, ошибок и времени обработки, подготовить конфигурацию Prometheus и описать базовые панели Grafana.

---

## Состав проекта

- `cmd/server/main.go` запускает HTTP-сервер на порту `8080` и подключает маршрут `/metrics`.
- `internal/httpapi/handler.go` содержит HTTP-обработчики маршрутов `/health` и `/students/{id}`.
- `internal/httpapi/middleware.go` реализует middleware для записи метрик по каждому HTTP-запросу.
- `internal/httpapi/response_writer.go` содержит обёртку над `http.ResponseWriter` для фиксации HTTP-статуса.
- `internal/metrics/metrics.go` описывает Prometheus-метрики приложения.
- `internal/student/model.go` описывает модель студента.
- `internal/student/repo.go` реализует in-memory-репозиторий студентов.
- `monitoring/prometheus.yml` содержит конфигурацию сбора метрик Prometheus.
- `monitoring/prometheus.docker.yml` содержит конфигурацию Prometheus для запуска через Docker.
- `monitoring/grafana/provisioning/datasources/prometheus.yml` автоматически подключает Prometheus как источник данных Grafana.
- `docker-compose.yml` запускает Prometheus и Grafana в контейнерах.

---

## Структура проекта

```text
pz4-monitoring/
  cmd/
    server/
      main.go
  internal/
    httpapi/
      handler.go
      middleware.go
      response_writer.go
    metrics/
      metrics.go
    student/
      model.go
      repo.go
  monitoring/
    grafana/
      provisioning/
        datasources/
          prometheus.yml
    prometheus.docker.yml
    prometheus.yml
  docker-compose.yml
  go.mod
  README.md
```

---

## Описание сервиса

В работе реализован HTTP-сервис со следующими маршрутами:

| Метод и маршрут | Назначение |
|------|----------|
| `GET /health` | Проверка работоспособности сервиса |
| `GET /students/{id}` | Получение информации о студенте по идентификатору |
| `GET /metrics` | Выдача метрик приложения в формате Prometheus |

Сервис хранит небольшой набор данных в памяти приложения и возвращает JSON-ответы. Для наблюдения за работой сервиса используется клиентская библиотека Prometheus для Go: приложение публикует метрики через `/metrics`, Prometheus периодически считывает их, а Grafana может использовать Prometheus как источник данных для графиков и дашбордов.

---

## Реализованные метрики

В проекте добавлены три основные метрики:

| Метрика | Тип | Назначение |
|------|------|----------|
| `app_http_requests_total` | CounterVec | Общее число HTTP-запросов с разрезом по методу и пути |
| `app_http_errors_total` | CounterVec | Число ошибочных ответов с разрезом по методу, пути и статус-коду |
| `app_http_request_duration_seconds` | HistogramVec | Распределение длительности обработки HTTP-запросов |

Метрики записываются в middleware после выполнения обработчика. Для определения кода ответа используется собственная обёртка `StatusResponseWriter`, которая сохраняет статус, переданный через `WriteHeader`.

---

## HTTP-обработчики

### Проверка состояния сервиса

Маршрут `GET /health` возвращает простой JSON-ответ:

![alt text](img/1.png)

Если маршрут вызывается методом, отличным от `GET`, сервер возвращает `405 Method Not Allowed`, а middleware учитывает этот ответ в метриках.

![alt text](img/2.png)

### Получение студента

Маршрут `GET /students/{id}` извлекает идентификатор из URL, проверяет его формат и ищет студента в репозитории.

Пример запроса:

```bash
curl http://localhost:8080/students/1
```

![alt text](img/3.png)

Если идентификатор передан в неверном формате, сервер возвращает `400 Bad Request`. Если студент не найден, сервер возвращает `404 Not Found`. Оба случая попадают в метрику `app_http_errors_total`.

![alt text](image.png)

### Экспорт метрик

Маршрут `GET /metrics` подключён через `promhttp.Handler()` и отдаёт данные в текстовом формате Prometheus.

После нескольких запросов в выводе `/metrics` появляются строки вида:

![alt text](img/4.png)

---

## Примеры проверки работы

### Запуск HTTP-сервера

```bash
go run ./cmd/server
```

### Проверка маршрутов

Во втором терминале:

```bash
curl http://localhost:8080/health
curl http://localhost:8080/students/1
curl http://localhost:8080/students/2
curl http://localhost:8080/students/999
curl http://localhost:8080/metrics
```

После этих запросов в `/metrics` должны быть доступны счётчики запросов, ошибок и histogram времени обработки.

## Настройка Prometheus

Файл `monitoring/prometheus.yml` содержит два задания сбора:

```yaml
global:
  scrape_interval: 5s

scrape_configs:
  - job_name: "go_app"
    static_configs:
      - targets: ["localhost:8080"]

  - job_name: "prometheus"
    static_configs:
      - targets: ["localhost:9090"]
```

Запуск Prometheus с локальным бинарным файлом:

```bash
prometheus --config.file=monitoring/prometheus.yml
```

После запуска интерфейс Prometheus доступен по адресу:

```text
http://localhost:9090
```

Чтобы увидеть веб-интерфейс Prometheus, откройте этот адрес в браузере. На главной странице можно вводить PromQL-запросы и нажимать `Execute`, чтобы увидеть значения метрик.

Для проверки подключения приложения откройте страницу:

```text
http://localhost:9090/targets
```

В разделе Targets цель `go_app` должна находиться в состоянии `UP`. Если отображается `DOWN`, значит Prometheus не может обратиться к Go-приложению на порту `8080`.

В строке запроса Prometheus можно проверить метрики:

```promql
app_http_requests_total
app_http_errors_total
app_http_request_duration_seconds_count
```

---

## Запуск Prometheus и Grafana через Docker

Для практической работы не обязательно устанавливать Prometheus и Grafana вручную. В проект добавлен `docker-compose.yml`, который запускает оба сервиса в контейнерах.

Сначала запустите Go-приложение:

```bash
go run ./cmd/server
```

Затем во втором терминале из корня проекта запустите контейнеры:

```bash
docker compose up -d
```

После запуска будут доступны:

| Сервис | Адрес |
|------|------|
| Go-приложение | `http://localhost:8080` |
| Prometheus | `http://localhost:9090` |
| Grafana | `http://localhost:3000` |

Чтобы увидеть веб-интерфейс Prometheus, откройте `http://localhost:9090`, затем перейдите в `Status` -> `Target health` или сразу откройте `http://localhost:9090/targets`. Там нужно проверить, что target `go_app` имеет состояние `UP`.

Чтобы увидеть веб-интерфейс Grafana, откройте `http://localhost:3000`. Grafana запускается с логином `admin` и паролем `admin`. После входа можно перейти в раздел Dashboards и создать новый dashboard.

Источник данных Prometheus подключается автоматически через provisioning-файл, поэтому вручную добавлять его при запуске через Docker Compose не требуется.

Для Docker используется отдельная конфигурация `monitoring/prometheus.docker.yml`. В ней Go-приложение указано как `host.docker.internal:8080`, потому что Prometheus работает внутри контейнера, а приложение запущено на основной системе Windows.

Проверить состояние сбора можно в Prometheus на странице Targets. Цель `go_app` должна перейти в состояние `UP`.

![alt text](img/6.png)

Остановить контейнеры:

```bash
docker compose down
```

---

## Настройка Grafana

Grafana используется для визуализации метрик, которые уже собраны Prometheus.

Последовательность настройки:

1. Запустить Grafana и открыть `http://localhost:3000`.
2. Если Grafana запущена через Docker Compose из этого проекта, источник Prometheus уже будет добавлен автоматически.
3. Если Grafana установлена вручную, перейти в раздел добавления источников данных.
4. Выбрать Prometheus.
5. Указать URL Prometheus: `http://localhost:9090`.
6. Сохранить источник данных.
7. Создать новый Dashboard и добавить панели.

Чтобы увидеть данные в веб-интерфейсе Grafana:

1. Откройте `http://localhost:3000`.
2. Войдите под пользователем `admin` с паролем `admin`.
3. Откройте раздел Dashboards.
4. Создайте новый dashboard.
5. Добавьте панель и выберите источник данных Prometheus.
6. Вставьте один из PromQL-запросов ниже.
7. Нажмите `Run queries` или обновите панель.

Перед построением графиков нужно сгенерировать несколько запросов к Go-приложению, иначе графики могут быть пустыми:

```powershell
1..20 | ForEach-Object { curl http://localhost:8080/health }
1..15 | ForEach-Object { curl http://localhost:8080/students/1 }
1..5  | ForEach-Object { curl http://localhost:8080/students/999 }
```

Примеры PromQL-запросов для панелей:

| Панель | Запрос |
|------|------|
| Общее число запросов | `sum(app_http_requests_total)` |
| Число ошибок | `sum(app_http_errors_total)` |
| Запросы по маршрутам | `sum by (path) (app_http_requests_total)` |
| Ошибки по статус-кодам | `sum by (status_code) (app_http_errors_total)` |
| Средняя длительность обработки | `sum(rate(app_http_request_duration_seconds_sum[1m])) / sum(rate(app_http_request_duration_seconds_count[1m]))` |

![alt text](img/5.png)

---

## Инструкция по запуску

### Установка зависимостей

Из корня проекта:

```bash
go mod tidy
```

### Запуск сервера

```bash
go run ./cmd/server
```

### Проверка маршрутов приложения

```bash
curl http://localhost:8080/health
curl http://localhost:8080/students/1
curl http://localhost:8080/metrics
```

### Запуск Prometheus

Через Docker Compose:

```bash
docker compose up -d
```

После запуска откройте веб-интерфейс Prometheus:

```text
http://localhost:9090
```

Страница проверки targets:

```text
http://localhost:9090/targets
```

Веб-интерфейс Grafana:

```text
http://localhost:3000
```

Логин и пароль Grafana:

```text
admin
admin
```

Или через локально установленный Prometheus:

```bash
prometheus --config.file=monitoring/prometheus.yml
```

### Сборка проекта

```bash
go build ./...
```

---

## Особенности реализации

- Для метрик используется пакет `github.com/prometheus/client_golang`.
- Endpoint `/metrics` подключён через `promhttp.Handler()`.
- `CounterVec` фиксирует количество запросов и ошибок.
- `HistogramVec` фиксирует длительность обработки HTTP-запросов.
- Middleware централизованно записывает метрики для всех маршрутов.
- HTTP-статус ответа фиксируется через собственную обёртку над `http.ResponseWriter`.
- Конфигурация Prometheus вынесена в отдельный файл `monitoring/prometheus.yml`.
- Репозиторий студентов хранится в памяти и не требует внешней базы данных.

---

## Контрольные вопросы

### Что такое метрики приложения?

Метрики приложения — это числовые показатели, которые описывают состояние и поведение сервиса во времени: количество запросов, число ошибок, время ответа, потребление памяти и другие параметры.

### Чем метрики отличаются от логов?

Логи описывают отдельные события, а метрики показывают агрегированное поведение системы. По логам удобно разбирать конкретную ошибку, а по метрикам — наблюдать динамику нагрузки, задержек и сбоев.

### Какую роль выполняет Prometheus?

Prometheus регулярно опрашивает HTTP-endpoint `/metrics`, сохраняет полученные значения как временные ряды и позволяет анализировать их с помощью PromQL.

### Что такое scraping в Prometheus?

Scraping — это процесс периодического сбора метрик с указанных targets. Prometheus сам делает HTTP-запросы к приложениям и забирает опубликованные метрики.

### Зачем приложению маршрут `/metrics`?

Маршрут `/metrics` нужен, чтобы приложение могло отдать Prometheus свои текущие метрики в стандартном текстовом формате.

### Что делает `promhttp.Handler()`?

`promhttp.Handler()` создаёт HTTP-обработчик, который публикует зарегистрированные Prometheus-метрики приложения.

### Для чего нужна Grafana?

Grafana подключается к Prometheus как к источнику данных и строит графики, панели и дашборды для наглядного анализа состояния приложения.

### Какие три основные метрики реализованы в этой работе?

В работе реализованы общее число запросов, число ошибочных ответов и длительность обработки HTTP-запросов.

### Что показывает Histogram?

Histogram показывает распределение наблюдаемых значений по заранее заданным интервалам. В этой работе histogram используется для анализа времени обработки HTTP-запросов.

### Почему мониторинг важен для сопровождения backend-приложений?

Мониторинг позволяет видеть состояние сервиса в динамике, быстро замечать рост ошибок, увеличение времени ответа и изменение нагрузки на отдельные маршруты.

---

## Вывод

В ходе выполнения практического занятия был реализован учебный HTTP-сервис на Go с экспортом метрик Prometheus. Приложение обрабатывает маршруты `/health` и `/students/{id}`, публикует `/metrics`, фиксирует количество запросов, число ошибок и длительность обработки. Дополнительно подготовлена конфигурация Prometheus и описана настройка Grafana для построения базового дашборда мониторинга backend-приложения.
