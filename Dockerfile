# Stage 1: Build stage
FROM golang:1.25-alpine AS builder

WORKDIR /build

COPY go.mod go.sum ./

RUN go mod download

COPY . .

# Compile both the server and worker statically-linked Go binaries
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o server ./cmd/server
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o worker ./cmd/worker

# Stage 2: Runtime stage
FROM alpine:3.20

RUN apk add --no-cache ca-certificates tzdata

WORKDIR /app

# Copy the compiled binaries
COPY --from=builder /build/server .
COPY --from=builder /build/worker .

# Copy HTML templates
COPY templates/ templates/

EXPOSE 8443

CMD ["./server"]
