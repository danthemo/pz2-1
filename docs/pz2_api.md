# API для практического занятия №2

## Proto-контракт

Сервис описан в файле `proto/student.proto`.

```proto
syntax = "proto3";

package student;

option go_package = "example.com/pz2-grpc/gen/studentpb;studentpb";

message PingRequest {
  string message = 1;
}

message PingResponse {
  string message = 1;
}

message GetStudentRequest {
  int64 id = 1;
}

message Student {
  int64 id = 1;
  string full_name = 2;
  string group = 3;
  string email = 4;
}

message GetStudentResponse {
  Student student = 1;
}

service StudentService {
  rpc Ping(PingRequest) returns (PingResponse);
  rpc GetStudentByID(GetStudentRequest) returns (GetStudentResponse);
}
```

## RPC-методы

### `Ping`

Используется для проверки доступности сервиса.

Пример клиентского вызова:

```go
resp, err := client.Ping(ctx, &studentpb.PingRequest{
    Message: "hello grpc",
})
```

Ожидаемый ответ:

```text
message: "Server received: hello grpc"
```

Если поле `message` не заполнено, сервер использует значение `ping`.

### `GetStudentByID`

Возвращает сведения о студенте по идентификатору.

Пример клиентского вызова:

```go
resp, err := client.GetStudentByID(ctx, &studentpb.GetStudentRequest{
    Id: 1,
})
```

Успешный результат:

```text
student {
  id: 1
  full_name: "Ходыч Даниил Евгеньевич"
  group: "ЭФМО-02-25"
  email: "danthemo@mail.ru"
}
```

## Обработка ошибок

- При `id <= 0` сервер возвращает `codes.InvalidArgument`.
- Если студент не найден, сервер возвращает `codes.NotFound`.

## Сборка и запуск

```bash
go build ./...
go run ./cmd/server
go run ./cmd/client
```
