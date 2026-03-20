FROM golang:1.25 AS build

WORKDIR /app

COPY go.mod ./
COPY services ./services
COPY shared ./shared

RUN CGO_ENABLED=0 GOOS=linux go build -o /out/tasks ./services/tasks/cmd/tasks

FROM gcr.io/distroless/base-debian12

COPY --from=build /out/tasks /tasks

EXPOSE 8082

ENTRYPOINT ["/tasks"]
