# Диаграмма взаимодействия

```mermaid
sequenceDiagram
    participant C as gRPC Client
    participant S as StudentService
    participant R as In-memory Repository

    C->>S: Ping("hello grpc")
    S-->>C: PingResponse("Server received: hello grpc")

    C->>S: GetStudentByID(1)
    S->>R: GetByID(1)
    R-->>S: Student
    S-->>C: GetStudentResponse(Student)
```
