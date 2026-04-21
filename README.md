# Практическое занятие №2. gRPC: создание простого микросервиса, вызовы методов

**Студент:** Ходыч Даниил Евгеньевич  
**Группа:** ЭФМО-02-25

---

## Цель работы

Целью работы является разработка учебного gRPC-микросервиса на Go с использованием Protocol Buffers. В рамках задания необходимо описать контракт сервиса в `.proto`-файле, сгенерировать код клиента и сервера, реализовать gRPC-сервер `StudentService`, а также подготовить клиент для вызова методов `Ping` и `GetStudentByID`.

---

## Состав проекта

- `proto/student.proto` содержит protobuf-контракт сервиса и сообщений.
- `gen/studentpb/` содержит сгенерированный Go-код для protobuf и gRPC.
- `internal/student/data.go` реализует in-memory-репозиторий студентов.
- `internal/student/service.go` реализует методы gRPC-сервиса.
- `cmd/server/main.go` запускает gRPC-сервер на порту `50051`.
- `cmd/client/main.go` запускает учебный клиент и демонстрирует вызовы методов.

---

## Структура проекта

```text
pz2-grpc/
  cmd/
    client/
      main.go
    server/
      main.go
  docs/
    pz2_api.md
    pz2_diagram.md
  gen/
    studentpb/
      student.pb.go
      student_grpc.pb.go
  internal/
    student/
      data.go
      service.go
  proto/
    student.proto
  go.mod
  README.md
```

---

## Описание сервиса

В работе реализован один gRPC-сервис `StudentService` со следующими методами:

| Метод | Назначение |
|------|----------|
| `Ping` | Проверка доступности сервиса |
| `GetStudentByID` | Получение информации о студенте по идентификатору |

Сервис хранит небольшой набор данных в памяти приложения и возвращает типизированные protobuf-ответы.

Подробное описание сообщений и сценариев приведено в [docs/pz2_api.md](docs/pz2_api.md). Схема взаимодействия клиента и сервера приведена в [docs/pz2_diagram.md](docs/pz2_diagram.md).

---

## Proto-контракт

Файл `proto/student.proto` описывает:

- сообщения `PingRequest` и `PingResponse`;
- сообщения `GetStudentRequest`, `Student` и `GetStudentResponse`;
- сервис `StudentService` и его RPC-методы.

Основной фрагмент контракта:

```proto
syntax = "proto3";

package student;

option go_package = "example.com/pz2-grpc/gen/studentpb;studentpb";

service StudentService {
  rpc Ping(PingRequest) returns (PingResponse);
  rpc GetStudentByID(GetStudentRequest) returns (GetStudentResponse);
}
```

---

## Примеры проверки работы

### Запуск gRPC-сервера

```bash
go run ./cmd/server
```

Ожидаемый результат:

```text
gRPC server started on :50051
```

### Запуск gRPC-клиента

```bash
go run ./cmd/client
```

Ожидаемый пример вывода:

```text
Ping response: Server received: hello grpc
Student: id=1, full_name=Ходыч Даниил Евгеньевич, group=ЭФМО-02-25, email=danthemo@mail.ru
```

![alt text](img/1.png)

### Проверка сценария ошибки

Если в клиенте изменить идентификатор:

```go
Id: 1,
```

на

```go
Id: 999,
```

![alt text](img/2.png)

сервис вернёт gRPC-ошибку `NotFound`, так как студент с таким идентификатором отсутствует в памяти сервера.

---

## Инструкция по генерации кода

Для генерации protobuf- и gRPC-кода использовалась команда:

```bash
protoc --proto_path=proto --go_out=. --go_opt=module=example.com/pz2-grpc --go-grpc_out=. --go-grpc_opt=module=example.com/pz2-grpc proto/student.proto
```

Для её выполнения должны быть доступны:

- `protoc`;
- `protoc-gen-go`;
- `protoc-gen-go-grpc`.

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

### Запуск клиента

Во втором терминале:

```bash
go run ./cmd/client
```

### Сборка проекта

```bash
go build ./...
```

---

## Особенности реализации

- gRPC-сервер использует пакет `google.golang.org/grpc`.
- Для локального подключения клиента применяются `insecure` credentials, что допустимо в учебной среде.
- Ошибки обрабатываются через `status.Error` и коды `codes.InvalidArgument` и `codes.NotFound`.
- Репозиторий студентов хранится в памяти и не требует внешней базы данных.

---

## Вывод

В ходе выполнения практического задания был реализован минимальный учебный gRPC-микросервис на Go. В проекте описан protobuf-контракт, сгенерирован типизированный код клиента и сервера, реализованы методы `Ping` и `GetStudentByID`, а также подготовлен демонстрационный клиент для проверки работы сервиса. Практика показывает базовый цикл разработки gRPC-приложения: от описания контракта до запуска сервера и клиентских вызовов.
